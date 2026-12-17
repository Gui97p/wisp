package lsp

import (
	"bytes"
	"encoding/json"
	"log"
	"maps"
	"os"
	"strings"
	"testing"
)

func TestCompletionOfGenericFunctionsHasSignatureAndParens(t *testing.T) {
	c := start(t)
	cases := map[string]string{
		"std":   "import \"std/hash\";\nfunc main() {\n\thash.o¦\n}\n",
		"local": "func pick<T>(T a, T b) T {\n\treturn a;\n}\nfunc main() {\n\tpi¦\n}\n",
	}
	for name, src := range cases {
		label := map[string]string{"std": "of", "local": "pick"}[name]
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
	rest := c.open(map[string]string{"main.wsp": pre + "func main() {\n\tmatch compare(5, 2) {\n\t\t.Greater => return;\n\t\t.¦\n\t}\n}\n"}).completion()
	if strings.Join(rest, ",") != "Less,Equal" {
		t.Errorf("an arm that is already there is not offered again, gave %v", rest)
	}
}

func TestDotCompletionInsideInTuple(t *testing.T) {
	c := start(t)
	pre := "enum Kind {\n\tLu;\n\tLl;\n}\nfunc kind(int c) Kind => .Lu;\n"
	bodies := []string{
		"func main() {\n\tbool b = kind(1) in (.¦\n}\n",
		"func main() {\n\tbool b = kind(1) in (.Lu, .¦\n}\n",
		"func main() {\n\tKind k = .Lu;\n\tbool b = k !in (.Lu, .¦\n}\n",
	}
	for _, body := range bodies {
		got := c.open(map[string]string{"main.wsp": pre + body}).completion()
		if strings.Join(got, ",") != "Lu,Ll" {
			t.Errorf("%q gave %v", body, got)
		}
	}
}

func TestResultWithAStartingValueAndAnArrow(t *testing.T) {
	c := start(t)
	valid := "import \"std/mem\";\nfunc twice(int x) int => x * 2;\nfunc a(int n) int r = n * 2 {\n\tr += 1;\n}\nfunc b(int n) int => n + 1;\nfunc c(int n) int plain => n + 1;\nfunc d(int n) int s = n + 1 => if s > 3 => s : 0;\nfunc e(int n) int s = n => s += 5;\nfunc f(int n) int s = n => twice(s);\nfunc g(int n) int s = n + 1 => s * 2;\nfunc h([]byte dst, []byte src) int n = len(src) => mem.copy(dst, src, n);\nfunc main() {}\n"
	for _, d := range c.open(map[string]string{"main.wsp": valid}).diagnostics() {
		if d.Severity == 1 {
			t.Errorf("a valid declaration reported: %s", d.Message)
		}
	}
}

func TestHashableConstraint(t *testing.T) {
	c := start(t)
	pre := "enum Color {\n\tRed;\n}\nstruct Point {\n\tint x, y;\n}\nfunc (Point a) eq(Point b) bool => a.x == b.x;\nfunc (Point a) hash() uint64 => uint64(a.x);\nstruct NoHash {\n\tint x;\n}\nfunc (NoHash a) eq(NoHash b) bool => a.x == b.x;\nstruct Plain {\n\tint x;\n}\nfunc key<Hashable K>(K a, K b) bool => a == b;\n"
	valid := []string{"key(1, 2)", "key(\"a\", \"b\")", "key(true, false)", "key(1.5, 2.5)", "key<float32>(1.0, 2.0)", "key(Color.Red, Color.Red)", "key(Point{x: 1, y: 2}, Point{x: 1, y: 2})", "key(&n, &n)", "key<uint8>(1, 2)"}
	for _, use := range valid {
		src := pre + "func main() {\n\tint n = 1;\n\t" + use + ";\n}\n"
		for _, d := range c.open(map[string]string{"main.wsp": src}).diagnostics() {
			if d.Severity == 1 && strings.Contains(d.Message, "Hashable") {
				t.Errorf("%s reported: %s", use, d.Message)
			}
		}
	}
	cases := map[string]string{
		"key(NoHash{x: 1}, NoHash{x: 1})": "func (NoHash a) hash() uint64",
		"key(Plain{x: 1}, Plain{x: 1})":   "to be hashed",
		"key([2]int{1, 2}, [2]int{1, 2})": "cannot be hashed",
	}
	for use, want := range cases {
		src := pre + "func main() {\n\t" + use + ";\n}\n"
		found := false
		for _, d := range c.open(map[string]string{"main.wsp": src}).diagnostics() {
			if d.Severity == 1 && strings.Contains(strings.Join(append([]string{d.Message}, relatedTexts(d)...), " "), want) {
				found = true
			}
		}
		if !found {
			t.Errorf("%s did not report %q", use, want)
		}
	}
}

func relatedTexts(d diagnostic) []string {
	return []string{d.Message}
}

func TestKindConstraints(t *testing.T) {
	c := start(t)
	pre := "enum Color {\n\tRed;\n}\nenum Shape {\n\tCircle { int r; };\n\tDot;\n}\nfunc label<Enum E>(E e) string => e.name();\nfunc address<Pointer P>(P p) uint => uint(p);\nfunc same<Pointer P>(P a, b) bool => a == b;\n"
	for _, use := range []string{"label(Color.Red)", "address(&n)", "same(&n, &n)", "label<Color>(Color.Red)"} {
		src := pre + "func main() {\n\tint n = 1;\n\t" + use + ";\n}\n"
		for _, d := range c.open(map[string]string{"main.wsp": src}).diagnostics() {
			if d.Severity == 1 {
				t.Errorf("%s reported: %s", use, d.Message)
			}
		}
	}
	cases := map[string]string{
		"label(3)":                  "int does not satisfy Enum",
		"label(Shape.Dot)":          "does not satisfy Enum",
		"address(3)":                "int does not satisfy Pointer",
		"address(maybe)":            "does not satisfy Pointer",
		"address<Color>(Color.Red)": "Color does not satisfy Pointer",
	}
	for use, want := range cases {
		src := pre + "func main() {\n\tint n = 1;\n\t?*int maybe = &n;\n\t" + use + ";\n}\n"
		found := false
		for _, d := range c.open(map[string]string{"main.wsp": src}).diagnostics() {
			if d.Severity == 1 && strings.Contains(d.Message, want) {
				found = true
			}
		}
		if !found {
			t.Errorf("%s did not report %q", use, want)
		}
	}
}

func TestUnselectedArmsOfAGenericMatchAreChecked(t *testing.T) {
	c := start(t)
	src := "func of<Hashable K>(K key) uint64 {\n\tmatch type key {\n\t\tsigned |k| => return truncate(uint64, k);\n\t\t*_ |k| => return uint64(p);\n\t\tenum |k| => return nothing(k);\n\t\t_ => return missing;\n\t}\n}\nfunc main() {\n\tint x = int(of(3));\n}\n"
	want := map[string]bool{"identifier p not declared": false, "identifier nothing not declared": false, "identifier missing not declared": false}
	for _, d := range c.open(map[string]string{"main.wsp": src}).diagnostics() {
		for message := range want {
			if d.Severity == 1 && strings.Contains(d.Message, message) {
				want[message] = true
			}
		}
	}
	for message, found := range want {
		if !found {
			t.Errorf("no error with %q", message)
		}
	}

	valid := "func of<Hashable K>(K key) uint64 {\n\tmatch type key {\n\t\tsigned |k| => return truncate(uint64, k);\n\t\t*_ |k| => return uint64(uint(k));\n\t\t_ => return 0;\n\t}\n}\nfunc main() {\n\tint x = int(of(3));\n}\n"
	for _, d := range c.open(map[string]string{"main.wsp": valid}).diagnostics() {
		if d.Severity == 1 {
			t.Errorf("a valid generic match reported: %s", d.Message)
		}
	}
}

func TestHashMethodOfAPrivateTypeIsCallableByGenericCode(t *testing.T) {
	c := start(t)
	lib := "public func key<Hashable K>(K k) uint64 => k.hash();\n"
	main := "import \"lib\";\n\nstruct P {\n\tint x;\n}\n\nfunc (P a) eq(P b) bool => a.x == b.x;\nfunc (P a) hash() uint64 => uint64(a.x);\n\nfunc main() {\n\tuint64 h = lib.key(P{x: 1});\n}\n"
	s := openSweep(t, c, "main.wsp", map[string]string{"main.wsp": main, "lib/lib.wsp": lib})
	for _, name := range []string{"main.wsp", "lib/lib.wsp"} {
		for _, d := range s.errorsOf(name) {
			t.Errorf("%s: a private type with a hash method was refused: %s", name, d.Message)
		}
	}
}

func TestGenericInlineKeepsTheImportsOfItsOwnFile(t *testing.T) {
	c := start(t)
	lib := "import \"std/hash\";\n\npublic struct Box<Hashable K> {\n\tpublic K value;\n}\n\npublic inline func (*Box<K> b) code(K key) uint64 => hash.of(key);\npublic inline func codeFree<Hashable K>(K key) uint64 => hash.of(key);\n"
	other := "public func unrelated() int => 1;\n"
	main := "import \"lib\";\n\nfunc main() {\n\tlib.Box<int> b = lib.Box<int>{value: 1};\n\tuint64 x = lib.codeFree(5);\n\tuint64 y = b.code(5);\n}\n"
	s := openSweep(t, c, "main.wsp", map[string]string{"main.wsp": main, "lib/lib.wsp": lib, "lib/other.wsp": other})
	for _, name := range []string{"main.wsp", "lib/lib.wsp"} {
		for _, d := range s.errorsOf(name) {
			t.Errorf("%s: %s", name, d.Message)
		}
	}
}

func TestBindingsInArmsUsePipesAndCastsToOptional(t *testing.T) {
	c := start(t)
	errorsOf := func(src string) []string {
		var out []string
		for _, d := range c.open(map[string]string{"main.wsp": src}).diagnostics() {
			if d.Severity == 1 {
				out = append(out, d.Message)
			}
		}
		return out
	}
	old := "func f(int x) int {\n\tmatch type x {\n\t\tint n => return n;\n\t\t_ => return 0;\n\t}\n}\nfunc main() {}\n"
	if got := errorsOf(old); len(got) == 0 || !strings.Contains(got[0], "written between pipes") {
		t.Errorf("the old binding was not refused: %v", got)
	}
	current := "func f(int x) int {\n\tmatch type x {\n\t\tint |n| => return n;\n\t\t_ => return 0;\n\t}\n}\nfunc main() {}\n"
	for _, message := range errorsOf(current) {
		t.Errorf("the new binding reported: %s", message)
	}

	pruned := "func f<Hashable K>(K key) bool {\n\tif (?Enum)(key) |e| {\n\t\treturn nothing(e);\n\t}\n\treturn false;\n}\nfunc main() {\n\tbool b = f(3);\n}\n"
	found := false
	for _, message := range errorsOf(pruned) {
		if strings.Contains(message, "identifier nothing not declared") {
			found = true
		}
	}
	if !found {
		t.Errorf("a typo in the branch of a cast that no instance takes was not found")
	}

	viaInstance := "func f<Hashable K>(K key) bool {\n\tif (?Enum)(key) |e| {\n\t\treturn int(e) > 0;\n\t}\n\treturn false;\n}\nfunc main() {\n\tbool a = f(3);\n\tbool b = f(\"s\");\n}\n"
	for _, message := range errorsOf(viaInstance) {
		t.Errorf("the body of a cast that no instance takes was analysed: %s", message)
	}

	valid := "interface Shape {\n\tfunc area() int;\n}\nstruct Square implements Shape {\n\tint side;\n}\nfunc (*Square s) area() int => s.side;\nfunc f(Shape s) int {\n\tif (?*Square)(s) |q| {\n\t\treturn q.side;\n\t}\n\treturn 0;\n}\nfunc main() {}\n"
	for _, message := range errorsOf(valid) {
		t.Errorf("a valid is reported: %s", message)
	}
}

func TestModuleHoverShowsItsDocOnly(t *testing.T) {
	c := start(t)
	lib := "/// Things for the tests, in a few words.\n\nimport \"std/errors\";\n\n/// Doubles.\npublic func twice(int x) int => x * 2;\n\npublic func pick<T>(T a, T b) T => a;\n"
	main := "import \"lib\";\n\nfunc main() {\n\tint a = li¦b.twice(2);\n\tint b = lib.pick<int>(1, 2);\n}\n"
	got := c.openAs("main.wsp", map[string]string{"main.wsp": main, "lib/lib.wsp": lib}).hover()
	if !strings.Contains(got, "Things for the tests") || strings.Contains(got, "twice") || strings.Contains(got, "pick") {
		t.Errorf("a module hover should give its doc and not its declarations: %q", got)
	}

	generic := "import \"lib\";\n\nfunc main() {\n\tint a = lib.twice(2);\n\tint b = li¦b.pick<int>(1, 2);\n}\n"
	got = c.openAs("main.wsp", map[string]string{"main.wsp": generic, "lib/lib.wsp": lib}).hover()
	if !strings.Contains(got, "Things for the tests") || strings.Contains(got, "func pick") {
		t.Errorf("the module part of a generic call should show the module: %q", got)
	}

	member := "import \"lib\";\n\nfunc main() {\n\tint b = lib.pi¦ck<int>(1, 2);\n}\n"
	got = c.openAs("main.wsp", map[string]string{"main.wsp": member, "lib/lib.wsp": lib}).hover()
	if !strings.Contains(got, "func pick") {
		t.Errorf("the name of a generic function should show the function: %q", got)
	}

	none := "import \"lib\";\n\nfunc main() {\n\tint a = li¦b.twice(2);\n}\n"
	got = c.openAs("main.wsp", map[string]string{"main.wsp": none, "lib/lib.wsp": "public func twice(int x) int => x * 2;\n"}).hover()
	if !strings.Contains(got, "An imported module") || strings.Contains(got, "twice") {
		t.Errorf("a module with no doc: %q", got)
	}
}

func TestImportGoesToTheMainFileOfTheModule(t *testing.T) {
	c := start(t)
	main := "import \"li¦b\";\n\nfunc main() {\n\tint a = lib.one();\n}\n"
	cases := map[string]map[string]string{
		"lib/lib.wsp": {"lib/a.wsp": "public func one() int => 1;\n", "lib/lib.wsp": "public func two() int => 2;\n", "lib/z.wsp": "public func three() int => 3;\n"},
		"lib/m.wsp":   {"lib/a.wsp": "public func one() int => 1;\n", "lib/m.wsp": "/// The doc.\n\npublic func two() int => 2;\n", "lib/z.wsp": "public func three() int => 3;\n"},
		"lib/a.wsp":   {"lib/z.wsp": "public func one() int => 1;\n", "lib/b.wsp": "public func two() int => 2;\n", "lib/a.wsp": "public func three() int => 3;\n"},
	}
	for want, files := range cases {
		files["main.wsp"] = main
		locations := c.openAs("main.wsp", files).definition()
		if len(locations) != 3 || !strings.HasSuffix(locations[0].URI, want) {
			t.Errorf("want %s first of 3, got %v", want, locations)
		}
	}
}

func TestModuleOfSeveralFilesIsAFolder(t *testing.T) {
	c := start(t)
	files := map[string]string{
		"lib/a.wsp": "/// The first part.\n\npublic func one() int => 1;\n",
		"lib/b.wsp": "/// The second part.\n\npublic func two() int => 2;\n",
	}
	main := "import \"li¦b\";\n\nfunc main() {\n\tint a = lib.one();\n}\n"
	files["main.wsp"] = main
	got := c.openAs("main.wsp", files).hover()
	if !strings.Contains(got, "Module folder") || strings.Contains(got, "Module file") || !strings.Contains(got, "a.wsp, b.wsp") || !strings.Contains(got, "The first part.") || !strings.Contains(got, "The second part.") {
		t.Errorf("the hover of an import of a folder: %q", got)
	}

	files["main.wsp"] = "import \"lib\";\n\nfunc main() {\n\tint a = li¦b.one();\n}\n"
	got = c.openAs("main.wsp", files).hover()
	if !strings.Contains(got, "The first part.") || !strings.Contains(got, "The second part.") {
		t.Errorf("the hover of a module name uses one file only: %q", got)
	}

	files["main.wsp"] = "import \"lib\";\n\nfunc main() {\n\tint a = lib.on¦e();\n}\n"
	p := c.openAs("main.wsp", files)
	if start, end := p.hoverRange(); end-start != len("one") {
		t.Errorf("the hover of a call marks %d characters, want %d", end-start, len("one"))
	}
}

func TestReferencesOfADeclaration(t *testing.T) {
	c := start(t)
	files := map[string]string{
		"lib/lib.wsp": "public struct Box {\n\tpublic int size;\n}\npublic func (Box b) grow() int => b.size + 1;\npublic func twice(int x) int => x * 2;\n",
		"main.wsp":    "import \"lib\";\n\nfunc local(int n) int => n;\n\nfunc main() {\n\tlib.Box b = lib.Box{size: 1};\n\tint a = lib.twice(b.size);\n\tint c = lib.twice(a) + local(a) + local(2);\n\tint d = b.grow();\n}\n",
	}
	cases := []struct {
		file, text string
		want       int
	}{
		{"main.wsp", "func lo¦cal", 3},
		{"lib/lib.wsp", "func tw¦ice", 3},
		{"main.wsp", "lib.tw¦ice(b.size)", 3},
		{"lib/lib.wsp", "public int si¦ze", 4},
		{"main.wsp", "b.si¦ze", 4},
		{"lib/lib.wsp", "func (Box b) gr¦ow", 2},
		{"lib/lib.wsp", "struct Bo¦x", 4},
	}
	for _, tc := range cases {
		src := files[tc.file]
		marker := strings.Replace(tc.text, "¦", "", 1)
		at := strings.Index(src, marker)
		if at < 0 {
			t.Fatalf("%q not in %s", marker, tc.file)
		}
		cursor := at + strings.Index(tc.text, "¦")
		withMark := map[string]string{}
		maps.Copy(withMark, files)
		withMark[tc.file] = src[:cursor] + "¦" + src[cursor:]
		p := c.openAs(tc.file, withMark)
		if got := p.references(); len(got) != tc.want {
			t.Errorf("references at %q: want %d, got %d: %v", tc.text, tc.want, len(got), got)
		}
		defs := p.definition()
		if len(defs) != 1 {
			t.Errorf("definition at %q: got %v", tc.text, defs)
		} else if declaration := strings.HasPrefix(tc.text, "func") || strings.HasPrefix(tc.text, "public") || strings.HasPrefix(tc.text, "struct"); declaration {
			before := src[:cursor]
			row := strings.Count(before, "\n")
			col := cursor - (strings.LastIndex(before, "\n") + 1)
			r := defs[0].Range
			if int(r.Start.Line) != row || int(r.Start.Character) > col || int(r.End.Character) <= col {
				t.Errorf("the definition at the name %q is %+v, which does not hold the cursor (line %d, column %d)", tc.text, r, row, col)
			}
		}
	}
}

func TestReferencesOfVariantsTypeParametersAndLabels(t *testing.T) {
	c := start(t)
	files := map[string]string{
		"lib/lib.wsp": "public enum Shape {\n\tCircle { int r };\n\tNone;\n}\npublic func id<T>(T x) T => x;\npublic func area(Shape s) int => match s {\n\t.Circle |c| => c.r;\n\t.None => 0;\n};\n",
		"main.wsp":    "import \"lib\";\n\nfunc main() {\n\tlib.Shape a = lib.Shape.Circle{r: 2};\n\tlib.Shape b = lib.Shape.None;\n\tint n = lib.id<int>(3);\n\tint k = lib.id(n);\n\t#loop for i in 0..3 {\n\t\tif i == 1 => continue #loop;\n\t}\n}\n",
	}
	cases := []struct {
		file, text string
		want       int
	}{
		{"lib/lib.wsp", "Circ¦le {", 3},
		{"lib/lib.wsp", ".Circ¦le |c|", 3},
		{"main.wsp", "Shape.Circ¦le{", 3},
		{"lib/lib.wsp", "No¦ne;", 3},
		{"main.wsp", "Shape.No¦ne", 3},
		{"lib/lib.wsp", "id<¦T>", 3},
		{"lib/lib.wsp", "(¦T x)", 3},
		{"lib/lib.wsp", "func i¦d<T>", 3},
		{"lib/lib.wsp", "{ int ¦r }", 3},
		{"lib/lib.wsp", "c.¦r;", 3},
		{"main.wsp", "{¦r: 2}", 3},
		{"main.wsp", "import \"li¦b\"", 7},
		{"main.wsp", "li¦b.Shape a", 7},
		{"main.wsp", "#lo¦op for", 2},
		{"main.wsp", "continue #lo¦op", 2},
	}
	for _, tc := range cases {
		src := files[tc.file]
		marker := strings.Replace(tc.text, "¦", "", 1)
		at := strings.Index(src, marker)
		if at < 0 {
			t.Fatalf("%q not in %s", marker, tc.file)
		}
		cursor := at + strings.Index(tc.text, "¦")
		withMark := map[string]string{}
		maps.Copy(withMark, files)
		withMark[tc.file] = src[:cursor] + "¦" + src[cursor:]
		p := c.openAs(tc.file, withMark)
		if got := p.references(); len(got) != tc.want {
			t.Errorf("references at %q: want %d, got %d: %v", tc.text, tc.want, len(got), got)
		}
	}
}

func TestBindingIsOfferedInAnArrowBody(t *testing.T) {
	c := start(t)
	pre := "func g(?int opt) int {\n\tint other = 1;\n"
	post := "\n\treturn 0;\n}\nfunc main() {}\n"
	for _, line := range []string{
		"\tif opt |val| => return v¦",
		"\tif opt |val| => v¦",
		"\tif opt |val| => ¦",
		"\tif opt |val| => return v¦;",
	} {
		got := c.openAs("main.wsp", map[string]string{"main.wsp": pre + line + post}).completion()
		found := false
		for _, name := range got {
			if name == "val" {
				found = true
			}
		}
		if !found {
			t.Errorf("%q does not offer the binding", line)
		}
	}
}

func TestHoverOfAnUnnamedResultInAGenericMethod(t *testing.T) {
	c := start(t)
	src := "struct S<K> {\n\tint n;\n}\nfunc (*S<K> s) f() ?K ¦_ {\n\treturn null;\n}\nfunc main() {}\n"
	got := c.openAs("main.wsp", map[string]string{"main.wsp": src}).hover()
	if strings.Contains(got, "_result") || !strings.Contains(got, "?K _") {
		t.Errorf("the lowered name of the result leaked: %q", got)
	}
}

func TestStartingValueThatTheArrowReplaces(t *testing.T) {
	c := start(t)
	warnings := func(src string) []string {
		var out []string
		for _, d := range c.open(map[string]string{"main.wsp": src}).diagnostics() {
			if d.Severity == 2 && strings.Contains(d.Message, "starting value") {
				out = append(out, d.Message)
			}
		}
		return out
	}
	unread := "func twice(int x) int => x * 2;\nfunc a(int k) int s = k => 7;\nfunc b(int k) int s = 0 => twice(k);\nfunc main() {}\n"
	if got := warnings(unread); len(got) != 2 {
		t.Errorf("two unread starting values were expected to be reported: %v", got)
	}
	read := "func twice(int x) int => x * 2;\nfunc a(int k) int s = k => s + 1;\nfunc b(int k) int s = k => s += 1;\nfunc c(int k) int plain => k + 1;\nfunc d(int k) int s = k => twice(s);\nfunc main() {}\n"
	if got := warnings(read); len(got) != 0 {
		t.Errorf("a starting value that is read was reported: %v", got)
	}
}

func TestCharIsNotCalculatedWith(t *testing.T) {
	c := start(t)
	errorsOf := func(body string) []string {
		src := "func main() {\n\tchar a = 'a';\n\t" + body + "\n}\n"
		var out []string
		for _, d := range c.open(map[string]string{"main.wsp": src}).diagnostics() {
			if d.Severity == 1 {
				out = append(out, d.Message)
			}
		}
		return out
	}
	for _, body := range []string{"char d = a + 1;", "a++;", "char d = 65;", "int i = a;", "uint32 u = a;", "bool x = a == 65;", "char d = char(0xD800);", "byte b = 'é';"} {
		if len(errorsOf(body)) == 0 {
			t.Errorf("%q was accepted", body)
		}
	}
	for _, body := range []string{"int i = int(a) + 1;", "char d = char(98);", "bool x = a < 'b';", "byte b = 'z';", "int n = 'A';", "let c = 'x';"} {
		for _, message := range errorsOf(body) {
			t.Errorf("%q reported: %s", body, message)
		}
	}
}

func TestConstantAndOperatorRules(t *testing.T) {
	c := start(t)
	for _, body := range []string{
		"int x = 1; int a = x << 64;",
		"uint8 x = 1; uint8 a = x << 9;",
		"int a = 1 << 70;",
		"uint8 a = 255 + 1;",
		"uint a = 0 - 1;",
		"uint u = 5; uint a = -u;",
		"int a = 1; bool b = a == 1 == true;",
	} {
		src := "func main() {\n\t" + body + "\n}\n"
		found := false
		for _, d := range c.open(map[string]string{"main.wsp": src}).diagnostics() {
			if d.Severity == 1 {
				found = true
			}
		}
		if !found {
			t.Errorf("%q was accepted", body)
		}
	}
	for _, body := range []string{"int a = 5; bool b = a & 1 == 1 && a | 2 != 0;", "int x = 1; int a = x << 63;", "uint32 a = ~0;", "int a = 1; bool b = (a == 1) == true && a < 3;"} {
		src := "func main() {\n\t" + body + "\n}\n"
		for _, d := range c.open(map[string]string{"main.wsp": src}).diagnostics() {
			if d.Severity == 1 {
				t.Errorf("%q reported: %s", body, d.Message)
			}
		}
	}
}

func TestDotCompletionInMatchInsideAStructField(t *testing.T) {
	c := start(t)
	pre := "enum Kind byte {\n\tIdent;\n\tLoop;\n\tIf;\n}\nstruct Token {\n\tKind kind;\n\tuint32 start, end;\n}\n"
	bodies := []string{
		"func a(string text) Token => .{kind: match text {\n\t\"loop\" => .Loop;\n\t_ => .¦\n}};\n",
		"func b(string text) Token {\n\treturn .{kind: match text {\n\t\t\"loop\" => .Loop;\n\t\t_ => .¦\n\t}};\n}\n",
		"func c(string text) {\n\tToken t = .{kind: match text {\n\t\t\"loop\" => .¦\n\t\t_ => .Ident;\n\t}};\n}\n",
	}
	for _, body := range bodies {
		got := c.open(map[string]string{"main.wsp": pre + body + "func main() {}\n"}).completion()
		if strings.Join(got, ",") != "Ident,Loop,If" {
			t.Errorf("%q gave %v", body, got)
		}
	}
}
