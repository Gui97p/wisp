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
