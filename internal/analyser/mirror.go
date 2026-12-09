package analyser

import (
	"fmt"

	"github.com/Gui97p/wisp/internal/ast"
)

type mirrorKey interface {
	ast.Node
	comparable
}

func MirrorTemplates(program *ast.Program, info *Info) {
	var originals []ast.Node
	known := map[ast.Node]bool{}
	for _, decl := range program.Declarations {
		fd, isFunc := decl.(*ast.FuncDecl)
		if !isFunc || fd.Instance != "" || !isTemplate(fd) {
			continue
		}
		ast.Inspect(fd, func(n ast.Node) bool {
			originals = append(originals, n)
			known[n] = true
			return true
		})
	}
	if len(originals) == 0 {
		return
	}

	mirrorMap(info.Idents, originals, known)
	mirrorMap(info.Types, originals, known)
	mirrorMap(info.Members, originals, known)
	mirrorMap(info.CallReturns, originals, known)
	mirrorMap(info.MethodCalls, originals, known)
	mirrorMap(info.VarTypes, originals, known)
	mirrorMap(info.VarSymbols, originals, known)
	mirrorMap(info.Variants, originals, known)
	mirrorMap(info.ConstValues, originals, known)
	mirrorMap(info.EnumValues, originals, known)
	mirrorMap(info.TypeCases, originals, known)
	mirrorMap(info.SizeOf, originals, known)
}

func isTemplate(fd *ast.FuncDecl) bool {
	if len(fd.TypeParams) > 0 {
		return true
	}
	return fd.Receiver != nil && len(fd.Receiver.Type.Args) > 0
}

func mirrorMap[K mirrorKey, V any](m map[K]V, originals []ast.Node, known map[ast.Node]bool) {
	if len(m) == 0 {
		return
	}
	index := map[string]K{}
	for key := range m {
		if known[key] {
			continue
		}
		name := mirrorName(key)
		if _, taken := index[name]; !taken {
			index[name] = key
		}
	}
	if len(index) == 0 {
		return
	}
	for _, node := range originals {
		key, isKey := node.(K)
		if !isKey {
			continue
		}
		if _, has := m[key]; has {
			continue
		}
		if copied, found := index[mirrorName(key)]; found {
			m[key] = m[copied]
		}
	}
}

func mirrorName(n ast.Node) string {
	line, col := n.Position()
	endLine, endCol := n.EndPosition()
	return fmt.Sprintf("%T:%d:%d:%d:%d", n, line, col, endLine, endCol)
}
