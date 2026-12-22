package x64

import (
	"slices"

	"github.com/Gui97p/wisp/internal/analyser"
	"github.com/Gui97p/wisp/internal/ast"
)

const maxQuadCopy = 32

func madeOfQuads(tp analyser.Type) bool {
	switch u := underlying(tp).(type) {
	case analyser.ArrayType:
		return madeOfQuads(u.Element)
	default:
		if !isStructType(tp) {
			return sizeOf(tp) == 4
		}
		st := structOf(tp)
		for _, name := range st.Order {
			if !madeOfQuads(layoutOf(st).Fields[name].Type) {
				return false
			}
		}
		return len(st.Order) > 0 && sizeOf(tp) == 4*quadCount(tp)
	}
}

func quadCount(tp analyser.Type) int {
	switch u := underlying(tp).(type) {
	case analyser.ArrayType:
		return int(u.Size) * quadCount(u.Element)
	default:
		if !isStructType(tp) {
			return 1
		}
		st := structOf(tp)
		count := 0
		for _, name := range st.Order {
			count += quadCount(layoutOf(st).Fields[name].Type)
		}
		return count
	}
}

func (t *X64Target) writableInPlace(call *analyser.InlineCall, param *analyser.Symbol) bool {
	if len(call.Body.Statements) != 1 || len(call.Returns) != 1 {
		return false
	}
	ret, ok := call.Body.Statements[0].(*ast.ReturnStmt)
	if !ok || len(ret.Values) != 1 {
		return false
	}
	literal, ok := ret.Values[0].(*ast.StructLiteral)
	if !ok || !isStructType(call.Returns[0]) || !call.Returns[0].Equals(param.Type) {
		return false
	}
	if _, variant := t.info.Variants[literal]; variant {
		return false
	}
	st := structOf(call.Returns[0])
	for i, value := range literal.Values {
		written := slices.Index(st.Order, literal.Keys[i])
		if written < 0 || !t.readsOnlyFrom(value, param, st, written) {
			return false
		}
	}
	return true
}

func (t *X64Target) readsOnlyFrom(value ast.Expression, param *analyser.Symbol, st *analyser.StructType, written int) bool {
	safe := true
	ast.Inspect(value, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.ReturnStmt:
			safe = false
		case *ast.MemberExpr:
			object, ok := node.Object.(*ast.IdentLiteral)
			if !ok || t.info.Idents[object] != param {
				return safe
			}
			read := slices.Index(st.Order, node.Field)
			if read < written {
				safe = false
			} else if read == written {
				field := layoutOf(st).Fields[node.Field].Type
				if _, array := arrayOf(field); array || isStructType(field) {
					safe = false
				}
			}
			return false
		case *ast.IdentLiteral:
			if t.info.Idents[node] == param {
				safe = false
			}
		}
		return safe
	})
	return safe
}
