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

func TestEachArmSeesItsOwnNames(t *testing.T) {
	c := start(t)
	src := "struct W {\n\tint n;\n}\nfunc (*W w) key(string k) {}\nfunc show<T>(*W w, *T v) {\n\tmatch type v@ {\n\t\t[]byte => {\n\t\t\tlet e = 5;\n\t\t\tw.key(\"b\");\n\t\t}\n\t\tenum |e| => {\n\t\t\tw.key(\"c\");\n\t\t}\n\t\trecord => {\n\t\t\tw.key(\"d\");\n\t\t}\n\t\t_ => {}\n\t}\n}\nfunc main() {}\n"
	details := func(text string) map[string]string {
		out := map[string]string{}
		for _, it := range c.open(map[string]string{"main.wsp": text}).completionItems() {
			out[it.Label] = it.Detail
		}
		return out
	}
	with := func(old, new string) string { return strings.Replace(src, old, new, 1) }

	if got := details(with("w.key(\"c\");", "¦")); got["e"] != "enum" || strings.Contains(got["v"], "__wisp") {
		t.Errorf("in the Enum arm e is the enum: e %q, v %q", got["e"], got["v"])
	}
	if got := details(with("w.key(\"d\");", "¦")); got["e"] != "" || got["v"] != "*T" {
		t.Errorf("the record arm does not see the e of another arm: e %q, v %q", got["e"], got["v"])
	}
	if got := details(with("w.key(\"b\");", "¦")); got["e"] != "int" {
		t.Errorf("the bytes arm sees its own e: %q", got["e"])
	}
	members := c.open(map[string]string{"main.wsp": with("w.key(\"c\");", "e.¦")}).completion()
	if !slices.Contains(members, "name") {
		t.Errorf("an enum has name(): %v", members)
	}
}

func TestADroppedStaticIfStillChecksNames(t *testing.T) {
	c := start(t)
	src := "struct P {\n\tint x;\n}\nfunc show<T>(*T v) {\n\tmatch type v@ {\n\t\trecord => {\n\t\t\tstatic for f in fields(T) {\n\t\t\t\tstatic if false {\n\t\t\t\t\tif nothere(&v.(f)) => continue;\n\t\t\t\t}\n\t\t\t}\n\t\t}\n\t\t_ => {}\n\t}\n}\nfunc main() {\n\tP p;\n\tshow(&p);\n}\n"
	found := false
	for _, d := range c.open(map[string]string{"main.wsp": src}).diagnostics() {
		if strings.Contains(d.Message, "nothere") {
			found = true
		}
	}
	if !found {
		t.Errorf("an undeclared function inside a static if that is dropped went unnoticed")
	}
}

func TestABindIsOfferedWhileTheLineIsUnfinished(t *testing.T) {
	c := start(t)
	head := "struct S {\n\tint n;\n}\nfunc owned(int a, string s) !string {\n\treturn s;\n}\n"
	cases := map[string]string{
		"an if without its arrow":  head + "func (*S s) read<T>(*T out, int a, int depth) ! => match type out@ {\n\tbool |v| => owned(a, if v¦)!;\n\tstring => owned(a, out@)!;\n}\nfunc main() {}\n",
		"the same in a block body": head + "func (*S s) read<T>(*T out, int a, int depth) ! {\n\tmatch type out@ {\n\t\tbool |v| => owned(a, if v¦)!;\n\t\tstring => owned(a, out@)!;\n\t}\n}\nfunc main() {}\n",
		"a call not closed":        head + "func (*S s) read<T>(*T out, int a, int depth) ! => match type out@ {\n\tbool |v| => owned(a, v¦\n\tstring => owned(a, out@)!;\n}\nfunc main() {}\n",
		"no semicolon":             head + "func (*S s) read<T>(*T out, int a, int depth) ! => match type out@ {\n\tbool |v| => out@ = v¦\n\t_ => {}\n}\nfunc main() {}\n",
	}
	for name, src := range cases {
		found := ""
		for _, it := range c.open(map[string]string{"main.wsp": src}).completionItems() {
			if it.Label == "v" {
				found = it.Detail
			}
		}
		if found != "bool" {
			t.Errorf("%s: v is %q, want bool", name, found)
		}
	}
}

func TestACastIsHelpedWhileItIsTyped(t *testing.T) {
	c := start(t)
	head := "enum Token {\n\tEnd;\n\tBool{bool b;};\n}\nstruct P {\n\tint n;\n}\nfunc f(Token t) {\n"
	tail := "\n}\nfunc main() {}\n"
	cases := []struct{ body, want string }{
		{"\tlet b = (?¦", "Token"},
		{"\tlet b = (*¦", "P"},
		{"\tlet b = (*P¦", "P"},
		{"\tlet b = (?Token.¦", "Bool"},
	}
	for _, tc := range cases {
		p := c.open(map[string]string{"main.wsp": head + tc.body + tail})
		found := false
		for _, label := range p.completion() {
			found = found || label == tc.want
		}
		if !found {
			t.Errorf("%q does not offer %s", tc.body, tc.want)
		}
		for _, d := range p.diagnostics() {
			if strings.Contains(d.Message, "does not dereference") || strings.Contains(d.Message, "expected expression") {
				t.Errorf("%q: misleading %q", tc.body, d.Message)
			}
		}
	}
}

func TestSnippetsComeFromTheServerAndNeverInsideAString(t *testing.T) {
	c := start(t)
	has := func(src string) bool {
		for _, label := range c.open(map[string]string{"main.wsp": src}).completion() {
			if label == "interface" {
				return true
			}
		}
		return false
	}
	if !has("func main() {\n\tint n = 1;\n\tint¦\n}\n") {
		t.Error("a snippet is not offered in a statement")
	}
	if has("func main() {\n\tstring s = \"inte¦\";\n}\n") {
		t.Error("a snippet is offered inside a string")
	}
	if has("func main() {\n\tint n = 1;\n\tn.¦\n}\n") {
		t.Error("a snippet is offered after a dot")
	}
}

func TestAnArmThatAnEarlierOneCoversIsWarned(t *testing.T) {
	c := start(t)
	arms := func(first, second string) []string {
		src := "func f<T>(*T out) {\n\tmatch type out@ {\n\t\t" + first + " => out@ = 1;\n\t\t" + second + " => out@ = 2;\n\t\t_ => {}\n\t}\n}\nfunc main() {\n\tint n;\n\tf(&n);\n}\n"
		var got []string
		for _, d := range c.open(map[string]string{"main.wsp": src}).diagnostics() {
			if strings.Contains(d.Message, "never runs") {
				got = append(got, d.Message)
			}
		}
		return got
	}
	for _, tc := range [][2]string{{"unsigned", "unsigned"}, {"signed", "int8"}, {"unsigned", "byte"}, {"[]_", "[]int"}, {"[_]_", "[3]int"}, {"*_", "*int"}} {
		if len(arms(tc[0], tc[1])) == 0 {
			t.Errorf("%s then %s is not warned", tc[0], tc[1])
		}
	}
	for _, tc := range [][2]string{{"uint8", "unsigned"}, {"[]byte", "[]_"}, {"int", "int8"}, {"signed", "unsigned"}, {"[3]_", "[4]_"}} {
		if got := arms(tc[0], tc[1]); len(got) != 0 {
			t.Errorf("%s then %s is warned: %v", tc[0], tc[1], got)
		}
	}
}

func TestAParameterUsedOnlyInASkippedArmIsUsed(t *testing.T) {
	c := start(t)
	src := "func f<T>(*T out, int extra) {\n\tmatch type out@ {\n\t\tbool => out@ = true;\n\t\t[]_ => out@ = extra;\n\t\t_ => {}\n\t}\n}\nfunc main() {\n\tbool b;\n\tf(&b, 1);\n}\n"
	for _, d := range c.open(map[string]string{"main.wsp": src}).diagnostics() {
		if strings.Contains(d.Message, "never used") {
			t.Errorf("unexpected: %s", d.Message)
		}
	}
}

func TestAnArmThatNamesItsElementType(t *testing.T) {
	c := start(t)
	body := "func f<T>(*T out) {\n\tmatch type out@ {\n\t\t[]<E> |items| => {\n\t\t\tE first = items[0];\n\t\t\tE¦ other = first;\n\t\t\tfirst = other;\n\t\t}\n\t\t?<E> => {}\n\t\t_ => {}\n\t}\n}\nfunc main() {}\n"
	p := c.open(map[string]string{"main.wsp": body})
	offered := false
	for _, label := range p.completion() {
		offered = offered || label == "E"
	}
	if !offered {
		t.Error("E is not offered inside its arm")
	}
	for _, d := range p.diagnostics() {
		if strings.Contains(d.Message, "unknown type") || strings.Contains(d.Message, "not declared") {
			t.Errorf("unexpected: %s", d.Message)
		}
	}
	outside := "func f([]<E> xs) {}\nfunc main() {}\n"
	found := false
	for _, d := range c.open(map[string]string{"main.wsp": outside}).diagnostics() {
		found = found || strings.Contains(d.Message, "names a type only in an arm")
	}
	if !found {
		t.Error("a <E> outside an arm is not reported")
	}
}

func TestAParameterOfAnUncalledGenericUsedInSomeArms(t *testing.T) {
	c := start(t)
	src := "func f<T>(*T out, int extra, int depth) {\n\tmatch type out@ {\n\t\tbool => out@ = true;\n\t\t[]<E> => {\n\t\t\tE item;\n\t\t\titem = item;\n\t\t\tout@ = out@[extra..];\n\t\t}\n\t\t?<E> => {\n\t\t\tif depth > 0 => return;\n\t\t}\n\t\t_ => {}\n\t}\n}\nfunc main() {}\n"
	for _, d := range c.open(map[string]string{"main.wsp": src}).diagnostics() {
		if strings.Contains(d.Message, "parameter") && strings.Contains(d.Message, "never used") {
			t.Errorf("unexpected: %s", d.Message)
		}
	}
}

func TestNoSampleNameReachesADiagnostic(t *testing.T) {
	c := start(t)
	src := "func f<T>(*T out) {\n\tmatch type out@ {\n\t\t[]<E>, [_]<E> => {\n\t\t\t[]E xs;\n\t\t\tout@ = xs;\n\t\t}\n\t\t_ => {}\n\t}\n}\nfunc main() {}\n"
	found := false
	for _, d := range c.open(map[string]string{"main.wsp": src}).diagnostics() {
		if strings.Contains(d.Message, "__wisp") {
			t.Errorf("a sample name leaks: %s", d.Message)
		}
		found = found || strings.Contains(d.Message, "assign expected")
	}
	if !found {
		t.Error("the assignment of a slice to an array is not reported")
	}
}
