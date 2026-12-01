package lsp

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func truncations(text string, cuts int) []string {
	lines := strings.Split(text, "\n")
	var out []string
	step := max(1, len(lines)/cuts)
	for n := step; n < len(lines); n += step {
		out = append(out, strings.Join(lines[:n], "\n")+"\n")
		l := lines[n]
		if len(l) > 3 {
			out = append(out, strings.Join(lines[:n], "\n")+"\n"+l[:len(l)/2])
		}
	}
	return out
}

func TestFuzzTruncatedRealFiles(t *testing.T) {
	var paths []string
	for _, pattern := range []string{"../../tour/*.wsp", "../../std/errors/*.wsp", "../../std/testing.wsp", "../../std/conv/float.wsp", "../../std/math/math.wsp", "../../std/fmt/*.wsp"} {
		found, _ := filepath.Glob(pattern)
		paths = append(paths, found...)
	}
	if len(paths) == 0 {
		t.Skip("no files")
	}
	c := start(t)
	for _, path := range paths {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		name := filepath.Base(path)
		for i, text := range truncations(string(raw), 8) {
			s := openSweep(t, c, name, map[string]string{name: text})
			s.invariants(t)
			lines := strings.Split(text, "\n")
			last := len(lines) - 1
			for _, n := range []int{last, max(0, last-1), len(lines) / 2} {
				pr := c.at(s.path(name), text, n, len(lines[n]))
				pr.hover()
				pr.completion()
				pr.definition()
				pr.semanticTokens()
			}
			if t.Failed() {
				t.Fatalf("%s: cut %d of %d bytes", name, i, len(text))
			}
		}
	}
}
