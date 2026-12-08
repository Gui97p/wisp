package notes

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

var binary string

func repoRoot() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", ".."))
}

func TestMain(m *testing.M) {
	root := repoRoot()
	binary = filepath.Join(root, "bin", "wisp")
	build := exec.Command("go", "build", "-o", binary, "./cmd/main")
	build.Dir = root
	if out, err := build.CombinedOutput(); err != nil {
		fmt.Fprintf(os.Stderr, "build failed: %v\n%s", err, out)
		os.Exit(1)
	}
	os.Exit(m.Run())
}

const tagsModule = `#standalone
public note Rule {
	string name;
	bool skip;
	int order;
}
`

func check(t *testing.T, main string) (string, error) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "tags.wsp"), []byte(tagsModule), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "main.wsp"), []byte(main), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(binary, "check")
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func TestDiagnostics(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want string
	}{
		{
			"an unknown note key",
			"import \"tags\";\nstruct S {\n\tint a [tagz: skip];\n}\nfunc main() {}\n",
			"unknown note tagz",
		},
		{
			"an unknown field of the note",
			"import \"tags\";\nstruct S {\n\tint a [tags: nme = \"x\"];\n}\nfunc main() {}\n",
			"Rule has no field nme",
		},
		{
			"a value without a name that is not first",
			"import \"tags\";\nstruct S {\n\tint a [tags: skip, \"x\"];\n}\nfunc main() {}\n",
			"a value without a name can only come first in the note",
		},
		{
			"a value of the wrong type",
			"import \"tags\";\nstruct S {\n\tint a [tags: order = \"x\"];\n}\nfunc main() {}\n",
			"order is int, and this value does not fit it",
		},
		{
			"a flag that is not a bool",
			"import \"tags\";\nstruct S {\n\tint a [tags: order];\n}\nfunc main() {}\n",
			"order is not a flag",
		},
		{
			"the same field twice",
			"import \"tags\";\nstruct S {\n\tint a [tags: skip, skip];\n}\nfunc main() {}\n",
			"skip is set twice in the note",
		},
		{
			"a static for that walks something else",
			"func main() {\n\tstatic for i in 0..3 {\n\t}\n}\n",
			"a static for walks fields(T) or variants(T)",
		},
		{
			"fields of something that has none",
			"func walk<T>() {\n\tstatic for f in fields(T) {\n\t}\n}\nfunc main() {\n\twalk<int>();\n}\n",
			"int has no fields to walk",
		},
		{
			"variants of something that is not an enum",
			"struct S {\n\tint a;\n}\nfunc main() {\n\tstatic for v in variants(S) {\n\t}\n}\n",
			"S is not an enum, so it has no variants",
		},
		{
			"a static if that is not constant",
			"func main() {\n\tint n = 3;\n\tstatic if n == 3 {\n\t}\n}\n",
			"the condition of a static if must be known at compile time",
		},
		{
			"the handle used as a value",
			"struct S {\n\tint a;\n}\nfunc take(int x) {}\nfunc main() {\n\tstatic for f in fields(S) {\n\t\ttake(f);\n\t}\n}\n",
			"f is a static for variable",
		},
		{
			"a member the handle does not have",
			"struct S {\n\tint a;\n}\nfunc main() {\n\tstatic for f in fields(S) {\n\t\tint x = f.tag;\n\t}\n}\n",
			"a field has no tag",
		},
		{
			"a note type that is not a note",
			"struct S {\n\tint a;\n}\nfunc main() {\n\tstatic for f in fields(S) {\n\t\tconst r = f.note(S);\n\t}\n}\n",
			"note needs the type of a note",
		},
		{
			"fields outside a static for",
			"struct S {\n\tint a;\n}\nfunc main() {\n\tconst n = fields(S);\n}\n",
			"fields(T) only exists as the subject of a static for",
		},
		{
			"a payload of another enum",
			"enum A {\n\tX{int a;};\n}\nenum B {\n\tY{int b;};\n}\nfunc main() {\n\tA.X p = .{a: 1};\n\tB b = B(p);\n}\n",
			"is the data of a variant of A, not of B",
		},
		{
			"a payload of another enum as an optional value",
			"enum A {\n\tX{int a;};\n}\nenum B {\n\tY{int b;};\n}\nfunc main() {\n\tB b = .Y{b: 1};\n\t?A.X p = (?A.X)(b);\n}\n",
			"is the data of a variant of A, not of B",
		},
		{
			"something that is not a payload becomes an enum",
			"enum A {\n\tX{int a;};\n}\nfunc main() {\n\tA a = A(3);\n}\n",
			"only the data of one of its variants can become a A",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			out, err := check(t, c.src)
			if err == nil {
				t.Fatalf("expected an error, got success:\n%s", out)
			}
			if !strings.Contains(out, c.want) {
				t.Fatalf("expected %q in:\n%s", c.want, out)
			}
		})
	}
}

func TestSuggestsTheNoteKey(t *testing.T) {
	out, _ := check(t, "import \"tags\";\nstruct S {\n\tint a [tagz: skip];\n}\nfunc main() {}\n")
	if !strings.Contains(out, "did you mean tags") {
		t.Fatalf("expected a suggestion in:\n%s", out)
	}
}

func TestNotesParseAndCheck(t *testing.T) {
	src := "import \"tags\";\n" +
		"struct S {\n\tstring a [tags: \"x\", skip; tags2: 1];\n}\nfunc main() {}\n"
	out, err := check(t, src)
	if err == nil || !strings.Contains(out, "unknown note tags2") {
		t.Fatalf("expected an unknown note, got:\n%s", out)
	}
}

func TestRangeDiagnostics(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want string
	}{
		{"a step of zero", "func main() {\n\tfor i in step(0..4, 0) {\n\t}\n}\n", "the step of a range must be positive"},
		{"a negative step", "func main() {\n\tfor i in step(0..4, -1) {\n\t}\n}\n", "use rev(...) to count down"},
		{"rev of a number", "func main() {\n\tint n = 3;\n\tfor i in rev(n) {\n\t}\n}\n", "rev needs a range, an array or a slice"},
		{"a range that starts above its end", "func main() {\n\tfor i in 5..1 {\n\t}\n}\n", "wrap the range in rev(...)"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			out, err := check(t, c.src)
			if c.name == "a range that starts above its end" {
				if !strings.Contains(out, c.want) {
					t.Fatalf("expected %q in:\n%s", c.want, out)
				}
				return
			}
			if err == nil {
				t.Fatalf("expected an error, got success:\n%s", out)
			}
			if !strings.Contains(out, c.want) {
				t.Fatalf("expected %q in:\n%s", c.want, out)
			}
		})
	}
}

func TestWarningNamesTheGenericCallee(t *testing.T) {
	out, _ := check(t, "import \"std/conv\";\nfunc main() {\n\tconv.parseFloat<float>(\"1.5\");\n}\n")
	if !strings.Contains(out, "the result of conv.parseFloat is not used") {
		t.Fatalf("the warning names the function the user wrote:\n%s", out)
	}
}

func TestSubjectlessArmNamesTheCondition(t *testing.T) {
	out, _ := check(t, "func f(byte c) int {\n\treturn match {\n\t\tc == 1, '-' => 1;\n\t\t_ => 2;\n\t};\n}\nfunc main() {\n\tf(1);\n}\n")
	if !strings.Contains(out, "holds a condition, got untyped char") || strings.Contains(out, "operator ||") {
		t.Fatalf("the error talks about the arm, not a lowered operator:\n%s", out)
	}
}

func TestUnknownTypeNamesTheMissingImport(t *testing.T) {
	out, _ := check(t, "func f(io.Writer w) {}\nfunc main() {\n\tf(null);\n}\n")
	if !strings.Contains(out, "unknown type io.Writer") || !strings.Contains(out, "the module io is not imported") {
		t.Fatalf("the error should say that the module is not imported:\n%s", out)
	}
}

func TestPayloadNamedThroughItsModule(t *testing.T) {
	dir := t.TempDir()
	shapes := "#standalone\npublic enum Shape {\n\tDot;\n\tCircle{int r;};\n}\n"
	main := "import \"shapes\";\nfunc main() {\n\tshapes.Shape s = .Circle{r: 3};\n\t?*shapes.Shape.Circle c = (?*shapes.Shape.Circle)(&s);\n\t?shapes.Shape.Circle v = (?shapes.Shape.Circle)(s);\n\tshapes.Shape.Dot d = .{};\n\tshapes.Shape back = shapes.Shape(d);\n}\n"
	for name, src := range map[string]string{"shapes.wsp": shapes, "main.wsp": main} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	cmd := exec.Command(binary, "check")
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil && strings.Contains(string(out), "error") {
		t.Fatalf("a payload is named as module.Enum.Variant:\n%s", out)
	}
}
