package lsp

import (
	"strings"
	"testing"
)

func TestHoverGenericCallInsideTemplateShowsTheTemplate(t *testing.T) {
	c := start(t)
	got := (c.open(map[string]string{"main.wsp": "interface Num {\n\tint | float\n}\nfunc clamp<Num T>(T x, T lo, T hi) T {\n\treturn if x < lo => lo : x;\n}\nfunc twice<Num T>(T x) T {\n\treturn cla¦mp(x, x, x);\n}\nfunc main() {\n\tint a = twice(3);\n}\n"}).hover())
	got2 := (c.open(map[string]string{"main.wsp": "interface Num {\n\tint | float\n}\nfunc clamp<Num T>(T x, T lo, T hi) T {\n\treturn if x < lo => lo : x;\n}\nfunc main() {\n\tint b = cla¦mp(1, 2, 3);\n}\n"}).hover())
	if !strings.Contains(got, "clamp<Num T>") {
		t.Errorf("inside the template: %s", got)
	}
	if !strings.Contains(got2, "clamp<int>") {
		t.Errorf("at a use: %s", got2)
	}
}
