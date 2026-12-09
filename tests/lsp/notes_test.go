package lsp

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const tagsFile = "#standalone\npublic note Rule {\n\tstring name;\n\tbool skip;\n\tint order;\n}\n"

func TestNotesInLSP(t *testing.T) {
	c := start(t)

	keys := c.openAs("main.wsp", map[string]string{"tags.wsp": tagsFile, "main.wsp": "import \"tags\";\nstruct S {\n\tint a [¦];\n}\nfunc main() {}\n"}).completion()
	if !slices.Contains(keys, "tags") {
		t.Errorf("a note offers the keys of the notes it can use: %v", keys)
	}

	fields := c.openAs("main.wsp", map[string]string{"tags.wsp": tagsFile, "main.wsp": "import \"tags\";\nstruct S {\n\tint a [tags: ¦];\n}\nfunc main() {}\n"}).completion()
	for _, want := range []string{"name", "skip", "order"} {
		if !slices.Contains(fields, want) {
			t.Errorf("a note offers its fields, lacks %q: %v", want, fields)
		}
	}

	rest := c.openAs("main.wsp", map[string]string{"tags.wsp": tagsFile, "main.wsp": "import \"tags\";\nstruct S {\n\tint a [tags: skip, ¦];\n}\nfunc main() {}\n"}).completion()
	if slices.Contains(rest, "skip") || !slices.Contains(rest, "name") {
		t.Errorf("a note offers only the fields it has not set: %v", rest)
	}

	value := c.openAs("main.wsp", map[string]string{"tags.wsp": tagsFile, "main.wsp": "import \"tags\";\nstruct S {\n\tint a [tags: order = ¦];\n}\nfunc main() {}\n"}).completion()
	if slices.Contains(value, "skip") || slices.Contains(value, "name") {
		t.Errorf("a value is not a field name: %v", value)
	}

	enumFields := c.openAs("main.wsp", map[string]string{"tags.wsp": tagsFile, "main.wsp": "import \"tags\";\nenum E {\n\tA{int x [tags: ¦];};\n}\nfunc main() {}\n"}).completion()
	if !slices.Contains(enumFields, "order") {
		t.Errorf("the fields of a variant take notes too: %v", enumFields)
	}
}

func TestNoteReferencesAndTokens(t *testing.T) {
	c := start(t)
	files := map[string]string{
		"tags.wsp": "#standalone\npublic note Rule {\n\tstring name;\n\tbool ski¦p;\n\tint order;\n}\n",
		"main.wsp": "import \"tags\";\nstruct S {\n\tint a [tags: skip];\n\tint b [tags: skip, order = 2];\n}\nfunc main() {}\n",
	}
	p := c.openAs("tags.wsp", files)
	refs := p.references()
	inMain := 0
	for _, r := range refs {
		if strings.HasSuffix(r.URI, "main.wsp") {
			inMain++
		}
	}
	if inMain != 2 {
		t.Errorf("the uses of a note field are references to it, got %d in main.wsp: %+v", inMain, refs)
	}

	main := c.openAs("main.wsp", map[string]string{"tags.wsp": tagsFile, "main.wsp": files["main.wsp"]})
	var keyTokens, fieldTokens int
	for _, tok := range main.semanticTokens() {
		if tok.line == 2 && tok.kind == "namespace" && tok.length == 4 {
			keyTokens++
		}
		if tok.line == 3 && tok.kind == "property" && (tok.length == 4 || tok.length == 5) {
			fieldTokens++
		}
	}
	if keyTokens != 1 || fieldTokens < 2 {
		t.Errorf("a note colors its key and its fields: key %d, fields %d, %+v", keyTokens, fieldTokens, main.semanticTokens())
	}
}

func TestCompletionUsesTheScopeOfItsOwnFile(t *testing.T) {
	c := start(t)
	files := map[string]string{
		"a.wsp": "struct Scanner {\n\tint idx;\n}\n\nfunc (*Scanner s) advance() byte {\n\ts.idx++;\n\ts¦\n}\n",
		"b.wsp": "func put(int w, int v) {\n\tw = v;\n\tv = w;\n\tw = v;\n\tv = w;\n\tw = v;\n\tv = w;\n\tw = v;\n}\n",
	}
	got := c.openAs("a.wsp", files).completion()
	if !slices.Contains(got, "s") {
		t.Errorf("the receiver of the method is offered: %v", got)
	}
	if slices.Contains(got, "w") || slices.Contains(got, "v") {
		t.Errorf("the parameters of a function of another file are not: %v", got)
	}
}

func TestImplicitDotInNestedMatchArms(t *testing.T) {
	c := start(t)
	head := "enum Token {\n\tObjectBegin;\n\tObjectEnd;\n\tInt{int i;};\n\tNull;\n}\nstruct S {\n\tbyte ch;\n}\n"
	cases := map[string]string{
		"flat":         head + "func f(*S s) Token {\n\treturn match s.ch {\n\t\t'{' => .ObjectBegin;\n\t\t_ => .¦\n\t};\n}\n",
		"nested":       head + "func f(*S s) Token {\n\treturn match s.ch {\n\t\t'{' => .ObjectBegin;\n\t\t_ => match {\n\t\t\ts.ch > 3 => .¦\n\t\t};\n\t};\n}\n",
		"nested open":  head + "func f(*S s) Token {\n\treturn match s.ch {\n\t\t'{' => .ObjectBegin;\n\t\t_ => match {\n\t\t\ts.ch > 3 => .¦\n\t\t}\n\t}\n}\n",
		"three levels": head + "func f(*S s) Token {\n\treturn match s.ch {\n\t\t'{' => .ObjectBegin;\n\t\t_ => match {\n\t\t\ts.ch > 3 => match s.ch {\n\t\t\t\t1 => .Null;\n\t\t\t\t_ => .¦\n\t\t\t}\n\t\t}\n\t}\n}\n",
		"fallible":     head + "func f(*S s) !Token {\n\treturn match s.ch {\n\t\t'{' => .ObjectBegin;\n\t\t_ => match {\n\t\t\ts.ch > 3 => .¦\n\t\t}\n\t}\n}\n",
	}
	for name, src := range cases {
		got := c.open(map[string]string{"main.wsp": src}).completion()
		if !slices.Contains(got, "ObjectEnd") {
			t.Errorf("%s: %v", name, got)
		}
	}
}

func TestVariantLiteralFieldsAfterReturnAndYield(t *testing.T) {
	c := start(t)
	head := "enum Token {\n\tObjectBegin;\n\tString{string raw;};\n\tInt{int i;};\n}\nstruct S {\n\tbyte ch;\n}\n"
	cases := map[string]string{
		"return":       head + "func f(*S s) Token {\n\treturn .String{¦};\n}\n",
		"var":          head + "func f(*S s) {\n\tToken t = .String{¦};\n}\n",
		"qualified":    head + "func f(*S s) {\n\tToken t = Token.String{¦};\n}\n",
		"arm":          head + "func f(*S s) Token {\n\treturn match s.ch {\n\t\t1 => .String{¦};\n\t\t_ => .Int{i: 1};\n\t};\n}\n",
		"yield":        head + "func f(*S s) Token {\n\treturn match s.ch {\n\t\t1 => {\n\t\t\ts.ch++;\n\t\t\tyield .String{¦};\n\t\t}\n\t\t_ => .Int{i: 1};\n\t};\n}\n",
		"yield nested": head + "func f(*S s) Token {\n\treturn match s.ch {\n\t\t1 => .Int{i: 1};\n\t\t_ => match {\n\t\t\ts.ch > 1 => {\n\t\t\t\ts.ch++;\n\t\t\t\tyield .String{¦};\n\t\t\t}\n\t\t}\n\t};\n}\n",
	}
	for name, src := range cases {
		got := c.open(map[string]string{"main.wsp": src}).completion()
		if !slices.Contains(got, "raw") && !slices.Contains(got, "i") {
			t.Errorf("%s: %v", name, got[:min(len(got), 8)])
		}
	}
}

func TestBindingsOfPipesAreCompleted(t *testing.T) {
	c := start(t)
	head := "import \"std/errors\";\n"
	cases := map[string]string{
		"defer! closed no semicolon": head + "func f() ! {\n\tdefer! |e| e = errors.annotate(e¦)\n\tint x = 1;\n}\n",
		"call closed no semicolon":   head + "func g(error e) error { return e; }\nfunc f(error e) ! {\n\terror x = g(e¦)\n\tint y = 1;\n}\n",
		"defer! full":                head + "func f() ! {\n\tdefer! |e| e = errors.annotate(e¦, \"x\");\n\tint x = 1;\n}\n",
		"defer! body":                head + "func f() ! {\n\tdefer! |e| {\n\t\te¦\n\t}\n\tint x = 1;\n}\n",
		"coalesce":                   head + "func g() !int { return 1; }\nfunc f() ! {\n\tint v = g() ?? |e| fail errors.annotate(e¦, \"x\");\n}\n",
		"if capture":                 head + "func g() ?int { return 1; }\nfunc f() {\n\tif g() |v| {\n\t\tv¦\n\t}\n}\n",
	}
	for name, src := range cases {
		got := c.open(map[string]string{"main.wsp": src}).completion()
		if !slices.Contains(got, "e") && !slices.Contains(got, "v") || name == "coalesce" && !slices.Contains(got, "e") {
			t.Errorf("%s: %v", name, got[:min(len(got), 8)])
		}
	}
}

func TestYieldInsideStatementBlocksKeepsTheArmType(t *testing.T) {
	c := start(t)
	head := "enum Token {\n\tObjectEnd;\n\tInt{int i;};\n\tFloat{float f;};\n}\nstruct S {\n\tbyte ch;\n}\n"
	cases := map[string]string{
		"char compare": head + "func f(*S s) Token {\n\treturn match s.ch {\n\t\t1 => .ObjectEnd;\n\t\t_ => match {\n\t\t\ts.ch > 1 => {\n\t\t\t\tif s.ch == '.' {\n\t\t\t\t\tyield .¦\n\t\t\t\t}\n\t\t\t\tyield .ObjectEnd;\n\t\t\t}\n\t\t}\n\t};\n}\n",
		"int compare":  head + "func f(*S s) Token {\n\treturn match s.ch {\n\t\t1 => .ObjectEnd;\n\t\t_ => match {\n\t\t\ts.ch > 1 => {\n\t\t\t\tif s.ch == 46 {\n\t\t\t\t\tyield .¦\n\t\t\t\t}\n\t\t\t\tyield .ObjectEnd;\n\t\t\t}\n\t\t}\n\t};\n}\n",
		"else":         head + "func f(*S s) Token {\n\treturn match s.ch {\n\t\t1 => .ObjectEnd;\n\t\t_ => match {\n\t\t\ts.ch > 1 => {\n\t\t\t\tif s.ch == 46 {\n\t\t\t\t\tyield .ObjectEnd;\n\t\t\t\t} else {\n\t\t\t\t\tyield .¦\n\t\t\t\t}\n\t\t\t}\n\t\t}\n\t};\n}\n",
		"loop":         head + "func f(*S s) Token {\n\treturn match s.ch {\n\t\t1 => .ObjectEnd;\n\t\t_ => match {\n\t\t\ts.ch > 1 => {\n\t\t\t\tloop s.ch < 3 {\n\t\t\t\t\ts.ch++;\n\t\t\t\t}\n\t\t\t\tyield .¦\n\t\t\t}\n\t\t}\n\t};\n}\n",
	}
	for name, src := range cases {
		got := c.open(map[string]string{"main.wsp": src}).completion()
		if !slices.Contains(got, "Int") {
			t.Errorf("%s: %v", name, got[:min(len(got), 8)])
		}
	}
}

func TestStatementMatchArmInYieldBlock(t *testing.T) {
	c := start(t)
	head := "enum Token {\n\tObjectEnd;\n\tBool{bool b;};\n\tString{string raw;};\n}\nstruct S {\n\tbyte ch;\n\tstring src;\n}\n"
	cases := map[string]string{
		"statement match in arm": head + "func f(*S s) Token {\n\treturn match s.ch {\n\t\t1 => .ObjectEnd;\n\t\t'\"' => {\n\t\t\tstring value = s.src;\n\t\t\tmatch value {\n\t\t\t\t\"true\", \"false\" => .¦\n\t\t\t}\n\t\t\tyield .String{raw: value};\n\t\t};\n\t\t_ => .ObjectEnd;\n\t};\n}\n",
	}
	for name, src := range cases {
		got := c.open(map[string]string{"main.wsp": src}).completion()
		if !slices.Contains(got, "Bool") {
			t.Errorf("%s: %v", name, got[:min(len(got), 8)])
		}
	}
}

func TestCompareAfterUnwrappedCall(t *testing.T) {
	c := start(t)
	src := "enum Token {\n\tEnd;\n\tNull;\n}\nstruct S {\n\tint i;\n}\nfunc (*S s) next() !Token {\n\treturn .End;\n}\nfunc f(*S s) ! {\n\tloop s.next()! != .¦ {}\n}\n"
	got := c.open(map[string]string{"main.wsp": src}).completion()
	if !slices.Contains(got, "End") {
		t.Errorf("%v", got[:min(len(got), 8)])
	}
}

func TestNoSelfInOwnInitializer(t *testing.T) {
	c := start(t)
	src := "func f(int decode) {\n\tint depth = de¦\n}\n"
	got := c.open(map[string]string{"main.wsp": src}).completion()
	if slices.Contains(got, "depth") || !slices.Contains(got, "decode") {
		t.Errorf("%v", got[:min(len(got), 8)])
	}
}

func TestYieldInAssignedMatch(t *testing.T) {
	c := start(t)
	head := "enum Token {\n\tEnd;\n\tKey{string raw;};\n}\nstruct S {\n\tbyte ch;\n}\n"
	cases := map[string]string{
		"assigned": head + "func f(*S s) {\n\tToken t = .End;\n\tt = match s.ch {\n\t\t1 => .End;\n\t\t_ => {\n\t\t\tif s.ch == 2 {\n\t\t\t\tyield .Ke¦\n\t\t\t}\n\t\t\tyield .End;\n\t\t};\n\t};\n}\n",
		"declared": head + "func f(*S s) {\n\tToken t = match s.ch {\n\t\t1 => .End;\n\t\t_ => {\n\t\t\tyield .Ke¦\n\t\t};\n\t};\n}\n",
	}
	for name, src := range cases {
		got := c.open(map[string]string{"main.wsp": src}).completion()
		if !slices.Contains(got, "Key") {
			t.Errorf("%s: %v", name, got[:min(len(got), 8)])
		}
	}
}

func TestStructLiteralHoverOnlyOnHeaderAndKeys(t *testing.T) {
	c := start(t)
	head := "struct P {\n\tint x;\n\tint y;\n}\n"
	body := func(at string) string {
		return head + "func main() {\n\tP p = P{" + at + "};\n}\n"
	}
	if got := c.open(map[string]string{"main.wsp": body("x:¦ 1, y: 2")}).hover(); got != "" {
		t.Errorf("gap hovered the literal: %q", got)
	}
	if got := c.open(map[string]string{"main.wsp": head + "func main() {\n\tP p = ¦P{x: 1, y: 2};\n}\n"}).hover(); got == "" {
		t.Errorf("the type name should still hover")
	}
	if got := c.open(map[string]string{"main.wsp": body("¦x: 1, y: 2")}).hover(); got == "" {
		t.Errorf("a key should still hover")
	}
}

func TestVariantLiteralHoverStopsAtBrace(t *testing.T) {
	c := start(t)
	head := "enum Token {\n\tEnd;\n\tKey{string raw;};\n}\n"
	for name, tc := range map[string]struct {
		line string
		on   bool
	}{
		"dot name":    {"Token t = .Ke¦y{raw: \"a\"};", true},
		"dot brace":   {"Token t = .Key¦{raw: \"a\"};", false},
		"dot inside":  {"Token t = .Key{ra¦w: \"a\"};", true},
		"dot gap":     {"Token t = .Key{raw:¦ \"a\"};", false},
		"named name":  {"Token t = Token.Ke¦y{raw: \"a\"};", true},
		"named brace": {"Token t = Token.Key¦{raw: \"a\"};", false},
	} {
		got := c.open(map[string]string{"main.wsp": head + "func main() {\n\t" + tc.line + "\n}\n"}).hover()
		if (got != "") != tc.on {
			t.Errorf("%s: hover %q", name, got)
		}
	}
}

func TestReturnWithNamedResult(t *testing.T) {
	c := start(t)
	head := "enum Token {\n\tEnd;\n\tNull;\n}\n"
	cases := map[string]string{
		"single": head + "func f(int x) !Token t {\n\tif x == 0 => return .¦\n\tt = .End;\n}\n",
		"pair":   head + "func f(int x) (int n, Token t) {\n\treturn 1, .¦\n}\n",
	}
	for name, src := range cases {
		got := c.open(map[string]string{"main.wsp": src}).completion()
		if !slices.Contains(got, "Null") {
			t.Errorf("%s: %v", name, got[:min(len(got), 8)])
		}
	}
}

func TestStdFilesDoNotReportDeadCode(t *testing.T) {
	c := start(t)
	path, err := filepath.Abs("../../std/math/ieee.wsp")
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Skip("no std checkout")
	}
	p := &project{c: c, dir: filepath.Dir(path), path: path, text: string(data)}
	c.notify("textDocument/didOpen", map[string]any{"textDocument": map[string]any{"uri": "file://" + path, "languageId": "wisp", "version": 1, "text": string(data)}})
	for _, d := range p.diagnostics() {
		if strings.Contains(d.Message, "never used") {
			t.Errorf("%d: %s", d.Range.Start.Line+1, d.Message)
		}
	}
}

func TestMatchArmPatternsOfAnUnwrappedSubject(t *testing.T) {
	c := start(t)
	head := "enum Token {\n\tObjectBegin;\n\tObjectEnd;\n\tInt{int i;};\n\tNull;\n}\nstruct S {\n\tbyte ch;\n}\nfunc (*S s) next() !Token => .Null;\n"
	cases := map[string]string{
		"arrow body":      head + "func f(*S s, int depth, limit) !int => match s.next()! {\n\t.¦\n};\n",
		"arrow body arm":  head + "func f(*S s, int depth, limit) !int => match s.next()! {\n\t.Null => 1;\n\t.¦\n};\n",
		"block body":      head + "func f(*S s) !int {\n\treturn match s.next()! {\n\t\t.¦\n\t};\n}\n",
		"statement match": head + "func f(*S s) ! {\n\tmatch s.next()! {\n\t\t.¦\n\t}\n}\n",
	}
	for name, src := range cases {
		got := c.open(map[string]string{"main.wsp": src}).completion()
		if !slices.Contains(got, "ObjectEnd") {
			t.Errorf("%s: %v", name, got)
		}
	}
}

func TestYieldInLoopInsideArmOfArrowFunction(t *testing.T) {
	c := start(t)
	head := "enum Token {\n\tArrayBegin;\n\tArrayEnd;\n\tInt{int i;};\n}\nenum Value {\n\tNull;\n\tInt{int i;};\n\tArray{[]Value items;};\n}\nstruct S {\n\tint i;\n}\nfunc (*S s) next() !Token => .ArrayEnd;\nfunc (*S s) peek() !Token => .ArrayEnd;\n"
	cases := map[string]string{
		"arrow":        head + "func value(*S s, int depth, limit) !Value => match s.next()! {\n\t.Int |i| => .Int{i: i.i};\n\t.ArrayBegin => {\n\t\tloop {\n\t\t\tlet p = s.peek()!;\n\t\t\tif p == .ArrayEnd {\n\t\t\t\ts.next()!;\n\t\t\t\tyield .¦\n\t\t\t}\n\t\t}\n\t}\n};\n",
		"block":        head + "func value(*S s, int depth, limit) !Value {\n\treturn match s.next()! {\n\t\t.Int |i| => .Int{i: i.i};\n\t\t.ArrayBegin => {\n\t\t\tloop {\n\t\t\t\tlet p = s.peek()!;\n\t\t\t\tif p == .ArrayEnd {\n\t\t\t\t\ts.next()!;\n\t\t\t\t\tyield .¦\n\t\t\t\t}\n\t\t\t}\n\t\t}\n\t};\n}\n",
		"simple arrow": head + "func value(*S s) !Value => match s.next()! {\n\t.ArrayBegin => {\n\t\tyield .¦\n\t}\n};\n",
	}
	for name, src := range cases {
		got := c.open(map[string]string{"main.wsp": src}).completion()
		if !slices.Contains(got, "Null") {
			t.Errorf("%s: %v", name, got)
		}
	}
}

func TestMatchOffersOnlyTheVariantsStillMissing(t *testing.T) {
	c := start(t)
	head := "enum Value {\n\tNull;\n\tBool{bool b;};\n\tInt{int i;};\n\tFloat{float f;};\n\tString{string s;};\n}\nfunc use(int n) {}\n"
	cases := []struct {
		name string
		src  string
		want []string
		not  []string
	}{
		{"arms with bindings", head + "func f(Value v) {\n\tmatch v {\n\t\t.Null => use(0);\n\t\t.Bool |b| => use(1);\n\t\t.Int |i| => use(i.i);\n\t\t.¦\n\t}\n}\n", []string{"Float", "String"}, []string{"Null", "Bool", "Int"}},
		{"several patterns in one arm", head + "func f(Value v) {\n\tmatch v {\n\t\t.Null, .Bool => use(0);\n\t\t.¦\n\t}\n}\n", []string{"Int", "Float", "String"}, []string{"Null", "Bool"}},
		{"arms with blocks", head + "func f(Value v) {\n\tmatch v {\n\t\t.Null => {\n\t\t\tuse(0);\n\t\t}\n\t\t.¦\n\t}\n}\n", []string{"Bool", "String"}, []string{"Null"}},
		{"an arrow function", head + "func f(Value v) int => match v {\n\t.Null => 1;\n\t.Bool |b| => 2;\n\t.¦\n};\n", []string{"Int", "String"}, []string{"Null", "Bool"}},
		{"a returned match", head + "func f(Value v) int {\n\treturn match v {\n\t\t.Null => 1;\n\t\t.¦\n\t};\n}\n", []string{"Int", "String"}, []string{"Null"}},
		{"a dereferenced pointer", head + "func f(*Value v) {\n\tmatch v@ {\n\t\t.Null => use(0);\n\t\t.Bool |b| => use(1);\n\t\t.¦\n\t}\n}\n", []string{"Int", "Float", "String"}, []string{"Null", "Bool"}},
		{"a dereferenced pointer, first arm", head + "func f(*Value v) {\n\tmatch v@ {\n\t\t.¦\n\t}\n}\n", []string{"Null", "Bool", "String"}, nil},
		{"the first arm", head + "func f(Value v) {\n\tmatch v {\n\t\t.¦\n\t}\n}\n", []string{"Null", "Bool", "String"}, nil},
		{"a value position keeps all", head + "func f(Value v) Value {\n\tmatch v {\n\t\t.Null => use(0);\n\t}\n\treturn .¦\n}\n", []string{"Null", "Bool", "String"}, nil},
	}
	for _, tc := range cases {
		got := c.open(map[string]string{"main.wsp": tc.src}).completion()
		for _, w := range tc.want {
			if !slices.Contains(got, w) {
				t.Errorf("%s: lacks %s: %v", tc.name, w, got)
			}
		}
		for _, n := range tc.not {
			if slices.Contains(got, n) {
				t.Errorf("%s: offers %s, which an arm already has: %v", tc.name, n, got)
			}
		}
	}
}

func TestMatchTypeAndStaticForCompletion(t *testing.T) {
	c := start(t)
	arms := "func f<T>(*T v) {\n\tmatch type v@ {\n\t\t¦\n\t}\n}\n"
	got := c.open(map[string]string{"main.wsp": arms}).completion()
	for _, w := range []string{"signed", "unsigned", "record", "union"} {
		if !slices.Contains(got, w) {
			t.Errorf("an arm of a match type lacks %s: %v", w, got)
		}
	}
	loop := "func f<T>(*T v) {\n\tstatic for x in ¦\n}\n"
	got = c.open(map[string]string{"main.wsp": loop}).completion()
	for _, w := range []string{"fields", "variants"} {
		if !slices.Contains(got, w) {
			t.Errorf("a static for lacks %s: %v", w, got)
		}
	}
}
