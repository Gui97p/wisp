package lsp

import (
	"strings"
	"testing"
)

const operatorSource = `struct V { float32 x; }

func (V a) add(V b) V => .{x: a.x + b.x};
func (V a) neg() V => .{x: -a.x};
func (float32 s) mul(V v) V => .{x: s * v.x};

func main() {
	V a = .{x: 1};
	V b = a ¦+ a;
	V c = ¦-a;
	V d = 2 ¦* a;
	V e = b;
	e ¦+= a;
}
`

func TestOperatorHoverAndDefinitionGoToTheMethod(t *testing.T) {
	c := start(t)
	cases := []struct {
		marker string
		want   string
		line   int
	}{
		{"a ¦+ a", "func (V a) add(V b) V", 2},
		{"c = ¦-a", "func (V a) neg() V", 3},
		{"2 ¦* a", "func (float32 s) mul(V v) V", 4},
		{"e ¦+= a", "func (V a) add(V b) V", 2},
	}
	for _, tc := range cases {
		plain := strings.Replace(tc.marker, "¦", "", 1)
		src := strings.Replace(strings.ReplaceAll(operatorSource, "¦", ""), plain, tc.marker, 1)
		hover := c.open(map[string]string{"main.wsp": src}).hover()
		if !strings.Contains(hover, tc.want) {
			t.Errorf("%s: the hover shows %q, want %q", tc.marker, hover, tc.want)
		}
		locations := c.open(map[string]string{"main.wsp": src}).definition()
		if len(locations) != 1 || locations[0].Range.Start.Line != tc.line {
			t.Errorf("%s: definition is %v, want line %d", tc.marker, locations, tc.line)
		}
	}
}

func TestIndexSliceAndInHooksAreChecked(t *testing.T) {
	c := start(t)
	base := "struct V { int a; }\n\nfunc main() {\n\tV v;\n%s\n}\n"
	cases := map[string]string{
		"\tint a = v[0];":      "V can't be indexed",
		"\t[]int s = v[1..2];": "V can't be sliced",
		"\tbool b = 1 in v;":   "'in' not supported for V",
		"\tint e = v[^1];":     "has no length",
	}
	for line, want := range cases {
		found := false
		for _, d := range c.open(map[string]string{"main.wsp": strings.Replace(base, "%s", line, 1)}).diagnostics() {
			found = found || strings.Contains(d.Message, want)
		}
		if !found {
			t.Errorf("%s: no diagnostic with %q", line, want)
		}
	}

	ok := "struct G { [4]int v; }\nfunc (*G g) index(int i) *int => &g.v[i];\nfunc (*G g) len() int => 4;\nfunc (*G g) slice(int a, int b) []int => g.v[a..b];\nfunc (*G g) has(int x) bool => x == g.v[0];\n\nfunc main() {\n\tG g;\n\tg[1] = 2;\n\tint a = g[1];\n\t[]int s = g[1..];\n\tbool b = 2 in g;\n}\n"
	for _, d := range c.open(map[string]string{"main.wsp": ok}).diagnostics() {
		if strings.Contains(d.Message, "can't") || strings.Contains(d.Message, "not supported") {
			t.Errorf("a type with the hooks is refused: %s", d.Message)
		}
	}
}

func TestInGoesToHas(t *testing.T) {
	c := start(t)
	source := "struct G { [4]int v; }\n\nfunc (*G g) has(int x) bool => x == g.v[0];\n\nfunc main() {\n\tG g;\n\tbool a = 2 ¦in g;\n\tbool b = 2 ¦!in g;\n}\n"
	for _, marker := range []string{"2 ¦in g", "2 ¦!in g"} {
		plain := strings.ReplaceAll(source, "¦", "")
		src := strings.Replace(plain, strings.Replace(marker, "¦", "", 1), marker, 1)
		hover := c.open(map[string]string{"main.wsp": src}).hover()
		if !strings.Contains(hover, "func (*G g) has(int x) bool") {
			t.Errorf("%s: the hover shows %q", marker, hover)
		}
		locations := c.open(map[string]string{"main.wsp": src}).definition()
		if len(locations) != 1 || locations[0].Range.Start.Line != 2 {
			t.Errorf("%s: definition is %v", marker, locations)
		}
	}
}

func TestBracketsHaveNoHover(t *testing.T) {
	c := start(t)
	src := "struct G { [4]int v; }\n\nfunc (*G g) index(int i) *int => &g.v[i];\n\nfunc main() {\n\tG g;\n\tint a = g¦[1];\n}\n"
	if hover := c.open(map[string]string{"main.wsp": src}).hover(); hover != "" && !strings.Contains(hover, "G g") {
		t.Errorf("the bracket shows %q", hover)
	}
}

func TestHasOfAVecNeedsComparableElements(t *testing.T) {
	c := start(t)
	src := "import \"std/seq\";\n\nstruct Raw { int a; }\n\nfunc main() {\n\tseq.Vec<Raw> r;\n\tbool a = r.has(Raw{a: 1});\n\tseq.Vec<int> n;\n\tbool b = 1 in n;\n}\n"
	var refused []string
	for _, d := range c.open(map[string]string{"main.wsp": src}).diagnostics() {
		if strings.Contains(d.Message, "does not satisfy Comparable") {
			refused = append(refused, d.Message)
		}
	}
	if len(refused) != 1 || !strings.Contains(refused[0], "Raw") {
		t.Errorf("only the Vec of Raw is refused: %v", refused)
	}
}

func TestMethodsOfAConstrainedElementAreOnlyOfferedWhenItFits(t *testing.T) {
	c := start(t)
	body := "import \"std/seq\";\n\nstruct Raw { int a; }\n\nfunc main() {\n\tseq.Vec<%s> v;\n\tv.¦;\n}\n"
	offered := func(element string) map[string]bool {
		got := map[string]bool{}
		for _, name := range c.open(map[string]string{"main.wsp": strings.Replace(body, "%s", element, 1)}).completion() {
			got[name] = true
		}
		return got
	}
	raw, number := offered("Raw"), offered("int")
	for _, name := range []string{"has", "sort", "indexOf"} {
		if raw[name] {
			t.Errorf("%s is offered on a Vec of Raw", name)
		}
		if !number[name] {
			t.Errorf("%s is not offered on a Vec of int", name)
		}
	}
	if !raw["reverse"] || !raw["append"] {
		t.Errorf("the methods without a constraint stay: %v", raw)
	}
}
