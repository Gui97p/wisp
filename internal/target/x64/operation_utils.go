package x64

import (
	"fmt"
	"math/bits"
	"slices"
	"strings"

	"github.com/Gui97p/wisp/internal/analyser"
	"github.com/Gui97p/wisp/internal/ast"
	x64context "github.com/Gui97p/wisp/internal/target/x64/context"
)

func (t *X64Target) pop(reg x64context.Register) {
	regStr := t.ctx.GetRegister(reg, 8)
	if reg.Class() == x64context.SSE {
		if !t.text.popXmm(regStr) {
			t.text.printft("movsd %s, [rsp]\n", regStr)
			t.text.printlnt("add rsp, 8")
		}
	} else if !t.text.popInto(regStr, t.registerNames(reg)) {
		t.text.printft("pop %s\n", regStr)
	}
	t.ctx.AddPushed(-1)
}

func (t *X64Target) registerNames(reg x64context.Register) []string {
	names := []string{t.ctx.GetRegister(reg, 1), t.ctx.GetRegister(reg, 2), t.ctx.GetRegister(reg, 4), t.ctx.GetRegister(reg, 8)}
	if low, ok := strings.CutSuffix(names[0], "l"); ok && len(low) == 1 {
		names = append(names, low+"h")
	}
	return names
}

func (t *X64Target) clearXmm(reg x64context.Register) {
	name := t.ctx.GetRegister(reg, 8)
	t.text.printft("xorps %s, %s\n", name, name)
}

func (t *X64Target) push(reg x64context.Register) {
	t.pushWord(Reg{reg, 8})
}

var panicLabels = map[string]string{
	"unwrapped error":             "the error was unwrapped here",
	"unwrapped null":              "this value is null",
	"integer overflow":            "the result does not fit its type",
	"integer conversion":          "the value does not fit the new type",
	"integer divide by zero":      "the divisor is zero",
	"shift count out of range":    "the count is negative or not smaller than the width",
	"null pointer dereference":    "this pointer is null",
	"range step must be positive": "the step is not positive",
}

var invertedJump = map[string]string{
	"jno": "jo", "jnc": "jc", "jne": "je", "je": "jne",
	"jnz": "jz", "jz": "jnz", "jbe": "ja", "jb": "jae",
}

func (t *X64Target) coldPanic(okJump string, message string) {
	label := t.newLabel("cold")
	t.text.printft("%s %s\n", invertedJump[okJump], label)
	t.coldBlock(label, func() { t.panic(message) })
}

func (t *X64Target) coldBlock(label string, emit func()) {
	hot := t.text
	t.text = t.cold
	t.text.printf("%s:\n", label)
	emit()
	t.text = hot
}

func (t *X64Target) flushCold() {
	t.text.b.Write(t.cold.b.Bytes())
	t.cold.b.Reset()
}

type panicText string

func (t *X64Target) cstring(text string) string {
	label, ok := t.createData("pstr", panicText(text))
	if !ok {
		t.rodata.printf("%s db %s\n", label, bytesToAsm(append([]byte(text), 0)))
	}
	return label
}

func (t *X64Target) panicSite(message, file string) {
	t.prelude.define("__wisp_panic_site")
	t.text.printft("lea rdi, [rel %s]\n", t.cstring(message))
	t.text.printft("lea rsi, [rel %s]\n", t.cstring(file))
	t.text.printft("mov edx, %d\n", t.line<<8|min(t.col, 255))
	t.text.printlnt("call __wisp_panic_site")
}

func (t *X64Target) panic(message string) {
	if !t.snippets && t.line != 0 {
		if file := displayFile(t.file); file != "" {
			t.panicSite(message, file)
			return
		}
	}
	message += t.where(panicLabels[message])
	t.prelude.define("__wisp_panic")
	label, ok := t.createData("str", message)
	if !ok {
		t.rodata.printf("%s db %s\n", label, bytesToAsm(append([]byte(message), 0)))
	}
	t.text.printft("lea rdi, [rel %s]\n", label)
	t.text.printft("mov esi, %d\n", len(message))
	t.text.printlnt("call __wisp_panic")
}

func (t *X64Target) pieces(size int) []int {
	var pieces []int

	for size > 0 {
		piece := 1
		for piece*2 <= size && piece < 8 {
			piece *= 2
		}

		pieces = append(pieces, piece)
		size -= piece
	}

	return pieces
}

func (t *X64Target) zero(dst Operand) {
	switch d := dst.(type) {
	case Reg:
		xor := "xor"
		if d.Reg.Class() == x64context.SSE {
			xor = "xorps"
		}
		r := t.ctx.GetRegister(d.Reg, d.Size)
		t.text.printft("%s %s, %s\n", xor, r, r)
	case Mem:
		size := d.Size
		if size >= REP_THRESHOLD {
			regs := t.pushRep(x64context.SI)
			t.text.printlnt("xor eax, eax")
			t.text.printft("lea rdi, %s\n", t.memText(d))
			t.text.printft("mov ecx, %d\n", d.Size/8)
			t.text.printlnt("rep stosq")
			t.popRep(regs)
			d = d.at(size&^7, size&7)
		}
		off := 0
		for _, p := range t.pieces(d.Size) {
			t.store(Imm(0), d.at(off, p))
			off += p
		}
	}
}

func (t *X64Target) aliasMem(size int) Mem {
	reg := t.ctx.AllocFreeRegisterAmong(x64context.R8, x64context.R9, x64context.R10, x64context.R11)
	if reg == x64context.NoReg {
		t.fail("x86-64: no available registers")
		return Mem{}
	}
	t.loadWord(reg, t.hidden)
	return deref(reg, 0, size)
}

func (t *X64Target) local(sym *analyser.Symbol) Operand {
	size := sizeOf(sym.Type)
	if sym == t.resultAlias {
		return t.aliasMem(size)
	}
	if reg, ok := t.ctx.Register(sym); ok {
		return Reg{reg, size}
	}
	off, _ := t.ctx.Get(sym)
	return slot(off, size)
}

func (t *X64Target) hiddenLocal(sym *analyser.Symbol, size int) Operand {
	if _, ok := t.ctx.Register(sym); ok {
		return t.local(sym)
	}
	return slot(t.ctx.Reserve(size), size)
}

func (t *X64Target) inlineLocal(sym *analyser.Symbol) Operand {
	size := sizeOf(sym.Type)
	reg, bound := t.ctx.Register(sym)
	if bound && reg.Class() != x64context.SSE {
		return t.local(sym)
	}
	if _, ok := t.ctx.Get(sym); !ok {
		t.ctx.Set(sym, size)
	}
	return t.local(sym)
}

func (t *X64Target) localMem(sym *analyser.Symbol) Mem {
	size := sizeOf(sym.Type)
	if sym == t.resultAlias {
		return t.aliasMem(size)
	}
	off, _ := t.ctx.Get(sym)
	return slot(off, size)
}

func (t *X64Target) words(op Operand) []Operand {
	switch o := op.(type) {
	case Wide:
		return o.Words
	case Mem:
		ops := []Operand{}
		off := 0
		for _, p := range t.pieces(o.Size) {
			ops = append(ops, o.at(off, p))
			off += p
		}
		return ops
	default:
		return []Operand{op}
	}
}

func (t *X64Target) store(op Operand, dst Operand) {
	if r, ok := dst.(Reg); ok {
		t.loadWord(r.Reg, op)
		t.freeOp(op)
		return
	}
	d := dst.(Mem)
	switch o := op.(type) {
	case Mem:
		if o.Quads && o.Size == d.Size {
			for off := 0; off < d.Size; off += 4 {
				t.storeWord(d.at(off, 4), o.at(off, 4))
			}
			t.freeOp(op)
			return
		}
		size := o.Size
		if size >= REP_THRESHOLD {
			var regs []x64context.Register
			dstText := t.memText(d)
			movInst := "lea"
			if d.Base == x64context.SI {
				regs = t.pushRep()
				t.loadWord(x64context.AX, Addr{d})
				dstText = t.ctx.GetRegister(x64context.AX, 8)
				movInst = "mov"
			} else {
				regs = t.pushRep(x64context.AX)
			}
			t.text.printft("lea rsi, %s\n", t.memText(o))
			t.text.printft("%s rdi, %s\n", movInst, dstText)
			t.text.printft("mov ecx, %d\n", size/8)
			t.text.printlnt("rep movsq")
			t.popRep(regs)
			op = o.at(size&^7, size&7)
			d = d.at(size&^7, size&7)
		}
	}
	off := 0
	for _, w := range t.words(op) {
		size := min(8, d.Size-off)
		switch wo := w.(type) {
		case Reg:
			size = wo.Size
		case Mem:
			size = wo.Size
		}
		size = min(size, d.Size-off)
		t.storeWord(d.at(off, size), w)
		off += size
	}
	t.freeOp(op)
}

func (t *X64Target) pushValue(op Operand) int {
	ws := t.words(op)
	for _, w := range ws {
		t.pushWord(w)
		t.freeWord(w)
	}
	return len(ws)
}

func (t *X64Target) field(op Operand, i int) Operand {
	words := t.words(op)
	if _, ok := op.(Mem); ok {
		if i >= len(words) {
			t.fail("x86-64: operand index out of range")
			return nil
		}
		return words[i]
	}
	var r Operand
	for j, w := range words {
		if i == j {
			r = w
			continue
		}
		t.freeWord(w)
	}
	if r == nil {
		t.fail("x86-64: operand index out of range")
	}
	return r
}

func (t *X64Target) freeOp(op Operand) {
	if mem, isMem := op.(Mem); isMem {
		t.freeWord(mem)
		return
	}
	for _, w := range t.words(op) {
		t.freeWord(w)
	}
}

func (t *X64Target) readReg(op Operand, size int) x64context.Register {
	if r, ok := op.(Reg); ok {
		return r.Reg
	}
	return t.materialize(op, size)
}

func (t *X64Target) readXmm(op Operand) x64context.Register {
	if r, ok := op.(Reg); ok {
		return r.Reg
	}
	return t.materializeXmm(op)
}

func (t *X64Target) materialize(op Operand, size int) x64context.Register {
	switch o := op.(type) {
	case Imm:
		reg := t.ctx.AllocFreeRegister()
		if reg == x64context.NoReg {
			t.fail("x86-64: no available registers")
			return reg
		}
		value := uint64(o)
		if size < 8 {
			mask := (uint64(1) << (size * 8)) - 1
			value &= mask
		}
		t.text.printft("mov %s, %d\n", t.ctx.GetRegister(reg, size), value)
		return reg
	case Reg:
		if t.ctx.IsHome(o.Reg) && o.Reg != t.inPlace {
			reg := t.ctx.AllocFreeRegister()
			if reg == x64context.NoReg {
				t.fail("x86-64: no available registers")
				return reg
			}
			t.loadWord(reg, Reg{o.Reg, 8})
			return reg
		}
		return o.Reg
	case Mem:
		reg := t.ctx.AllocFreeRegister()
		if reg == x64context.NoReg {
			t.fail("x86-64: no available registers")
			return reg
		}
		t.loadWord(reg, o)
		t.freeWord(o)
		return reg
	case Addr:
		reg := t.ctx.AllocFreeRegister()
		if reg == x64context.NoReg {
			t.fail("x86-64: no available registers")
			return reg
		}
		t.loadWord(reg, o)
		t.freeWord(o)
		return reg
	default:
		t.fail("x86-64: unsupported operand %s", o)
	}
	return x64context.NoReg
}

func (t *X64Target) materializeXmm(op Operand) x64context.Register {
	switch o := op.(type) {
	case Reg:
		if t.ctx.IsHome(o.Reg) && o.Reg != t.inPlace {
			reg := t.ctx.AllocFreeXmm()
			if reg == x64context.NoReg {
				t.fail("x86-64: no available registers")
				return reg
			}
			t.loadWord(reg, o)
			return reg
		}
		return o.Reg
	case Mem:
		reg := t.ctx.AllocFreeXmm()
		if reg == x64context.NoReg {
			t.fail("x86-64: no available registers")
			return reg
		}
		t.loadWord(reg, o)
		t.freeWord(o)
		return reg
	default:
		t.fail("x86-64: unsupported operand %s", o)
	}
	return x64context.NoReg
}

func (t *X64Target) compileInto(expr ast.Expression, dst Mem, tp analyser.Type) error {
	switch e := expr.(type) {
	case *ast.StructLiteral:
		st := structOf(tp)
		if variant, ok := t.info.Variants[e]; ok {
			return t.compileVariant(e, dst, variant)
		}
		layout := layoutOf(st)
		for _, field := range st.Order {
			f := layout.Fields[field]
			mem := dst.at(f.Offset, f.Size)
			index := slices.Index(e.Keys, field)
			if index != -1 {
				if err := t.compileInto(e.Values[index], mem, f.Type); err != nil {
					return err
				}
			} else {
				t.zero(mem)
			}
		}
	case *ast.ArrayLiteral:
		if _, isSpan := tp.(analyser.SpanType); isSpan && len(e.Elements) == 0 {
			t.zero(dst)
			return nil
		}
		ar, ok := arrayOf(tp)
		if !ok {
			return fmt.Errorf("x86-64: not an array")
		}
		size := sizeOf(ar.Element)
		if t.valueCount(e.Elements) != len(e.Elements) {
			stored := 0
			err := t.eachValue(e.Elements, func(i int, op Operand) error {
				t.store(op, dst.at(i*size, size))
				stored++
				return nil
			})
			if err != nil {
				return err
			}
			for ; stored < int(ar.Size); stored++ {
				t.zero(dst.at(stored*size, size))
			}
			return nil
		}
		if e.Fill {
			filled := int(e.Filled)
			if ar.Size == 0 || size == 0 || filled == 0 {
				for n := range ar.Size {
					t.zero(dst.at(int(n)*size, size))
				}
				return nil
			}
			if err := t.compileInto(e.Elements[0], dst.at(0, size), ar.Element); err != nil {
				return err
			}
			if filled > 1 {
				regs := t.pushRep()
				t.text.printft("lea rsi, %s\n", t.memText(dst.at(0, size)))
				t.text.printft("lea rdi, [rsi+%d]\n", size)
				t.text.printft("mov rcx, %d\n", (filled-1)*size)
				t.text.printlnt("rep movsb")
				t.popRep(regs)
			}
			for n := filled; n < int(ar.Size); n++ {
				t.zero(dst.at(n*size, size))
			}
			return nil
		}
		for n := range ar.Size {
			mem := dst.at(int(n)*size, size)
			if int(n) < len(e.Elements) {
				if err := t.compileInto(e.Elements[n], mem, ar.Element); err != nil {
					return err
				}
			} else {
				t.zero(mem)
			}
		}
	default:
		op, err := t.compileExpr(expr)
		if err != nil {
			return err
		}
		t.store(op, dst)
	}
	return nil
}

func (t *X64Target) opText(op Operand, size int) string {
	switch o := op.(type) {
	case Imm:
		return fmt.Sprint(o)
	case Reg:
		return t.ctx.GetRegister(o.Reg, size)
	case Mem:
		return t.memText(o)
	default:
		t.fail("x86-64: unsupported operand %s", o)
	}
	return ""
}

func (t *X64Target) spill(op Operand) Operand {
	switch o := op.(type) {
	case Imm:
		return op
	case Mem:
		if slices.Contains(x64context.RegisterOrder, o.Base) || slices.Contains(x64context.RegisterOrder, o.Index) {
			offset := t.ctx.Reserve(o.Size)
			memSlot := slot(offset, o.Size)
			t.store(op, memSlot)
			return memSlot
		}
		return op
	case Reg:
		offset := t.ctx.Reserve(o.Size)
		memSlot := slot(offset, o.Size)
		t.store(op, memSlot)
		return memSlot
	case Addr:
		memSlot := slot(t.ctx.Reserve(8), 8)
		t.store(op, memSlot)
		return memSlot
	case Wide:
		offset := t.ctx.Reserve(o.Size)
		memSlot := slot(offset, o.Size)
		t.store(op, memSlot)
		return memSlot
	}
	t.fail("spill failed: invalid operand %s", op)
	return nil
}

func (t *X64Target) valueTypes(exprs []ast.Expression) []analyser.Type {
	types := []analyser.Type{}

	for _, expr := range exprs {
		if spread, ok := t.info.SpreadTypes[expr]; ok {
			types = append(types, spread...)
			continue
		}
		switch e := expr.(type) {
		case *ast.CallExpr:
			types = append(types, t.info.CallReturns[e]...)
		default:
			types = append(types, t.info.Types[e])
		}
	}

	return types
}

func (t *X64Target) eachValue(exprs []ast.Expression, callback func(i int, op Operand) error) error {
	i := 0
	for _, expr := range exprs {
		var ops []Operand
		var err error
		if spread, ok := expr.(*ast.SpreadExpr); ok {
			expr = spread.Value
		}
		switch e := expr.(type) {
		case *ast.CallExpr:
			ops, err = t.compileCallValues(e)
			if err != nil {
				return err
			}
		case *ast.PropagateExpr:
			ops, err = t.compilePropagate(e)
			if err != nil {
				return err
			}
		case *ast.CoalesceExpr:
			ops, err = t.compileCoalesce(e)
			if err != nil {
				return err
			}
		case *ast.SwitchExpr:
			ops, err = t.compileSwitchValues(e)
			if err != nil {
				return err
			}
		case *ast.BlockExpr:
			if _, static := t.info.Statics[e]; static {
				op, err := t.compileExpr(e)
				if err != nil {
					return err
				}
				ops = []Operand{op}
				break
			}
			ops, err = t.compileBlockValues(e)
			if err != nil {
				return err
			}
		default:
			op, err := t.compileExpr(e)
			if err != nil {
				return err
			}
			ops = []Operand{op}
		}

		for _, op := range ops {
			if err := callback(i, op); err != nil {
				return err
			}
			i++
		}
	}

	return nil
}

func (t *X64Target) widen(op Operand, tp analyser.Type, size int) Operand {
	if _, ok := op.(Imm); ok {
		return op
	}

	srcSize := sizeOf(tp)
	reg := t.materialize(op, srcSize)
	if srcSize >= size {
		return Reg{reg, size}
	}

	dstSize := size
	if srcSize < 8 {
		inst := ucastOperators[srcSize][dstSize]
		if isSigned(tp) {
			inst = castOperators[srcSize][dstSize]
		} else if srcSize == 4 && size == 8 {
			dstSize = 4
		}

		dstReg := t.ctx.GetRegister(reg, dstSize)
		t.text.printft("%s %s, %s\n", inst, dstReg, t.ctx.GetRegister(reg, srcSize))
	}

	return Reg{reg, size}
}

func (t *X64Target) scale(op Operand, size int) Operand {
	switch o := op.(type) {
	case Imm:
		return Imm(int64(o) * int64(size))
	case Reg:
		reg := t.ctx.GetRegister(o.Reg, 8)
		switch {
		case size == 1:
		case size&(size-1) == 0:
			t.text.printft("shl %s, %d\n", reg, bits.TrailingZeros(uint(size)))
		default:
			t.text.printft("imul %s, %s, %d\n", reg, reg, size)
		}
	}
	return op
}

func (t *X64Target) offset(op Operand, tp analyser.Type, size int) Operand {
	return t.scale(t.widen(op, tp, 8), size)
}

func (t *X64Target) withFreeRegisters(fn func() error) error {
	live := t.ctx.AllocatedRegisters()
	for _, r := range live {
		t.ctx.FreeRegister(r)
	}
	err := fn()
	for _, r := range live {
		t.ctx.AllocRegister(r)
	}
	return err
}

func (t *X64Target) descriptorOperand(tp analyser.Type) Operand {
	if tag, ok := analyser.InstanceTag(tp); ok {
		return Imm(tag)
	}
	mod, key, _ := analyser.DescriptorOf(tp)
	return Addr{Of: t.typeLabel(mod, key)}
}

func (t *X64Target) typeLabel(module, key string) Mem {
	sym := "__wisp_type_" + re.ReplaceAllString(key, "_")
	if module != t.module {
		t.prelude.define(sym)
	}
	return label(sym, 8)
}
