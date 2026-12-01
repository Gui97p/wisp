package lsp

import (
	"bytes"
	"encoding/json"
	"log"
	"os"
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

func TestFailsDiagnostics(t *testing.T) {
	c := start(t)
	cases := []struct{ decl, want string }{
		{"#fails(code < 0, errors.Kind.Invalid)\n\tfunc a(c_int x) !c_int;", "write a name after the type of a"},
		{"func b(c_int x) c_int code;", "only #fails uses"},
		{"#fails(null, errors.Kind.NotFound)\n\tfunc c(c_int x) !*c_char found;", "#fails(found == null, ...)"},
		{"#fails(found == null, errors.Kind.NotFound)\n\t#fails(found == found, errors.Kind.Invalid)\n\tfunc d(c_int x) !*c_char found;", "cannot be combined"},
		{"#fails(n == null, errors.Kind.NotFound)\n\tfunc e(c_int x) !c_int n;", "returns a pointer"},
	}
	for _, tc := range cases {
		src := "import \"std/errors\";\nextern \"lib_\" {\n\t" + tc.decl + "\n}\nfunc main() {}\n"
		found := false
		for _, d := range c.open(map[string]string{"main.wsp": src}).diagnostics() {
			if d.Severity == 1 && strings.Contains(d.Message, tc.want) {
				found = true
			}
		}
		if !found {
			t.Errorf("no error with %q for:\n%s", tc.want, tc.decl)
		}
	}

	valid := "import \"std/errors\";\nextern \"lib_\" {\n\t#fails(code == -1, errors.Kind.NotFound)\n\t#fails(code < -1, errors.Kind.Invalid)\n\tfunc look(c_int x) !c_int code;\n\t#fails(found == null, errors.Kind.NotFound)\n\tfunc find(c_int x) !*c_char found;\n}\nfunc main() {}\n"
	for _, d := range c.open(map[string]string{"main.wsp": valid}).diagnostics() {
		if d.Severity == 1 {
			t.Errorf("a valid declaration reported: %s", d.Message)
		}
	}
}

func TestHoverInsideAnExternFunctionMarksEachField(t *testing.T) {
	c := start(t)
	base := "import \"std/errors\";\nextern \"lib_\" {\n\t#fails(code < 0, errors.Kind.Invalid)\n\tfunc checked(c_int value, *c_char name) !c_int code;\n\tfunc sum([]c_int values) c_int;\n}\nfunc main() {}\n"
	for _, mark := range []string{"c_i¦nt value", "va¦lue", "*c_c¦har", "na¦me", "!c_i¦nt code", "co¦de;", "[]c_i¦nt values", "val¦ues)"} {
		plain := strings.Replace(mark, "¦", "", 1)
		at := strings.Index(base, plain)
		if at < 0 {
			t.Fatalf("no %q", plain)
		}
		src := base[:at] + strings.Replace(mark, "¦", "¦", 1) + base[at+len(plain):]
		p := c.open(map[string]string{"main.wsp": src})
		raw := p.c.call("textDocument/hover", p.at())
		var h struct {
			Range *struct {
				Start, End struct{ Line, Character int }
			} `json:"range"`
		}
		json.Unmarshal(raw, &h)
		if h.Range == nil {
			t.Errorf("%s: no range", mark)
			continue
		}
		if h.Range.Start.Line != h.Range.End.Line || h.Range.End.Character-h.Range.Start.Character > 8 {
			t.Errorf("%s: the hover marks %+v, more than the field", mark, h.Range)
		}
	}

	name := c.open(map[string]string{"main.wsp": strings.Replace(base, "func checked", "func che¦cked", 1)}).hover()
	if !strings.Contains(name, "func checked(") || strings.Contains(name, "__wisp") {
		t.Errorf("the name shows %q", name)
	}
}

func TestEnumIntegerTypeDiagnostics(t *testing.T) {
	c := start(t)
	cases := map[string]string{
		"enum A uint8 {\n\tX = 256;\n}\n":            "does not fit uint8",
		"enum A uint8 {\n\tX = -1;\n}\n":             "does not fit uint8",
		"enum A float {\n\tX;\n}\n":                  "is not one",
		"enum A string {\n\tX;\n}\n":                 "is not one",
		"enum A uint8 {\n\tX { int v; };\n\tY;\n}\n": "has no integer type",
		"enum A {\n\tX = 18446744073709551615;\n}\n": "has to fit in 63 bits",
	}
	for decl, want := range cases {
		found := false
		for _, d := range c.open(map[string]string{"main.wsp": decl + "func main() {}\n"}).diagnostics() {
			if d.Severity == 1 && strings.Contains(d.Message, want) {
				found = true
			}
		}
		if !found {
			t.Errorf("no error with %q for:\n%s", want, decl)
		}
	}
	for _, d := range c.open(map[string]string{"main.wsp": "enum Flag uint8 {\n\tOff;\n\tOn = 200;\n}\nenum Level int8 {\n\tLow = -3;\n\tHigh;\n}\nfunc main() {\n\tFlag f = .On;\n\tLevel l = .Low;\n\tint n = int(f) + int(l);\n}\n"}).diagnostics() {
		if d.Severity == 1 {
			t.Errorf("a valid enum reported: %s", d.Message)
		}
	}
}

func TestDotCompletionInsideConditionalValues(t *testing.T) {
	var logged bytes.Buffer
	log.SetOutput(&logged)
	defer log.SetOutput(os.Stderr)
	c := start(t)
	pre := "enum Ordering {\n\tLess = -1;\n\tEqual;\n\tGreater;\n}\n"
	bodies := []string{
		"public func compare<Orderable T>(T a, b) Ordering => if a < b => .¦\n",
		"func a(int x, int y) Ordering => if x < y => .Less : .¦\n",
		"func b(int x, int y) Ordering => if x < y => .Less : if x == y => .Equal : .¦\n",
		"func c(int x, int y) Ordering {\n\treturn if x < y => .¦\n}\n",
		"func d(int x, int y) Ordering {\n\tOrdering o = if x < y => .¦\n\treturn o;\n}\n",
		"func e(int x) Ordering => match x {\n\t1 => .¦\n\t_ => .Equal;\n}\n",
	}
	for _, body := range bodies {
		got := c.open(map[string]string{"main.wsp": pre + body + "func main() {}\n"}).completion()
		if strings.Join(got, ",") != "Less,Equal,Greater" {
			t.Errorf("%q gave %v", body, got)
		}
	}
	if strings.Contains(logged.String(), "analyser panic") {
		t.Errorf("the analyser panicked on an unfinished generic function:\n%s", logged.String())
	}
	notEnum := c.open(map[string]string{"main.wsp": pre + "func f(int x) int => if x < 1 => .¦\n"}).completion()
	if len(notEnum) != 0 {
		t.Errorf("an int branch offered %v", notEnum)
	}
}

func TestDotCompletionAfterAGenericCall(t *testing.T) {
	c := start(t)
	pre := "enum Ordering {\n\tLess = -1;\n\tEqual;\n\tGreater;\n}\nfunc compare<Orderable T>(T a, b) Ordering => if a < b => .Less : if a > b => .Greater : .Equal;\n"
	bodies := []string{
		"func main() {\n\tmatch compare(5, 2) {\n\t\t.Greater => return;\n\t\t.¦\n\t}\n}\n",
		"func main() {\n\tmatch compare(5, 2) {\n\t\t.¦\n\t}\n}\n",
		"func main() {\n\tif compare(1, 2) == .¦\n}\n",
		"func main() {\n\tif compare(1, 2) != .¦\n}\n",
	}
	for _, body := range bodies {
		got := c.open(map[string]string{"main.wsp": pre + body}).completion()
		if strings.Join(got, ",") != "Less,Equal,Greater" {
			t.Errorf("%q gave %v", body, got)
		}
	}
	std := "import \"std/cmp\";\nfunc main() {\n\tmatch cmp.compare(5, 2) {\n\t\t.¦\n\t}\n}\n"
	if got := c.open(map[string]string{"main.wsp": std}).completion(); strings.Join(got, ",") != "Less,Equal,Greater" {
		t.Errorf("a generic function of another module gave %v", got)
	}
}

func TestResultWithAStartingValueNeedsABlock(t *testing.T) {
	c := start(t)
	arrow := "func a(int n) int r = n * 2 => r += 1;\nfunc main() {}\n"
	found := false
	for _, d := range c.open(map[string]string{"main.wsp": arrow}).diagnostics() {
		if d.Severity == 1 && strings.Contains(d.Message, "needs a block") {
			found = true
		}
	}
	if !found {
		t.Errorf("a result with a starting value and => was accepted")
	}

	valid := "func a(int n) int r = n * 2 {\n\tr += 1;\n}\nfunc b(int n) int => n + 1;\nfunc c(int n) int plain => n + 1;\nfunc main() {}\n"
	for _, d := range c.open(map[string]string{"main.wsp": valid}).diagnostics() {
		if d.Severity == 1 {
			t.Errorf("a valid declaration reported: %s", d.Message)
		}
	}
}
