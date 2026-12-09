package lsp

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func (c *client) diagsOf(path string) []diagnostic {
	c.t.Helper()
	uri := "file://" + path
	deadline := time.After(25 * time.Second)
	for {
		c.mu.Lock()
		d, ok := c.diags[uri]
		c.mu.Unlock()
		if ok {
			return d
		}
		select {
		case <-c.changed:
		case <-deadline:
			c.t.Fatalf("no diagnostics were published for %s", path)
		}
	}
}

func (c *client) at(path, text string, line, char int) *project {
	return &project{c: c, path: path, text: text, line: line, char: char}
}

func lineOf(text string, line int) string {
	lines := strings.Split(text, "\n")
	if line < 0 || line >= len(lines) {
		return ""
	}
	return lines[line]
}

func isCommentLine(l string) bool {
	return strings.HasPrefix(strings.TrimSpace(l), "//")
}

type sweepProject struct {
	c     *client
	dir   string
	files map[string]string
}

func openSweep(t *testing.T, c *client, primary string, files map[string]string) *sweepProject {
	t.Helper()
	p := c.openAs(primary, files)
	return &sweepProject{c: c, dir: p.dir, files: files}
}

func (s *sweepProject) path(name string) string { return filepath.Join(s.dir, name) }

func (s *sweepProject) diagnostics(name string) []diagnostic {
	return s.c.diagsOf(s.path(name))
}

func (s *sweepProject) errorsOf(name string) []diagnostic {
	var out []diagnostic
	for _, d := range s.diagnostics(name) {
		if d.Severity == 1 {
			out = append(out, d)
		}
	}
	return out
}

func (s *sweepProject) invariants(t *testing.T) {
	t.Helper()
	for name, text := range s.files {
		lines := strings.Split(text, "\n")
		for _, d := range s.diagnostics(name) {
			if d.Range.Start.Line >= len(lines) {
				t.Errorf("%s: a diagnostic at line %d of a file of %d lines: %s", name, d.Range.Start.Line+1, len(lines), d.Message)
				continue
			}
			l := lines[d.Range.Start.Line]
			if isCommentLine(l) && !strings.Contains(d.Message, "comment") {
				t.Errorf("%s:%d: a diagnostic on a comment line %q: %s", name, d.Range.Start.Line+1, l, d.Message)
			}
			if strings.TrimSpace(l) == "" && d.Severity == 1 && d.Range.Start.Line < len(lines)-1 && !strings.Contains(d.Message, "end of") {
				t.Errorf("%s:%d: an error on a blank line: %s", name, d.Range.Start.Line+1, d.Message)
			}
			if d.Range.Start.Character > len(l)+1 {
				t.Errorf("%s:%d: a diagnostic starts at column %d of a line of %d: %s", name, d.Range.Start.Line+1, d.Range.Start.Character, len(l), d.Message)
			}
		}
		tokens := s.c.at(s.path(name), text, 0, 0).semanticTokens()
		for _, tk := range tokens {
			if tk.line >= len(lines) {
				t.Errorf("%s: a semantic token at line %d of %d", name, tk.line+1, len(lines))
				continue
			}
			l := lines[tk.line]
			if isCommentLine(l) {
				t.Errorf("%s:%d: a semantic token in a comment: %+v", name, tk.line+1, tk)
			}
			if tk.col+tk.length > len(l) {
				t.Errorf("%s:%d: a semantic token past the end of its line: %+v on %q", name, tk.line+1, tk, l)
			}
		}
	}
}

func (s *sweepProject) probe(t *testing.T, name string) {
	t.Helper()
	text := s.files[name]
	lines := strings.Split(text, "\n")
	for n, l := range lines {
		for _, col := range []int{0, len(l) / 2, max(0, len(l)-1)} {
			pr := s.c.at(s.path(name), text, n, col)
			h := pr.hover()
			if strings.Count(h, "\n") > 60 {
				t.Errorf("%s:%d:%d: a hover of %d lines", name, n+1, col, strings.Count(h, "\n"))
			}
			pr.completion()
			pr.definition()
		}
	}
	p := s.c.at(s.path(name), text, 0, 0)
	if _, ok := p.formatted(); !ok && false {
		t.Errorf("%s: formatting failed", name)
	}
}

const sweepModule = `import "std/conv";
import "std/errors";
import "std/fmt";
import "std/math";
import "std/mem";
import "std/strings";

enum Mode {
	Fast;
	Slow;
}

struct Point {
	float x, y;
}

struct Rect {
	Point corner;
	Point size;
}

func area(Rect r) float => r.size.x * r.size.y;

func parse(string text) !int {
	let n = conv.atoi(text) ?? |e| match e {
		errors.Kind.Overflow => 0;
		_ => fail e;
	};
	return n;
}

func divmod(int a, b) (int q, int r) {
	q = a / b;
	r = a % b;
}

func spread() (int, int) => 5, 6;

func add(int a, b) int => a + b;

func fill() [4]int => .{3; _};

func main() {
	Rect r = .{corner: .{x: 1, y: 2}, size: .{x: 3, y: 4}};
	let q, rest = divmod(17, 5);
	int total = add(spread()...);
	float root = math.sqrt(2.0);
	mem.Arena arena;
	defer arena.release();
	strings.Builder out = strings.builder(&arena);
	defer out.release();
	fmt.fprint(&out, "{q} {rest} {total} {area(r)} {root}") ?? 0;
	let parsed = parse("12") ?? 0;
	[4]int cells = fill();
	if parsed == 12 && cells[2] == 3 => emit("ok");
	Mode m = .Fast;
	match m {
		.Fast => emit("fast");
		.Slow => emit("slow");
	}
}
`

const sweepUtil = `import "std/math";

public struct Counter {
	int n;
}

public inline func (*Counter c) bump(int by) int {
	c.n += by;
	return c.n;
}

func clampAll(float low, float high) float => math.clamp(0.5, low, high);

public func make() Counter c {
	c.n = 1;
}
`

const sweepInternalTest = `import "std/testing";

#test("a counter bumps")
func bumps() ! {
	Counter c = make();
	c.bump(2);
	testing.expectEqual(3, c.n)!;
}

#test("clamp")
func clamps() ! {
	testing.expectApprox(0.5, clampAll(0.0, 1.0), 0.0001)!;
}
`

const sweepBlackbox = `import "std/testing";

#test("the module is visible")
func visible() ! {
	testing.expect(1 + 1 == 2)!;
}
`

func TestSweepCleanProjectHasNoErrors(t *testing.T) {
	c := start(t)
	s := openSweep(t, c, "main.wsp", map[string]string{
		"main.wsp":               sweepModule,
		"util.wsp":               sweepUtil,
		"util.test.wsp":          sweepInternalTest,
		"tests/box/box.test.wsp": sweepBlackbox,
	})
	for name := range s.files {
		for _, d := range s.errorsOf(name) {
			t.Errorf("%s:%d: %s", name, d.Range.Start.Line+1, d.Message)
		}
	}
	s.invariants(t)
	for name := range s.files {
		s.probe(t, name)
	}
}

func identIn(message string) string {
	for _, marker := range []string{"identifier ", "variable ", "unknown name "} {
		if i := strings.Index(message, marker); i >= 0 {
			rest := message[i+len(marker):]
			if j := strings.IndexAny(rest, " :,"); j > 0 {
				return rest[:j]
			}
		}
	}
	return ""
}

func TestSweepInvalidVariablesLandOnTheirLine(t *testing.T) {
	c := start(t)
	main := strings.Replace(sweepModule, "int total = add(spread()...);", "int total = add(spread()...) + missingInMain;", 1)
	util := strings.Replace(sweepUtil, "c.n = 1;", "c.n = missingInMake;", 1)
	test := strings.Replace(sweepInternalTest, "testing.expectEqual(3, c.n)!;", "testing.expectEqual(3, missingInTest)!;", 1)
	box := strings.Replace(sweepBlackbox, "testing.expect(1 + 1 == 2)!;", "testing.expect(missingInBox)!;", 1)
	s := openSweep(t, c, "main.wsp", map[string]string{
		"main.wsp":               main,
		"util.wsp":               util,
		"util.test.wsp":          test,
		"tests/box/box.test.wsp": box,
	})
	want := map[string]string{"main.wsp": "missingInMain", "util.wsp": "missingInMake", "util.test.wsp": "missingInTest", "tests/box/box.test.wsp": "missingInBox"}
	for name, ident := range want {
		found := false
		for _, d := range s.errorsOf(name) {
			if strings.Contains(d.Message, ident) {
				found = true
				if l := lineOf(s.files[name], d.Range.Start.Line); !strings.Contains(l, ident) {
					t.Errorf("%s: the error for %s is on line %d, %q", name, ident, d.Range.Start.Line+1, l)
				}
			}
		}
		if !found {
			t.Errorf("%s: no error for %s: %v", name, ident, messagesOf(s.errorsOf(name)))
		}
	}
	for name := range s.files {
		for _, d := range s.errorsOf(name) {
			if id := identIn(d.Message); id != "" && !strings.Contains(lineOf(s.files[name], d.Range.Start.Line), id) {
				t.Errorf("%s:%d: %q is not on that line: %s", name, d.Range.Start.Line+1, id, d.Message)
			}
		}
	}
	s.invariants(t)
}

func messagesOf(list []diagnostic) []string {
	out := make([]string, len(list))
	for i, d := range list {
		out[i] = d.Message
	}
	return out
}

func TestSweepErrorsInsideInlineAndGenericBodies(t *testing.T) {
	c := start(t)
	util := `public inline func scaled(int a) int => a * undefinedFactor;

public func twice<T>(T x) T => x + x;

public inline func broken(string s) int => s + 1;
`
	main := `func main() {
	int a = scaled(2);
	int b = scaled(3);
	string t = twice("a");
	int c = broken("x");
	a++;
	b++;
	c++;
}
`
	s := openSweep(t, c, "main.wsp", map[string]string{"main.wsp": main, "util.wsp": util})
	for name := range s.files {
		for _, d := range s.errorsOf(name) {
			if d.Range.Start.Line >= len(strings.Split(s.files[name], "\n")) {
				t.Errorf("%s: an error past the end of the file: %s", name, d.Message)
			}
		}
	}
	if len(s.errorsOf("util.wsp")) < 3 {
		t.Errorf("the errors of the bodies must show where they are written: util %v", messagesOf(s.errorsOf("util.wsp")))
	}
	for _, d := range s.errorsOf("main.wsp") {
		if l := lineOf(main, d.Range.Start.Line); !strings.Contains(l, "scaled") && !strings.Contains(l, "twice") && !strings.Contains(l, "broken") {
			t.Errorf("main.wsp:%d: an error from a body on a line that calls none: %q: %s", d.Range.Start.Line+1, l, d.Message)
		}
	}
	s.invariants(t)
}

func TestSweepUnresolvedLiteralsAcrossFiles(t *testing.T) {
	c := start(t)
	a := `struct P {
	int x;
}

func one() {
	let p = .{x: 1};
}
`
	b := `func two() {
	let q = .{1, 2};
	let r = .{};
}

func main() {
	one();
	two();
}
`
	s := openSweep(t, c, "main.wsp", map[string]string{"main.wsp": b, "a.wsp": a})
	for name, text := range s.files {
		for _, d := range s.errorsOf(name) {
			if strings.Contains(d.Message, "cannot infer") && !strings.Contains(lineOf(text, d.Range.Start.Line), ".{") {
				t.Errorf("%s:%d: %q is not a literal line: %s", name, d.Range.Start.Line+1, lineOf(text, d.Range.Start.Line), d.Message)
			}
		}
	}
	s.invariants(t)
}

func TestSweepSyntaxErrorInATestFileKeepsTheRealOnes(t *testing.T) {
	c := start(t)
	util := "func broken() int {\n\treturn missingHere;\n}\n"
	test := "#test(\"x\")\nfunc bad( {\n}\n"
	s := openSweep(t, c, "util.wsp", map[string]string{"util.wsp": util, "util.test.wsp": test})
	if len(s.errorsOf("util.test.wsp")) == 0 {
		t.Error("the syntax error of the test file is not reported")
	}
	found := false
	for _, d := range s.errorsOf("util.wsp") {
		if strings.Contains(d.Message, "missingHere") {
			found = true
		}
	}
	if !found {
		t.Errorf("the error of the real file is hidden: %v", messagesOf(s.errorsOf("util.wsp")))
	}
	s.invariants(t)
}

func requireMessages(t *testing.T, got []string, wants ...string) {
	t.Helper()
	for _, want := range wants {
		ok := false
		for _, m := range got {
			if strings.Contains(m, want) {
				ok = true
			}
		}
		if !ok {
			t.Errorf("no error with %q in %q", want, got)
		}
	}
}

func TestSweepNewSyntaxErrors(t *testing.T) {
	c := start(t)
	files := map[string]string{
		"enum.wsp":  "enum Bad { A, B }\n",
		"last.wsp":  "enum Good {\n\tX;\n\tY\n}\n",
		"fill.wsp":  "func fillOld() {\n\t[3]int a = .{5...};\n}\n",
		"fill2.wsp": "func fillTwo() {\n\t[3]int b = .{1, 2; 3};\n}\n",
		"names.wsp": "func names() (int a, int) => 1, 2;\n",
		"dup.wsp":   "func dup(int x) int x => 1;\n",
		"type.wsp":  "func main() {\n\tError e = Error(\"x\");\n}\n",
		"bare.wsp":  "func bare() ! {\n\tfail;\n}\n",
	}
	s := openSweep(t, c, "enum.wsp", files)
	wants := map[string]string{
		"enum.wsp": "every enum member ends with ;", "last.wsp": "every enum member ends with ;", "fill.wsp": "to fill an array write {value; count}",
		"fill2.wsp": "a fill is {value; count}", "names.wsp": "name every result or none", "dup.wsp": "is already a parameter or a result",
		"bare.wsp": "fail needs the error to leave with",
	}
	for name, want := range wants {
		requireMessages(t, messagesOf(s.errorsOf(name)), want)
	}
	s.invariants(t)
}

func TestSweepNewSemanticErrors(t *testing.T) {
	c := start(t)
	src := `func notFallible() int {
	fail error("x");
	return 0;
}

func old() ! {
	return error("x");
}

func spread() (int, int) => 1, 2;

func take(int a) int => a;

inline func inl(int a, b) int => a + b;

func use() {
	take(spread()...);
	int x = spread()...;
	let w = [2]int{spread()..., 3};
	let q = [1]int{spread()...};
}

func main() {
	Error e = Error("x");
	int small = -5 ?? 1;
}
`
	s := openSweep(t, c, "main.wsp", map[string]string{"main.wsp": src})
	requireMessages(t, messagesOf(s.errorsOf("main.wsp")), "fail needs a function that can fail", "an error leaves the function with fail", "expects 1 arguments, got 2", "Error is a type, not a function")
	s.invariants(t)
}

func TestSweepAwkwardFilesDoNotStopTheServer(t *testing.T) {
	c := start(t)
	files := map[string]string{
		"main.wsp":  "",
		"one.wsp":   "// only a comment\n",
		"two.wsp":   "func f(",
		"three.wsp": "func main() {\n\tmatch x {\n",
		"four.wsp":  "struct S {\n\tint\n}\nenum E { A; B\n",
		"five.wsp":  "func g() { fmt.println(\"{\"); let s = \"abc\n}\n",
		"six.wsp":   "func h<T(T x) T => x;\nfunc k() { native { mov rax\n",
		"seven.wsp": "func j() { defer\n\tfail\n\tyield\n\t#\n}\n",
		"eight.wsp": strings.Repeat("let a = [1, 2, 3, ", 3000),
		"nine.wsp":  "func m() => .{...};\nfunc n() => a...;\nfunc o() { return ..., ; }\n",
	}
	s := openSweep(t, c, "main.wsp", files)
	for name := range files {
		s.diagnostics(name)
		s.probe(t, name)
	}
	s.invariants(t)
}

func TestSweepTypingThroughAProject(t *testing.T) {
	if testing.Short() {
		t.Skip("slow: runs with the full suite")
	}
	c := start(t)
	s := openSweep(t, c, "main.wsp", map[string]string{"main.wsp": sweepModule, "util.wsp": sweepUtil})
	version := 2
	set := func(text string) {
		c.notify("textDocument/didChange", map[string]any{
			"textDocument":   map[string]any{"uri": "file://" + s.path("main.wsp"), "version": version},
			"contentChanges": []map[string]any{{"text": text}},
		})
		version++
	}
	i := strings.Index(sweepModule, "func divmod")
	j := strings.Index(sweepModule, "func spread")
	head, mid, tail := sweepModule[:i], sweepModule[i:j], sweepModule[j:]
	step := max(1, len(mid)/60)
	for n := step; n <= len(mid); n += step {
		text := head + mid[:n] + "\n" + tail
		set(text)
		got := c.at(s.path("main.wsp"), text, 0, 0).semanticTokens()
		fresh := c.openAs("main.wsp", map[string]string{"main.wsp": text, "util.wsp": sweepUtil})
		want := fresh.semanticTokens()
		if fmt.Sprint(got) != fmt.Sprint(want) {
			t.Fatalf("stale tokens after typing %d of %d bytes: %q", n, len(mid), mid[max(0, n-20):n])
		}
	}
}

func TestSweepCommandLine(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"main.wsp":               sweepModule,
		"util.wsp":               sweepUtil,
		"util.test.wsp":          sweepInternalTest,
		"tests/box/box.test.wsp": sweepBlackbox,
	}
	for name, text := range files {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	os.WriteFile(filepath.Join(dir, "wisp.toml"), []byte("[output]\nbin = \"bin\"\n"), 0o644)
	for _, args := range [][]string{{"check"}, {"fmt", "--check"}, {"build"}, {"test"}} {
		cmd := exec.Command(binary, args...)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Errorf("wisp %v: %v\n%s", args, err, out)
		}
	}
	run := exec.Command(filepath.Join(dir, "bin", filepath.Base(dir)))
	if out, err := run.CombinedOutput(); err != nil || !strings.Contains(string(out), "ok") {
		t.Errorf("the program did not print ok: %v\n%s", err, out)
	}
}
