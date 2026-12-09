package lsp

import (
	_ "embed"
	"encoding/json"
	"sort"
	"strings"
	"sync"

	protocol "github.com/tliron/glsp/protocol_3_16"
)

//go:embed snippets.json
var snippetsJSON []byte

var snippetItems = sync.OnceValue(func() []protocol.CompletionItem {
	var raw map[string]struct {
		Prefix      string   `json:"prefix"`
		Body        []string `json:"body"`
		Description string   `json:"description"`
	}
	if json.Unmarshal(snippetsJSON, &raw) != nil {
		return nil
	}
	names := make([]string, 0, len(raw))
	for name := range raw {
		names = append(names, name)
	}
	sort.Strings(names)

	format := protocol.InsertTextFormatSnippet
	kind := protocol.CompletionItemKindSnippet
	var items []protocol.CompletionItem
	for _, name := range names {
		sn := raw[name]
		text := strings.Join(sn.Body, "\n")
		doc := sn.Description
		items = append(items, protocol.CompletionItem{
			Label:            sn.Prefix,
			Kind:             &kind,
			Detail:           &doc,
			InsertText:       &text,
			InsertTextFormat: &format,
			SortText:         ptr("z" + sn.Prefix),
		})
	}
	return items
})

func withSnippets(path string, pos protocol.Position, items []protocol.CompletionItem) []protocol.CompletionItem {
	statement := false
	for _, it := range items {
		if it.Label == "let" || it.Label == "func" {
			statement = true
			break
		}
	}
	if !statement {
		return items
	}
	before := textBefore(path, int(pos.Line), int(pos.Character))
	if insideLiteralOrComment(before) {
		return items
	}
	word := typedWord(linePrefix(path, int(pos.Line), int(pos.Character)))
	if strings.HasSuffix(strings.TrimSuffix(before, word), ".") {
		return items
	}
	return append(items, snippetItems()...)
}
