package x64

import (
	"fmt"
	"math"

	"github.com/Gui97p/wisp/internal/analyser"
	"github.com/Gui97p/wisp/internal/ast"
	x64context "github.com/Gui97p/wisp/internal/target/x64/context"
)

func (t *X64Target) resolveIntLiteral(value int64) (Operand, error) {
	if int64(int32(value)) != value {
		reg := t.ctx.AllocFreeRegister()
		if reg == x64context.NoReg {
			return nil, fmt.Errorf("x86-64: no available registers")
		}
		t.text.printft("mov %s, %d\n", t.ctx.GetRegister(reg, 8), value)
		return Reg{Reg: reg, Size: 8}, nil
	}
	return Imm(value), nil
}

func (*X64Target) resolveBoolLiteral(value bool) (Operand, error) {
	if value {
		return Imm(1), nil
	} else {
		return Imm(0), nil
	}
}

func floatBits(value float64, size int) uint64 {
	if size == 4 {
		return uint64(math.Float32bits(float32(value)))
	}
	return math.Float64bits(value)
}

type floatdata struct {
	bits uint64
	size int
}

func (t *X64Target) resolveFloatLiteral(value float64, size int) (Operand, error) {
	bits := floatBits(value, size)
	l, ok := t.createData("float", floatdata{bits: bits, size: size})
	if !ok {
		s := "dq"
		if size == 4 {
			s = "dd"
		}
		t.rodata.printf("%s %s %d\n", l, s, bits)
	}
	return label(l, size), nil
}

func (t *X64Target) resolveStringLiteral(value string) (Operand, error) {
	decoded, err := decodeEscapes(value)
	if err != nil {
		return nil, err
	}
	return t.bytesLiteral(decoded), nil
}

func (t *X64Target) bytesLiteral(decoded []byte) Operand {
	label, ok := t.createData("str", string(decoded))
	if !ok {
		t.rodata.printf("%s db %s\n", label, bytesToAsm(append(decoded, 0)))
	}
	return strLit(label, len(decoded))
}

func (t *X64Target) compileErrorLiteral(e *analyser.ErrorLiteral) (Operand, error) {
	l, err := t.errorRecord(e)
	if err != nil {
		return nil, err
	}
	reg := t.ctx.AllocFreeRegister()
	t.text.printft("lea %s, [rel %s]\n", t.ctx.GetRegister(reg, 8), l)
	return Reg{reg, 8}, nil
}

func (t *X64Target) errorRecord(e *analyser.ErrorLiteral) (string, error) {
	dl, dn, err := t.stringData(e.Domain)
	if err != nil {
		return "", err
	}
	ml, mn, err := t.stringData(e.Message)
	if err != nil {
		return "", err
	}
	fl, fn := t.rawStringData(displayFile(e.File))
	block := ""
	if e.Block != "" {
		message, err := decodeEscapes(e.Message)
		if err != nil {
			return "", err
		}
		header := "error: " + string(message)
		if e.Domain != "" {
			header = "error[" + e.Domain + "]: " + string(message)
		}
		block = header + e.Block
	}
	el, en := t.rawStringData(block)

	key := fmt.Sprintf("%s|%d|%s|%s|%d", e.Domain, e.Code, e.Message, displayFile(e.File), e.Line)
	l, ok := t.createData("err", key)
	if !ok {
		t.rodata.printf("%s: dq %s, %d, %d, %s, %d, %s, %d, %d, %s, %d\n", l, dl, dn, e.Code, ml, mn, fl, fn, e.Line, el, en)
	}
	return l, nil
}

type pendingLambda struct {
	name, display string
	lit           *ast.FuncLiteral
}

func (t *X64Target) compileFuncLiteral(e *ast.FuncLiteral) (Operand, error) {
	return Addr{Of: label(t.queueLambda(e), 8)}, nil
}

func (t *X64Target) queueLambda(e *ast.FuncLiteral) string {
	name := fmt.Sprintf("__wisp_lambda_%d", t.lambdaCount)
	t.lambdaCount++
	display := t.funcName
	if display == "" {
		display = t.module
	}
	t.lambdas = append(t.lambdas, pendingLambda{name: name, lit: e, display: display + ".<lambda>"})
	return name
}

func (t *X64Target) queueAdapter(sym *analyser.Symbol) string {
	name := sym.CName + "$adapter"
	if t.adapterSet[name] {
		return name
	}
	t.adapterSet[name] = true
	t.adapters = append(t.adapters, pendingAdapter{name: name, sym: sym})
	return name
}

var errFieldOffset = map[string]int{
	"domain":  0,
	"code":    16,
	"message": 24,
	"file":    40,
	"line":    56,
	"block":   64,
}
