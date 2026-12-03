package analyser

import (
	"hash/fnv"
	"strings"

	"github.com/Gui97p/wisp/internal/ast"
)

var BoxCodes = []string{
	"int", "int8", "int16", "int32", "int64",
	"uint", "uint8", "uint16", "uint32", "uint64",
	"float32", "float64",
	"bool", "string", "pointer", "error", "null", "char",
}

func BoxCode(name string) int {
	for i, code := range BoxCodes {
		if code == name {
			return i + 1
		}
	}
	return 0
}

type BoxLayout struct {
	Code     string
	Identity string
}

func boxPrimitiveName(name string) string {
	if name == "float" {
		return "float64"
	}
	return name
}

func BoxKey(t Type) string {
	switch v := t.(type) {
	case PrimitiveType:
		return boxPrimitiveName(v.Name)
	case NamedType:
		return qualifiedName(v.Module, v.Name)
	case *StructType:
		return qualifiedName(v.Module, v.Name)
	case PointerType:
		return "*" + BoxKey(v.Element)
	case VoidType:
		return "void"
	}
	return t.String()
}

func qualifiedName(module, name string) string {
	if module == "" {
		return name
	}
	return strings.ReplaceAll(module, "/", ".") + "." + name
}

func Layout(t Type) BoxLayout {
	switch v := t.(type) {
	case PrimitiveType:
		return BoxLayout{Code: boxPrimitiveName(v.Name)}
	case NamedType:
		if isCharType(v) {
			return BoxLayout{Code: "char"}
		}
		if v.Enum {
			return BoxLayout{Code: "int", Identity: BoxKey(v)}
		}
		return BoxLayout{Identity: BoxKey(v)}
	case ErrorType:
		return BoxLayout{Code: "error"}
	case NullType:
		return BoxLayout{Code: "null"}
	case PointerType:
		pointee := "void"
		switch elem := v.Element.(type) {
		case PrimitiveType, NamedType, *StructType:
			pointee = BoxKey(elem)
		case PointerType:
			pointee = "pointer"
		}
		return BoxLayout{Code: "pointer", Identity: pointee}
	}
	return BoxLayout{}
}

func (l BoxLayout) Named() bool {
	return l.Code == "" && l.Identity != ""
}

func boxable(t Type) (bool, string) {
	switch v := t.(type) {
	case PrimitiveType:
		return true, ""
	case UntypedIntType, UntypedFloatType:
		return true, ""
	case NamedType:
		return boxable(v.Underlying)
	case PointerType, ErrorType, NullType:
		return true, ""
	case *StructType:
		if v.Optional != nil {
			return boxable(v.Optional)
		}
		return false, "pass a pointer to it instead"
	case ArrayType, SpanType:
		return false, "pass its address or a string instead"
	case BoxedType:
		return false, "an any is what the variadic already holds: write the type it should be"
	}
	return false, ""
}

func (ft *FuncType) acceptsBoxes() bool {
	if !ft.Variadic || len(ft.Params) == 0 {
		return false
	}
	_, boxed := ft.Params[len(ft.Params)-1].(BoxedType)
	return boxed
}

func (a *Analyser) checkBoxedArgs(expr *ast.CallExpr, argTypes []Type, fixed int) {
	if !hasSpread(a, expr.Args) && len(argTypes) != len(expr.Args) {
		a.error(expr, "a call with several results cannot be passed to an untyped variadic: spread it with ...")
		return
	}

	boxedEnd := len(argTypes)
	argEnd := len(expr.Args)
	if expr.Spread {
		boxedEnd--
		argEnd--
		span, isSpan := argTypes[boxedEnd].(SpanType)
		if boxedEnd < fixed || !isSpan {
			a.error(expr, "... passes on the untyped variadic of the calling function, and has to be the last argument")
			return
		}
		if _, boxed := span.Element.(BoxedType); !boxed {
			a.errorf(expr, "... passes on an untyped variadic, got %s", span.String())
			return
		}
	}

	box := func(node ast.Node, t Type) bool {
		if _, invalid := t.(InvalidType); invalid {
			return false
		}
		ok, hint := boxable(t)
		if !ok {
			hint = variadicHint(node, t, hint)
			d := a.errorf(node, "cannot pass %s as an untyped variadic argument", t.String())
			if hint != "" {
				d.WithHelp("%s", hint)
			}
			return false
		}
		return true
	}

	f := fixed
	for j := fixed; j < argEnd; j++ {
		arg := expr.Args[j]
		if a.spreadArgs[arg] {
			values := a.info.SpreadTypes[arg]
			boxes := make([]Type, len(values))
			allowed := true
			for k, value := range values {
				boxes[k] = value
				if !box(arg, value) {
					allowed = false
				}
			}
			if allowed {
				if len(values) == 1 {
					a.info.Boxes[arg] = values[0]
				} else {
					a.info.SpreadBoxes[arg] = boxes
				}
			}
			f += len(values)
			continue
		}

		t := argTypes[f]
		f++
		if _, invalid := t.(InvalidType); invalid {
			continue
		}

		switch t.(type) {
		case UntypedIntType:
			t = defaultType(t)
			a.fixUntyped(arg, t)
		case UntypedFloatType:
			t = PrimitiveType{Name: "float64"}
			a.fixUntyped(arg, t)
		}

		if st, isStruct := t.(*StructType); isStruct && st.Optional == nil && isAddressable(arg) {
			address := &ast.UnaryExpr{Operator: "&", Value: arg}
			a.at(arg, address)
			t = PointerType{Element: t}
			a.info.Types[address] = t
			expr.Args[j] = address
			arg = address
		}

		if _, held := t.(BoxedType); held {
			continue
		}

		if !box(arg, t) {
			continue
		}
		a.info.Boxes[arg] = t
	}
}

func (a *Analyser) checkTypeCase(expr *ast.BinaryExpr) Type {
	if !expr.TypeTest {
		a.errorf(expr, "an any value is inspected with a match on types").
			WithHelp("write `match type a { int |v| => ... }`")
		return InvalidType{}
	}

	if group, ok := a.typeGroup(expr.Right); ok {
		a.info.TypeCases[expr] = &TypeCase{Type: group, Group: true}
		return PrimitiveType{Name: "bool"}
	}

	t, ok := a.labelType(expr.Right)
	if !ok {
		return InvalidType{}
	}

	if it, isInterface := t.(*InterfaceType); isInterface {
		switch {
		case it.builtin != "" || it.ConstraintOnly():
			a.errorf(expr.Right, "%s is a constraint, so it cannot be used in a case", it.Name)
			return InvalidType{}
		case !it.Dynamic:
			a.errorf(expr.Right, "interface %s needs to be dynamic to be used in a case", it.Name).
				WithHelp("write #dynamic before its declaration: the values of the types that implement it can then be told apart here")
			return InvalidType{}
		}
		a.info.TypeCases[expr] = &TypeCase{Type: t, Dynamic: it}
		return PrimitiveType{Name: "bool"}
	}

	if okType, hint := boxable(t); !okType {
		d := a.errorf(expr.Right, "%s cannot be held by an untyped variadic", t.String())
		if hint != "" {
			d.WithHelp("%s", hint)
		}
		return InvalidType{}
	}

	a.info.TypeCases[expr] = &TypeCase{Type: t, Group: false}
	return PrimitiveType{Name: "bool"}
}

func (a *Analyser) typeGroup(label ast.Expression) (Type, bool) {
	id, ok := label.(*ast.IdentLiteral)
	if !ok || (id.Value != "signed" && id.Value != "unsigned") {
		return nil, false
	}
	if sym, found := a.scope.Resolve(id.Value); found && isTypeSymbol(sym) {
		return nil, false
	}
	if id.Value == "signed" {
		return PrimitiveType{Name: "int"}, true
	}
	return PrimitiveType{Name: "uint"}, true
}

func (a *Analyser) labelType(label ast.Expression) (Type, bool) {
	switch l := label.(type) {
	case *ast.NullLiteral:
		return NullType{}, true
	case *ast.TypeLabel:
		t := a.resolveTypeRef(l, a.scope, l.Type)
		if _, invalid := t.(InvalidType); invalid || t == nil {
			return nil, false
		}
		return t, true
	case *ast.IdentLiteral:
		sym, found := a.scope.Resolve(l.Value)
		if found && sym.Kind == INTERFACE {
			sym.Used = true
			return sym.Type, true
		}
		if !found || !isTypeSymbol(sym) {
			a.errorf(l, "%s is not a type", l.Value).WithHelp("an arm of a match on types names a type, or one of the groups signed and unsigned")
			return nil, false
		}
		sym.Used = true
		return sym.Type, true
	case *ast.MemberExpr:
		if module, isIdent := l.Object.(*ast.IdentLiteral); isIdent {
			if sym, found := a.lookupType(a.scope, module.Value, l.Field); found && (isTypeSymbol(sym) || sym.Kind == INTERFACE) {
				return sym.Type, true
			}
		}
	}

	a.error(label, "an any value is only compared with a type, in a match").
		WithHelp("write `match type a { int |v| => ... }`")
	return nil, false
}

func isTypeSymbol(sym *Symbol) bool {
	return sym.Kind == TYPE || sym.Kind == STRUCT
}

func (a *Analyser) narrowSwitchVariable(condition ast.Expression) {
	match, ok := condition.(*ast.BinaryExpr)
	if !ok || match.Bind == nil {
		return
	}
	tc := a.info.TypeCases[match]
	if tc == nil {
		a.scope.Define(&Symbol{Name: match.Bind.Name, Kind: VAR, Type: InvalidType{}, Used: true, Line: match.Bind.Line, Col: match.Bind.Col})
		return
	}
	id, ok := match.Left.(*ast.IdentLiteral)
	if !ok {
		return
	}
	original := a.info.Idents[id]
	if original == nil {
		return
	}

	narrowed := &Symbol{Name: match.Bind.Name, Kind: VAR, Type: tc.Type, File: original.File, Line: match.Bind.Line, Col: match.Bind.Col, Shared: match.Bind.Shared}
	a.scope.Define(narrowed)
	a.info.Narrowed[narrowed] = original
}

func (a *Analyser) assignsSwitchVariable(target ast.Expression) bool {
	id, ok := target.(*ast.IdentLiteral)
	if !ok {
		return false
	}
	sym, found := a.scope.Resolve(id.Value)
	if !found {
		return false
	}
	if _, narrowed := a.info.Narrowed[sym]; !narrowed {
		return false
	}
	a.errorf(target, "cannot assign to %s, the variable of a type match", id.Value)
	return true
}

func DescriptorOf(t Type) (module, key string, ok bool) {
	switch v := t.(type) {
	case NamedType:
		return v.Module, BoxKey(v), true
	case *StructType:
		return v.Module, BoxKey(v), true
	case PointerType:
		switch elem := v.Element.(type) {
		case NamedType:
			return elem.Module, BoxKey(elem), true
		case *StructType:
			return elem.Module, BoxKey(elem), true
		}
	}
	return "", "", false
}

func InstanceTag(t Type) (int64, bool) {
	if p, isPointer := t.(PointerType); isPointer {
		t = p.Element
	}
	var info *InstanceInfo
	switch v := t.(type) {
	case NamedType:
		info = v.Instance
	case *StructType:
		info = v.Instance
	}
	if info == nil {
		return 0, false
	}
	h := fnv.New64a()
	h.Write([]byte(info.Decl.key(info.Args)))
	return int64(1<<62 | h.Sum64()&(1<<62-1)), true
}

func TypeKey(module, name string) string {
	return qualifiedName(module, name)
}

func variadicHint(node ast.Node, t Type, fallback string) string {
	switch v := t.(type) {
	case SpanType:
		if _, boxed := v.Element.(BoxedType); boxed {
			if id, isIdent := node.(*ast.IdentLiteral); isIdent {
				return "to pass the variadic on, add the dots after it: " + id.Value + "..."
			}
			return "to pass the variadic on, add ... after it"
		}
	}
	return fallback
}
