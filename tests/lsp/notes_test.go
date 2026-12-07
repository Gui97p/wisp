package lsp

import (
	"slices"
	"strings"
	"testing"
)

const tagsFile = "#standalone\npublic note Rule {\n\tstring name;\n\tbool skip;\n\tint order;\n}\n"

func TestNotesInLSP(t *testing.T) {
	c := start(t)

	keys := c.openAs("main.wsp", map[string]string{"tags.wsp": tagsFile, "main.wsp": "import \"tags\";\nstruct S {\n\tint a [¦];\n}\nfunc main() {}\n"}).completion()
	if !slices.Contains(keys, "tags") {
		t.Errorf("a note offers the keys of the notes it can use: %v", keys)
	}

	fields := c.openAs("main.wsp", map[string]string{"tags.wsp": tagsFile, "main.wsp": "import \"tags\";\nstruct S {\n\tint a [tags: ¦];\n}\nfunc main() {}\n"}).completion()
	for _, want := range []string{"name", "skip", "order"} {
		if !slices.Contains(fields, want) {
			t.Errorf("a note offers its fields, lacks %q: %v", want, fields)
		}
	}

	rest := c.openAs("main.wsp", map[string]string{"tags.wsp": tagsFile, "main.wsp": "import \"tags\";\nstruct S {\n\tint a [tags: skip, ¦];\n}\nfunc main() {}\n"}).completion()
	if slices.Contains(rest, "skip") || !slices.Contains(rest, "name") {
		t.Errorf("a note offers only the fields it has not set: %v", rest)
	}

	value := c.openAs("main.wsp", map[string]string{"tags.wsp": tagsFile, "main.wsp": "import \"tags\";\nstruct S {\n\tint a [tags: order = ¦];\n}\nfunc main() {}\n"}).completion()
	if slices.Contains(value, "skip") || slices.Contains(value, "name") {
		t.Errorf("a value is not a field name: %v", value)
	}

	enumFields := c.openAs("main.wsp", map[string]string{"tags.wsp": tagsFile, "main.wsp": "import \"tags\";\nenum E {\n\tA{int x [tags: ¦];};\n}\nfunc main() {}\n"}).completion()
	if !slices.Contains(enumFields, "order") {
		t.Errorf("the fields of a variant take notes too: %v", enumFields)
	}
}

func TestNoteReferencesAndTokens(t *testing.T) {
	c := start(t)
	files := map[string]string{
		"tags.wsp": "#standalone\npublic note Rule {\n\tstring name;\n\tbool ski¦p;\n\tint order;\n}\n",
		"main.wsp": "import \"tags\";\nstruct S {\n\tint a [tags: skip];\n\tint b [tags: skip, order = 2];\n}\nfunc main() {}\n",
	}
	p := c.openAs("tags.wsp", files)
	refs := p.references()
	inMain := 0
	for _, r := range refs {
		if strings.HasSuffix(r.URI, "main.wsp") {
			inMain++
		}
	}
	if inMain != 2 {
		t.Errorf("the uses of a note field are references to it, got %d in main.wsp: %+v", inMain, refs)
	}

	main := c.openAs("main.wsp", map[string]string{"tags.wsp": tagsFile, "main.wsp": files["main.wsp"]})
	var keyTokens, fieldTokens int
	for _, tok := range main.semanticTokens() {
		if tok.line == 2 && tok.kind == "namespace" && tok.length == 4 {
			keyTokens++
		}
		if tok.line == 3 && tok.kind == "property" && (tok.length == 4 || tok.length == 5) {
			fieldTokens++
		}
	}
	if keyTokens != 1 || fieldTokens < 2 {
		t.Errorf("a note colors its key and its fields: key %d, fields %d, %+v", keyTokens, fieldTokens, main.semanticTokens())
	}
}
