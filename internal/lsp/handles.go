package lsp

import (
	"regexp"
	"strings"

	protocol "github.com/tliron/glsp/protocol_3_16"
)

var staticForHeader = regexp.MustCompile(`\bstatic\s+for\s+(\w+)\s+in\s+(fields|variants)\s*\(`)

type handleMember struct {
	name, detail string
}

var fieldMembers = []handleMember{
	{"name", "string: the name of the field"},
	{"type", "the type of the field"},
	{"index", "int: the position of the field in the struct"},
	{"offset", "int: the offset of the field in bytes"},
	{"size", "int: the size of the field in bytes"},
	{"note", "note(Rule): the note of that type written on the field, constant; a field without one gives the zero value"},
}

var variantMembers = []handleMember{
	{"name", "string: the name of the variant"},
	{"index", "int: the position of the variant in the enum"},
	{"tag", "int: the number that stands for the variant"},
	{"Payload", "type: the payload of the variant, a struct you can walk with fields"},
	{"note", "note(Rule): the note of that type written on the variant, constant; a variant without one gives the zero value"},
}

func staticForKind(text, name string) (string, bool) {
	kind, found := "", false
	for _, m := range staticForHeader.FindAllStringSubmatchIndex(text, -1) {
		if text[m[2]:m[3]] != name {
			continue
		}
		open := strings.Index(text[m[1]:], "{")
		if open < 0 {
			continue
		}
		depth := 0
		inside := true
		for _, c := range text[m[1]+open:] {
			if c == '{' {
				depth++
			} else if c == '}' {
				depth--
				if depth == 0 {
					inside = false
					break
				}
			}
		}
		if inside {
			kind, found = text[m[4]:m[5]], true
		}
	}
	return kind, found
}

func handleMembers(kind string) []handleMember {
	if kind == "variants" {
		return variantMembers
	}
	return fieldMembers
}

func handleItems(kind string) []protocol.CompletionItem {
	var items []protocol.CompletionItem
	for _, m := range handleMembers(kind) {
		items = append(items, item(m.name, protocol.CompletionItemKindProperty, m.detail))
	}
	return items
}

func handleHover(path string, pos protocol.Position) *protocol.Hover {
	lines := splitLines(fileBuffer[path])
	if int(pos.Line) >= len(lines) {
		return nil
	}
	text := lines[pos.Line]
	start, end := int(pos.Character), int(pos.Character)
	for start > 0 && start <= len(text) && isIdentByte(text[start-1]) {
		start--
	}
	for end < len(text) && isIdentByte(text[end]) {
		end++
	}
	if start >= end || start > len(text) {
		return nil
	}
	word := text[start:end]
	before := textBefore(path, int(pos.Line), start)
	rng := &protocol.Range{Start: protocol.Position{Line: pos.Line, Character: protocol.UInteger(start)}, End: protocol.Position{Line: pos.Line, Character: protocol.UInteger(end)}}

	if start > 0 && text[start-1] == '.' {
		receiver := start - 1
		from := receiver
		for from > 0 && isIdentByte(text[from-1]) {
			from--
		}
		if kind, found := staticForKind(before, text[from:receiver]); found {
			for _, m := range handleMembers(kind) {
				if m.name == word {
					return markdownHover("```wisp\n"+word+"\n```\n"+m.detail, rng)
				}
			}
		}
		return nil
	}

	kind, found := staticForKind(before, word)
	if !found {
		return nil
	}
	what, list := "field", "name, type, index, offset, size and note(...)"
	if kind == "variants" {
		what, list = "variant", "name, index, tag, Payload and note(...)"
	}
	return markdownHover("```wisp\nstatic for "+word+" in "+kind+"(T)\n```\nOne "+what+" at a time, known at compile time. It has "+list+". The loop is unrolled: each copy of the body has the "+what+" fixed, and `v.("+word+")` reaches it in a value.", rng)
}
