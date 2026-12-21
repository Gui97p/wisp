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
