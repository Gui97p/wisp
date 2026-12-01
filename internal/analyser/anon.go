package analyser

import (
	"sort"

	"github.com/Gui97p/wisp/internal/ast"
)

func isInferredSize(expr ast.Expression) bool {
	id, ok := expr.(*ast.IdentLiteral)
	return ok && id.Value == "_"
}

func (a *Analyser) checkAnonLiteral(expr *ast.AnonLiteral) Type {
	a.pendingAnon[expr] = a.currentFile
	return AnonType{}
}

func anonTarget(to Type) Type {
	if st, ok := isOptionalStruct(to); ok {
		return st.Optional
	}
	if element, ok := optionalElement(to); ok {
		return element
	}
	return to
}

func (a *Analyser) resolveAnonTernary(ternary *ast.TernaryExpr, to Type) (Type, bool) {
	arm := func(slot *ast.Expression) bool {
		switch (*slot).(type) {
		case *ast.AnonLiteral, *ast.TernaryExpr:
			built, ok := a.resolveAnon(slot, to)
			if !ok {
				return false
			}
			if built.Equals(to) {
				return true
			}
			return a.coerce(slot, built, to)
		}
		from, known := a.info.Types[*slot]
		if !known {
			return false
		}
		if _, isNull := from.(NullType); isNull {
			return a.coerce(slot, from, to)
		}
		if from.Equals(to) {
			return true
		}
		return a.coerce(slot, from, to)
	}
	thenOk := arm(&ternary.Then)
	elseOk := arm(&ternary.Else)
	if !thenOk || !elseOk {
		return nil, false
	}
	a.info.Types[ternary] = to
	return to, true
}

func buildsAnon(t Type) bool {
	switch underlying(anonTarget(t)).(type) {
	case *StructType, ArrayType, SpanType:
		return true
	}
	return false
}

func isPendingAnon(t Type) bool {
	_, ok := t.(AnonType)
	return ok
}

func isLiteralTemporary(expr ast.Expression) bool {
	switch expr.(type) {
	case *ast.StructLiteral, *ast.ArrayLiteral:
		return true
	}
	return false
}

func (a *Analyser) resolveAnonAddress(unary *ast.UnaryExpr, to Type) (Type, bool) {
	pointer, ok := underlying(to).(PointerType)
	if !ok {
		a.errorf(unary, "&.{...} builds a pointer, but %s is expected here", to.String())
		delete(a.pendingAnon, unary.Value.(*ast.AnonLiteral))
		return nil, false
	}
	if _, ok := a.resolveAnon(&unary.Value, pointer.Element); !ok {
		return nil, false
	}
	a.info.Types[unary] = to
	return to, true
}

func (a *Analyser) resolveAnon(slot *ast.Expression, to Type) (Type, bool) {
	if unary, isUnary := (*slot).(*ast.UnaryExpr); isUnary && unary.Operator == "&" {
		if _, anon := unary.Value.(*ast.AnonLiteral); anon {
			return a.resolveAnonAddress(unary, to)
		}
	}
	if ternary, isTernary := (*slot).(*ast.TernaryExpr); isTernary {
		return a.resolveAnonTernary(ternary, to)
	}
	lit, ok := (*slot).(*ast.AnonLiteral)
	if !ok {
		return nil, false
	}
	delete(a.pendingAnon, lit)

	target := anonTarget(to)
	switch t := underlying(target).(type) {
	case *StructType:
		if lit.Fill {
			a.errorf(lit, "%s is a struct: ... fills an array with one value", t.Name)
			return nil, false
		}
		if t.Sum != nil {
			a.errorf(lit, "%s has variants: write .Name{...} with the variant you want", t.Name)
			return nil, false
		}
		for _, element := range lit.Elements {
			name, bare := element.(*ast.IdentLiteral)
			if !bare {
				a.errorf(element, "%s is a struct: write name: value pairs, or just a name when a variable has the name of the field", t.Name)
				return nil, false
			}
			if _, isField := t.Fields[name.Value]; !isField {
				a.suggest(a.errorf(element, "%s has no field %s: a name alone stands for name: name, so it must be a field", t.Name, name.Value), name.Value, fieldNames(t))
				return nil, false
			}
			line, col := name.Position()
			lit.Keys = append(lit.Keys, name.Value)
			lit.KeyAt = append(lit.KeyAt, ast.Position{Line: line, Col: col, EndLine: line, EndCol: col + len(name.Value) - 1})
			lit.Values = append(lit.Values, name)
		}
		lit.Elements = nil
		node := &ast.StructLiteral{Name: t.Name, Keys: lit.Keys, KeyAt: lit.KeyAt, Values: lit.Values}
		node.NodePos = lit.NodePos
		a.checkFieldInits(node, t)
		a.info.Types[node] = target
		*slot = node
		return target, true
	case ArrayType:
		if len(lit.Keys) > 0 {
			a.errorf(lit, "an array takes plain values, not name: value pairs")
			return nil, false
		}
		node := &ast.ArrayLiteral{Elements: lit.Elements, Fill: lit.Fill, Count: lit.Count}
		node.NodePos = lit.NodePos
		result, ok := a.fillArray(node, t)
		if !ok {
			return nil, false
		}
		a.info.Types[node] = result
		a.anonOrigin[node] = lit
		*slot = node
		return result, true
	case SpanType:
		if len(lit.Keys) > 0 {
			a.errorf(lit, "a slice takes plain values, not name: value pairs")
			return nil, false
		}
		node := &ast.ArrayLiteral{Elements: lit.Elements, Fill: lit.Fill, Count: lit.Count}
		node.NodePos = lit.NodePos
		if len(lit.Elements) == 0 {
			a.info.Types[node] = target
			*slot = node
			return target, true
		}
		result, ok := a.fillArray(node, ArrayType{Element: t.Element, Size: -1})
		if !ok {
			return nil, false
		}
		a.info.Types[node] = result
		a.anonOrigin[node] = lit
		*slot = node
		a.insertSlice(slot, t)
		a.anonOrigin[*slot] = lit
		return t, true
	}

	a.errorf(lit, "cannot build %s from .{...}", target.String())
	return nil, false
}

func (a *Analyser) fillArray(node *ast.ArrayLiteral, at ArrayType) (ArrayType, bool) {
	a.unwrapSpreads(node.Elements)

	if node.Fill {
		if !a.fillCount(node, &at) {
			return at, false
		}
		elementType := a.checkExpr(node.Elements[0])
		if _, invalid := elementType.(InvalidType); invalid {
			return at, true
		}
		if !a.coerce(&node.Elements[0], elementType, at.Element) {
			a.helpMismatch(a.errorf(node.Elements[0], "array element expects %s, got %s", at.Element.String(), elementType.String()), elementType, at.Element)
			return at, true
		}
		a.checkConstFits(node.Elements[0], at.Element)
		return at, true
	}

	type entry struct {
		index  int
		from   Type
		spread bool
	}
	var entries []entry
	for i := range node.Elements {
		element := node.Elements[i]
		if a.spreadArgs[element] {
			values := a.info.SpreadTypes[element]
			if values == nil {
				values = a.spreadValues(element)
			}
			for _, value := range values {
				entries = append(entries, entry{i, value, true})
			}
			continue
		}
		entries = append(entries, entry{i, a.checkExpr(element), false})
	}

	count := int64(len(entries))
	if at.Size < 0 {
		at.Size = count
	}
	if count > at.Size {
		a.errorf(node, "an array of %d takes at most %d values, got %d", at.Size, at.Size, count)
		return at, false
	}
	for n, e := range entries {
		if _, invalid := e.from.(InvalidType); invalid {
			continue
		}
		element := node.Elements[e.index]
		if e.spread {
			if !e.from.Equals(at.Element) {
				a.errorf(element, "array element %d expects %s, got %s", n+1, at.Element.String(), e.from.String())
			}
			continue
		}
		if !a.coerce(&node.Elements[e.index], e.from, at.Element) {
			a.helpMismatch(a.errorf(node.Elements[e.index], "array element %d expects %s, got %s", n+1, at.Element.String(), e.from.String()), e.from, at.Element)
			continue
		}
		a.checkConstFits(node.Elements[e.index], at.Element)
	}
	if count < at.Size {
		a.requireZeroValue(node, "the elements left out", at.Element)
	}
	return at, true
}

func (a *Analyser) checkArrayLiteral(expr *ast.ArrayLiteral) Type {
	saved := a.inferSize
	a.inferSize = true
	declared := a.resolveTypeRef(expr, a.scope, *expr.Type)
	a.inferSize = saved
	if declared == nil {
		return InvalidType{}
	}

	switch t := declared.(type) {
	case ArrayType:
		result, ok := a.fillArray(expr, t)
		if !ok {
			return InvalidType{}
		}
		return result
	case SpanType:
		if len(expr.Elements) > 0 {
			a.errorf(expr, "a slice literal has no elements: write [%d]%s{...} for an array, which becomes a slice where one is expected", len(expr.Elements), t.Element.String())
			return InvalidType{}
		}
		return t
	case InvalidType:
		return t
	}
	a.errorf(expr, "%s is not an array or slice type", declared.String())
	return InvalidType{}
}

func (a *Analyser) reportUnresolvedAnon() {
	nodes := make([]*ast.AnonLiteral, 0, len(a.pendingAnon))
	for node := range a.pendingAnon {
		nodes = append(nodes, node)
	}
	sort.Slice(nodes, func(i, j int) bool {
		li, ci := nodes[i].Position()
		lj, cj := nodes[j].Position()
		if li != lj {
			return li < lj
		}
		return ci < cj
	})
	for _, node := range nodes {
		saved := a.currentFile
		a.currentFile = a.pendingAnon[node]
		a.errorf(node, "cannot infer the type of .{...} here").
			WithHelp("it takes the type of what receives it: write it where a type is expected, or name the type, as in Point{x: 1} or [3]int{1, 2, 3}")
		a.currentFile = saved
	}
}

func (a *Analyser) inferredSize(declared, value Type) (Type, bool) {
	at, ok := declared.(ArrayType)
	if !ok || at.Size >= 0 {
		return declared, true
	}
	va, ok := value.(ArrayType)
	if !ok {
		return declared, false
	}
	at.Size = va.Size
	return at, true
}

func (a *Analyser) fillCount(node *ast.ArrayLiteral, at *ArrayType) bool {
	if isInferredSize(node.Count) {
		if at.Size < 0 {
			a.errorf(node.Count, "{value; _} takes the size of the type, and this type has none: write the count, as in [_]%s{value; 5}", at.Element.String())
			return false
		}
		node.Filled = at.Size
		return true
	}
	a.checkExpr(node.Count)
	value, ok := a.evalConst(node.Count)
	if !ok || value.Kind != ConstInt {
		a.error(node.Count, "the count of a fill must be a constant integer, or _ for the size of the type")
		return false
	}
	if value.Int.Sign() < 0 || !value.Int.IsInt64() {
		a.errorf(node.Count, "the count of a fill cannot be %s", value.Int)
		return false
	}
	count := value.Int.Int64()
	if at.Size >= 0 && count > at.Size {
		a.errorf(node.Count, "the count %d is bigger than the size %d of the type", count, at.Size)
		return false
	}
	if at.Size < 0 {
		at.Size = count
	}
	node.Filled = count
	if count < at.Size {
		a.requireZeroValue(node, "the elements after the count", at.Element)
	}
	return true
}
