package analyser

import (
	"github.com/Gui97p/wisp/internal/ast"
)

func hookOwner(t Type) (Type, bool) {
	if pt, ok := t.(PointerType); ok && !pt.Nullable {
		t = pt.Element
	}
	if _, ok := structValue(t); !ok {
		return nil, false
	}
	return t, true
}

func (a *Analyser) hasHook(owner Type, name string) bool {
	return MethodsOf(owner)[name] != nil || a.hasExtensionNamed(name)
}

func hookShape(ft *FuncType, params int) bool {
	if ft != nil && len(ft.Params) == 0 && len(ft.Returns) == 0 {
		return true
	}
	return ft != nil && !ft.Fallible && len(ft.Params) == params && len(ft.Returns) == 1
}

func (a *Analyser) lowerIndex(expr *ast.IndexExpr, container Type) (Type, bool) {
	owner, ok := hookOwner(container)
	if !ok {
		return nil, false
	}
	if _, isPointer := container.(PointerType); isPointer && !a.hasHook(owner, "index") {
		return nil, false
	}
	if !a.hasHook(owner, "index") {
		a.errorf(expr, "%s can't be indexed", container).
			WithHelp("declare func (*%s x) index(int i) *Element, and x[i] calls it", owner)
		return InvalidType{}, true
	}
	if ft := MethodsOf(owner)["index"]; ft != nil && !hookShape(ft, 1) {
		a.errorf(expr, "index of %s has to be func (*%s x) index(Key k) Element, one argument and one result, and no !", owner, owner)
		return InvalidType{}, true
	}

	call := a.operatorCall(expr, a.pristine(expr.Array), "index", a.pristine(expr.Index))
	lowered := call
	if ft := MethodsOf(owner)["index"]; ft != nil {
		if pt, isPtr := ft.Returns[0].(PointerType); isPtr && !pt.Nullable {
			deref := &ast.DerefExpr{Value: call}
			a.at(expr, deref)
			lowered = deref
		}
	}
	result := a.checkLowered(lowered)
	expr.Lowered = lowered
	return result, true
}

func (a *Analyser) lowerSlice(expr *ast.SliceExpr, container Type) (Type, bool) {
	owner, ok := hookOwner(container)
	if !ok {
		return nil, false
	}
	if _, isPointer := container.(PointerType); isPointer && !a.hasHook(owner, "slice") {
		return nil, false
	}
	if !a.hasHook(owner, "slice") {
		a.errorf(expr, "%s can't be sliced", container).
			WithHelp("declare func (*%s x) slice(int from, int to) []Element, and x[a..b] calls it", owner)
		return InvalidType{}, true
	}
	if ft := MethodsOf(owner)["slice"]; ft != nil && !hookShape(ft, 2) {
		a.errorf(expr, "slice of %s has to be func (*%s x) slice(int from, int to) Result, two arguments and one result, and no !", owner, owner)
		return InvalidType{}, true
	}

	start := expr.Start
	if start == nil {
		zero := &ast.IntLiteral{Value: 0}
		a.synthetic(expr, zero)
		start = zero
	} else {
		start = a.pristine(start)
	}
	var end ast.Expression
	if expr.End == nil {
		if !repeatable(expr.Array) {
			a.error(expr, "a slice without an end reads the length of a value it has to read twice, and this one has a call or side effect in it").
				WithHelp("put the value in a variable first, or write the end")
			return InvalidType{}, true
		}
		if !a.hasHook(owner, "len") {
			a.errorf(expr, "a slice without an end needs the length, and %s has no len", owner).
				WithHelp("declare func (*%s x) len() int, or write the end", owner)
			return InvalidType{}, true
		}
		end = a.operatorCall(expr, a.pristine(expr.Array), "len")
	} else {
		end = a.pristine(expr.End)
	}

	call := a.operatorCall(expr, a.pristine(expr.Array), "slice", start, end)
	result := a.checkLowered(call)
	expr.Lowered = call
	return result, true
}

func (a *Analyser) lowerHas(expr *ast.InExpr, container Type) (Type, bool) {
	owner, ok := hookOwner(container)
	if !ok {
		return nil, false
	}
	boolType := PrimitiveType{Name: "bool"}
	if _, isPointer := container.(PointerType); isPointer && !a.hasHook(owner, "has") {
		return nil, false
	}
	if !a.hasHook(owner, "has") {
		a.errorf(expr, "'in' not supported for %s", container).
			WithHelp("declare func (*%s x) has(Element e) bool, and e in x calls it", owner)
		return boolType, true
	}
	if ft := MethodsOf(owner)["has"]; ft != nil && (!hookShape(ft, 1) || (len(ft.Returns) == 1 && !ft.Returns[0].Equals(boolType))) {
		a.errorf(expr, "has of %s has to be func (*%s x) has(Element e) bool, one argument, a bool result, and no !", owner, owner)
		return boolType, true
	}
	call := a.operatorCall(expr, a.pristine(expr.Right), "has", a.pristine(expr.Left))
	a.checkLowered(call)
	expr.Lowered = call
	return boolType, true
}
