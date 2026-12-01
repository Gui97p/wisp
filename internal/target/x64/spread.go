package x64

import (
	"github.com/Gui97p/wisp/internal/ast"
)

func (t *X64Target) compileSpreadPart(part *ast.SpreadPart) (Operand, error) {
	if part.Index == 0 {
		var ops []Operand
		var err error
		inner := part.Value
		if spread, ok := inner.(*ast.SpreadExpr); ok {
			inner = spread.Value
		}
		switch e := inner.(type) {
		case *ast.CallExpr:
			ops, err = t.compileCallValues(e)
		case *ast.PropagateExpr:
			ops, err = t.compilePropagate(e)
		}
		if err != nil {
			return nil, err
		}
		types := t.info.SpreadTypes[part.Value]
		slots := make([]Mem, len(ops))
		for k, op := range ops {
			size := sizeOf(types[k])
			slots[k] = slot(t.ctx.Reserve(size), size)
			t.store(op, slots[k])
			t.freeOp(op)
		}
		if t.spreadSlots == nil {
			t.spreadSlots = map[ast.Expression][]Mem{}
		}
		t.spreadSlots[part.Value] = slots
	}
	return t.spreadSlots[part.Value][part.Index], nil
}
