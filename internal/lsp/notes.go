package lsp

import (
	"fmt"
	"regexp"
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

var noteDeclHead = regexp.MustCompile(`^(public |internal |private )?(struct|note|enum)\b`)
var noteKeywords = map[string]bool{"public": true, "internal": true, "private": true, "struct": true, "note": true, "enum": true}

func insideMemberBody(lines []string, line int) bool {
	if line < len(lines) {
		if current := lines[line]; current != "" && current[0] != ' ' && current[0] != '\t' {
			return noteDeclHead.MatchString(current) && strings.Contains(current, "{")
		}
	}
	for i := min(line, len(lines)) - 1; i >= 0; i-- {
		l := lines[i]
		if l == "" || l[0] == ' ' || l[0] == '\t' {
			continue
		}
		if l[0] == '}' {
			return false
		}
		return noteDeclHead.MatchString(l)
	}
	return false
}

func noteBracket(prefix string) (int, bool) {
	depth := 0
	for i := len(prefix) - 1; i >= 0; i-- {
		switch prefix[i] {
		case ']':
			depth++
		case '[':
			if depth == 0 {
				return i, true
			}
			depth--
		}
	}
	return 0, false
}

func followsMember(head string) bool {
	trimmed := strings.TrimRight(head, " \t")
	if strings.TrimSpace(trimmed) == "" {
		return false
	}
	last := trimmed[len(trimmed)-1]
	if last != '}' && !isIdentByte(last) {
		return false
	}
	end := len(trimmed)
	start := end
	for start > 0 && isIdentByte(trimmed[start-1]) {
		start--
	}
	return !noteKeywords[trimmed[start:end]]
}

func noteItems(path string, pos protocol.Position) ([]protocol.CompletionItem, bool) {
	lines, ok := bufferLines(path)
	if !ok || int(pos.Line) >= len(lines) {
		return nil, false
	}
	prefix := linePrefix(path, int(pos.Line), int(pos.Character))
	open, ok := noteBracket(prefix)
	if !ok || !followsMember(prefix[:open]) || !insideMemberBody(lines, int(pos.Line)) {
		return nil, false
	}

	segment := prefix[open+1:]
	if i := strings.LastIndex(segment, ";"); i >= 0 {
		segment = segment[i+1:]
	}

	candidates := infoCandidates(path, pos)
	if len(candidates) == 0 {
		return []protocol.CompletionItem{}, true
	}
	info := candidates[0]
	line, col := int(pos.Line)+1, int(pos.Character)+1

	colon := strings.Index(segment, ":")
	if colon < 0 {
		items := []protocol.CompletionItem{}
		scope := scopeAt(info, line, col)
		for _, sym := range scope.Visible() {
			if sym.Kind != analyser.MODULE {
				continue
			}
			mt, isModule := sym.Type.(*analyser.ModuleType)
			if !isModule {
				continue
			}
			_, st, found := analyser.ModuleNote(mt)
			if !found {
				continue
			}
			it := item(sym.Name, protocol.CompletionItemKindModule, "note "+shortNoteName(st.Name))
			text := sym.Name + ": "
			it.InsertText = &text
			items = append(items, it)
		}
		return items, true
	}

	key := strings.TrimSpace(segment[:colon])
	_, st := noteStruct(info, line, col, key)
	if st == nil {
		return []protocol.CompletionItem{}, true
	}

	parts := strings.Split(segment[colon+1:], ",")
	current := parts[len(parts)-1]
	if strings.Contains(current, "=") {
		return []protocol.CompletionItem{}, true
	}
	used := map[string]bool{}
	for _, part := range parts[:len(parts)-1] {
		name, _, _ := strings.Cut(part, "=")
		used[strings.TrimSpace(name)] = true
	}

	items := []protocol.CompletionItem{}
	for _, name := range st.Order {
		if used[name] {
			continue
		}
		tp := st.Fields[name]
		it := item(name, protocol.CompletionItemKindField, analyser.TypeText(tp))
		if doc := st.FieldDocs[name]; doc != "" {
			it.Documentation = protocol.MarkupContent{Kind: protocol.MarkupKindMarkdown, Value: doc}
		}
		if analyser.TypeText(tp) != "bool" {
			text := name + " = "
			it.InsertText = &text
		}
		items = append(items, it)
	}
	return items, true
}

func declNotes(d ast.Declaration) []ast.Note {
	var out []ast.Note
	switch decl := d.(type) {
	case *ast.StructDecl:
		for _, m := range decl.Members {
			out = append(out, m.Notes...)
		}
	case *ast.TypeDecl:
		for _, m := range decl.Members {
			out = append(out, m.Notes...)
			for _, f := range m.Fields {
				out = append(out, f.Notes...)
			}
		}
	}
	return out
}

func noteReferences(pa *projectAnalysis, m *moduleAnalysis, d ast.Declaration, target protocol.Location, add func(line, col, length int)) {
	for _, n := range declNotes(d) {
		sym, st := noteStruct(m.info, n.Line, n.Col, n.Key)
		if st == nil {
			continue
		}
		if loc := symbolLocation(sym); loc != nil && sameStart(*loc, target) {
			add(n.Line, n.Col, len(n.Key))
		}
		for _, item := range n.Items {
			if item.Field == "" {
				continue
			}
			if defs := pa.structField(st, item.Field); len(defs) > 0 && sameStart(defs[0], target) {
				add(item.Line, item.Col, len(item.Field))
			}
		}
	}
}
