package lsp

import (
	"strings"
	"testing"
)

func TestCompletionOfGenericFunctionsHasSignatureAndParens(t *testing.T) {
	c := start(t)
	cases := map[string]string{
		"std":   "import \"std/math\";\nfunc main() {\n\tmath.ab¦\n}\n",
		"local": "func pick<T>(T a, T b) T {\n\treturn a;\n}\nfunc main() {\n\tpi¦\n}\n",
	}
	for name, src := range cases {
		label := map[string]string{"std": "abs", "local": "pick"}[name]
		found := false
		for _, it := range c.open(map[string]string{"main.wsp": src}).completionItems() {
			if it.Label != label {
				continue
			}
			found = true
			if !strings.HasPrefix(it.Detail, "func "+label+"<") {
				t.Errorf("%s: detail %q", name, it.Detail)
			}
			if !strings.HasPrefix(it.InsertText, label+"(") {
				t.Errorf("%s: insert text %q", name, it.InsertText)
			}
		}
		if !found {
			t.Errorf("%s: %s not offered", name, label)
		}
	}
}

func TestMissingImportDoesNotSuggestAWrongName(t *testing.T) {
	c := start(t)
	p := c.open(map[string]string{"main.wsp": "func main() {\n\tmath.Float x = 1.0;\n\tx = x;\n}\n"})
	imported := false
	for _, a := range p.codeActions() {
		if strings.HasPrefix(a.Title, "Replace with") {
			t.Errorf("unexpected %s", a.Title)
		}
		if a.Title == `Add import "std/math"` {
			imported = true
		}
	}
	if !imported {
		t.Error("no quick fix to add the import")
	}
}
