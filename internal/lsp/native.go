package lsp

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/Gui97p/wisp/internal/analyser"
	"github.com/Gui97p/wisp/internal/ast"
	protocol "github.com/tliron/glsp/protocol_3_16"
)

func nativeStructOf(tp analyser.Type) *analyser.StructType {
	switch v := tp.(type) {
	case *analyser.StructType:
		return v
	case analyser.NamedType:
		return nativeStructOf(v.Underlying)
	}
	return nil
}

func positionRange(at ast.Position) *protocol.Range {
	return &protocol.Range{
		Start: protocol.Position{Line: protocol.UInteger(at.Line - 1), Character: protocol.UInteger(at.Col - 1)},
		End:   protocol.Position{Line: protocol.UInteger(at.EndLine - 1), Character: protocol.UInteger(at.EndCol)},
	}
}

func positionHas(at ast.Position, line, col int) bool {
	if at.Line == 0 || line < at.Line || line > at.EndLine {
		return false
	}
	if line == at.Line && col < at.Col {
		return false
	}
	return !(line == at.EndLine && col > at.EndCol)
}

func refHelp(ref analyser.NativeRef) string {
	switch ref.Kind {
	case analyser.RefVariable:
		name := ref.Sym.Name
		if len(ref.Path) > 0 {
			name += "." + strings.Join(ref.Path, ".")
		}
		tp := ""
		if ref.Type != nil {
			tp = ref.Type.String()
		}
		return fmt.Sprintf("```wisp\n%s %s\n```\nA Wisp variable. A native block that names it reads and writes it in memory.", tp, name)
	case analyser.RefFunction:
		sig := ""
		if ref.Sym.Type != nil {
			sig = ref.Sym.Type.String()
		}
		if !strings.HasPrefix(sig, ref.Sym.Name) {
			sig = ref.Sym.Name + sig
		}
		return fmt.Sprintf("```wisp\nfunc %s\n```\nThe address of the function. The block follows its calling convention.", sig)
	}
	return ""
}

func nativeHover(info *analyser.Info, file string, line, col int) *protocol.Hover {
	for stmt, native := range info.Natives {
		if !sameFile(native.File, file) {
			continue
		}
		for i, instr := range stmt.Instrs {
			if !positionHas(instr.At, line, col) {
				continue
			}
			for j, op := range instr.Operands {
				if i >= len(native.Instrs) || j >= len(native.Instrs[i].Operands) {
					continue
				}
				info := native.Instrs[i].Operands[j]
				if info.Mem {
					for k, term := range op.Terms {
						if positionHas(term.At, line, col) && k < len(info.Terms) {
							return markdownHover(refHelp(info.Terms[k].Ref), positionRange(term.At))
						}
					}
					continue
				}
				if positionHas(op.At, line, col) {
					if text := refHelp(info.Ref); text != "" {
						return markdownHover(text, positionRange(op.At))
					}
				}
			}
		}
	}
	return nil
}

type nativeSite struct {
	line, col int
	sym       *analyser.Symbol
}

func nativeSites(info *analyser.Info, file string) []nativeSite {
	var sites []nativeSite
	add := func(ref analyser.NativeRef, path []string, at ast.Position, addr bool) {
		if ref.Sym == nil || (ref.Kind != analyser.RefVariable && ref.Kind != analyser.RefFunction) {
			return
		}
		col := at.Col
		if addr {
			col++
		}
		if ref.Kind == analyser.RefFunction && len(path) > 1 {
			col += len(strings.Join(path[:len(path)-1], ".")) + 1
		}
		sites = append(sites, nativeSite{at.Line, col, ref.Sym})
	}
	for stmt, native := range info.Natives {
		if !sameFile(native.File, file) {
			continue
		}
		for i, instr := range stmt.Instrs {
			if i >= len(native.Instrs) {
				break
			}
			for j, op := range instr.Operands {
				if j >= len(native.Instrs[i].Operands) {
					break
				}
				resolved := native.Instrs[i].Operands[j]
				if resolved.Mem {
					for k, term := range op.Terms {
						if k < len(resolved.Terms) {
							add(resolved.Terms[k].Ref, term.Path, term.At, false)
						}
					}
					continue
				}
				add(resolved.Ref, op.Path, op.At, resolved.Addr)
			}
		}
	}
	return sites
}

func nativeSymbolAt(info *analyser.Info, file string, line, col int) *analyser.Symbol {
	for _, s := range nativeSites(info, file) {
		if s.line == line && col >= s.col && col < s.col+len(s.sym.Name) {
			return s.sym
		}
	}
	return nil
}

func sameFile(a, b string) bool {
	return a == "" || b == "" || filepath.Clean(a) == filepath.Clean(b)
}
