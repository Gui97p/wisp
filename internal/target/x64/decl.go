package x64

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/Gui97p/wisp/internal/analyser"
	"github.com/Gui97p/wisp/internal/ast"
	"github.com/Gui97p/wisp/internal/module"
	x64context "github.com/Gui97p/wisp/internal/target/x64/context"
)

func (t *X64Target) compileDeclaration(decl ast.Declaration) error {
	switch d := decl.(type) {
	case *ast.FuncDecl:
		if d.Extern || (d.TagNamed("test") != nil && !t.testBuild) || len(d.TypeParams) > 0 || (d.Receiver != nil && len(d.Receiver.Type.Args) > 0) {
			return nil
		}
		t.file = t.files[decl]
		ctx := t.ctx
		t.ctx = x64context.NewContext()
		err := t.compileFunc(d)
		t.ctx = ctx
		if err != nil {
			return err
		}
		err = t.drainLambdas()
		if err != nil {
			return err
		}
		return t.drainAdapters()
	case *ast.VarDecl:
		syms := t.info.VarSymbols[d]
		for i := range d.Vars {
			sym := syms[i]
			l := symbolName(sym.Module, sym.EmitName())
			t.data.printft("global %s\n", l)
			t.data.printft("align 8\n%s:\n", l)

			var init ast.Expression
			if len(d.Values) > 0 {
				init = d.Values[i]
			}
			if err := t.emitData(init, sym.Type); err != nil {
				return err
			}
			t.drainLambdas()
			if err := t.drainAdapters(); err != nil {
				return err
			}
		}
		return nil
	case *ast.StructDecl:
		if len(d.TypeParams) > 0 {
			return nil
		}
		structName := d.Name
		if d.Emit != "" {
			structName = d.Emit
		}
		key := analyser.TypeKey(t.module, structName)
		sym := "__wisp_type_" + re.ReplaceAllString(key, "_")
		t.data.printft("global %s\nalign 8\n%s:\n\tdq 1, %s\n", sym, sym, t.dynamicTable(key))
	case *ast.TypeDecl:
		if len(d.TypeParams) > 0 {
			return nil
		}
		typeName := d.Name
		if d.Emit != "" {
			typeName = d.Emit
		}
		key := analyser.TypeKey(t.module, typeName)
		sym := "__wisp_type_" + re.ReplaceAllString(key, "_")
		t.data.printft("global %s\nalign 8\n%s:\n\tdq 1, %s\n", sym, sym, t.dynamicTable(key))
		for _, member := range d.Members {
			if !member.Payload {
				continue
			}
			variantKey := analyser.TypeKey(t.module, typeName+"."+member.Name)
			variantSym := "__wisp_type_" + re.ReplaceAllString(variantKey, "_")
			t.data.printft("global %s\nalign 8\n%s:\n\tdq 1, 0\n", variantSym, variantSym)
		}
	case *ast.ConstDecl:
		for _, sym := range t.info.VarSymbols[d] {
			if err := t.emitConstSymbol(sym, true); err != nil {
				return err
			}
		}
	case *ast.InterfaceDecl:
		if d.TagNamed("dynamic") != nil && len(d.TypeParams) == 0 {
			sym := "__wisp_iface_" + re.ReplaceAllString(analyser.TypeKey(t.module, d.Name), "_")
			t.data.printft("global %s\nalign 8\n%s:\n\tdq 1\n", sym, sym)
		}
	case *ast.ImportDecl, *ast.StaticAssertDecl:
	default:
		return fmt.Errorf("x86-64: unsupported declaration %T", d)
	}
	return nil
}

func (t *X64Target) drainLambdas() error {
	for len(t.lambdas) > 0 {
		l := t.lambdas[0]
		t.lambdas = t.lambdas[1:]
		ctx := t.ctx
		t.ctx = x64context.NewContext()
		err := t.compileFuncBody(l.name, l.display, false, false, t.info.VarSymbols[l.lit], t.info.Types[l.lit].(*analyser.FuncType).Returns, l.lit.Fallible, l.lit.Block)
		t.ctx = ctx
		if err != nil {
			return err
		}
	}
	return nil
}

func (t *X64Target) drainAdapters() error {
	for len(t.adapters) > 0 {
		a := t.adapters[0]
		t.adapters = t.adapters[1:]
		ctx := t.ctx
		t.ctx = x64context.NewContext()
		err := t.emitAdapter(a)
		t.ctx = ctx
		if err != nil {
			return err
		}
	}
	return nil
}

func (t *X64Target) emitData(expr ast.Expression, tp analyser.Type) error {
	size := sizeOf(tp)

	if expr == nil {
		t.data.printft("times %d db 0\n", size)
		return nil
	}

	switch u := underlying(tp).(type) {
	case analyser.PrimitiveType:
		value, ok := t.info.ConstValues[expr]
		if !ok {
			return fmt.Errorf("x86-64: unsupported global initializer")
		}
		if u.Name == "string" {
			dl, dn, err := t.stringData(value.Str)
			if err != nil {
				return err
			}
			t.data.printft("dq %s\n\tdq %d\n", dl, dn)
			return nil
		}
		t.data.printft("%s ", directive[size])
		switch value.Kind {
		case analyser.ConstBool:
			if value.Bool {
				t.data.println("1")
			} else {
				t.data.println("0")
			}
		case analyser.ConstInt:
			if isFloat(tp) {
				t.data.printf("%d\n", floatBits(float64(value.Bits()), size))
			} else {
				t.data.printf("%d\n", value.Bits())
			}
		case analyser.ConstFloat:
			t.data.printf("%d\n", floatBits(value.Float, size))
		}
		return nil
	case analyser.PointerType:
		t.data.printlnt("dq 0")
		return nil
	case analyser.ErrorType:
		if call, isCall := expr.(*ast.CallExpr); isCall {
			if literal, ok := t.info.ErrorLiterals[call]; ok {
				label, err := t.errorRecord(literal)
				if err != nil {
					return err
				}
				t.data.printft("dq %s\n", label)
				return nil
			}
		}
		t.data.printlnt("dq 0")
		return nil
	case *analyser.InterfaceType:
		return t.emitInterfaceData(expr)
	case analyser.ArrayType:
		lit, ok := expr.(*ast.ArrayLiteral)
		if !ok {
			return fmt.Errorf("x86-64: unsupported global initializer")
		}
		if lit.Fill {
			if u.Size == 0 {
				return nil
			}
			if lit.Filled > 0 {
				t.data.printft("%%rep %d\n", lit.Filled)
				if err := t.emitData(lit.Elements[0], u.Element); err != nil {
					return err
				}
				t.data.printlnt("%endrep")
			}
			if rest := int(u.Size) - int(lit.Filled); rest > 0 {
				t.data.printft("times %d db 0\n", rest*sizeOf(u.Element))
			}
			return nil
		}
		for _, element := range lit.Elements {
			if err := t.emitData(element, u.Element); err != nil {
				return err
			}
		}
		if missing := int(u.Size) - len(lit.Elements); missing > 0 {
			t.data.printft("times %d db 0\n", missing*sizeOf(u.Element))
		}
		return nil
	case *analyser.StructType:
		if variant, isVariant := t.info.Variants[expr]; isVariant {
			return t.emitVariantData(expr, variant)
		}
		lit, ok := expr.(*ast.StructLiteral)
		if !ok {
			return fmt.Errorf("x86-64: unsupported global initializer")
		}
		st := structOf(u)
		layout := layoutOf(st)

		values := map[string]ast.Expression{}
		for i, key := range lit.Keys {
			values[key] = lit.Values[i]
		}

		pos := 0
		for _, field := range st.Order {
			lField := layout.Fields[field]
			if lField.Offset > pos {
				t.data.printft("times %d db 0\n", lField.Offset-pos)
			}
			if err := t.emitData(values[field], lField.Type); err != nil {
				return err
			}
			pos = lField.Offset + lField.Size
		}
		if layout.Size > pos {
			t.data.printft("times %d db 0\n", layout.Size-pos)
		}
		return nil
	case *analyser.FuncType:
		switch e := expr.(type) {
		case *ast.NullLiteral:
			t.data.printlnt("dq 0")
		case *ast.FuncLiteral:
			t.data.printft("dq %s\n", t.queueLambda(e))
		case *ast.IdentLiteral:
			t.data.printft("dq %s\n", t.funcLabel(t.info.Idents[e]))
		case *ast.MemberExpr:
			sym, err := t.resolveCallee(e)
			if err != nil {
				return err
			}
			t.data.printft("dq %s\n", t.funcLabel(sym))
		case *ast.GenericExpr:
			t.data.printft("dq %s\n", t.funcLabel(t.info.GenericFuncs[e]))
		default:
			return fmt.Errorf("x86-64: unsupported global initializer")
		}
		return nil
	}

	return fmt.Errorf("x86-64: unsupported global initializer")
}

type variantCell struct {
	offset int
	size   int
	tag    int
	expr   ast.Expression
	tp     analyser.Type
}

func (t *X64Target) emitVariantData(expr ast.Expression, variant *analyser.VariantInfo) error {
	layout := layoutOf(variant.Sum)
	tag := layout.Fields[sumTagField]
	cells := []variantCell{{offset: tag.Offset, size: tag.Size, tag: int(variant.Variant.Tag)}}

	if lit, ok := expr.(*ast.StructLiteral); ok && variant.Variant.Payload != nil {
		payload := layout.Fields[variant.Variant.Field]
		inner := layoutOf(variant.Variant.Payload)
		for _, field := range variant.Variant.Payload.Order {
			f := inner.Fields[field]
			cell := variantCell{offset: payload.Offset + f.Offset, size: f.Size, tp: f.Type}
			if index := slices.Index(lit.Keys, field); index != -1 {
				cell.expr = lit.Values[index]
			}
			cells = append(cells, cell)
		}
	}

	slices.SortFunc(cells, func(a, b variantCell) int { return cmp.Compare(a.offset, b.offset) })

	pos := 0
	for _, cell := range cells {
		if cell.offset > pos {
			t.data.printft("times %d db 0\n", cell.offset-pos)
		}
		if cell.tp == nil {
			t.data.printft("%s %d\n", directive[cell.size], cell.tag)
		} else if err := t.emitData(cell.expr, cell.tp); err != nil {
			return err
		}
		pos = cell.offset + cell.size
	}
	if layout.Size > pos {
		t.data.printft("times %d db 0\n", layout.Size-pos)
	}
	return nil
}

const minRegisterWeight = 8

func classOf(tp analyser.Type) x64context.Class {
	switch t := underlying(tp).(type) {
	case analyser.PrimitiveType:
		switch t.Name {
		case "float", "float32", "float64":
			return x64context.SSE
		case "string":
		default:
			return x64context.Int
		}
	case *analyser.FuncType, analyser.ImplicitEnumType, analyser.PointerType:
		return x64context.Int
	}
	return x64context.Memory
}

func (t *X64Target) compileFuncBody(name, display string, entry, cabi bool, params []*analyser.Symbol, returns []analyser.Type, fallible bool, body *ast.BlockStmt) error {
	t.funcName = display
	t.sites = nil
	t.candidates = nil
	t.loopSyms = map[*ast.ForStmt]*loopState{}
	desc, err := newDesc(t.format, name, name, true, 32, false)
	if err != nil {
		return err
	}
	t.text.printf("\nsection .text%s\n", desc)
	t.text.printf("%s:\n", name)

	if t.trace {
		t.ctx.Reserve(8)
	}

	types := []analyser.Type{}
	for _, sym := range params {
		types = append(types, sym.Type)
	}

	t.funcReturns = slices.Clone(returns)
	t.fallible = fallible
	if fallible {
		t.funcReturns = append(t.funcReturns, analyser.ErrorType{})
	}

	sret := usesSret(t.funcReturns)
	var args []x64context.ArgLoc
	if cabi {
		for _, tp := range append(slices.Clone(types), t.funcReturns...) {
			if isStructType(tp) {
				return fmt.Errorf("x86-64: a function with a C name cannot take or return a struct on Windows yet")
			}
		}
		args = t.assignWin64Args(types, false)
	} else {
		args = assignArgs(types, sret)
	}

	stackSize := t.ctx.Size()

	n := 0
	if t.optimize && !t.trace && !entry && !fallible && !sret && !cabi {
		ps := map[*analyser.Symbol]bool{}
		ok := len(args) == len(params)
		for i, arg := range args {
			if classOf(params[i].Type) != x64context.Int || len(arg.Regs) != 1 {
				ok = false
			} else {
				ps[params[i]] = true
			}
		}
		if ok {
			n = t.framelessPrefix(body, ps)
		}
		if n == len(body.Statements) {
			n = 0
		}
	}
	if n > 0 {
		t.frameless = true
		for i, arg := range args {
			t.ctx.Bind(params[i], arg.Regs[0])
			t.ctx.AllocRegister(arg.Regs[0])
		}
		for _, s := range body.Statements[:n] {
			if err := t.compileStatement(s); err != nil {
				return err
			}
		}
		t.frameless = false
		for i, arg := range args {
			t.ctx.Unbind(params[i])
			t.ctx.FreeRegister(arg.Regs[0])
		}
	}

	if t.ctx.Size() != stackSize {
		return fmt.Errorf("x86-64: frameless prefix used the stack")
	}

	for _, sym := range params {
		t.ctx.Set(sym, sizeOf(sym.Type))
	}

	t.text.printlnt("push rbp")
	t.text.printlnt("mov rbp, rsp")

	if sret {
		t.hidden = slot(t.ctx.Reserve(8), 8)
		t.text.printft("mov %s, rdi\n", t.memText(t.hidden))
	}

	t.funcBody = body
	t.escapes = nil
	t.resultAlias = nil
	if sret && !fallible && !cabi && !entry && len(returns) == 1 {
		if named := t.aliasableResult(body, returns[0]); named != nil {
			t.resultAlias = named
			t.ctx.Alias(named, 0)
		}
	}

	t.collectVariables(body)
	taken := t.nativeRegisters(body)
	if t.optimize {
		weight := map[*analyser.Symbol]int{}
		barred := map[*analyser.Symbol]bool{}
		t.weigh(&ast.BlockStmt{Statements: body.Statements[n:]}, 0, weight, barred)

		for sym, w := range weight {
			if barred[sym] || w < minRegisterWeight {
				continue
			}
			class := classOf(sym.Type)
			if class == x64context.Memory {
				continue
			}
			t.candidates = append(t.candidates, candidate{sym: sym, weight: w, class: class})
		}
		slices.SortFunc(t.candidates, func(a, b candidate) int {
			return cmp.Or(b.weight-a.weight, a.sym.Line-b.sym.Line, a.sym.Col-b.sym.Col)
		})

		ni, nx := 0, 0
		for _, cand := range t.candidates {
			switch cand.class {
			case x64context.Int:
				for ni < len(x64context.SavedOrder) && taken[x64context.SavedOrder[ni].Name()] {
					ni++
				}
				if ni < len(x64context.SavedOrder) {
					t.ctx.Bind(cand.sym, x64context.SavedOrder[ni])
					ni++
				}
			case x64context.SSE:
				for nx < len(x64context.XMMSavedOrder) && taken[x64context.XMMSavedOrder[nx].Name()] {
					nx++
				}
				if nx < len(x64context.XMMSavedOrder) {
					t.ctx.Bind(cand.sym, x64context.XMMSavedOrder[nx])
					nx++
				}
			}
		}
	}
	for _, reg := range x64context.SavedOrder {
		if taken[reg.Name()] {
			t.ctx.MarkSaved(reg)
		}
	}
	t.text.printlnt("sub rsp, .frame\n")
	if t.trace {
		t.text.printft("lea r11, [rel desc_%s]\n", name)
		t.text.printlnt("mov [rbp-8], r11")
	}

	t.savedRegs = nil
	t.savedXmms = nil
	for _, reg := range t.ctx.SavedRegisters() {
		off := t.ctx.Reserve(8)
		t.text.printft("mov %s, %s\n", t.memText(slot(off, 8)), t.ctx.GetRegister(reg, 8))
		t.savedRegs = append(t.savedRegs, savedReg{reg, off})
	}

	if cabi {
		off := t.ctx.Reserve(16)
		t.store(Reg{x64context.DI, 8}, slot(off, 8))
		t.store(Reg{x64context.SI, 8}, slot(off-8, 8))
		t.savedRegs = append(t.savedRegs, savedReg{reg: x64context.DI, offset: off}, savedReg{reg: x64context.SI, offset: off - 8})

		for _, reg := range x64context.XMMWin64SavedOrder {
			off := t.ctx.Reserve(16)
			rStr := t.ctx.GetRegister(reg, 8)
			t.text.printft("movups [rbp-%d], %s\n", off, rStr)
			t.savedXmms = append(t.savedXmms, savedReg{reg: reg, offset: off})
		}
	}

	for i, arg := range args {
		sym := params[i]
		loc := t.local(sym)
		size := sizeOf(sym.Type)
		for j, reg := range arg.Regs {
			if home, ok := loc.(Reg); ok {
				t.loadWord(home.Reg, Reg{reg, home.Size})
			} else {
				wordSize := min(8, size-8*j)
				t.storeWord(loc.(Mem).at(8*j, wordSize), Reg{reg, wordSize})
			}
		}
	}

	for i, arg := range args {
		sym := params[i]
		offset, _ := t.ctx.Get(sym)
		size := sizeOf(sym.Type)
		if home, ok := t.local(sym).(Reg); ok && len(arg.Regs) == 0 && size > 0 {
			t.loadWord(home.Reg, deref(x64context.BP, 16+arg.Stack, size))
			continue
		}
		if len(arg.Regs) == 0 && size > 0 {
			for k := range (size + 7) / 8 {
				reg := t.ctx.AllocFreeRegister()
				if reg == x64context.NoReg {
					return fmt.Errorf("x86-64: no available registers")
				}
				t.loadWord(reg, deref(x64context.BP, 16+arg.Stack+8*k, 8))
				t.storeWord(slot(offset, size).at(8*k, min(8, size-8*k)), Reg{reg, 8})
				t.ctx.FreeRegister(reg)
			}
		}
	}

	t.deferScopes = nil
	t.deferError, t.deferExits = nil, nil
	if fallible && hasFallibleDefer(body) {
		cell := slot(t.ctx.Reserve(8), 8)
		t.store(Imm(0), cell)
		t.deferError = &cell
	}
	l := len(body.Statements)
	t.endsInReturn = l > 0 && isReturn(body.Statements[l-1])
	if t.endsInReturn {
		t.lastReturn = body.Statements[l-1]
	}
	if err := t.compileStatement(&ast.BlockStmt{Statements: body.Statements[n:]}); err != nil {
		return err
	}

	t.text.newLine()
	if fallible && len(t.funcReturns) == 1 && !t.endsInReturn {
		if t.deferError != nil {
			t.text.printft("mov rax, %s\n", t.memText(*t.deferError))
		} else {
			t.text.printlnt("xor eax, eax")
		}
	}
	t.text.println(".return:")

	if entry {
		if fallible {
			reg := "rax"
			if len(returns) > 0 {
				reg = "rdx"
			}

			t.prelude.define("__wisp_error_emit")
			t.text.printft(`test %s, %s
		jz .ok
		push %s
		mov rdi, %s
		call __wisp_error_emit
		pop rax
		mov rax, [rax+16]
	
		.ok:
	`, reg, reg, reg, reg)
		} else if len(returns) == 0 {
			t.text.printlnt("xor eax, eax")
		}
	}

	for _, saved := range t.savedRegs {
		t.text.printft("mov %s, %s\n", t.ctx.GetRegister(saved.reg, 8), t.memText(slot(saved.offset, 8)))
	}
	for _, saved := range t.savedXmms {
		t.text.printft("movups %s, [rbp-%d]\n", t.ctx.GetRegister(saved.reg, 8), saved.offset)
	}

	t.text.printlnt("mov rsp, rbp")
	t.text.printlnt("pop rbp")
	t.text.printlnt("ret")
	t.flushCold()
	t.text.printft(".frame equ %d\n", t.ctx.AlignTo(16))

	if t.trace {
		t.emitDescriptor(name)
	}
	tText, err := textOf(t.format)
	if err != nil {
		return err
	}
	if tText != "" {
		tText = " " + tText
	}
	t.text.printf("section .text%s\n", tText)

	if t.ctx.Pushed() != 0 {
		return fmt.Errorf("x86-64: stack alignment failed")
	}

	t.funcName = ""
	return nil
}

func isReturn(stmt ast.Statement) bool {
	_, ok := stmt.(*ast.ReturnStmt)
	return ok
}

func isYield(stmt ast.Statement) bool {
	_, ok := stmt.(*ast.YieldStmt)
	return ok
}

const descriptorMagic = 0x57495350

func (t *X64Target) emitDescriptor(name string) {
	desc, err := newDesc(t.format, name, "desc_"+name, false, 8, t.pic)
	if err != nil {
		t.fail("%s", err.Error())
		return
	}
	prefix := ".rodata"
	if t.pic && t.format == "elf64" {
		prefix = ".data.rel.ro"
	}
	t.text.printf("section %s%s\n", prefix, desc)
	t.text.printf("desc_%s:\n", name)
	t.text.printft("dq 0x%x\n", descriptorMagic)
	t.text.printft("dq %s\n", name)
	sites := t.sites
	if t.module == module.TestMainPath {
		sites = nil
	}
	t.text.printft("dq %d\n", len(sites))
	for i, site := range sites {
		t.text.printft("dq %s%s - %s, .s%d, %d\n", name, site.label, name, i, len(site.text))
	}
	for i, site := range sites {
		data := bytesToAsm([]byte(site.text))
		if data == "" {
			data = "0"
		}
		t.text.printf(".s%d: db %s\n", i, data)
	}
}

func (t *X64Target) compileFunc(fd *ast.FuncDecl) error {
	if fd.Inline && fd.HasConstParams() {
		return nil
	}

	fdName := fd.Name
	if fd.Receiver != nil {
		fdName = fmt.Sprintf("%s_%s", fd.Receiver.Type.Name, fd.Name)
	}
	if fd.Emit != "" {
		fdName = fd.Emit
	}
	name := t.funcSymbol(t.module, fdName)
	display := t.module + "."
	if fd.CExport != "" {
		name = fd.CExport
		display = fd.CExport
	}

	if fd.Receiver != nil {
		display += fd.Receiver.Type.Name + "."
	}
	title := display + fd.Name
	if fd.Instance != "" {
		title = t.module + "." + fd.Instance
	}
	t.text.printf("global %s\n", name)

	if fd.TagNamed("naked") != nil {
		return t.compileNakedFunc(fd, name)
	}

	return t.compileFuncBody(name, title, t.isEntry && fd.Name == "main", fd.CExport != "" && t.abi == "win64", t.info.VarSymbols[fd], t.info.FuncReturns[fd], fd.Fallible, fd.Body)
}

func (t *X64Target) compileNakedFunc(fd *ast.FuncDecl, name string) error {
	desc, err := newDesc(t.format, name, name, true, 32, false)
	if err != nil {
		return err
	}
	t.text.printf("\nsection .text%s\n", desc)
	t.text.printf("%s:\n", name)

	for _, stmt := range fd.Body.Statements {
		if native, ok := stmt.(*ast.NativeStmt); ok {
			if err := t.compileNativeStmt(native); err != nil {
				return err
			}
		}
	}

	tText, err := textOf(t.format)
	if err != nil {
		return err
	}
	if tText != "" {
		tText = " " + tText
	}
	t.text.printf("section .text%s\n", tText)
	return nil
}

func (t *X64Target) synthetic(name string, tp analyser.Type, at ast.Node, order int) *analyser.Symbol {
	line, col := at.Position()
	return &analyser.Symbol{Name: name, Kind: analyser.VAR, Type: tp, Line: line, Col: col + order}
}

func (t *X64Target) weigh(root ast.Node, depth int, weight map[*analyser.Symbol]int, barred map[*analyser.Symbol]bool) {
	ast.Inspect(root, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.ForStmt:
			t.weigh(n.Body, depth+1, weight, barred)
			t.weigh(n.Start, depth, weight, barred)
			t.weigh(n.End, depth+1, weight, barred)
			t.weigh(n.Step, depth+1, weight, barred)
			t.weigh(n.Range, depth, weight, barred)
			vs := t.info.VarSymbols[n]
			if n.Var != "" {
				weight[vs[0]] += 2 << (3 * min(depth+1, 8))
			}
			if n.Var2 != "" {
				weight[vs[1]] += 2 << (3 * min(depth+1, 8))
			}
			if n.Range != nil {
				intTp := analyser.PrimitiveType{Name: "int"}
				st := &loopState{
					i: t.synthetic("__wisp_for_i", intTp, n, 2),
				}
				t.loopSyms[n] = st
				b := 1 << (3 * min(depth+1, 8))
				weight[st.i] += 3 * b
				tp := t.info.Types[n.Range]
				if _, ok := tp.(analyser.ArrayType); !ok {
					st.n = t.synthetic("__wisp_for_n", intTp, n, 1)
					weight[st.n] += b
				}
				if n.Var2 != "" {
					st.p = t.synthetic("__wisp_for_p", intTp, n, 0)
					weight[st.p] += b
				}
			} else if n.Start == nil {
				st := &loopState{count: t.synthetic("__wisp_for_count", t.info.Types[n.End], n, 0)}
				t.loopSyms[n] = st
				weight[st.count] += 2 << (3 * min(depth+1, 8))
			}
			return false
		case *ast.LoopStmt:
			t.weigh(n.Body, depth+1, weight, barred)
			if n.Condition != nil {
				t.weigh(n.Condition, depth+1, weight, barred)
			}
			if n.UntilCondition != nil {
				t.weigh(n.UntilCondition, depth+1, weight, barred)
			}
			return false
		case *ast.IdentLiteral:
			sym := t.info.Idents[n]
			if sym != nil && !sym.Global && (sym.Kind == analyser.VAR || sym.Kind == analyser.PARAM) {
				weight[sym] += 1 << (3 * min(depth, 8))
			}
			return false
		case *ast.UnaryExpr:
			if ident, ok := n.Value.(*ast.IdentLiteral); ok && n.Operator == "&" {
				barred[t.info.Idents[ident]] = true
			}
			return true
		case *ast.CallExpr:
			if call, ok := t.info.Inlines[n]; ok {
				t.weigh(call.Body, depth, weight, barred)
			}
			if mc, ok := t.info.MethodCalls[n]; ok && mc.PointerReceiver && !mc.ObjectIsPointer {
				if ident, ok := mc.Receiver.(*ast.IdentLiteral); ok {
					barred[t.info.Idents[ident]] = true
				}
			}
			return true
		case *ast.NativeStmt:
			if info, ok := t.info.Natives[n]; ok && t.nativeActive(n) {
				for _, sym := range info.Vars {
					barred[sym] = true
				}
			}
			return false
		case *ast.FuncLiteral:
			return false
		}
		return true
	})
}

func (t *X64Target) collectVariables(stmt ast.Statement) {
	switch s := stmt.(type) {
	case *ast.BlockStmt:
		for _, stmt := range s.Statements {
			t.collectVariables(stmt)
		}
	case *ast.VarStmt:
		for i := range s.Vars {
			t.ctx.Set(t.info.VarSymbols[s][i], sizeOf(t.info.VarTypes[s][i]))
		}
	case *ast.IfStmt:
		t.collectVariables(s.Then)
		if s.Else != nil {
			t.collectVariables(s.Else)
		}
	case *ast.ForStmt:
		if s.Var != "" {
			t.ctx.Set(t.info.VarSymbols[s][0], sizeOf(t.info.VarTypes[s][0]))
		}
		if s.Var2 != "" {
			t.ctx.Set(t.info.VarSymbols[s][1], sizeOf(t.info.VarTypes[s][1]))
		}
		t.collectVariables(s.Body)
	case *ast.LoopStmt:
		t.collectVariables(s.Body)
	case *ast.DeferStmt:
		t.collectVariables(s.Body)
	}
}
