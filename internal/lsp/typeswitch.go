package lsp

import (
	"regexp"
	"strings"

	protocol "github.com/tliron/glsp/protocol_3_16"
)

var typeCaseTyping = regexp.MustCompile(`^\s*(?:[A-Za-z0-9_.*]+\s*,\s*)*[A-Za-z0-9_]*$`)

var switchTypeHeader = regexp.MustCompile(`\bmatch\s+type\b[^{}]*$`)

func insideTypeSwitch(text string) bool {
	depth := 0
	for i := len(text) - 1; i >= 0; i-- {
		switch text[i] {
		case '}':
			depth++
		case '{':
			if depth == 0 {
				start := strings.LastIndex(text[:i], "\n") + 1
				return switchTypeHeader.MatchString(text[start:i])
			}
			depth--
		}
	}
	return false
}

func typeGroupItems() []protocol.CompletionItem {
	return []protocol.CompletionItem{
		item("signed", protocol.CompletionItemKindClass, "group: every signed integer, v is an int"),
		item("unsigned", protocol.CompletionItemKindClass, "group: every unsigned integer, v is a uint"),
		item("enum", protocol.CompletionItemKindClass, "group: every enum without data, v has name()"),
		item("record", protocol.CompletionItemKindClass, "group: every struct, its fields are walked with fields(T)"),
		item("union", protocol.CompletionItemKindClass, "group: every enum with data, its variants are walked with variants(T)"),
	}
}

var staticForSubject = regexp.MustCompile(`\bstatic\s+for\s+\w+\s+in\s+\w*$`)

func staticForItems() []protocol.CompletionItem {
	return []protocol.CompletionItem{
		item("fields", protocol.CompletionItemKindFunction, "fields(T): the fields of a struct, known at compile time; a field has name, type, index, offset, size and note(...)"),
		item("variants", protocol.CompletionItemKindFunction, "variants(T): the variants of an enum, known at compile time; a variant has name, index, tag, Payload and note(...)"),
	}
}
