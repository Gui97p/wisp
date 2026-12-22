package x64

import (
	"fmt"
	"math"

	"github.com/Gui97p/wisp/internal/analyser"
	"github.com/Gui97p/wisp/internal/ast"
	x64context "github.com/Gui97p/wisp/internal/target/x64/context"
)

type intRange struct {
	value   ast.Expression
	low     int64
	span    int64
	operand int
}

func (t *X64Target) asRange(expr *ast.BinaryExpr) (intRange, bool) {
	none := intRange{}
	lower, isLower := expr.Left.(*ast.BinaryExpr)
	upper, isUpper := expr.Right.(*ast.BinaryExpr)
	if expr.Operator != "&&" || !isLower || !isUpper || lower.Lowered != nil || upper.Lowered != nil {
		return none, false
	}
	if lower.Operator != ">=" || (upper.Operator != "<=" && upper.Operator != "<") || !t.sameValue(lower.Left, upper.Left) {
		return none, false
	}
	tp := t.info.Types[lower.Left]
	if tp == nil || !isInteger(tp) {
		return none, false
	}
	low, lowOk := t.constInt(lower.Right)
	high, highOk := t.constInt(upper.Right)
	if upper.Operator == "<" {
		high--
	}
	if !lowOk || !highOk || low > high || low < math.MinInt32 || low > math.MaxInt32 || high-low > math.MaxInt32 {
		return none, false
	}
	return intRange{value: lower.Left, low: low, span: high - low, operand: sizeOf(tp)}, true
}

func (t *X64Target) sameValue(a, b ast.Expression) bool {
	switch left := a.(type) {
	case *ast.IdentLiteral:
		right, ok := b.(*ast.IdentLiteral)
		return ok && t.info.Idents[left] != nil && t.info.Idents[left] == t.info.Idents[right]
	case *ast.MemberExpr:
		return a == b
	}
	return false
}

func (t *X64Target) constInt(expr ast.Expression) (int64, bool) {
	value, ok := t.info.Folded(expr)
	if !ok || value.Kind != analyser.ConstInt || !value.Int.IsInt64() {
		return 0, false
	}
	return value.Int.Int64(), true
}

func (t *X64Target) compareRange(r intRange) (x64context.Register, error) {
	op, err := t.compileExpr(r.value)
	if err != nil {
		return x64context.NoReg, err
	}
	reg := t.ctx.AllocFreeRegister()
	if reg == x64context.NoReg {
		return reg, fmt.Errorf("x86-64: no available registers")
	}
	t.loadWord(reg, op)
	t.freeOp(op)
	name := t.ctx.GetRegister(reg, r.operand)
	if r.low != 0 {
		t.text.printft("sub %s, %d\n", name, r.low)
	}
	t.text.printft("cmp %s, %d\n", name, r.span)
	return reg, nil
}

type byteSet string

func (t *X64Target) inConstantBytes(expr *ast.InExpr) (Operand, bool, error) {
	tp := t.info.Types[expr.Left]
	if tp == nil || !isInteger(tp) || sizeOf(tp) != 1 {
		return nil, false, nil
	}
	raw, ok := t.constText(expr.Right)
	if !ok {
		return nil, false, nil
	}
	text, err := decodeEscapes(raw)
	if err != nil {
		return nil, false, err
	}

	table := make([]byte, 256)
	for _, b := range text {
		table[b] = 1
	}
	label, exists := t.createData("set", byteSet(text))
	if !exists {
		t.rodata.printf("%s db %s\n", label, bytesToAsm(table))
	}

	op, err := t.compileExpr(expr.Left)
	if err != nil {
		return nil, false, err
	}
	index := t.ctx.AllocFreeRegister()
	base := t.ctx.AllocFreeRegister()
	if index == x64context.NoReg || base == x64context.NoReg {
		return nil, false, fmt.Errorf("x86-64: no available registers")
	}
	t.loadWord(index, op)
	t.freeOp(op)
	t.text.printft("movzx %s, %s\n", t.ctx.GetRegister(index, 4), t.ctx.GetRegister(index, 1))
	t.text.printft("lea %s, [rel %s]\n", t.ctx.GetRegister(base, 8), label)
	t.text.printft("cmp byte [%s+%s], 0\n", t.ctx.GetRegister(base, 8), t.ctx.GetRegister(index, 8))
	t.text.printft("setne %s\n", t.ctx.GetRegister(index, 1))
	t.ctx.FreeRegister(base)
	return Reg{index, 1}, true, nil
}

func (t *X64Target) constText(expr ast.Expression) (string, bool) {
	if literal, ok := expr.(*ast.StringLiteral); ok {
		return literal.Value, true
	}
	value, ok := t.info.Folded(expr)
	return value.Str, ok && value.Kind == analyser.ConstString
}
