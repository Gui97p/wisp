package analyser

import (
	"fmt"
	"hash/fnv"
	"path/filepath"
	"sort"
	"strings"

	"github.com/Gui97p/wisp/internal/ast"
	"github.com/Gui97p/wisp/internal/diag"
	"github.com/Gui97p/wisp/internal/parser"
)

type ExtInfo struct {
	Name     string
	Receiver string
}

const hiddenSelfType = "__wisp_Self"

func paramLabel(name string) string {
	if name == hiddenSelfType {
		return "the receiver"
	}
	return name
}

func (s *Scope) addExtension(sym *Symbol) {
	if s.extensions == nil {
		s.extensions = map[string][]*Symbol{}
	}
	s.extensions[sym.Ext.Name] = append(s.extensions[sym.Ext.Name], sym)
}

func (m *ModuleType) extensions(name string) []*Symbol {
	if m.ext == nil {
		m.ext = map[string][]*Symbol{}
		for _, sym := range m.Ext {
			m.ext[sym.Ext.Name] = append(m.ext[sym.Ext.Name], sym)
		}
	}
	return m.ext[name]
}

func (a *Analyser) ownTypeNames() map[string]bool {
	if a.ownNames != nil {
		return a.ownNames
	}
	own := map[string]bool{}
	for _, d := range a.program.Declarations {
		switch decl := d.(type) {
		case *ast.StructDecl:
			own[decl.Name] = true
		case *ast.TypeDecl:
			own[decl.Name] = true
		case *ast.InterfaceDecl:
			own[decl.Name] = true
		}
	}
	a.ownNames = own
	return own
}

func (a *Analyser) ownMethodTypes() map[string]bool {
	own := map[string]bool{}
	for _, d := range a.program.Declarations {
		switch decl := d.(type) {
		case *ast.StructDecl:
			own[decl.Name] = true
		case *ast.TypeDecl:
			own[decl.Name] = true
		}
	}
	return own
}

func (a *Analyser) isExtension(fd *ast.FuncDecl) bool {
	if fd.Receiver == nil || fd.MethodOf != "" || fd.ProvidedBy != "" {
		return false
	}
	if a.ownMethods == nil {
		a.ownMethods = a.ownMethodTypes()
	}
	return !ownsReceiver(fd, a.ownMethods)
}

func (a *Analyser) liftExtensions() {
	own := a.ownTypeNames()
	taken := map[string]bool{}
	for i, d := range a.program.Declarations {
		fd, ok := d.(*ast.FuncDecl)
		if !ok || !a.isExtension(fd) {
			continue
		}
		file := a.declFiles[d]
		a.currentFile = file
		hidden := a.liftExtension(fd, own, taken)
		a.program.Declarations[i] = hidden
		a.declFiles[hidden] = file
	}
}

func IsExtensionDecl(fd *ast.FuncDecl, own map[string]bool) bool {
	return fd.Receiver != nil && fd.MethodOf == "" && fd.ProvidedBy == "" && !ownsReceiver(fd, own)
}

func ownsReceiver(fd *ast.FuncDecl, own map[string]bool) bool {
	ref := fd.Receiver.Type
	if ref.Module != "" || ref.IsFunc || !own[ref.Name] {
		return false
	}
	for _, p := range fd.TypeParams {
		if p.Name == ref.Name {
			return false
		}
	}
	switch len(ref.Layers) {
	case 0:
		return true
	case 1:
		return ref.Layers[0].Pointer
	}
	return false
}

func (a *Analyser) liftExtension(fd *ast.FuncDecl, own map[string]bool, taken map[string]bool) *ast.FuncDecl {
	recv := *fd.Receiver
	ref := recv.Type
	at := ast.Position{Line: recv.Line, Col: recv.Col, EndLine: recv.EndLine, EndCol: recv.EndCol}

	params := append([]ast.TypeParam{}, fd.TypeParams...)
	declared := map[string]*ast.TypeParam{}
	for i := range params {
		declared[params[i].Name] = &params[i]
	}
	var free []string
	var collect func(r *ast.TypeRef)
	collect = func(r *ast.TypeRef) {
		if r.Module == "" && r.Name != "" && declared[r.Name] == nil && !own[r.Name] && !primitives[r.Name] && !contains(free, r.Name) {
			if _, found := a.scope.Resolve(r.Name); !found {
				free = append(free, r.Name)
			}
		}
		for _, arg := range r.Args {
			if arg.Type != nil {
				collect(arg.Type)
			}
		}
		for i := range r.FuncParams {
			collect(&r.FuncParams[i])
		}
		for i := range r.FuncReturns {
			collect(&r.FuncReturns[i])
		}
	}
	collect(&ref)
	for _, name := range free {
		params = append(params, ast.TypeParam{Name: name, At: at})
	}
	for i := range params {
		declared[params[i].Name] = &params[i]
	}

	receiverType := ref
	base := declared[ref.Name]
	switch {
	case ref.Module == "" && len(ref.Args) == 0 && !ref.IsFunc && base != nil && !primitives[ref.Name]:
		if base.Constraint == nil && !base.Const && onlyPointers(ref.Layers) {
			declaredByUser := false
			for _, p := range fd.TypeParams {
				declaredByUser = declaredByUser || p.Name == ref.Name
			}
			if declaredByUser {
				a.errorAtRef(fd, ref, "the receiver of an extension has to say what it extends: %s has no limit, so it would match every value", ref.Name).
					WithHelp("limit it with an interface: func (%s x) %s<math.Number %s>()", ref.Name, fd.Name, ref.Name)
			} else {
				a.errorAtRef(fd, ref, "the receiver of an extension has to say what it extends: %s is not a known type, so it reads as a type parameter, and would match every value", ref.Name).
					WithHelp("write the type that it extends, or limit %s with an interface: func (%s x) %s<math.Number %s>()", ref.Name, ref.Name, fd.Name, ref.Name)
			}
		}
	case ref.IsFunc:
	default:
		sym, found := a.lookupType(a.scope, ref.Module, ref.Name)
		if ref.Module == "" && primitives[ref.Name] {
			sym, found = &Symbol{Name: ref.Name, Kind: TYPE}, true
		}
		switch {
		case !found:
			a.errorAtRef(fd, ref, "unknown type %s", ref.String())
		case sym.Generic != nil && sym.Kind != INTERFACE && len(ref.Args) > 0:
		default:
			core := ref
			core.Layers = nil
			params = append(params, ast.TypeParam{
				Name:       hiddenSelfType,
				Constraint: &ast.Constraint{Kind: ast.ConstraintType, Type: &core, At: at},
				At:         at,
			})
			receiverType = ast.TypeRef{Name: hiddenSelfType, Layers: ref.Layers, Line: ref.Line, Col: ref.Col, EndLine: ref.EndLine, EndCol: ref.EndCol}
		}
	}

	receiver := recv
	receiver.Type = receiverType
	if receiver.Name == "" {
		receiver.Name = "_"
	}

	key := ref.String()
	for _, p := range fd.TypeParams {
		if p.Constraint != nil {
			key += "|" + p.Name + ":" + p.Constraint.String()
		}
	}
	if isBinaryOperatorMethod(fd.Name) && len(fd.Params) == 1 && !fd.Params[0].Any {
		key += "~" + fd.Params[0].Type.String()
	}
	name := extensionName(fd.Name, key)
	for taken[name] {
		a.errorAtName(fd, "%s is already extended with %s", ref.String(), fd.Name)
		name += "_"
	}
	taken[name] = true

	hidden := *fd
	hidden.Receiver = nil
	hidden.Name = name
	hidden.Emit = ""
	hidden.TypeParams = params
	hidden.Params = append([]ast.Param{receiver}, fd.Params...)
	hidden.MethodOf = fd.Name
	hidden.ExtensionOf = ref.String()
	hidden.ExtensionParams = len(fd.TypeParams)
	if a.mangled == nil {
		a.mangled = map[string]string{}
	}
	a.mangled[name] = fd.Name
	return &hidden
}

func onlyPointers(layers []ast.TypeLayer) bool {
	for _, l := range layers {
		if !l.Pointer {
			return false
		}
	}
	return true
}

func extensionName(method, receiver string) string {
	h := fnv.New32a()
	h.Write([]byte(receiver))
	return fmt.Sprintf("__wisp_ext_%s_%08x", method, h.Sum32())
}

type extCandidate struct {
	sym *Symbol
	via *Symbol
}

func (a *Analyser) extensionCandidates(name string) []extCandidate {
	return a.visibleExtensions(func(n string) bool { return n == name })
}

func (a *Analyser) visibleExtensions(want func(string) bool) []extCandidate {
	var found []extCandidate
	seen := map[*Symbol]bool{}
	add := func(sym, via *Symbol) {
		if !seen[sym] {
			seen[sym] = true
			found = append(found, extCandidate{sym: sym, via: via})
		}
	}
	for scope := a.scope; scope != nil; scope = scope.parent {
		file := ""
		if scope.file != nil {
			file = filepath.Clean(*scope.file)
		}
		for name, list := range scope.extensions {
			if !want(name) {
				continue
			}
			for _, sym := range list {
				if sym.Private && sym.File != "" && file != "" && filepath.Clean(sym.File) != file {
					continue
				}
				add(sym, nil)
			}
		}
		for _, imported := range scope.privates[file] {
			if imported.Kind != MODULE {
				continue
			}
			if mt, ok := imported.Type.(*ModuleType); ok {
				for _, sym := range mt.Ext {
					if want(sym.Ext.Name) {
						add(sym, imported)
					}
				}
			}
		}
	}
	return found
}

type ExtensionMember struct {
	Name   string
	Symbol *Symbol
	Module string
}

func ExtensionsFor(scope *Scope, file string, t Type) []ExtensionMember {
	probe := NewAnalyser(&ast.Program{}, map[string]*ModuleInfo{}, map[ast.Declaration]string{}, "")
	probe.scope = scope
	probe.moduleScope = scope
	probe.currentFile = file
	restore := scope.bindFiles(&probe.currentFile)
	defer restore()
	var members []ExtensionMember
	for _, c := range probe.visibleExtensions(func(string) bool { return true }) {
		if ok, _ := probe.matchExtension(c, t, true); ok {
			module := ""
			if c.via != nil {
				module = c.via.Name
			}
			members = append(members, ExtensionMember{Name: c.sym.Ext.Name, Symbol: c.sym, Module: module})
		}
	}
	return members
}

func (a *Analyser) hasMemberNamed(objType Type, name string) bool {
	if ptr, ok := objType.(PointerType); ok {
		objType = ptr.Element
	}
	if st, ok := objType.(*StructType); ok {
		if _, found := st.Fields[name]; found {
			return true
		}
	}
	return false
}

func (a *Analyser) matchExtension(c extCandidate, objType Type, addressable bool) (matched, keepPointer bool) {
	g := c.sym.Generic
	if g == nil || g.Func == nil || len(g.Func.Params) == 0 {
		return false, false
	}
	ref := g.Func.Params[0].Type
	pointerRecv := len(ref.Layers) > 0 && ref.Layers[0].Pointer
	t := defaultType(objType)
	_, objectPtr := t.(PointerType)

	try := func(t Type) bool {
		bound := make([]*TypeValue, len(g.Params))
		if !a.matchShape(g, ref, t, bound) {
			return false
		}
		a.inferFromConstraints(g, bound)
		values := make([]TypeValue, len(bound))
		for i, b := range bound {
			if b != nil {
				values[i] = *b
			}
		}
		return len(a.boundFailures(g, values)) == 0
	}

	bare := len(ref.Layers) == 0 && ref.Module == "" && len(ref.Args) == 0 && !ref.IsFunc && g.paramIndex(ref.Name) >= 0
	switch {
	case pointerRecv && !objectPtr:
		return try(PointerType{Element: t}), false
	case !pointerRecv && objectPtr:
		if bare && try(t) {
			return true, true
		}
		return try(t.(PointerType).Element), false
	}
	return try(t), false
}

func (a *Analyser) matchShape(g *GenericDecl, ref ast.TypeRef, t Type, bound []*TypeValue) bool {
	switch t.(type) {
	case InvalidType, NullType, AnonType, nil:
		return false
	}
	for _, layer := range ref.Layers {
		switch {
		case layer.Pointer:
			pt, ok := t.(PointerType)
			if !ok {
				return false
			}
			t = pt.Element
		case layer.Optional:
			element, ok := optionalElement(t)
			if !ok {
				return false
			}
			t = element
		case layer.IsSpan:
			switch v := t.(type) {
			case SpanType:
				t = v.Element
			case ArrayType:
				t = v.Element
			default:
				return false
			}
		default:
			at, ok := t.(ArrayType)
			if !ok {
				return false
			}
			if id, isIdent := layer.Expr.(*ast.IdentLiteral); isIdent {
				if idx := g.paramIndex(id.Value); idx >= 0 && g.Params[idx].Const {
					value := ConstValue{Kind: ConstInt, Int: bigInt(at.Size)}
					if msg := bindValue(g, bound, idx, value, a.resolveTypeRef(g.Func, g.Scope, g.Params[idx].Type)); msg != "" {
						return false
					}
				}
			}
			t = at.Element
		}
	}

	if ref.IsFunc {
		ft, ok := t.(*FuncType)
		if !ok || len(ft.Params) != len(ref.FuncParams) || len(ft.Returns) != len(ref.FuncReturns) {
			return false
		}
		for i := range ref.FuncParams {
			if !a.matchShape(g, ref.FuncParams[i], ft.Params[i], bound) {
				return false
			}
		}
		for i := range ref.FuncReturns {
			if !a.matchShape(g, ref.FuncReturns[i], ft.Returns[i], bound) {
				return false
			}
		}
		return true
	}

	if ref.Module == "" && len(ref.Args) == 0 {
		idx := g.paramIndex(ref.Name)
		if idx < 0 || g.Params[idx].Const {
			return true
		}
		t = defaultType(t)
		if bound[idx] != nil {
			return bound[idx].Type.Equals(t)
		}
		bound[idx] = &TypeValue{Type: t}
		return true
	}

	if len(ref.Args) > 0 {
		instance := instanceOf(t)
		if instance == nil {
			return false
		}
		symbol, found := a.lookupType(g.Scope, ref.Module, ref.Name)
		if !found || symbol.Generic != instance.Decl {
			return false
		}
		for i, arg := range ref.Args {
			if i >= len(instance.Args) {
				break
			}
			given := instance.Args[i]
			switch {
			case arg.Type != nil && given.Value == nil:
				if !a.matchShape(g, *arg.Type, given.Type, bound) {
					return false
				}
			case arg.Type != nil && given.Value != nil:
				if idx := g.paramIndex(arg.Type.Name); idx >= 0 && g.Params[idx].Const && arg.Type.Module == "" {
					if msg := bindValue(g, bound, idx, *given.Value, given.Type); msg != "" {
						return false
					}
				}
			}
		}
	}
	return true
}

func (a *Analyser) extension(expr *ast.CallExpr, member *ast.MemberExpr, objType Type, explicit []ast.TypeArg, expected Type) ([]Type, bool) {
	a.extHint = expected
	return a.callExtension(expr, member, objType, explicit)
}

func (a *Analyser) extensionOf(expr *ast.CallExpr, member *ast.MemberExpr, mod *ModuleType, extensions []*Symbol, expected Type) ([]Type, bool) {
	a.extHint = expected
	return a.callExtensionOf(expr, member, mod, extensions)
}

func (a *Analyser) callExtension(expr *ast.CallExpr, member *ast.MemberExpr, objType Type, explicit []ast.TypeArg) ([]Type, bool) {
	hint := a.extHint
	a.extHint = nil
	operand := a.extOperand
	a.extOperand = nil
	switch objType.(type) {
	case *ModuleType, ErrorType, InvalidType, nil:
		return nil, false
	}
	if a.hasMemberNamed(objType, member.Field) {
		return nil, false
	}
	candidates := a.extensionCandidates(member.Field)
	if len(candidates) == 0 {
		return nil, false
	}
	addressable := isAddressable(member.Object)
	var matches []extCandidate
	keep := map[*Symbol]bool{}
	retype := map[*Symbol]Type{}
	for _, c := range candidates {
		if ok, keepPointer := a.matchExtension(c, objType, addressable); ok {
			matches = append(matches, c)
			keep[c.sym] = keepPointer
		}
	}
	if len(matches) == 0 {
		for _, alt := range untypedAlternatives(objType) {
			for _, c := range candidates {
				if ok, keepPointer := a.matchExtension(c, alt, addressable); ok {
					matches = append(matches, c)
					keep[c.sym] = keepPointer
					retype[c.sym] = alt
				}
			}
			if len(matches) > 0 {
				break
			}
		}
	}
	if len(matches) > 1 {
		var fitting []extCandidate
		for _, m := range matches {
			if extensionTakes(m.sym.Generic.Func, len(expr.Args)) {
				fitting = append(fitting, m)
			}
		}
		if len(fitting) > 0 {
			matches = fitting
		}
	}
	if len(matches) > 1 && operand != nil {
		var fitting []extCandidate
		for _, m := range matches {
			if a.extensionOperandFits(m, operand) {
				fitting = append(fitting, m)
			}
		}
		if len(fitting) > 0 {
			matches = fitting
		}
	}
	switch len(matches) {
	case 0:
		return nil, false
	case 1:
	default:
		var from []string
		for _, m := range matches {
			from = append(from, extensionOrigin(m))
		}
		a.errorf(member, "%s is an extension of %s in %s, and the call cannot tell which one to use", member.Field, objType.String(), strings.Join(from, " and ")).
			WithHelp("call the one you want as a function, with the value as the first argument: %s.%s(x, ...)", extensionModule(matches[0]), member.Field)
		a.evalArgTypes(expr)
		return []Type{InvalidType{}}, true
	}

	match := matches[0]
	if match.via != nil {
		match.via.Used = true
	}
	g := match.sym.Generic
	ref := g.Func.Params[0].Type
	pointerRecv := len(ref.Layers) > 0 && ref.Layers[0].Pointer
	_, objectPtr := defaultType(objType).(PointerType)
	objectPtr = objectPtr && !keep[match.sym]
	if pointerRecv && !objectPtr && !addressable && !isSliceView(objType) {
		a.errorf(expr, "method %s needs a pointer receiver, but the value is a temporary", member.Field)
	}

	declared := g.Func.Params[1:]
	variadic := len(declared) > 0 && (declared[len(declared)-1].Variadic || declared[len(declared)-1].Any)
	fixed := len(declared)
	if variadic {
		fixed--
	}
	if len(expr.Args) < fixed || (!variadic && len(expr.Args) > fixed) {
		a.evalArgTypes(expr)
		a.errorf(expr, "method %s expects %s, got %d", member.Field, argumentCount(fixed, variadic), len(expr.Args))
		return []Type{InvalidType{}}, true
	}

	if a.mangled == nil {
		a.mangled = map[string]string{}
	}
	a.mangled[match.sym.Name] = member.Field

	receiver := a.receiverArgument(member.Object, objType, pointerRecv, objectPtr)
	if to := retype[match.sym]; to != nil {
		convert := &ast.IdentLiteral{Value: to.String()}
		line, col := member.Object.Position()
		convert.SetPos(line, col)
		endLine, endCol := member.Object.EndPosition()
		convert.SetEndPos(endLine, endCol)
		call := &ast.CallExpr{Name: convert, Args: []ast.Expression{receiver}}
		call.SetPos(line, col)
		call.SetEndPos(endLine, endCol)
		receiver = call
	}
	name := &ast.IdentLiteral{Value: match.sym.Name}
	if member.FieldAt.Line != 0 {
		name.SetPos(member.FieldAt.Line, member.FieldAt.Col)
		name.SetEndPos(member.FieldAt.EndLine, member.FieldAt.EndCol)
	} else {
		line, col := member.Position()
		name.SetPos(line, col)
		endLine, endCol := member.EndPosition()
		name.SetEndPos(endLine, endCol)
	}
	expr.Generic = expr.Name
	expr.Name = name
	if expr.Plain == nil {
		expr.Plain = append([]ast.Expression{}, expr.Args...)
	}
	expr.Args = append([]ast.Expression{receiver}, expr.Args...)
	a.info.Extensions[expr] = match.sym
	a.keepChecked(member.Object, objType)
	a.callHint = hint
	returns := a.callGeneric(expr, match.sym.Type, explicit)
	delete(a.reuse, member.Object)
	return returns, true
}

func extensionModule(c extCandidate) string {
	if c.via != nil {
		return c.via.Name
	}
	return c.sym.Module
}

func extensionOrigin(c extCandidate) string {
	if c.via != nil {
		return c.via.ImportPath
	}
	return "this module"
}

func (a *Analyser) callExtensionOf(expr *ast.CallExpr, member *ast.MemberExpr, mod *ModuleType, extensions []*Symbol) ([]Type, bool) {
	hint := a.extHint
	a.extHint = nil
	first := a.checkExpr(expr.Args[0])
	a.keepChecked(expr.Args[0], first)
	var matches []*Symbol
	for _, sym := range extensions {
		if ok, _ := a.matchExtension(extCandidate{sym: sym}, first, isAddressable(expr.Args[0])); ok {
			matches = append(matches, sym)
		}
	}
	if len(matches) != 1 {
		return nil, false
	}
	a.nameExtension(matches[0])
	a.info.Members[member] = &MemberInfo{Kind: MemberModule}
	a.noteUse(member, matches[0])
	a.callHint = hint
	returns := a.callGeneric(expr, matches[0].Type, nil)
	delete(a.reuse, expr.Args[0])
	return returns, true
}

func (a *Analyser) keepChecked(object ast.Expression, t Type) {
	if a.reuse == nil {
		a.reuse = map[ast.Expression]Type{}
	}
	a.reuse[object] = t
}

func (a *Analyser) nameExtension(sym *Symbol) {
	if a.mangled == nil {
		a.mangled = map[string]string{}
	}
	a.mangled[sym.Name] = sym.Ext.Name
}

func ExtensionText(fd *ast.FuncDecl) string {
	own := min(fd.ExtensionParams, len(fd.TypeParams))
	params := make([]string, own)
	for i, p := range fd.TypeParams[:own] {
		params[i] = p.Name
		if p.Constraint != nil {
			params[i] = p.Constraint.String() + " " + p.Name
		}
	}
	generics := ""
	if own > 0 {
		generics = "<" + strings.Join(params, ", ") + ">"
	}
	receiver := fd.ExtensionOf
	if name := fd.Params[0].Name; name != "" && name != "_" {
		receiver += " " + name
	}
	results := make([]string, len(fd.ReturnTypes))
	for i := range fd.ReturnTypes {
		results[i] = fd.ReturnTypes[i].String()
	}
	text := fmt.Sprintf("func (%s) %s%s(%s)", receiver, fd.MethodOf, generics, strings.Join(genericMethodParams(fd), ", "))
	switch {
	case fd.Fallible && len(results) == 0:
		text += " !"
	case fd.Fallible:
		text += " !" + strings.Join(results, ", ")
	case len(results) > 0:
		text += " " + strings.Join(results, ", ")
	}
	return text
}

func FitExtensions(exts map[string]*Symbol, importer string, t Type) []*Symbol {
	visible, _ := visibleExports(exts, importer)
	probe := NewAnalyser(&ast.Program{}, map[string]*ModuleInfo{}, map[ast.Declaration]string{}, "")
	var fits []*Symbol
	for _, sym := range visible {
		if sym.Ext == nil {
			continue
		}
		if ok, _ := probe.matchExtension(extCandidate{sym: sym}, t, true); ok {
			fits = append(fits, sym)
		}
	}
	sort.Slice(fits, func(i, j int) bool { return fits[i].Ext.Name < fits[j].Ext.Name })
	return fits
}

func (a *Analyser) warnShadowedExtensions() {
	for _, d := range a.program.Declarations {
		fd, ok := d.(*ast.FuncDecl)
		if !ok || fd.ExtensionOf == "" || len(fd.Params) == 0 || fd.Params[0].Type.Name != hiddenSelfType || len(fd.TypeParams) == 0 {
			continue
		}
		self := fd.TypeParams[len(fd.TypeParams)-1]
		if self.Name != hiddenSelfType || self.Constraint == nil || self.Constraint.Type == nil {
			continue
		}
		a.currentFile = a.declFiles[d]
		ref := self.Constraint.Type
		var target Type
		if ref.Module == "" && primitives[ref.Name] {
			target = PrimitiveType{Name: ref.Name}
		} else if sym, found := a.lookupType(a.scope, ref.Module, ref.Name); found && (sym.Kind == STRUCT || sym.Kind == TYPE) && sym.Generic == nil {
			target = sym.Type
		}
		if target == nil || !a.hasMemberNamed(target, fd.MethodOf) && MethodsOf(target)[fd.MethodOf] == nil {
			continue
		}
		at := fd.NameAt
		if at.Line == 0 {
			line, col := fd.Position()
			at = ast.Position{Line: line, Col: col, EndLine: line, EndCol: col}
		}
		a.errors.Warn(a.declFiles[d], at.Line, at.Col, at.EndLine, at.EndCol, "%s already has %s, so this extension is never called on it", ref.String(), fd.MethodOf).
			WithLint("shadowed_extension").
			WithHelp("the method or field of the type always wins: rename the extension, or remove it")
	}
}

var MissingMethodHint func(file string, scope *Scope, t Type, name string) []string

func (a *Analyser) importHint(d *diag.Diagnostic, name string, t Type) {
	if MissingMethodHint == nil || d == nil || t == nil {
		return
	}
	paths := MissingMethodHint(a.currentFile, a.scope, t, name)
	var text string
	switch len(paths) {
	case 0:
		return
	case 1:
		text = fmt.Sprintf("%s has an extension %s for %s: add import %q", paths[0], name, TypeText(t), paths[0])
	default:
		text = fmt.Sprintf("these modules have an extension %s for %s: import the one you want: %s", name, TypeText(t), strings.Join(paths, ", "))
	}
	if d.Help != "" {
		text = d.Help + "; " + text
	}
	d.Help = text
}

func untypedAlternatives(t Type) []Type {
	prim := func(names ...string) []Type {
		out := make([]Type, len(names))
		for i, n := range names {
			out[i] = PrimitiveType{Name: n}
		}
		return out
	}
	switch v := t.(type) {
	case UntypedIntType:
		if v.Char {
			return append([]Type{PrimitiveType{Name: "byte"}}, prim("int")...)
		}
		return prim("uint", "int8", "int16", "int32", "int64", "uint8", "uint16", "uint32", "uint64", "float", "float32")
	case UntypedFloatType:
		return prim("float32")
	}
	return nil
}

func extensionTakes(fd *ast.FuncDecl, args int) bool {
	declared := fd.Params[1:]
	variadic := len(declared) > 0 && (declared[len(declared)-1].Variadic || declared[len(declared)-1].Any)
	fixed := len(declared)
	if variadic {
		fixed--
	}
	return args >= fixed && (variadic || args == fixed)
}

func TypeOfText(scope *Scope, text string) (result Type) {
	if scope == nil || strings.TrimSpace(text) == "" {
		return nil
	}
	expr, problem := parser.ParseExpressionText(text)
	if problem != "" {
		return nil
	}
	top := scope
	for top.parent != nil {
		top = top.parent
	}
	probe := NewAnalyser(&ast.Program{}, map[string]*ModuleInfo{}, map[ast.Declaration]string{}, "")
	probe.scope = scope
	probe.moduleScope = top
	if top.file != nil {
		probe.currentFile = *top.file
	}
	restore := top.bindFiles(&probe.currentFile)
	defer restore()
	defer func() {
		if recover() != nil {
			result = nil
		}
	}()
	t := probe.checkExpr(expr)
	if _, invalid := t.(InvalidType); invalid {
		return nil
	}
	return t
}
