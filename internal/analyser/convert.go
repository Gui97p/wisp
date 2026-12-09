package analyser

import (
	"fmt"

	"github.com/Gui97p/wisp/internal/ast"
)

func isUntyped(t Type) bool {
	switch t.(type) {
	case UntypedIntType, UntypedFloatType:
		return true
	}
	return false
}

func containsUntyped(t Type) bool {
	switch v := t.(type) {
	case UntypedIntType, UntypedFloatType:
		return true
	case ArrayType:
		return containsUntyped(v.Element)
	case SpanType:
		return containsUntyped(v.Element)
	}
	return false
}

func defaultType(t Type) Type {
	switch v := t.(type) {
	case UntypedIntType:
		if v.Char {
			return charType
		}
		return PrimitiveType{Name: "int"}
	case UntypedFloatType:
		return PrimitiveType{Name: "float"}
	case ArrayType:
		v.Element = defaultType(v.Element)
		return v
	case SpanType:
		v.Element = defaultType(v.Element)
		return v
	}
	return t
}

func underlying(t Type) Type {
	if nt, ok := t.(NamedType); ok {
		return nt.Underlying
	}
	return t
}

func numericLike(t Type) bool {
	return isNumeric(underlying(t))
}

func aliasPair(a, b string) bool {
	return (a == "int" && b == "int64") || (a == "int64" && b == "int") ||
		(a == "uint" && b == "uint64") || (a == "uint64" && b == "uint")
}

func LosslessWidening(from, to Type) bool {
	fp, ok1 := from.(PrimitiveType)
	tp, ok2 := to.(PrimitiveType)
	if !ok1 || !ok2 || fp.Name == tp.Name || fp.Name == "char" || tp.Name == "char" {
		return false
	}
	if fp.Name == "float32" && (tp.Name == "float64" || tp.Name == "float") {
		return true
	}
	if (fp.Name == "float" && tp.Name == "float64") || (fp.Name == "float64" && tp.Name == "float") {
		return true
	}

	fb, fs, fok := integerRange(fp)
	tb, ts, tok := integerRange(tp)
	if !fok || !tok {
		return false
	}

	switch {
	case fs == ts:
		return tb > fb || (tb == fb && aliasPair(fp.Name, tp.Name))
	case !fs && ts:
		return tb > fb
	}
	return false
}

func enumUnderlying(t Type) (Type, bool) {
	if nt, ok := t.(NamedType); ok && nt.Enum {
		return nt.Underlying, true
	}
	return nil, false
}

func implicitConversion(from, to Type) bool {
	if LosslessWidening(from, to) {
		return true
	}

	if u, ok := enumUnderlying(from); ok {
		if _, named := to.(NamedType); named {
			return false
		}
		return u.Equals(to) || LosslessWidening(u, to)
	}

	fp, ok1 := from.(PointerType)
	tp, ok2 := to.(PointerType)
	if ok1 && ok2 {
		_, fromVoid := fp.Element.(VoidType)
		_, toVoid := tp.Element.(VoidType)
		return fromVoid || toVoid
	}

	return false
}

func commonType(l, r Type) (Type, bool) {
	if l.Equals(r) && r.Equals(l) {
		return l, true
	}
	if implicitConversion(l, r) {
		return r, true
	}
	if implicitConversion(r, l) {
		return l, true
	}

	lp, lok := l.(PrimitiveType)
	rp, rok := r.(PrimitiveType)
	if !lok || !rok || lp.Name == "char" || rp.Name == "char" {
		return nil, false
	}

	lb, ls, ok1 := integerRange(lp)
	rb, rs, ok2 := integerRange(rp)
	if !ok1 || !ok2 || ls == rs {
		return nil, false
	}

	signedBits, unsignedBits := lb, rb
	if !ls {
		signedBits, unsignedBits = rb, lb
	}

	width := 8
	for width <= unsignedBits || width < signedBits {
		width *= 2
	}
	if width > 64 {
		return nil, false
	}

	name := fmt.Sprintf("int%d", width)
	if width == 64 && (lp.Name == "int" || rp.Name == "int") {
		name = "int"
	}
	return PrimitiveType{Name: name}, true
}

func (a *Analyser) fixUntyped(expr ast.Expression, target Type) {
	current, ok := a.info.Types[expr]
	if !ok || !isUntyped(current) || isUntyped(target) {
		return
	}
	if _, isAny := target.(AnyType); isAny {
		return
	}
	if !isNumeric(underlying(target)) {
		return
	}

	a.info.Types[expr] = target

	switch e := expr.(type) {
	case *ast.BinaryExpr:
		switch e.Operator {
		case "+", "-", "*", "/", "%", "&", "|", "^":
			a.fixUntyped(e.Left, target)
			a.fixUntyped(e.Right, target)
		case "<<", ">>":
			a.fixUntyped(e.Left, target)
		}
	case *ast.UnaryExpr:
		switch e.Operator {
		case "-", "+", "~":
			a.fixUntyped(e.Value, target)
		}
	case *ast.TernaryExpr:
		a.fixUntyped(e.Then, target)
		a.fixUntyped(e.Else, target)
	case *ast.SwitchExpr:
		for _, arm := range switchArms(e) {
			if len(arm.Values) == 1 {
				a.fixUntyped(arm.Values[0], target)
			}
		}
		if values := a.info.SwitchValues[e]; len(values) == 1 {
			values[0] = target
		}
	}
}

func (a *Analyser) insertCast(slot *ast.Expression, to Type) {
	inner := *slot
	cast := &ast.CastExpr{Value: inner, Implicit: true}

	line, col := inner.Position()
	cast.SetPos(line, col)
	endLine, endCol := inner.EndPosition()
	cast.SetEndPos(endLine, endCol)

	a.info.Types[cast] = to
	*slot = cast
}

func (a *Analyser) insertSlice(slot *ast.Expression, to SpanType) {
	inner := *slot
	slice := &ast.SliceExpr{Array: inner}

	line, col := inner.Position()
	slice.SetPos(line, col)
	endLine, endCol := inner.EndPosition()
	slice.SetEndPos(endLine, endCol)

	a.info.Types[slice] = to
	*slot = slice
}

func (a *Analyser) coerce(slot *ast.Expression, from, to Type) bool {
	if _, bad := from.(InvalidType); bad {
		return true
	}
	if _, bad := to.(InvalidType); bad {
		return true
	}

	if a.retypeNull(*slot, from, to) {
		return true
	}

	if _, anon := from.(AnonType); anon {
		resolved, ok := a.resolveAnon(slot, to)
		if !ok {
			return true
		}
		from = resolved
	}

	if handled, ok := a.coerceOptional(slot, from, to); handled {
		return ok
	}

	if isImplicitEnum(from) {
		return a.resolveDot(*slot, to)
	}

	if voidPointerConversion(from, to) {
		a.insertCast(slot, to)
		return true
	}

	if isInterfaceValue(from) {
		if tp, ok := to.(PointerType); ok && isVoidPointer(to) {
			voidPointer := PointerType{Element: VoidType{}}
			a.insertCast(slot, voidPointer)
			if tp.Nullable {
				return a.coerce(slot, voidPointer, to)
			}
			return true
		}
	}

	if it, isInterface := to.(*InterfaceType); isInterface {
		if handled, ok := a.coerceToInterface(slot, from, it); handled {
			return ok
		}
	}

	if from.Equals(to) {
		if isUntyped(from) {
			a.fixUntyped(*slot, to)
		}
		return true
	}

	if !isUntyped(from) && implicitConversion(from, to) {
		a.insertCast(slot, to)
		return true
	}

	if at, isArray := from.(ArrayType); isArray {
		if st, isSpan := to.(SpanType); isSpan && at.Element.Equals(st.Element) && sliceable(*slot) {
			if name, isConst := a.constantRoot(*slot); isConst {
				a.errorf(*slot, "cannot slice the constant %s", name).
					WithHelp("a constant is read-only data: copy it into a variable first, or index it")
				return true
			}
			a.insertSlice(slot, st)
			return true
		}
	}

	if decaysTo(from, to) && (!isArrayType(from) || isAddressable(*slot)) {
		a.insertCast(slot, to)
		return true
	}

	return false
}

func isArrayType(t Type) bool {
	_, ok := t.(ArrayType)
	return ok
}

func decaysTo(from, to Type) bool {
	pointer, ok := to.(PointerType)
	if !ok {
		return false
	}

	var element Type
	switch f := from.(type) {
	case ArrayType:
		element = f.Element
	case SpanType:
		element = f.Element
	case PrimitiveType:
		_, toVoid := pointer.Element.(VoidType)
		return f.Name == "string" && toVoid
	default:
		return false
	}

	if _, isVoid := pointer.Element.(VoidType); isVoid {
		return true
	}
	return element.Equals(pointer.Element)
}

func (a *Analyser) valueSlot(values []ast.Expression, n, i int) *ast.Expression {
	if len(values) != n || i >= len(values) {
		return nil
	}
	return &values[i]
}

func (a *Analyser) coerceAt(values []ast.Expression, n, i int, from, to Type) bool {
	slot := a.valueSlot(values, n, i)
	if slot == nil {
		return from.Equals(to)
	}
	return a.coerce(slot, from, to)
}

func (a *Analyser) retypeNull(expr ast.Expression, from, to Type) bool {
	if _, isNull := from.(NullType); !isNull {
		return false
	}
	lit, ok := expr.(*ast.NullLiteral)
	if !ok {
		return false
	}
	switch t := to.(type) {
	case ErrorType:
		a.info.Types[lit] = to
		return true
	case PointerType:
		if t.Nullable {
			a.info.Types[lit] = to
			return true
		}
	case *FuncType:
		if t.Nullable {
			a.info.Types[lit] = to
			return true
		}
	case NamedType:
		if _, isFunc := t.Underlying.(*FuncType); isFunc && t.Nullable {
			a.info.Types[lit] = to
			return true
		}
	}
	return false
}

func (a *Analyser) unifySlots(left, right *ast.Expression, lt, rt Type) (Type, Type) {
	if isImplicitEnum(lt) && isEnumType(rt) {
		a.resolveDot(*left, rt)
		return rt, rt
	}
	if isImplicitEnum(rt) && isEnumType(lt) {
		a.resolveDot(*right, lt)
		return lt, lt
	}
	if t, ok := a.unifyOptional(left, right, lt, rt); ok {
		return t, t
	}
	if a.retypeNull(*left, lt, rt) {
		return rt, rt
	}
	if a.retypeNull(*right, rt, lt) {
		return lt, lt
	}
	if !numericLike(lt) || !numericLike(rt) {
		return lt, rt
	}

	lu, ru := isUntyped(lt), isUntyped(rt)
	switch {
	case lu && ru:
		return lt, rt
	case lu:
		if lt.Equals(rt) {
			a.fixUntyped(*left, rt)
			return rt, rt
		}
		return lt, rt
	case ru:
		if rt.Equals(lt) {
			a.fixUntyped(*right, lt)
			return lt, lt
		}
		return lt, rt
	}

	if lt.Equals(rt) && rt.Equals(lt) {
		return lt, rt
	}

	common, ok := commonType(lt, rt)
	if !ok {
		return lt, rt
	}
	if !a.coerce(left, lt, common) || !a.coerce(right, rt, common) {
		return lt, rt
	}
	return common, common
}

func (a *Analyser) commonElement(current, next Type) (Type, bool) {
	switch {
	case isImplicitEnum(current) && isImplicitEnum(next):
		return current, true
	case isImplicitEnum(current) && isEnumType(next):
		return next, true
	case isImplicitEnum(next) && isEnumType(current):
		return current, true
	}
	if isUntyped(current) && isUntyped(next) {
		return typedSide(current, next), true
	}
	if isUntyped(current) {
		if current.Equals(next) {
			return next, true
		}
		return nil, false
	}
	if isUntyped(next) {
		if next.Equals(current) {
			return current, true
		}
		return nil, false
	}
	if current.Equals(next) && next.Equals(current) {
		return current, true
	}
	if numericLike(current) && numericLike(next) {
		return commonType(current, next)
	}
	return nil, false
}

func (a *Analyser) defaultUntyped() {
	for expr, t := range a.info.Types {
		if containsUntyped(t) {
			a.info.Types[expr] = defaultType(t)
		}
	}
	for _, values := range a.info.SwitchValues {
		for i, t := range values {
			if containsUntyped(t) {
				values[i] = defaultType(t)
			}
		}
	}
}

func (a *Analyser) conversionTarget(expr *ast.CallExpr) (Type, bool) {
	return a.typeCallee(expr, false)
}

func (a *Analyser) typeCallee(expr *ast.CallExpr, allowStruct bool) (Type, bool) {
	isType := func(sym *Symbol) bool {
		return sym.Kind == TYPE || (allowStruct && sym.Kind == STRUCT)
	}

	if member, ok := expr.Name.(*ast.MemberExpr); ok {
		module, isIdent := member.Object.(*ast.IdentLiteral)
		if !isIdent {
			return nil, false
		}
		if sym, found := a.lookupType(a.scope, module.Value, member.Field); found && isType(sym) {
			return sym.Type, true
		}
		return nil, false
	}

	id, ok := expr.Name.(*ast.IdentLiteral)
	if !ok {
		return nil, false
	}

	if sym, found := a.scope.Resolve(id.Value); found {
		if isType(sym) {
			return sym.Type, true
		}
		return nil, false
	}

	if primitives[id.Value] {
		return PrimitiveType{Name: id.Value}, true
	}
	return nil, false
}

func underlyingOf(t Type) Type {
	for {
		nt, ok := t.(NamedType)
		if !ok {
			return t
		}
		t = nt.Underlying
	}
}

func explicitConversion(from, to Type) bool {
	if from.Equals(to) {
		return true
	}
	if numericLike(from) && numericLike(to) {
		return true
	}
	if (isCharType(from) && isInteger(to)) || (isInteger(from) && isCharType(to)) {
		return true
	}
	if isByte(from) && isString(to) {
		return true
	}
	if span, ok := from.(SpanType); ok && isString(to) && isByteLike(span.Element) {
		return true
	}
	fu, tu := underlyingOf(from), underlyingOf(to)
	if _, ok := fu.(PointerType); ok && isWideInteger(tu) {
		return true
	}
	_, fromNamed := from.(NamedType)
	_, toNamed := to.(NamedType)
	return (fromNamed || toNamed) && fu.Equals(tu) && tu.Equals(fu)
}

func (a *Analyser) checkConversion(expr *ast.CallExpr, target Type) Type {
	if t, handled := a.sumConversion(expr, target); handled {
		return t
	}
	if len(expr.Args) != 1 {
		a.errorf(expr, "conversion to %s expects 1 argument, got %d", target.String(), len(expr.Args))
		a.evalArgTypes(expr)
		return target
	}

	from := a.checkExpr(expr.Args[0])
	if _, bad := from.(InvalidType); bad {
		return target
	}

	if at, isArray := from.(ArrayType); isArray && isString(target) && isByteLike(at.Element) && isAddressable(expr.Args[0]) {
		span := SpanType{Element: at.Element}
		a.insertSlice(&expr.Args[0], span)
		from = span
	}

	if _, isNull := from.(NullType); isNull && a.retypeNull(expr.Args[0], from, target) {
		from = target
	}

	if u, untypedChar := from.(UntypedIntType); untypedChar && u.Char && isString(target) {
		if lit, isLit := expr.Args[0].(*ast.CharLiteral); isLit && lit.Value < 0x80 {
			from = PrimitiveType{Name: "uint8"}
			a.fixUntyped(expr.Args[0], from)
		}
	}

	if _, boxed := from.(BoxedType); boxed {
		return a.assertBoxed(expr, target)
	}

	if !explicitConversion(from, target) {
		d := a.errorf(expr, "cannot convert %s to %s", from.String(), target.String())
		if isString(target) && (isCharType(from) || isUntypedChar(from)) {
			d.WithHelp("a char has from 1 to 4 bytes in UTF-8: utf8.encode writes them, and a byte converts with string(b)")
		}
		return InvalidType{}
	}

	if isUntyped(from) {
		if _, isFloat := from.(UntypedFloatType); isFloat && !isFloatType(target) {
			a.fixUntyped(expr.Args[0], PrimitiveType{Name: "float"})
		} else {
			a.checkConstFits(expr.Args[0], target)
			a.fixUntyped(expr.Args[0], target)
		}
	}

	cast := &ast.CastExpr{Value: expr.Args[0]}
	line, col := expr.Position()
	cast.SetPos(line, col)
	endLine, endCol := expr.EndPosition()
	cast.SetEndPos(endLine, endCol)

	a.info.Types[cast] = target
	expr.Cast = cast
	return target
}

func isFloatType(t Type) bool {
	p, ok := underlying(t).(PrimitiveType)
	return ok && isFloatName(p.Name)
}

func isWideInteger(t Type) bool {
	p, ok := t.(PrimitiveType)
	if !ok {
		return false
	}
	switch p.Name {
	case "int", "int64", "uint", "uint64":
		return true
	}
	return false
}

func (a *Analyser) checkConvExpr(expr *ast.ConvExpr) Type {
	expr.Lowered = nil
	if t, handled := a.checkOptionalCast(expr); handled {
		return t
	}
	result := a.resolveTypeRef(expr, a.scope, expr.Type)
	if isInvalidType(result) {
		for _, arg := range expr.Args {
			a.checkExpr(arg)
		}
		return result
	}
	if sum, toSum := result.(*StructType); toSum && sum.Sum != nil && len(expr.Args) == 1 {
		if t, handled := a.checkPayloadBuild(expr, sum); handled {
			return t
		}
	}
	if _, toError := result.(ErrorType); toError {
		return a.checkErrorConv(expr, result)
	}
	if span, toSpan := result.(SpanType); toSpan {
		return a.checkSpanConv(expr, span)
	}
	pointer, isPointer := result.(PointerType)
	if !isPointer {
		a.errorf(expr, "%s is not a pointer type: write a conversion to it as %s(x)", result, result)
		for _, arg := range expr.Args {
			a.checkExpr(arg)
		}
		return InvalidType{}
	}

	if len(expr.Args) != 1 {
		a.errorf(expr, "conversion to %s expects 1 argument, got %d", result.String(), len(expr.Args))
		for _, arg := range expr.Args {
			a.checkExpr(arg)
		}
		return result
	}

	arg := expr.Args[0]
	from := a.checkExpr(arg)
	if t, handled := a.checkPayloadView(expr, arg, from, pointer, result); handled {
		return t
	}
	if held, isHeld := from.(*InterfaceType); isHeld {
		if t, handled := a.lowerInterfaceCast(expr, arg, held, pointer, result); handled {
			return t
		}
	}
	switch {
	case isInvalidType(from):
		return result
	case isUntyped(from) && isInteger(from):
		a.checkConstFits(arg, PrimitiveType{Name: "uint64"})
		a.fixUntyped(arg, PrimitiveType{Name: "uint64"})
	case isNullType(from) && a.retypeNull(arg, from, result):
	case isInterfaceValue(from) && isVoidPointer(pointer):
	case isErrorType(from):
	case isWideInteger(underlyingOf(from)):
	case isString(underlyingOf(from)) && isByteLike(pointer.Element):
	case sequenceMatches(underlyingOf(from), pointer.Element):
		if _, isArray := underlyingOf(from).(ArrayType); isArray && !isAddressable(arg) {
			a.errorf(arg, "this array has no address to point at").
				WithHelp("store it in a variable first, then convert the variable")
			return InvalidType{}
		}
	default:
		if _, isPtr := underlyingOf(from).(PointerType); !isPtr {
			d := a.errorf(expr, "cannot convert %s to %s", from.String(), result.String())
			if _, hasElement := sequenceElement(underlyingOf(from)); hasElement {
				d.WithHelp("an array or span converts to a pointer to its own element type, or to *void")
			}
			return InvalidType{}
		}
	}

	cast := &ast.CastExpr{Value: arg}
	line, col := expr.Position()
	cast.SetPos(line, col)
	endLine, endCol := expr.EndPosition()
	cast.SetEndPos(endLine, endCol)

	a.info.Types[cast] = result
	expr.Cast = cast
	return result
}

func isNullType(t Type) bool {
	_, isNull := t.(NullType)
	return isNull
}

func isInvalidType(t Type) bool {
	_, bad := t.(InvalidType)
	return bad
}

func isByteLike(t Type) bool {
	p, ok := underlyingOf(t).(PrimitiveType)
	if !ok {
		return false
	}
	switch p.Name {
	case "int8", "uint8":
		return true
	}
	return false
}

func sequenceElement(t Type) (Type, bool) {
	switch v := t.(type) {
	case ArrayType:
		return v.Element, true
	case SpanType:
		return v.Element, true
	}
	return nil, false
}

func sequenceMatches(from Type, pointee Type) bool {
	element, ok := sequenceElement(from)
	if !ok {
		return false
	}
	if _, isVoid := pointee.(VoidType); isVoid {
		return true
	}
	return element.Equals(pointee)
}

func voidPointerConversion(from, to Type) bool {
	fp, ok := from.(PointerType)
	if !ok {
		return false
	}
	tp, ok := to.(PointerType)
	if !ok {
		return false
	}
	_, fromVoid := fp.Element.(VoidType)
	_, toVoid := tp.Element.(VoidType)
	return fromVoid != toVoid && !(fp.Nullable && !tp.Nullable)
}

func (a *Analyser) coerceToInterface(slot *ast.Expression, from Type, it *InterfaceType) (bool, bool) {
	if held, ok := from.(*InterfaceType); ok {
		if held.Equals(it) {
			return false, false
		}
		a.errorf(*slot, "a value of %s cannot become a %s yet", held.Name, it.Name).
			WithHelp("an interface value keeps its own methods: use a match on types to reach the value behind it")
		return true, true
	}

	pointer, isPointer := from.(PointerType)
	if !isPointer || pointer.Nullable || isVoidPointer(from) {
		if _, isNull := from.(NullType); isNull {
			return false, false
		}
		if _, isValue := from.(*StructType); isValue || isNamedConcrete(from) {
			if a.satisfiesInterface(PointerType{Element: from}, it) == "" {
				a.errorf(*slot, "%s is a value, and an interface holds a pointer to one: write &value", from).
					WithHelp("the interface %s keeps the object where it is, nothing is copied into it", it.Name)
				return true, true
			}
		}
		return false, false
	}

	if reason := a.satisfiesInterface(pointer, it); reason != "" {
		a.errorf(*slot, "%s cannot be used as %s", from, it.Name).WithHelp("%s", reason)
		return true, true
	}

	entries, ok := a.vtableEntries(*slot, pointer, it)
	if !ok {
		return true, true
	}
	a.insertInterfaceConversion(slot, pointer, it, entries)
	return true, true
}

func isNamedConcrete(t Type) bool {
	_, ok := t.(NamedType)
	return ok
}

func (a *Analyser) insertInterfaceConversion(slot *ast.Expression, from PointerType, to *InterfaceType, entries []VtableEntry) {
	inner := *slot
	cast := &ast.CastExpr{Value: inner, Implicit: true}

	line, col := inner.Position()
	cast.SetPos(line, col)
	endLine, endCol := inner.EndPosition()
	cast.SetEndPos(endLine, endCol)

	a.info.Types[cast] = to
	a.info.IfaceConversions[cast] = &IfaceConversion{Iface: to, From: from, Entries: entries}
	*slot = cast
}

func isInterfaceValue(t Type) bool {
	_, ok := t.(*InterfaceType)
	return ok
}

func isErrorType(t Type) bool {
	_, ok := t.(ErrorType)
	return ok
}

func (a *Analyser) checkErrorConv(expr *ast.ConvExpr, result Type) Type {
	if len(expr.Args) != 1 {
		a.errorf(expr, "conversion to Error expects 1 argument, got %d", len(expr.Args))
		for _, arg := range expr.Args {
			a.checkExpr(arg)
		}
		return result
	}
	arg := expr.Args[0]
	from := a.checkExpr(arg)
	if isInvalidType(from) {
		return result
	}
	if _, isPtr := underlyingOf(from).(PointerType); !isPtr {
		a.errorf(expr, "an Error is made from a pointer to its record, and the argument is %s", from.String())
		return InvalidType{}
	}
	cast := &ast.CastExpr{Value: arg}
	line, col := expr.Position()
	cast.SetPos(line, col)
	endLine, endCol := expr.EndPosition()
	cast.SetEndPos(endLine, endCol)
	a.info.Types[cast] = result
	expr.Cast = cast
	return result
}

func (a *Analyser) notAView(expr *ast.ConvExpr, from Type, span SpanType) Type {
	a.errorf(expr, "cannot convert %s to %s", from.String(), span.String()).
		WithHelp("a conversion to a slice is a view of the same memory: it takes a string (for []byte), or a slice or array whose elements have the same size and kind")
	return InvalidType{}
}

func viewCompatible(from, to Type) bool {
	if from.Equals(to) || underlyingOf(from).Equals(underlyingOf(to)) {
		return true
	}
	return isInteger(from) && isInteger(to) && SizeOf(underlyingOf(from)) == SizeOf(underlyingOf(to))
}

func (a *Analyser) checkSpanConv(expr *ast.ConvExpr, span SpanType) Type {
	if len(expr.Args) != 1 {
		a.errorf(expr, "conversion to %s expects 1 argument, got %d", span.String(), len(expr.Args))
		for _, arg := range expr.Args {
			a.checkExpr(arg)
		}
		return span
	}
	arg := expr.Args[0]
	from := a.checkExpr(arg)
	if isInvalidType(from) {
		return span
	}
	switch source := underlyingOf(from).(type) {
	case PrimitiveType:
		if !isString(source) || !isByteLike(span.Element) {
			return a.notAView(expr, from, span)
		}
	case SpanType:
		if !viewCompatible(source.Element, span.Element) {
			return a.notAView(expr, from, span)
		}
	case ArrayType:
		if !viewCompatible(source.Element, span.Element) {
			return a.notAView(expr, from, span)
		}
		if !isAddressable(arg) {
			a.errorf(arg, "this array has no address to look at").
				WithHelp("store it in a variable first, then convert the variable")
			return InvalidType{}
		}
		a.insertSlice(&expr.Args[0], SpanType{Element: source.Element})
		arg = expr.Args[0]
	default:
		return a.notAView(expr, from, span)
	}
	cast := &ast.CastExpr{Value: arg}
	line, col := expr.Position()
	cast.SetPos(line, col)
	endLine, endCol := expr.EndPosition()
	cast.SetEndPos(endLine, endCol)
	a.info.Types[cast] = span
	expr.Cast = cast
	return span
}

func (a *Analyser) assertBoxed(expr *ast.CallExpr, target Type) Type {
	var ref ast.TypeRef
	switch name := expr.Name.(type) {
	case *ast.IdentLiteral:
		ref.Name = name.Value
	case *ast.MemberExpr:
		module, _ := name.Object.(*ast.IdentLiteral)
		if module == nil {
			a.errorf(expr, "cannot convert any to %s", target.String())
			return InvalidType{}
		}
		ref.Module, ref.Name = module.Value, name.Field
	}
	ref.Layers = []ast.TypeLayer{{Optional: true}}
	conv := &ast.ConvExpr{Type: ref, Args: expr.Args}
	a.at(expr, conv)
	assert := &ast.PropagateExpr{Value: conv, Assert: true, Null: true}
	a.at(expr, assert)
	got := a.checkLowered(assert)
	if isInvalidType(got) {
		return InvalidType{}
	}
	cast := &ast.CastExpr{Value: assert}
	a.at(expr, cast)
	a.info.Types[cast] = target
	expr.Cast = cast
	return target
}
