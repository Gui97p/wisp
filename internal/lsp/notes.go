package lsp

import (
	"fmt"
	"strings"

	"github.com/Gui97p/wisp/internal/analyser"
	"github.com/Gui97p/wisp/internal/ast"
	protocol "github.com/tliron/glsp/protocol_3_16"
)

type noteHit struct {
	note ast.Note
	item *ast.NoteItem
}

func within(line, col, startLine, startCol, endLine, endCol int) bool {
	if endLine == 0 && endCol == 0 {
		endLine, endCol = startLine, startCol
	}
	if line < startLine || (line == startLine && col < startCol) {
		return false
	}
	return line < endLine || (line == endLine && col <= endCol)
}

func noteAt(program *ast.Program, line, col int) (noteHit, bool) {
	for _, d := range program.Declarations {
		switch decl := d.(type) {
		case *ast.StructDecl:
			for _, m := range decl.Members {
				if hit, ok := notesHit(m.Notes, line, col); ok {
					return hit, true
				}
			}
		case *ast.TypeDecl:
			for _, m := range decl.Members {
				if hit, ok := notesHit(m.Notes, line, col); ok {
					return hit, true
				}
				for _, f := range m.Fields {
					if hit, ok := notesHit(f.Notes, line, col); ok {
						return hit, true
					}
				}
			}
		}
	}
	return noteHit{}, false
}

func notesHit(notes []ast.Note, line, col int) (noteHit, bool) {
	for _, n := range notes {
		if within(line, col, n.Line, n.Col, n.EndLine, n.EndCol) {
			return noteHit{note: n}, true
		}
		for i := range n.Items {
			item := &n.Items[i]
			if item.Field == "" {
				continue
			}
			if within(line, col, item.Line, item.Col, item.Line, item.Col+len(item.Field)-1) {
				return noteHit{note: n, item: item}, true
			}
		}
	}
	return noteHit{}, false
}

func noteStruct(info *analyser.Info, line, col int, key string) (*analyser.Symbol, *analyser.StructType) {
	sym, ok := scopeFor(info, line, col).Resolve(key)
	if !ok || sym.Kind != analyser.MODULE {
		return nil, nil
	}
	mt, ok := sym.Type.(*analyser.ModuleType)
	if !ok {
		return nil, nil
	}
	noteSym, st, found := analyser.ModuleNote(mt)
	if !found {
		return nil, nil
	}
	return noteSym, st
}

func noteDefinition(pa *projectAnalysis, m *moduleAnalysis, own *ast.Program, line, col int) []protocol.Location {
	hit, ok := noteAt(own, line, col)
	if !ok {
		return nil
	}
	sym, st := noteStruct(m.info, line, col, hit.note.Key)
	if st == nil {
		return nil
	}
	if hit.item == nil {
		if loc := symbolLocation(sym); loc != nil {
			return []protocol.Location{*loc}
		}
		return nil
	}
	return pa.structField(st, hit.item.Field)
}

func noteHover(path string, line, col int) *protocol.Hover {
	program, info := analyseEntry(path)
	if program == nil || info == nil {
		return nil
	}
	local := declarationsOf(program, declarationFiles(path), path)
	hit, ok := noteAt(local, line, col)
	if !ok {
		return nil
	}
	_, st := noteStruct(info, line, col, hit.note.Key)
	if st == nil {
		return nil
	}
	if hit.item != nil {
		tp, found := st.Fields[hit.item.Field]
		if !found {
			return nil
		}
		return markdownHover(renderDoc(fmt.Sprintf("%s %s", analyser.TypeText(tp), hit.item.Field), st.FieldDocs[hit.item.Field]), wordRange(fileBuffer[path], line, col))
	}
	var b strings.Builder
	fmt.Fprintf(&b, "note %s.%s {\n", hit.note.Key, shortNoteName(st.Name))
	for _, name := range st.Order {
		fmt.Fprintf(&b, "\t%s %s;\n", analyser.TypeText(st.Fields[name]), name)
	}
	b.WriteString("}")
	return markdownHover(renderDoc(b.String(), "A note: data for a library, written after a member as `["+hit.note.Key+": ...]`."), wordRange(fileBuffer[path], line, col))
}

func shortNoteName(name string) string {
	if i := strings.LastIndex(name, "."); i >= 0 {
		return name[i+1:]
	}
	return name
}
