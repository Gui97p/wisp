package x64

import (
	"fmt"
	"strings"

	"github.com/Gui97p/wisp/internal/analyser"
	"github.com/Gui97p/wisp/internal/ast"
	"github.com/Gui97p/wisp/internal/target"
	x64context "github.com/Gui97p/wisp/internal/target/x64/context"
)

func (t *X64Target) useChars() string {
	label, ok := t.createData("__wisp_chars", [0]struct{}{})
	if !ok {
		t.rodata.printf("%s db ", label)
		for i := range 255 {
			t.rodata.printf("%d, ", i)
		}
		t.rodata.printf("%d\n", 255)
	}
	return label
}

func (t *X64Target) useErreq() string {
	if !t.postlude.define("erreq") {
		return "__wisp_erreq"
	}
	t.postlude.print(`__wisp_erreq:
	xor eax, eax
	test rdi, rdi
	jz .done
	cmp [rdi+16], rcx
	jne .done
	cmp [rdi+8], rdx
	jne .done
	mov rdi, [rdi]
	mov rcx, rdx
	xor eax, eax
	repe cmpsb
	sete al
.done:
	ret
`)
	return "__wisp_erreq"
}

func (t *X64Target) useDyn() string {
	if !t.postlude.define("dyn") {
		return "__wisp_dyn"
	}
	t.postlude.print(`__wisp_dyn:
	xor eax, eax
	cmp rdi, 4096
	jb .done
	mov rcx, [rdi+8]
	test rcx, rcx
	jz .done
	mov rdx, [rcx]
	add rcx, 8
.loop:
	test rdx, rdx
	jz .done
	cmp [rcx], rsi
	je .found
	add rcx, 16
	dec rdx
	jmp .loop
.found:
	mov rax, [rcx+8]
.done:
	ret
`)
	return "__wisp_dyn"
}

func (t *X64Target) useStreq() string {
	if !t.postlude.define("streq") {
		return "__wisp_streq"
	}
	t.postlude.print(`__wisp_streq:
	xor eax, eax
	cmp rsi, rcx
	jne .done
	mov rcx, rsi
	mov rsi, rdi
	mov rdi, rdx
	cld
	repe cmpsb
	sete al
.done:
	ret
`)
	return "__wisp_streq"
}

func (t *X64Target) useStrfind() string {
	if !t.postlude.define("strfind") {
		return "__wisp_strfind"
	}
	t.postlude.print(`__wisp_strfind:
	mov r8, rdi
	mov r9, rsi
    mov r10, rdx
    mov r11, rcx
    sub r11, r9
    jb .no
    inc r11
.loop:
    mov rdi, r8
    mov rsi, r10
    mov rcx, r9
	cld
    xor eax, eax
    repe cmpsb
    je .yes
    inc r10
    dec r11
    jnz .loop
.no:
    xor eax, eax
    ret
.yes:
    mov eax, 1
    ret
`)
	return "__wisp_strfind"
}

func (t *X64Target) useStrinstrings() string {
	if !t.postlude.define("strinstrings") {
		return "__wisp_in_strings"
	}
	t.postlude.print(`__wisp_in_strings:
    mov r8, rdi
    mov r9, rsi
    mov r10, rcx
.loop:
    test r10, r10
    jz .no
    cmp [rdx+8], r9
    jne .next
    mov rdi, r8
    mov rsi, [rdx]
    mov rcx, r9
    xor eax, eax
    repe cmpsb
    je .yes
.next:
    add rdx, 16
    dec r10
    jmp .loop
.no:
    xor eax, eax
    ret
.yes:
    mov eax, 1
    ret
`)
	return "__wisp_in_strings"
}

func (t *X64Target) useStrcmp() string {
	if !t.postlude.define("strcmp") {
		return "__wisp_strcmp"
	}
	t.postlude.print(`__wisp_strcmp:
	mov r8, rsi
	mov r9, rcx

	cmp r8, r9
	cmovb rcx, r8

	mov rsi, rdi
	mov rdi, rdx

	cld
	xor eax, eax
	repe cmpsb
	jne .diff

	cmp r8, r9
	je .equal
	jb .less

	mov rax, 1
	ret

.less:
	mov rax, -1
	ret

.diff:
	movzx eax, byte [rsi-1]
	movzx edx, byte [rdi-1]
	sub rax, rdx
	ret

.equal:
	xor eax, eax
	ret
`)
	return "__wisp_strcmp"
}

func (t *X64Target) compileBuiltin(name string, expr *ast.CallExpr) ([]Operand, error) {
	switch name {
	case "emit":
		return t.compileEmitBuiltin(expr)
	case "len":
		return t.compileLenBuiltin(expr)
	case "panic":
		return t.compilePanicBuiltin(expr)
	case "sizeof":
		tp := t.info.SizeOf[expr]
		return []Operand{Imm(sizeOf(tp))}, nil
	case "typeName":
		text, ok := t.info.TypeNames[expr]
		if !ok {
			return nil, fmt.Errorf("x86-64: typeName without a value")
		}
		operand, err := t.resolveStringLiteral(text)
		if err != nil {
			return nil, err
		}
		return []Operand{operand}, nil
	case "alignof", "offsetof", "memberCount":
		value, ok := t.info.LayoutValues[expr]
		if !ok {
			return nil, fmt.Errorf("x86-64: %s without a value", name)
		}
		return []Operand{Imm(value)}, nil
	case "staticAssert":
		return nil, nil
	default:
		return nil, fmt.Errorf("x86-64: builtin %s not supported", name)
	}
}

func (t *X64Target) compileEmitBuiltin(expr *ast.CallExpr) ([]Operand, error) {
	mod, err := target.Lookup(t.target)
	if err != nil {
		return nil, err
	}
	if mod.RuntimeSource == "" {
		return nil, fmt.Errorf("x86-64: target %s does not provide emit", mod.Name)
	}

	if len(expr.Args) != 1 {
		return nil, fmt.Errorf("x86-64: emit only accepts 1 parameter")
	}

	_, err = t.compileCall("__wisp_emit", true, expr.Args, nil, false, false)
	return nil, err
}

func (t *X64Target) compileLenBuiltin(expr *ast.CallExpr) ([]Operand, error) {
	var op Operand
	var err error

	switch arg := t.info.Types[expr.Args[0]].(type) {
	case analyser.ArrayType:
		op = Imm(arg.Size)
	case analyser.PrimitiveType:
		if arg.Name != "string" {
			return nil, fmt.Errorf("x86-64: cannot get length of %s", arg)
		}
		op, err = t.compileExpr(expr.Args[0])
		if err != nil {
			return nil, err
		}

		op = t.field(op, 1)
	case analyser.SpanType:
		op, err = t.compileExpr(expr.Args[0])
		if err != nil {
			return nil, err
		}

		op = t.field(op, 1)
	default:
		return nil, fmt.Errorf("x86-64: cannot get length of %s", arg)
	}

	return []Operand{op}, nil
}

func (t *X64Target) compilePanicBuiltin(expr *ast.CallExpr) ([]Operand, error) {
	mod, err := target.Lookup(t.target)
	if err != nil {
		return nil, err
	}
	if mod.RuntimeSource == "" {
		return nil, fmt.Errorf("x86-64: target %s does not provide panic", mod.Name)
	}

	if len(expr.Args) != 1 {
		return nil, fmt.Errorf("x86-64: panic only accepts 1 parameter")
	}

	block := strings.TrimPrefix(t.where(""), "\n") + "\n"
	l, ok := t.createData("str", block)
	if !ok {
		t.rodata.printf("%s db %s\n", l, bytesToAsm(append([]byte(block), 0)))
	}

	t.prelude.define("__wisp_panic_at")
	op, err := t.compileExpr(expr.Args[0])
	if err != nil {
		return nil, err
	}

	switch o := op.(type) {
	case Wide:
		t.loadWord(x64context.DI, o.Words[0])
		t.loadWord(x64context.SI, o.Words[1])
	case Mem:
		t.loadWord(x64context.DI, o.at(0, 8))
		t.loadWord(x64context.SI, o.at(8, 8))
	}
	t.freeOp(op)

	t.loadWord(x64context.DX, Addr{Of: label(l, 8)})
	t.loadWord(x64context.CX, Imm(len(block)))

	t.text.printlnt("call __wisp_panic_at")

	return nil, nil
}
