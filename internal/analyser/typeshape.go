package analyser

import (
	"strconv"

	"github.com/Gui97p/wisp/internal/ast"
)

func hasWildcard(ref ast.TypeRef) bool {
	if ref.Module == "" && ref.Name == "_" {
		return true
	}
	for _, layer := range ref.Layers {
		if layer.Text == "_" {
			return true
		}
	}
	return false
}

func isRecord(t Type) bool {
	st, ok := underlying(t).(*StructType)
	return ok && st.Sum == nil && st.Optional == nil
}

func isUnion(t Type) bool {
	st, ok := underlying(t).(*StructType)
	return ok && st.Sum != nil
}

func (a *Analyser) shapeMatches(ref ast.TypeRef, subject Type) bool {
	if len(ref.Layers) == 0 {
		if ref.Module == "" && ref.Name == "_" {
			return true
		}
		a.constraintAsTest = true
		resolved := a.resolveTypeRef(nil, a.scope, ref)
		a.constraintAsTest = false
		if resolved == nil || isInvalidType(resolved) {
			return false
		}
		if it, isInterface := resolved.(*InterfaceType); isInterface {
			return a.satisfiesInterface(subject, it) == ""
		}
		return resolved.Equals(subject)
	}

	layer := ref.Layers[0]
	rest := ref
	rest.Layers = ref.Layers[1:]
	switch {
	case layer.Optional:
		element, ok := optionalElement(subject)
		return ok && a.shapeMatches(rest, element)
	case layer.Pointer:
		pointer, ok := underlying(subject).(PointerType)
		return ok && !pointer.Nullable && a.shapeMatches(rest, pointer.Element)
	case layer.IsSpan:
		span, ok := underlying(subject).(SpanType)
		return ok && a.shapeMatches(rest, span.Element)
	}

	array, ok := underlying(subject).(ArrayType)
	if !ok {
		return false
	}
	if layer.Text != "_" {
		size, err := strconv.ParseInt(layer.Text, 0, 64)
		if err != nil || size != int64(array.Size) {
			return false
		}
	}
	return a.shapeMatches(rest, array.Element)
}
