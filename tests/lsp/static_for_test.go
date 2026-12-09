package lsp

import (
	"slices"
	"strings"
	"testing"
)

func TestStaticForHandleHoverAndCompletion(t *testing.T) {
	c := start(t)
	source := "struct P {\n\tint x;\n}\nenum E {\n\tA;\n\tB{int n;};\n}\nfunc show<T>(*T v) {\n\tmatch type v@ {\n\t\trecord => {\n\t\t\tstatic for f in fields(T) {\n\t\t\t\tstring n = f.name;\n\t\t\t}\n\t\t}\n\t\tunion => {\n\t\t\tstatic for g in variants(T) {\n\t\t\t\tstring n = g.name;\n\t\t\t}\n\t\t}\n\t\t_ => {}\n\t}\n}\nfunc main() {\n\tP p;\n\tshow(&p);\n}\n"
	with := func(old, new string) string { return strings.Replace(source, old, new, 1) }

	fields := c.open(map[string]string{"main.wsp": with("f.name", "f.¦name")}).completion()
	for _, want := range []string{"name", "type", "index", "offset", "size", "note"} {
		if !slices.Contains(fields, want) {
			t.Errorf("a field handle lacks %s: %v", want, fields)
		}
	}
	variants := c.open(map[string]string{"main.wsp": with("g.name", "g.¦name")}).completion()
	for _, want := range []string{"name", "index", "tag", "Payload", "note"} {
		if !slices.Contains(variants, want) {
			t.Errorf("a variant handle lacks %s: %v", want, variants)
		}
	}
	if slices.Contains(variants, "offset") {
		t.Errorf("a variant has no offset: %v", variants)
	}

	if got := c.open(map[string]string{"main.wsp": with("f.name", "f¦.name")}).hover(); !strings.Contains(got, "static for f in fields(T)") {
		t.Errorf("hover on the loop variable gave %q", got)
	}
	if got := c.open(map[string]string{"main.wsp": with("f.name", "f.na¦me")}).hover(); !strings.Contains(got, "the name of the field") {
		t.Errorf("hover on a member of the handle gave %q", got)
	}
	if got := c.open(map[string]string{"main.wsp": with("g.name", "g.ta¦g")}).hover(); strings.Contains(got, "of the field") {
		t.Errorf("a member that does not exist in a variant described as a field: %q", got)
	}
}

func TestInsideTheArmsAndTheStaticFor(t *testing.T) {
	c := start(t)
	src := "struct W {\n\tint n;\n}\nfunc (*W w) key(string k) {}\nfunc (*W w) other(int a) {}\nfunc show<T>(*W w, *T v) {\n\tmatch type v@ {\n\t\t[]_ |items| => {\n\t\t\tw.key(\"b\");\n\t\t}\n\t\trecord => {\n\t\t\tint local = 1;\n\t\t\tstatic for f in fields(T) {\n\t\t\t\tstring name = f.name;\n\t\t\t\tw.key(name);\n\t\t\t}\n\t\t}\n\t\t_ => {}\n\t}\n}\nfunc main() {}\n"
	with := func(old, new string) string { return strings.Replace(src, old, new, 1) }

	if got := c.open(map[string]string{"main.wsp": with("w.key(name);", "w.¦")}).completion(); !slices.Contains(got, "key") || !slices.Contains(got, "other") {
		t.Errorf("the methods of w inside a static for: %v", got)
	}
	got := c.open(map[string]string{"main.wsp": with("w.key(name);", "lo¦")}).completion()
	for _, want := range []string{"f", "name", "local", "w", "v", "T"} {
		if !slices.Contains(got, want) {
			t.Errorf("the names inside a static for lack %s: %v", want, got)
		}
	}
	for _, probe := range []struct{ from, to, want string }{
		{"w.key(\"b\")", "w.k¦ey(\"b\")", "key(string k)"},
		{"w.key(name)", "w.k¦ey(name)", "key(string k)"},
		{"int local = 1;", "int lo¦cal = 1;", "int local"},
		{"w.key(name)", "w.key(na¦me)", "string name"},
	} {
		if got := c.open(map[string]string{"main.wsp": with(probe.from, probe.to)}).hover(); !strings.Contains(got, probe.want) {
			t.Errorf("hover at %s gave %q", probe.to, got)
		}
	}
}

func TestTheBodyOfARecordArmIsChecked(t *testing.T) {
	c := start(t)
	src := "struct W {\n\tint n;\n}\nfunc (*W w) key(string k) {}\nfunc show<T>(*W w, *T v) {\n\tmatch type v@ {\n\t\trecord => {\n\t\t\tstatic for f in fields(T) {\n\t\t\t\tw.key();\n\t\t\t}\n\t\t}\n\t\t_ => {}\n\t}\n}\nfunc main() {}\n"
	diags := c.open(map[string]string{"main.wsp": src}).diagnostics()
	found := false
	for _, d := range diags {
		if strings.Contains(d.Message, "expects 1 arguments, got 0") {
			found = true
		}
	}
	if !found {
		t.Errorf("a call with a missing argument inside a static for went unnoticed: %v", diags)
	}
}
