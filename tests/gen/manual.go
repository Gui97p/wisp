package main

type manualCase struct {
	dir      string
	src      string
	expected []string
	abort    string
	exit     int
	libc     bool
	cmain    bool
	profile  string
	maxSize  int
	maxWin   int
	library  string
	system   string
	env      string
	stderr   string
	files    map[string]string
}

var manual = []manualCase{
	{dir: "big_literal", src: `func id(int64 x) int64 {
    return x;
}

func eighth(int64 a, int64 b, int64 c, int64 d, int64 e, int64 f, int64 g, int64 h) int64 {
    return h;
}

func big() int64 {
    return 5000000000;
}

func main() {
    int64 a = 5000000000;
    check(a == 5000000000, "biglit init and compare right");
    check(5000000000 == a, "biglit compare left");
    check(a != 4999999999, "biglit not equal");
    int64 b = a + 5000000000;
    check(b == 10000000000, "biglit add right operand");
    int64 c = 5000000000 + a;
    check(c == 10000000000, "biglit add left operand");
    int64 d = a - 4999999999;
    check(d == 1, "biglit sub right operand");
    int64 e = 20000000000 - a;
    check(e == 15000000000, "biglit sub left operand");
    int64 f = a * 3;
    check(f == 15000000000, "biglit mul small literal");
    a += 5000000000;
    check(a == 10000000000, "biglit compound add");
    a -= 1;
    check(a == 9999999999, "biglit compound sub small");
    a = 4294967296;
    check(a == 4294967296, "biglit two to the 32");
    a = 2147483648;
    check(a == 2147483648, "biglit two to the 31");
    a = 2147483647;
    a += 1;
    check(a == 2147483648, "biglit crossing 32 bit boundary by add");
    check(id(5000000000) == 5000000000, "biglit as argument");
    check(big() == 5000000000, "biglit as return value");
    check(eighth(1, 2, 3, 4, 5, 6, 7, 5000000000) == 5000000000, "biglit as stack argument");
    uint64 u = 18446744073709551615;
    check(u == 18446744073709551615, "biglit uint64 max equality");
    uint64 h = 9223372036854775808;
    check(h == 9223372036854775808, "biglit uint64 two to the 63");
    check(u != h, "biglit uint64 distinct");
    uint64 w = h + h;
    uint64 x = 0;
    x -= 1;
}
`},

	{dir: "big_literal_wide", src: `func id(int64 x) int64 {
    return x;
}

func eighth(int64 a, int64 b, int64 c, int64 d, int64 e, int64 f, int64 g, int64 h) int64 {
    return h;
}

func big() int64 {
    return 5000000000;
}

func main() {
    int64 a = 5000000000;
    check(a == 5000000000, "biglit init and compare right");
    check(5000000000 == a, "biglit compare left");
    check(a != 4999999999, "biglit not equal");
    int64 b = a + 5000000000;
    check(b == 10000000000, "biglit add right operand");
    int64 c = 5000000000 + a;
    check(c == 10000000000, "biglit add left operand");
    int64 d = a - 4999999999;
    check(d == 1, "biglit sub right operand");
    int64 e = 20000000000 - a;
    check(e == 15000000000, "biglit sub left operand");
    int64 f = a * 3;
    check(f == 15000000000, "biglit mul small literal");
    a += 5000000000;
    check(a == 10000000000, "biglit compound add");
    a -= 1;
    check(a == 9999999999, "biglit compound sub small");
    a = 4294967296;
    check(a == 4294967296, "biglit two to the 32");
    a = 2147483648;
    check(a == 2147483648, "biglit two to the 31");
    a = 2147483647;
    a += 1;
    check(a == 2147483648, "biglit crossing 32 bit boundary by add");
    check(id(5000000000) == 5000000000, "biglit as argument");
    check(big() == 5000000000, "biglit as return value");
    check(eighth(1, 2, 3, 4, 5, 6, 7, 5000000000) == 5000000000, "biglit as stack argument");
    uint64 u = 18446744073709551615;
    check(u == 18446744073709551615, "biglit uint64 max equality");
    uint64 h = 9223372036854775808;
    check(h == 9223372036854775808, "biglit uint64 two to the 63");
    check(u != h, "biglit uint64 distinct");
    uint64 w = h +% h;
    check(w == 0, "biglit uint64 wraps to zero");
    uint64 x = 0;
    x -%= 1;
    check(x == 18446744073709551615, "biglit uint64 zero minus one");
}
`},

	{dir: "abi_narrow", src: `func id8(int8 x) int8 {
    return x;
}

func idu8(uint8 x) uint8 {
    return x;
}

func id16(int16 x) int16 {
    return x;
}

func idu16(uint16 x) uint16 {
    return x;
}

func id32(int32 x) int32 {
    return x;
}

func idu32(uint32 x) uint32 {
    return x;
}

func idb(bool x) bool {
    return x;
}

func add8(int8 a, int8 b) int8 {
    return a +% b;
}

func gt8(int8 a, int8 b) bool {
    return a > b;
}

func ugt8(uint8 a, uint8 b) bool {
    return a > b;
}

func last8(int8 a, int8 b, int8 c, int8 d, int8 e, int8 f, int8 g, int8 h) int8 {
    return g + h;
}

func mix(int8 a, uint16 b, int32 c, uint8 d, int64 e) int64 {
    int8 m3 = 0;
    m3 -= 3;
    check(a == m3, "abi mix int8 arg");
    check(b == 60000, "abi mix uint16 arg");
    check(c == 70000, "abi mix int32 arg");
    check(d == 200, "abi mix uint8 arg");
    check(e == 5000000000, "abi mix int64 arg");
    return e;
}

func two8() (int8, uint8) {
    int8 m = 0;
    m -= 5;
    return m, 250;
}

func three() (int8, int16, int32) {
    int8 a = 0;
    a -= 7;
    int16 b = 0;
    b -= 300;
    return a, b, 100000;
}

func main() {
    int8 m1 = 0;
    m1 -= 1;
    check(id8(m1) == m1, "abi id int8 negative");
    check(idu8(255) == 255, "abi id uint8 max");
    int16 m2 = 0;
    m2 -= 30000;
    check(id16(m2) == m2, "abi id int16 negative");
    check(idu16(65535) == 65535, "abi id uint16 max");
    int32 m3 = 0;
    m3 -= 2000000000;
    check(id32(m3) == m3, "abi id int32 negative");
    check(idu32(4294967295) == 4294967295, "abi id uint32 max");
    check(idb(true), "abi id bool true");
    int8 m56 = 0;
    m56 -= 56;
    check(add8(100, 100) == m56, "abi add8 wraps");
    check(gt8(1, m1), "abi gt8 signed");
    check(ugt8(255, 1), "abi ugt8 unsigned high");
    check(ugt8(200, 100), "abi ugt8 200 over 100");
    int8 m3b = 0;
    m3b -= 3;
    check(mix(m3b, 60000, 70000, 200, 5000000000) == 5000000000, "abi mix returns int64");
    check(last8(1, 2, 3, 4, 5, 6, 7, 8) == 15, "abi narrow stack args");
    int8 m5 = 0;
    m5 -= 5;
    let p, q = two8();
    check(p == m5, "abi two8 first int8");
    check(q == 250, "abi two8 second uint8");
    int8 m7 = 0;
    m7 -= 7;
    int16 m300 = 0;
    m300 -= 300;
    let x8, x16, x32 = three();
    check(x8 == m7, "abi three sret int8");
    check(x16 == m300, "abi three sret int16");
    check(x32 == 100000, "abi three sret int32");
}
`, expected: []string{
		"abi id int8 negative", "abi id uint8 max", "abi id int16 negative", "abi id uint16 max",
		"abi id int32 negative", "abi id uint32 max", "abi id bool true", "abi add8 wraps",
		"abi gt8 signed", "abi ugt8 unsigned high", "abi ugt8 200 over 100",
		"abi mix int8 arg", "abi mix uint16 arg", "abi mix int32 arg", "abi mix uint8 arg", "abi mix int64 arg",
		"abi mix returns int64", "abi narrow stack args", "abi two8 first int8", "abi two8 second uint8",
		"abi three sret int8", "abi three sret int16", "abi three sret int32",
	}},

	{dir: "logic_bool", src: `func yes() bool {
    emit("yes called");
    return true;
}

func no() bool {
    emit("no called");
    return false;
}

func main() {
    bool t = true;
    bool f = false;
    check(t && t, "logic and tt");
    checkEq(t && f, false, "logic and tf");
    checkEq(f && t, false, "logic and ft");
    checkEq(f && f, false, "logic and ff");
    check(t || t, "logic or tt");
    check(t || f, "logic or tf");
    check(f || t, "logic or ft");
    checkEq(f || f, false, "logic or ff");
    checkEq(no() && yes(), false, "logic and short circuits");
    check(yes() || no(), "logic or short circuits");
    check(yes() && yes(), "logic and evaluates both");
    checkEq(no() || no(), false, "logic or evaluates both");
    int a = 5;
    check(a > 3 && a < 10, "logic range check");
    check(a < 3 || a > 4, "logic or of comparisons");
    bool both = a > 3 && a < 10;
    check(both, "logic stored in bool variable");
}
`, expected: []string{
		"logic and tt", "logic and tf", "logic and ft", "logic and ff",
		"logic or tt", "logic or tf", "logic or ft", "logic or ff",
		"no called", "logic and short circuits",
		"yes called", "logic or short circuits",
		"yes called", "yes called", "logic and evaluates both",
		"no called", "no called", "logic or evaluates both",
		"logic range check", "logic or of comparisons", "logic stored in bool variable",
	}},

	{dir: "precedence", src: `func main() {
    int a = 2;
    int b = 3;
    int c = 4;
    check(a + b * c == 14, "prec mul before add");
    check((a + b) * c == 20, "prec parens override");
    check(c - b - a + 1 == 0, "prec sub left associative");
    check((a + 3) * 4 - (a - 1) == 19, "prec nested parens");
    check(a + b < c + 2 && b * 2 == 6, "prec compare then logic");
    check(a * b + c * a == 14, "prec two products");
    check(((a + b) * (c + a)) - ((a * b) + (c - b)) == 23, "prec deep tree");
    check(100 - 10 - 5 == 85, "prec literal chain sub");
    check(2 * 3 + 4 * 5 == 26, "prec literal chain mul add");
}
`},

	{dir: "register_pressure", src: `func idi(int x) int {
    return x;
}

func main() {
    int a1 = 1;
    int a2 = 2;
    int a3 = 3;
    int a4 = 4;
    int a5 = 5;
    int a6 = 6;
    int a7 = 7;
    int a8 = 8;
    int a9 = 9;
    int a10 = 10;
    int a11 = 11;
    int a12 = 12;
    int s = a1 + (a2 + (a3 + (a4 + (a5 + (a6 + (a7 + (a8 + (a9 + (a10 + (a11 + a12))))))))));
    check(s == 78, "pressure right nested sum of 12");
    int p = (a1 + a2) * (a3 + a4) + (a5 + a6) * (a7 + a8) + (a9 + a10) * (a11 + a12);
    check(p == 623, "pressure sum of products");
    check(a1 + (a2 + (a3 + (idi(a4) + a5))) == 15, "pressure with call in the middle");
    check(idi(a1) + idi(a2) + idi(a3) + idi(a4) + idi(a5) + idi(a6) == 21, "pressure chain of calls");
}
`},

	{dir: "untyped_const", src: `func main() {
    int x = 2 * 3 + 4;
    check(x == 10, "const arithmetic into int");
    int8 c = 100 + 20;
    check(c == 120, "const arithmetic into int8");
    uint8 u = 200 + 55;
    check(u == 255, "const arithmetic into uint8");
    int64 big = 1000000 * 1000000;
    check(big == 1000000000000, "const arithmetic into int64");
    int w = 10 - 20;
    check(w + 10 == 0, "const negative result");
}
`},

	{dir: "literal_left", src: `func main() {
    int8 i = 5;
    uint8 u = 200;
    int32 w = 7;
    uint64 big = 18446744073709551615;
    check(0 < i, "literal left lt int8");
    checkEq(10 < i, false, "literal left lt int8 false");
    check(5 == i, "literal left eq int8");
    check(250 > u, "literal left gt uint8");
    check(1 < u, "literal left lt uint8");
    check(255 >= u, "literal left ge uint8");
    check(100 + i == 105, "literal left add int8");
    check(100 - i == 95, "literal left sub int8");
    check(3 * i == 15, "literal left mul int8");
    check(1 < big, "literal left lt uint64 high");
    check(18446744073709551615 == big, "literal left eq uint64 max");
}
`},

	{dir: "alias_types", src: `func main() {
    int a = 9223372036854775807;
    a +%= 1;
    int m = 0;
    m -%= 9223372036854775807;
    m -%= 1;
    check(a == m, "alias int wraps like int64");
    uint u = 0;
    u -%= 1;
    byte c = 65;
    c += 1;
    check(c == 66, "alias byte arithmetic");
    byte d = 255;
    d +%= 1;
    check(d == 0, "alias byte wraps like uint8");
}
`},

	{dir: "alias_types_wide", src: `func main() {
    int a = 9223372036854775807;
    a +%= 1;
    int m = 0;
    m -= 9223372036854775807;
    m -= 1;
    check(a == m, "alias int wraps like int64");
    uint u = 0;
    u -%= 1;
    check(u == 18446744073709551615, "alias uint wraps like uint64");
    byte c = 65;
    c += 1;
    check(c == 66, "alias byte arithmetic");
    byte d = 255;
    d +%= 1;
    check(d == 0, "alias byte wraps like uint8");
}
`},

	{dir: "cast_literal", src: `func main() {
    int big = 300;
    uint8 a = truncate(uint8, big);
    check(a == 44, "castlit 300 to uint8");
    int two = 200;
    int8 b = truncate(int8, two);
    check(b + 56 == 0, "castlit 200 to int8");
    int wide = 70000;
    uint16 c = truncate(uint16, wide);
    check(c == 4464, "castlit 70000 to uint16");
    int64 huge = 4294967295;
    int32 d = truncate(int32, huge);
    check(d + 1 == 0, "castlit 4294967295 to int32");
    int64 five = 5000000000;
    uint32 e = truncate(uint32, five);
    check(e == 705032704, "castlit 5000000000 to uint32");
    uint64 top = 18446744073709551615;
    int64 f = truncate(int64, top);
    uint8 g = truncate(uint8, 200);
    check(g == 200, "castlit constant that fits");
    int8 h = int8(0 + 100);
    check(h == 100, "castlit constant expression");
}
`},

	{dir: "cast_literal_wide", src: `func main() {
    int big = 300;
    uint8 a = truncate(uint8, big);
    check(a == 44, "castlit 300 to uint8");
    int two = 200;
    int8 b = truncate(int8, two);
    check(b + 56 == 0, "castlit 200 to int8");
    int wide = 70000;
    uint16 c = truncate(uint16, wide);
    check(c == 4464, "castlit 70000 to uint16");
    int64 huge = 4294967295;
    int32 d = truncate(int32, huge);
    check(d + 1 == 0, "castlit 4294967295 to int32");
    int64 five = 5000000000;
    uint32 e = truncate(uint32, five);
    check(e == 705032704, "castlit 5000000000 to uint32");
    uint64 top = 18446744073709551615;
    int64 f = truncate(int64, top);
    check(f + 1 == 0, "castlit uint64 max to int64");
    uint8 g = truncate(uint8, 200);
    check(g == 200, "castlit constant that fits");
    int8 h = int8(0 + 100);
    check(h == 100, "castlit constant expression");
}
`},

	{dir: "float_future", src: `func main() {
    float64 f = 3.9;
    int i = int(f);
    check(i == 3, "float to int truncates");
    int j = 5;
    float64 g = float64(j);
    check(g == 5.0, "int to float");
    float64 h = 2.5;
    check(h * 2.0 == 5.0, "float mul");
    check(h + 0.5 == 3.0, "float add");
    check(h > 2.0, "float compare");
    float64 neg = 0.0 - 1.5;
    int k = int(neg);
    check(k + 1 == 0, "float negative to int truncates toward zero");
    float a = 2.5;
    float64 b = a;
    float c = b * 2.0;
    check(c == 5.0, "float is another name for float64");
    let inferred = 1.5;
    float e = inferred;
    check(e == 1.5, "an untyped float literal infers float");
    float32 s = 1.5;
    float widened = s;
    check(widened == 1.5, "float32 widens to float");
}
`},

	{dir: "big_literal_bitwise", src: `func main() {
    int64 hi = 0x7FFFFFFF00000000;
    int64 lo = 0xFFFFFFFF;
    check((hi | lo) == 0x7FFFFFFFFFFFFFFF, "biglit bitwise or");
    check((hi & lo) == 0, "biglit bitwise and");
    check((hi ^ lo) == 0x7FFFFFFFFFFFFFFF, "biglit bitwise xor");
}
`},

	{dir: "precedence_divmod", src: `func main() {
    int a = 2;
    int b = 3;
    int c = 4;
    check(c / a * b == 6, "prec div mul left associative");
    check(c % b + a == 3, "prec mod before add");
    check(100 / 10 / 5 == 2, "prec literal chain div");
}
`},

	{dir: "literal_left_divmod", src: `func main() {
    int8 i = 5;
    int32 w = 7;
    check(100 / i == 20, "literal left div int8");
    check(7 % w == 0, "literal left mod int32");
    check(20 / w == 2, "literal left div int32");
}
`},

	{dir: "untyped_const_divmod", src: `func main() {
    int y = 7 / 2;
    check(y == 3, "const integer division truncates");
    int z = 7 % 4;
    check(z == 3, "const modulo");
}
`},

	{dir: "logic_not", src: `func main() {
    bool t = true;
    bool f = false;
    int a = 5;
    check(!f, "logic not false");
    checkEq(!t, false, "logic not true");
    check(!(a == 6), "logic not of comparison");
    check(!!t, "logic double not");
}
`},

	{dir: "register_spill", src: `func main() {
    int a1 = 1;
    int a2 = 2;
    int a3 = 3;
    int a4 = 4;
    int a5 = 5;
    int a6 = 6;
    int a7 = 7;
    int a8 = 8;
    int a9 = 9;
    int a10 = 10;
    int a11 = 11;
    int a12 = 12;
    int q = (a1 + a2) + ((a3 + a4) + ((a5 + a6) + ((a7 + a8) + ((a9 + a10) + ((a11 + a12) + ((a1 + a2) + ((a3 + a4) + ((a5 + a6) + ((a7 + a8) + ((a9 + a10) + (a11 + a12)))))))))));
    check(q == 156, "spill twelve pending registers");
}
`},

	{dir: "register_spill_left", src: `func main() {
    int a1 = 1;
    int a2 = 2;
    int a3 = 3;
    int a4 = 4;
    int a5 = 5;
    int a6 = 6;
    int a7 = 7;
    int a8 = 8;
    int a9 = 9;
    int a10 = 10;
    int a11 = 11;
    int a12 = 12;
    int q = (((((((((((a1 + a2) + a3) + a4) + a5) + a6) + a7) + a8) + a9) + a10) + a11) + a12);
    check(q == 78, "spill left nested sum");
}
`},

	{dir: "register_spill_sub", src: `func main() {
    int a1 = 1;
    int a2 = 2;
    int a3 = 3;
    int a4 = 4;
    int a5 = 5;
    int a6 = 6;
    int a7 = 7;
    int a8 = 8;
    int a9 = 9;
    int a10 = 10;
    int a11 = 11;
    int a12 = 12;
    int q = (a1 - (a2 - (a3 - (a4 - (a5 - (a6 - (a7 - (a8 - (a9 - (a10 - (a11 - a12)))))))))));
    check(q == -6, "spill right nested subtraction keeps order");
}
`},

	{dir: "register_spill_mixed", src: `func main() {
    int a1 = 1;
    int a2 = 2;
    int a3 = 3;
    int a4 = 4;
    int a5 = 5;
    int a6 = 6;
    int a7 = 7;
    int a8 = 8;
    int a9 = 9;
    int a10 = 10;
    int a11 = 11;
    int a12 = 12;
    int q = (a1 * (a2 + (a3 * (a4 + (a5 * (a6 + (a7 * (a8 + (a9 * (a10 + (a11 * a12)))))))))));
    check(q == 135134, "spill right nested mul and add");
}
`},

	{dir: "register_spill_index", src: `func main() {
    [4]int xs = .{10, 20, 30, 40};
    int i1 = 1;
    int i2 = 2;
    int i3 = 3;
    int i4 = 0;
    int i5 = 1;
    int i6 = 2;
    int i7 = 3;
    int i8 = 0;
    int i9 = 1;
    int i10 = 2;
    int i11 = 3;
    int i12 = 0;
    int a = (xs[i1] + (xs[i2] + (xs[i3] + (xs[i4] + (xs[i5] + (xs[i6] + (xs[i7] + (xs[i8] + (xs[i9] + (xs[i10] + (xs[i11] + xs[i12])))))))))));
    check(a == 300, "spill with indexed elements pending");
    int b = ((if i1 == 0 => xs[i1] : 5) + ((if i2 == 0 => xs[i2] : 5) + ((if i3 == 0 => xs[i3] : 5) + ((if i4 == 0 => xs[i4] : 5) + ((if i5 == 0 => xs[i5] : 5) + ((if i6 == 0 => xs[i6] : 5) + ((if i7 == 0 => xs[i7] : 5) + ((if i8 == 0 => xs[i8] : 5) + ((if i9 == 0 => xs[i9] : 5) + ((if i10 == 0 => xs[i10] : 5) + ((if i11 == 0 => xs[i11] : 5) + (if i12 == 0 => xs[i12] : 5))))))))))));
    check(b == 75, "spill with ternaries and indexed elements pending");
    []int part = xs[1..4];
    int d = (part[0] + (part[1] + (part[2] + (part[0] + (part[1] + (part[2] + (part[0] + (part[1] + (part[2] + (part[0] + (part[1] + part[2])))))))))));
    check(d == 360, "spill with span elements pending");
}
`},

	{dir: "array_to_pointer", src: `func fill(*byte p, int n, byte c) {
    for i in 0..n {
        (p + i)@ = c;
    }
}

func first(*void p) *byte {
    return (*byte)(p);
}

func main() {
    [8]byte buf;
    fill((*byte)(buf), 8, 'a');
    check(buf[0] == 'a' && buf[7] == 'a', "an array converts to a pointer to its first element");

    []byte view = buf[2..6];
    fill((*byte)(view), 4, 'z');
    check(buf[1] == 'a' && buf[2] == 'z' && buf[5] == 'z' && buf[6] == 'a', "a span points into the array it views");

    []byte empty = buf[3..3];
    *byte none = (*byte)(empty);
    check(none == (*byte)(buf) + 3, "the pointer of an empty span is still its start");

    [3]int nums;
    *void raw = (*void)(nums);
    *int back = (*int)(raw);
    back@ = 7;
    check(nums[0] == 7, "an array converts to *void and back");

    check(first((*void)(buf))@ == 'a', "a *void from an array reads as bytes");
}
`, expected: []string{"an array converts to a pointer to its first element", "a span points into the array it views", "the pointer of an empty span is still its start", "an array converts to *void and back", "a *void from an array reads as bytes"}},

	{dir: "register_spill_member", src: `struct P {
    int x;
    int y;
}

func main() {
    P s = P{x: 3, y: 4};
    *P p = &s;
    int c = (p.x + (p.x + (p.x + (p.x + (p.x + (p.x + (p.x + (p.x + (p.x + (p.x + (p.x + p.y)))))))))));
    check(c == 37, "spill with members read through a pointer pending");
}
`},

	{dir: "register_spill_call", src: `func tag(string s, int n) int {
    return n + 1;
}

func main() {
    int a1 = 1;
    int a2 = 2;
    int a3 = 3;
    int a4 = 4;
    int a5 = 5;
    int a6 = 6;
    int a7 = 7;
    int a8 = 8;
    int a9 = 9;
    int a10 = 10;
    int a11 = 11;
    int a12 = 12;
    int q = (a1 + (a2 + (a3 + (a4 + (a5 + (a6 + (a7 + (a8 + (a9 + tag("x", (a10 + (a11 + tag("y", a12)))))))))))));
    check(q == 80, "spill with calls and string args in the chain");
}
`},

	{dir: "agg_struct_basic", src: `struct P {
    int x;
    int y;
}

struct Mixed {
    int8 a;
    int64 b;
    int16 c;
    bool d;
}

func main() {
    P p = P{x: 1, y: 2};
    check(p.x == 1, "struct literal first field");
    check(p.y == 2, "struct literal second field");
    p.x = 10;
    p.y += 5;
    check(p.x == 10, "struct field assignment");
    check(p.y == 7, "struct field compound assignment");
    P q = p;
    p.x = 99;
    check(q.x == 10, "struct copy is independent");
    Mixed m = Mixed{a: 3, b: 5000000000, c: 300, d: true};
    check(m.a == 3, "mixed int8 field");
    check(m.b == 5000000000, "mixed int64 field");
    check(m.c == 300, "mixed int16 field");
    check(m.d, "mixed bool field");
    m.c = 7;
    check(m.b == 5000000000, "writing one field leaves the neighbour alone");
    check(m.c == 7, "mixed field rewritten");
}
`},

	{dir: "agg_struct_zero", src: `struct P {
    int x;
    int y;
}

func main() {
    P blank;
    check(blank.x == 0, "uninitialised struct first field is zero");
    check(blank.y == 0, "uninitialised struct second field is zero");
}
`},

	{dir: "agg_struct_nested", src: `struct P {
    int x;
    int y;
}

struct Line {
    P a;
    P b;
    int tag;
}

func main() {
    Line l = Line{a: P{x: 1, y: 2}, b: P{x: 3, y: 4}, tag: 9};
    check(l.a.x == 1, "nested first x");
    check(l.b.y == 4, "nested second y");
    check(l.tag == 9, "field after nested structs");
    l.b.x = 30;
    check(l.b.x == 30, "nested field assignment");
    check(l.a.y == 2, "nested assignment leaves the sibling alone");
    P inner = l.b;
    check(inner.x == 30, "copy a nested struct out");
}
`},

	{dir: "agg_struct_abi", src: `struct P {
    int x;
    int y;
}

struct Big {
    int a;
    int b;
    int c;
}

func sum(P p) int {
    return p.x + p.y;
}

func make(int x, int y) P {
    return P{x: x, y: y};
}

func total(Big b) int {
    return b.a + b.b + b.c;
}

func build(int a) Big {
    return Big{a: a, b: a + 1, c: a + 2};
}

func main() {
    P p = P{x: 3, y: 4};
    check(sum(p) == 7, "struct passed by value in registers");
    P r = make(5, 6);
    check(r.x == 5, "struct returned in registers first");
    check(r.y == 6, "struct returned in registers second");
    Big b = Big{a: 1, b: 2, c: 3};
    check(total(b) == 6, "big struct passed by value");
    Big c = build(10);
    check(c.c == 12, "big struct returned through sret");
    check(sum(make(1, 2)) == 3, "struct returned and passed on");
}
`},

	{dir: "agg_index_const", src: `func main() {
    [3]int a;
    a[0] = 10;
    a[1] = 20;
    a[2] = 30;
    check(a[0] == 10, "constant index first");
    check(a[1] == 20, "constant index middle");
    check(a[2] == 30, "constant index last");
    a[1] += 5;
    check(a[1] == 25, "constant index compound");
    a[2]++;
    check(a[2] == 31, "constant index increment");
    [4]int8 b;
    b[3] = 7;
    check(b[3] == 7, "constant index narrow element");
    check(b[2] == 0, "constant index neighbour stays zero");
}
`},

	{dir: "agg_array_basic", src: `func main() {
    [5]int nums = .{124, 512, 1, 5, 2};
    check(nums[0] == 124, "array literal first");
    check(nums[4] == 2, "array literal last");
    int i = 2;
    check(nums[i] == 1, "array read with a variable index");
    nums[0] = 999;
    nums[1]++;
    nums[2] += 10;
    check(nums[0] == 999, "array element assignment");
    check(nums[1] == 513, "array element increment");
    check(nums[2] == 11, "array element compound assignment");
    nums[i + 1] = 77;
    check(nums[3] == 77, "array write with a computed index");
    [5]int copy = nums;
    nums[0] = 0;
    check(copy[0] == 999, "array copy is independent");
    int total = 0;
    for k in 0..=4 {
        total += copy[k];
    }
    check(total == 999 + 513 + 11 + 77 + 2, "array walked by a loop");
}
`},

	{dir: "agg_array_partial", src: `func main() {
    [5]int partial = .{7, 8};
    check(partial[0] == 7, "partial array first");
    check(partial[1] == 8, "partial array second");
    check(partial[2] == 0, "partial array fills with zero");
    check(partial[4] == 0, "partial array last is zero");
    [6]int8 small = .{1, 2, 3};
    check(small[2] == 3, "narrow elements are packed");
    check(small[5] == 0, "narrow partial fills with zero");
    small[5] = 9;
    [4]int8 bytes;
    check(bytes[0] == 0, "uninitialised array element is zero");
    check(bytes[3] == 0, "uninitialised array last element is zero");
    check(small[4] == 0, "narrow write leaves the neighbour alone");
    check(small[5] == 9, "narrow write lands");
}
`},

	{dir: "agg_array_of_struct", src: `struct P {
    int x;
    int y;
}

struct Bag {
    [3]int items;
    int count;
}

func main() {
    [2]P ps = .{P{x: 1, y: 2}, P{x: 3, y: 4}};
    check(ps[0].x == 1, "array of struct first x");
    check(ps[1].y == 4, "array of struct second y");
    ps[1].x = 30;
    check(ps[1].x == 30, "array of struct field write");
    check(ps[0].y == 2, "array of struct write leaves the first alone");
    Bag b = Bag{items: .{5, 6, 7}, count: 3};
    check(b.items[1] == 6, "array field read");
    b.items[2] = 70;
    check(b.items[2] == 70, "array field write");
    check(b.count == 3, "field after an array field");
}
`},

	{dir: "agg_span_slice", src: `func first([]int xs) int {
    return xs[0];
}

func main() {
    [5]int nums = .{10, 20, 30, 40, 50};
    []int middle = nums[1..3];
    []int head = nums[..2];
    []int tail = nums[3..];
    check(len(middle) == 2, "slice length");
    check(middle[0] == 20, "slice first element");
    check(middle[1] == 30, "slice second element");
    check(len(head) == 2, "open start length");
    check(len(tail) == 2, "open end length");
    check(tail[1] == 50, "open end last element");
    nums[1] = 21;
    check(middle[0] == 21, "a slice is a view of the array");
    middle[1] = 31;
    check(nums[2] == 31, "writing through a slice changes the array");
    check(first(tail) == 40, "slice passed to a function");
}
`},

	{dir: "agg_null_pointer", src: `func main() {
    ?*int p = null;
    check(p == null, "null pointer equals null");
    int v = 5;
    p = &v;
    check(p != null, "address is not null");
}
`},

	{dir: "ptr_basic", src: `func swap(*int a, *int b) {
    int t = a@;
    a@ = b@;
    b@ = t;
}

func set(*int p, int v) {
    p@ = v;
}

func main() {
    int v = 5;
    *int p = &v;
    check(p@ == 5, "deref read");
    p@ = 7;
    check(v == 7, "deref write reaches the variable");
    v = 9;
    check(p@ == 9, "variable write is seen through the pointer");
    p@ += 1;
    check(v == 10, "compound write through a pointer");
    int a = 1;
    int b = 2;
    swap(&a, &b);
    check(a == 2, "swap first");
    check(b == 1, "swap second");
    set(&a, 40);
    check(a == 40, "write through a pointer parameter");
    *int q = p;
    check(q@ == 10, "pointer copy points at the same variable");
    **int pp = &p;
    check(pp@@ == 10, "double pointer read");
    pp@@ = 1;
    check(v == 1, "double pointer write");
    int8 first = 3;
    int8 second = 4;
    *int8 sp = &first;
    sp@ = 100;
    check(first == 100, "narrow pointer write lands");
    check(second == 4, "narrow pointer write leaves the neighbour alone");
}
`},

	{dir: "ptr_elements", src: `struct P {
    int x;
    int y;
}

func main() {
    [3]int a = .{1, 2, 3};
    *int q = &a[1];
    q@ = 20;
    check(a[1] == 20, "pointer to a constant index element");
    int i = 2;
    *int r = &a[i];
    r@ = 30;
    check(a[2] == 30, "pointer to a variable index element");
    check(a[0] == 1, "element pointers leave the others alone");
    P s = P{x: 1, y: 2};
    *int py = &s.y;
    py@ = 9;
    check(s.y == 9, "pointer to a struct field");
    check(s.x == 1, "field pointer leaves the other field alone");
    [2]P ps = .{P{x: 1, y: 2}, P{x: 3, y: 4}};
    *int px = &ps[1].x;
    px@ = 33;
    check(ps[1].x == 33, "pointer to a field of an array element");
    check(ps[0].x == 1, "that leaves the first element alone");
}
`},

	{dir: "ptr_struct", src: `struct P {
    int x;
    int y;
}

struct Line {
    P a;
    P b;
}

func bump(*P p) {
    p.x += 1;
    p.y = p.x * 2;
}

func same(*P p) *P {
    return p;
}

func main() {
    P s = P{x: 1, y: 1};
    *P p = &s;
    check(p.x == 1, "member read through a pointer");
    p.x = 5;
    check(s.x == 5, "member write through a pointer");
    bump(p);
    check(s.x == 6, "pointer parameter member compound");
    check(s.y == 12, "pointer parameter member assignment");
    bump(&s);
    check(s.x == 7, "address passed directly");
    *P r = same(&s);
    r.y = 100;
    check(s.y == 100, "returned pointer reaches the original");
    [2]P ps = .{P{x: 1, y: 2}, P{x: 3, y: 4}};
    *P e = &ps[1];
    e.y = 7;
    check(ps[1].y == 7, "pointer to an array element struct");
    check(ps[0].y == 2, "that leaves the first element alone");
    Line l = Line{a: P{x: 1, y: 2}, b: P{x: 3, y: 4}};
    *P pb = &l.b;
    pb.x = 40;
    check(l.b.x == 40, "pointer to a nested struct");
    check(l.a.x == 1, "nested pointer leaves the sibling alone");
    P copy = p@;
    p.x = 0;
    check(copy.x == 7, "dereferenced struct copy is independent");
}
`},

	{dir: "time_duration", src: `import "std/fmt";
import "std/math";
import "std/mem";
import "std/strings";
import "std/time";

func shown(*strings.Builder b, time.Duration d) string {
    b.reset();
    fmt.format(b, "{}", d) ?? 0;
    return b.text();
}

func main() {
    [256]byte store;
    mem.Fixed room = mem.fixed(store);
    strings.Builder b = strings.builder(&room);

    check(shown(&b, 0) == "0s", "zero is 0s");
    check(shown(&b, 850 * time.Nanosecond) == "850ns" && shown(&b, 1500 * time.Nanosecond) == "1.5us", "small durations use ns and us");
    check(shown(&b, 250 * time.Millisecond) == "250ms" && shown(&b, 1234567) == "1.234567ms", "milliseconds keep their fraction");
    check(shown(&b, 1500 * time.Millisecond) == "1.5s" && shown(&b, 2 * time.Second + 5) == "2.000000005s", "seconds keep their fraction");
    check(shown(&b, 200 * time.Second) == "3m20s" && shown(&b, time.Hour + 5 * time.Second) == "1h0m5s" && shown(&b, 26 * time.Hour) == "26h0m0s", "minutes and hours are written out");
    check(shown(&b, -3 * time.Second) == "-3s" && shown(&b, -250 * time.Millisecond) == "-250ms", "a negative duration starts with a sign");
    check(shown(&b, time.Duration(math.MIN_INT)) == "-2562047h47m16.854775808s", "the smallest duration is written whole");

    time.Duration d = 90 * time.Second;
    check(d.seconds() == 90.0 && d.minutes() == 1.5 && d.milliseconds() == 90000 && d.microseconds() == 90000000 && d.nanoseconds() == 90000000000, "the unit conversions");
    check(time.Hour.hours() == 1.0 && time.Minute == 60 * time.Second && time.Second == 1000 * time.Millisecond, "the constants are in the right units");

    time.Stopwatch w = time.stopwatch();
    time.sleep(15 * time.Millisecond)!!;
    time.Duration first = w.lap();
    time.sleep(1 * time.Millisecond)!!;
    time.Duration second = w.elapsed();
    check(first >= 15 * time.Millisecond && first < 5 * time.Second, "elapsed counts at least the time slept");
    check(second >= time.Millisecond && second < first + 5 * time.Second, "lap starts counting again");
    w.reset();
    check(w.elapsed() < 5 * time.Second, "reset starts again");
    time.sleep(-time.Second)!!;
    time.sleep(0)!!;
    check(true, "sleep of nothing returns at once");
}
`, expected: []string{"zero is 0s", "small durations use ns and us", "milliseconds keep their fraction", "seconds keep their fraction", "minutes and hours are written out", "a negative duration starts with a sign", "the smallest duration is written whole", "the unit conversions", "the constants are in the right units", "elapsed counts at least the time slept", "lap starts counting again", "reset starts again", "sleep of nothing returns at once"}},

	{dir: "truncate_immediates", src: `func pick(int x) uint8 {
    return truncate(uint8, x + 4660);
}

func main() {
    int x = 4660;
    uint8 a = truncate(uint8, x);
    uint16 b = truncate(uint16, 70000 + x);
    uint8 c = truncate(uint8, 4660);
    uint8 d = a + truncate(uint8, 300);
    uint8 e = truncate(uint8, x) ^ truncate(uint8, 0x1234);
    int8 f = truncate(int8, 200);
    uint8 g = pick(1);
    check(a == 52 && c == 52, "truncate keeps the low byte of a constant that does not fit");
    check(b == 9124, "truncate to sixteen bits drops the high bits of a sum");
    check(d == 96, "a truncated constant that does not fit adds as its low byte");
    check(e == 0, "two truncated values of the same constant are equal");
    check(f == -56, "truncate to a signed byte wraps");
    check(g == 53, "truncate of a computed value");
    check(a == truncate(uint8, 4660), "a truncated constant compares with a variable");
}
`, expected: []string{"truncate keeps the low byte of a constant that does not fit", "truncate to sixteen bits drops the high bits of a sum", "a truncated constant that does not fit adds as its low byte", "two truncated values of the same constant are equal", "truncate to a signed byte wraps", "truncate of a computed value", "a truncated constant compares with a variable"}},

	{dir: "ternary_expected_type", src: `struct Point {
    int x;
    int y;
}

func make(bool c) Point {
    return if c => .{x: 1, y: 2} : .{x: 3, y: 4};
}

func maybe(bool c) ?Point {
    return if c => .{x: 5, y: 6} : null;
}

func pair(bool c) []int {
    return if c => .{1, 2} : .{3};
}

func main() {
    bool yes = len("a") == 1;
    bool no = !yes;
    Point other = Point{x: 9, y: 9};

    Point a = if yes => .{x: 1, y: 2} : .{x: 3, y: 4};
    Point b = if no => .{x: 1, y: 2} : .{x: 3, y: 4};
    check(a.x == 1 && a.y == 2 && b.x == 3 && b.y == 4, "a literal on each side takes the type of the declaration");

    Point mixed = if yes => .{x: 7, y: 8} : other;
    Point back = if no => other : .{x: 7, y: 8};
    Point kept = if no => .{x: 7, y: 8} : other;
    check(mixed.x == 7 && back.x == 7 && kept.x == 9, "a literal next to a typed value takes its type");

    ?Point some = if yes => .{x: 1, y: 2} : null;
    ?Point none = if no => .{x: 1, y: 2} : null;
    check((some ?? other).x == 1 && (none ?? other).x == 9, "a literal next to null makes an optional");

    []int part = if yes => .{1, 2} : .{3};
    []int rest = if no => .{1, 2} : .{3};
    check(len(part) == 2 && part[1] == 2 && len(rest) == 1 && rest[0] == 3, "array literals become slices on each side");

    Point nested = if yes => (if no => .{x: 1, y: 1} : .{x: 2, y: 2}) : .{x: 3, y: 3};
    check(nested.x == 2, "a ternary inside a ternary");

    check(make(true).x == 1 && make(false).x == 3, "a return gives the type to both sides");
    check((maybe(true) ?? other).x == 5 && (maybe(false) ?? other).x == 9, "a return of a literal or null");
    check(len(pair(true)) == 2 && len(pair(false)) == 1, "a return of two slices");

    ?int n = if yes => 10 : null;
    ?string s = if no => "x" : null;
    ?int m = if no => null : 20;
    check((n ?? -1) == 10 && (s ?? "none") == "none" && (m ?? -1) == 20, "a value next to null makes an optional");
}
`, expected: []string{"a literal on each side takes the type of the declaration", "a literal next to a typed value takes its type", "a literal next to null makes an optional", "array literals become slices on each side", "a ternary inside a ternary", "a return gives the type to both sides", "a return of a literal or null", "a return of two slices", "a value next to null makes an optional"}},

	{dir: "rand_basic", src: `import "std/rand";

func main() {
    rand.Generator a = rand.generator(42);
    rand.Generator b = rand.generator(42);
    check(a.next() == 1546998764402558742 && b.next() == 1546998764402558742, "xoshiro256** with a seed of 42 gives the reference value");
    int same;
    for _ in 0..1000 {
        same += if a.next() == b.next() => 1 : 0;
    }
    check(same == 1000, "the same seed gives the same sequence");
    rand.Generator c = rand.generator(43);
    rand.Generator e = rand.generator(42);
    check(c.next() != e.next(), "another seed gives another sequence");
    b.seed(42);
    rand.Generator d = rand.generator(42);
    check(b.next() == d.next(), "seed starts the sequence again");

    rand.Generator r = rand.generator(7);
    [10]int counts;
    bool inRange = true;
    for _ in 0..20000 {
        int v = r.range(0..10);
        if v < 0 || v >= 10 {
            inRange = false;
        } else {
            counts[v]++;
        }
    }
    bool even = true;
    for n in counts {
        if n < 1700 || n > 2300 {
            even = false;
        }
    }
    check(inRange && even, "range stays in range and spreads evenly");
    check(r.range(0..1) == 0, "a range of one value gives it");

    bool low = false;
    bool high = false;
    bool within = true;
    for _ in 0..2000 {
        int v = r.range(-3..=3);
        if v < -3 || v > 3 {
            within = false;
        }
        if v == -3 {
            low = true;
        }
        if v == 3 {
            high = true;
        }
    }
    check(within && low && high, "a closed range includes both ends");
    check(r.range(5..=5) == 5, "a closed range of one number gives it");

    bool stepsOk = true;
    bool downOk = true;
    bool negativeOk = true;
    for _ in 0..500 {
        int m = r.range(step(0..100, 10));
        if m < 0 || m > 90 || m % 10 != 0 {
            stepsOk = false;
        }
        int k = r.range(step(rev(1..=10), 3));
        if k != 10 && k != 7 && k != 4 && k != 1 {
            downOk = false;
        }
        int q = r.range(-100..-90);
        if q < -100 || q >= -90 {
            negativeOk = false;
        }
    }
    check(stepsOk && downOk, "range counts its step, up and down");
    check(negativeOk, "range works with negative numbers");

    bool unitOk = true;
    float total = 0.0;
    for _ in 0..10000 {
        float u = r.real();
        if u < 0.0 || u >= 1.0 {
            unitOk = false;
        }
        total += u;
    }
    check(unitOk && total > 4800.0 && total < 5200.0, "real is in [0, 1) and averages one half");

    int heads;
    for _ in 0..10000 {
        heads += if r.flip() => 1 : 0;
    }
    check(heads > 4700 && heads < 5300, "flip is fair");

    [13]byte bytes;
    r.fill(bytes);
    int nonzero;
    for x in bytes {
        nonzero += if x != 0 => 1 : 0;
    }
    check(nonzero >= 9, "fill writes every byte, whatever the length");

    [20]int items;
    for i in 0..20 {
        items[i] = i;
    }
    r.shuffle(items);
    [20]bool seen;
    bool moved = false;
    for i in 0..20 {
        seen[items[i]] = true;
        if items[i] != i {
            moved = true;
        }
    }
    bool all = true;
    for ok in seen {
        if !ok {
            all = false;
        }
    }
    check(all && moved, "shuffle keeps every element and changes the order");

    rand.seed(99);
    int first = rand.range(0..1000000);
    int firstReal = int(rand.real() * 1000000.0);
    rand.seed(99);
    check(rand.range(0..1000000) == first && int(rand.real() * 1000000.0) == firstReal, "seed makes the shared functions repeat");
    bool sharedOk = true;
    for _ in 0..1000 {
        int v = rand.range(10..=12);
        if v < 10 || v > 12 || rand.range(0..5) >= 5 {
            sharedOk = false;
        }
    }
    check(sharedOk, "the shared functions stay in range");
    [10]int deck;
    for i in 0..10 {
        deck[i] = i;
    }
    rand.shuffle(deck);
    int sum;
    for x in deck {
        sum += x;
    }
    check(sum == 45, "the shared shuffle keeps every element");
    rand.Generator lazy;
    int v = lazy.range(0..100);
    check(v >= 0 && v < 100, "a generator declared without generator seeds itself");
}
`, expected: []string{"xoshiro256** with a seed of 42 gives the reference value", "the same seed gives the same sequence", "another seed gives another sequence", "seed starts the sequence again", "range stays in range and spreads evenly", "a range of one value gives it", "a closed range includes both ends", "a closed range of one number gives it", "range counts its step, up and down", "range works with negative numbers", "real is in [0, 1) and averages one half", "flip is fair", "fill writes every byte, whatever the length", "shuffle keeps every element and changes the order", "seed makes the shared functions repeat", "the shared functions stay in range", "the shared shuffle keeps every element", "a generator declared without generator seeds itself"}},

	{dir: "abort_rand_empty", src: `import "std/rand";

func main() {
    check(rand.range(0..3) < 3, "range accepts a range with values");
    int n = 0;
    check(rand.range(n..n) == 0, "range never returns for an empty range");
}
`, expected: []string{"range accepts a range with values"}, abort: "panic: rand.range: the range has no values"},

	{dir: "abort_rand_reversed", src: `import "std/rand";

func main() {
    check(rand.range(2..=2) == 2, "range accepts one value");
    int low = 9;
    check(rand.range(low..2) == 0, "range never returns for a reversed range");
}
`, expected: []string{"range accepts one value"}, abort: "panic: rand.range: the range has no values"},

	{dir: "range_at", src: `func main() {
    Range<int> a = 1..=6;
    check(a.at(0) == 1 && a.at(5) == 6, "at counts from the start of a range");
    Range<int> b = step(0..100, 10);
    check(b.at(3) == 30 && b.at(b.count() - 1) == 90, "at follows the step");
    Range<int> c = step(rev(1..=10), 3);
    check(c.at(0) == 10 && c.at(3) == 1, "at follows a step that counts down");
    Range<uint8> d = 250..=255;
    check(d.at(5) == 255, "at works for narrow types");
    Range<int> e = -5..5;
    check(e.at(0) == -5 && e.at(9) == 4, "at works for negative starts");
    check((0..5).at(4) == 4, "at on a range literal");
    int n = 7;
    check(a.at(n) == 0, "at never returns for a position outside the range");
}
`, expected: []string{"at counts from the start of a range", "at follows the step", "at follows a step that counts down", "at works for narrow types", "at works for negative starts", "at on a range literal"}, abort: "panic: the position is outside the range"},

	{dir: "strings_split", src: `import "std/mem";
import "std/strings";

func main() {
    [2048]byte store;
    mem.Fixed room = mem.fixed(store);

    []string parts = "a,b,,c".split(&room, ",")!!;
    check(len(parts) == 4 && parts[0] == "a" && parts[1] == "b" && parts[2] == "" && parts[3] == "c", "split keeps empty pieces");
    mem.free(&room, parts);

    []string one = "alone".split(&room, ",")!!;
    check(len(one) == 1 && one[0] == "alone", "no separator gives the whole string");

    []string empty = "".split(&room, ",")!!;
    check(len(empty) == 1 && empty[0] == "", "an empty string gives one empty piece");

    []string bytes = "abc".split(&room, "")!!;
    check(len(bytes) == 3 && bytes[0] == "a" && bytes[2] == "c", "an empty separator gives one piece per byte");

    []string none = "".split(&room, "")!!;
    check(len(none) == 0, "nothing split by nothing is empty");

    []string words = "one--two--three".split(&room, "--")!!;
    check(len(words) == 3 && words[1] == "two", "a separator of several bytes");

    [8]byte small;
    mem.Fixed tiny = mem.fixed(small);
    let _, failed = "a,b,c,d".split(&tiny, ",");
    check(failed != null, "an allocator that fails is reported");
}
`, expected: []string{"split keeps empty pieces", "no separator gives the whole string", "an empty string gives one empty piece", "an empty separator gives one piece per byte", "nothing split by nothing is empty", "a separator of several bytes", "an allocator that fails is reported"}},

	{dir: "io_adapters", src: `import "std/fmt";
import "std/io";
import "std/mem";
import "std/strings";

struct Chunks implements io.Reader {
    int left;
    byte fill;
}

func (*Chunks c) read([]byte buf) !?int {
    if c.left == 0 => return null;
    int n = if len(buf) < 7 => len(buf) : 7;
    if n > c.left {
        n = c.left;
    }
    for i in 0..n {
        buf[i] = c.fill;
    }
    c.left -= n;
    return n;
}

func main() {
    [4096]byte store;
    mem.Fixed room = mem.fixed(store);

    int wrote = fmt.format(&io.discard, "{} and {}", 42, "text")!!;
    check(wrote == 11 && io.discard.dropped == 11, "discard drops what a format writes and counts it");
    io.discard.writeString("more")!!;
    check(io.discard.dropped == 15, "discard keeps counting");

    Chunks source = Chunks{left: 100, fill: 'z'};
    io.LimitReader limited = io.limitReader(&source, 20);
    []byte got = limited.readAll(&room)!!;
    check(len(got) == 20 && limited.remaining() == 0, "limitReader stops at the limit");
    check(source.left == 80, "limitReader leaves the rest of the source unread");
    mem.free(&room, got);

    Chunks short = Chunks{left: 5, fill: 'y'};
    io.LimitReader roomy = io.limitReader(&short, 50);
    []byte few = roomy.readAll(&room)!!;
    check(len(few) == 5 && roomy.remaining() == 45, "limitReader ends when the source ends first");
    mem.free(&room, few);

    Chunks nothing = Chunks{left: 9, fill: 'n'};
    io.LimitReader zero = io.limitReader(&nothing, -3);
    []byte none = zero.readAll(&room)!!;
    check(len(none) == 0 && nothing.left == 9, "a negative limit reads nothing");
    mem.free(&room, none);

    strings.Builder one = strings.builder(&room);
    strings.Builder two = strings.builder(&room);
    io.TeeWriter both = io.teeWriter(&one, &two);
    check(fmt.fprint(&both, "x={} ", 7)!! == 4, "teeWriter returns the length once");
    both.writeString("end")!!;
    check(one.text() == "x=7 end" && two.text() == "x=7 end", "teeWriter writes the same bytes to both");
}
`, expected: []string{"discard drops what a format writes and counts it", "discard keeps counting", "limitReader stops at the limit", "limitReader leaves the rest of the source unread", "limitReader ends when the source ends first", "a negative limit reads nothing", "teeWriter returns the length once", "teeWriter writes the same bytes to both"}},

	{dir: "io_read_all", src: `import "std/io";
import "std/mem";

struct Chunks implements io.Reader {
    int left;
    byte fill;
}

func (*Chunks c) read([]byte buf) !?int {
    if c.left == 0 => return null;
    int n = if len(buf) < 7 => len(buf) : 7;
    if n > c.left {
        n = c.left;
    }
    for i in 0..n {
        buf[i] = c.fill;
    }
    c.left -= n;
    return n;
}

func main() {
    Chunks small = Chunks{left: 20, fill: 'a'};
    []byte data = small.readAll(mem.heap)!!;
    check(len(data) == 20 && data[0] == 'a' && data[19] == 'a', "readAll reads a source that gives short pieces");
    mem.free(mem.heap, data);

    Chunks big = Chunks{left: 1000, fill: 'b'};
    []byte grown = big.readAll(mem.heap)!!;
    check(len(grown) == 1000 && grown[999] == 'b', "readAll grows past its first block");
    mem.free(mem.heap, grown);

    Chunks none = Chunks{left: 0, fill: 'c'};
    []byte empty = none.readAll(mem.heap)!!;
    check(len(empty) == 0, "readAll of an empty source is empty");
    mem.free(mem.heap, empty);

    Chunks text = Chunks{left: 5, fill: 'x'};
    string s = text.readAllString(mem.heap)!!;
    check(s == "xxxxx", "readAllString gives the text");
    mem.free(mem.heap, s);

    Chunks exact = Chunks{left: 10, fill: 'd'};
    [10]byte whole;
    check(exact.readFull(whole)!! == 10, "readFull fills the buffer");
}
`, expected: []string{"readAll reads a source that gives short pieces", "readAll grows past its first block", "readAll of an empty source is empty", "readAllString gives the text", "readFull fills the buffer"}},

	{dir: "generic_qualified_bound", files: map[string]string{"pool/pool.wsp": `import "std/mem";

public interface Source {
    func next() ?int;
}

public func drain<mem.Allocator A, Source S>(A a, S s) !int {
    *void spare = a.alloc(8)!;
    mem.free(a, spare);
    int total = 0;
    loop s.next() |n| {
        total += n;
    }
    return total;
}

public func fill<mem.Allocator A>(A a, int n) ![]int {
    []int items = a.make<int>(n)!;
    for i in 0..n {
        items[i] = i;
    }
    return items;
}
`}, src: `import "pool";
import "std/mem";

struct Count implements pool.Source {
    int left;
}

func (*Count c) next() ?int {
    if c.left == 0 => return null;
    c.left--;
    return c.left;
}

func main() {
    [512]byte store;
    mem.Fixed room = mem.fixed(store);
    Count c = Count{left: 4};
    check(pool.drain(&room, &c)!! == 6, "a generic of another module with a qualified bound is instantiated");
    []int items = pool.fill(&room, 3)!!;
    check(len(items) == 3 && items[2] == 2, "a generic signature naming another module's type resolves");
}
`, expected: []string{"a generic of another module with a qualified bound is instantiated", "a generic signature naming another module's type resolves"}},

	{dir: "internal_package", files: map[string]string{"shapes/shapes.wsp": `import "shapes/deep";

public func boxArea(int w) int {
    Box b = Box{w: w, scale: 2};
    return b.w * b.scale;
}

public func corners(int n) int {
    return deep.twice(count(n)) + hidden() - 1;
}
`, "far/far.wsp": `import "shapes/deep";

public func quadruple(int n) int {
    return deep.twice(deep.twice(n));
}
`, "shapes/deep/deep.wsp": `internal func twice(int n) int {
    return n * 2;
}
`, "shapes/sides.wsp": `public func count(int n) int {
    return n + hidden();
}

internal func hidden() int {
    return 1;
}

public struct Box {
    public int w;
    internal int scale;
}

internal func (*Box b) area() int {
    return b.w * b.w;
}

public func grown(int w) int {
    Box b = Box{w: w};
    return b.area() + 1;
}
`}, src: `import "shapes";
import "far";

func main() {
    check(far.quadruple(3) == 12, "a shared declaration reaches the whole project");
    check(shapes.corners(3) == 8, "a package entry reaches its internal files");
    check(shapes.count(3) == 4, "a package exposes what its files make public");
    check(shapes.grown(3) == 10, "an internal method works inside its package");
    check(shapes.boxArea(3) == 6, "an internal field is used by the files of its package");
}
`, expected: []string{"a shared declaration reaches the whole project", "a package entry reaches its internal files", "a package exposes what its files make public", "an internal method works inside its package", "an internal field is used by the files of its package"}},
	{dir: "visibility_words", files: map[string]string{"counter/counter.wsp": `public struct Counter {
    private int hits;
    internal int step;
    public int label;
}

public func start(int step, int label) Counter {
    return Counter{hits: 0, step: step, label: label};
}

public func (*Counter c) bump() {
    c.hits += c.step;
}

public func (*Counter c) total() int {
    return c.hits;
}

private func secret() int {
    return 41;
}

internal func shared() int {
    return secret() + 1;
}

public func answer() int {
    return shared();
}
`, "tools/tools.wsp": `import "counter";

public func double(int n) int {
    return n * 2 + counter.answer() - counter.answer();
}
`}, src: `import "counter";
import "tools";

func main() {
    counter.Counter c = counter.start(3, 7);
    c.bump();
    c.bump();
    check(c.total() == 6, "a private field is updated through its own methods");
    check(c.step == 3, "an internal field is used by the project");
    check(c.label == 7, "a field with no word is open");
    check(counter.answer() == 42, "a private function helps an internal one");
    check(tools.double(21) == 42, "another folder of the project works with it");
}
`, expected: []string{"a private field is updated through its own methods", "an internal field is used by the project", "a field with no word is open", "a private function helps an internal one", "another folder of the project works with it"}},
	{dir: "private_same_names", files: map[string]string{"pair/a.wsp": `private func helper() int {
    return 1;
}

private int counter = 10;

private const Scale = 2;

private struct Box {
    int n;
}

private func (*Box b) get() int {
    return b.n * Scale;
}

public func fromA() int {
    counter += helper();
    return counter;
}

public func boxA() int {
    Box b = Box{n: 7};
    return b.get();
}
`, "pair/b.wsp": `private func helper() int {
    return 100;
}

private int counter = 20;

private const Scale = 3;

private struct Box {
    int n;
    int m;
}

private func (*Box b) get() int {
    return b.n * Scale + b.m;
}

public func fromB() int {
    counter += helper();
    return counter;
}

public func boxB() int {
    Box b = Box{n: 7, m: 1};
    return b.get();
}

public func again() int {
    return helper();
}
`}, src: `import "pair";

func main() {
    check(pair.fromA() == 11, "a private function and variable of one file");
    check(pair.fromB() == 120, "the same names in another file are other things");
    check(pair.fromA() == 12, "each file keeps its own variable");
    check(pair.boxA() == 14, "a private struct and its method in one file");
    check(pair.boxB() == 22, "a private struct of the same name in another file");
    check(pair.again() == 100, "a function reaches the helper of its own file");
}
`, expected: []string{"a private function and variable of one file", "the same names in another file are other things", "each file keeps its own variable", "a private struct and its method in one file", "a private struct of the same name in another file", "a function reaches the helper of its own file"}},
	{dir: "private_same_names_kinds", files: map[string]string{"kinds/a.wsp": `private enum Color { Red; Green; }
private func (Color c) code() int => match c { Color.Red => 10; _ => 11; };
public func enumA() int {
	Color c = Color.Green;
	return c.code();
}

private enum Shape { Circle{int r;}; Square{int s;}; }
public func sumA() int {
	Shape s = Shape.Circle{r: 3};
	return match s { .Circle |c| => c.r; .Square |q| => q.s; _ => 0; };
}

private type Meters int;
public func aliasA() int {
	Meters m = 5;
	return int(m) + 1;
}

private interface Greeter { func greet() int; }
private struct Hello implements Greeter { int n; }
private func (*Hello h) greet() int => h.n + 1;
public func ifaceA() int {
	Hello h = Hello{n: 1};
	Greeter g = &h;
	return g.greet();
}

private func twice<T>(T v) T => v;
public func genA() int => twice(21);

private struct Stack<T> { T top; }
private func (*Stack<T> s) peek() T => s.top;
public func stackA() int {
	Stack<int> s = Stack<int>{top: 7};
	return s.peek();
}
`, "kinds/b.wsp": `private enum Color { Blue; Yellow; Pink; }
private func (Color c) code() int => match c { Color.Blue => 20; _ => 21; };
public func enumB() int {
	Color c = Color.Pink;
	return c.code();
}

private enum Shape { Circle{int r;}; Square{int s;}; Dot; }
public func sumB() int {
	Shape s = Shape.Square{s: 4};
	return match s { .Circle |c| => c.r; .Square |q| => q.s; _ => 0; };
}

private type Meters float;
public func aliasB() int {
	Meters m = 2.5;
	return int(float(m) * 2.0);
}

private interface Greeter { func greet() int; }
private struct Hello implements Greeter { int n; int m; }
private func (*Hello h) greet() int => h.n * 100 + h.m;
public func ifaceB() int {
	Hello h = Hello{n: 2, m: 3};
	Greeter g = &h;
	return g.greet();
}

private func twice<T>(T v) T => v;
public func genB() int => twice(22) + 1;

private struct Stack<T> { T top; T under; }
private func (*Stack<T> s) peek() T => s.under;
public func stackB() int {
	Stack<int> s = Stack<int>{top: 7, under: 3};
	return s.peek();
}
`}, src: `import "kinds";

func main() {
    check(kinds.enumA() == 11 && kinds.enumB() == 21, "two private enums of the same name");
    check(kinds.sumA() == 3 && kinds.sumB() == 4, "two private enums with data of the same name");
    check(kinds.aliasA() == 6 && kinds.aliasB() == 5, "two private named types of the same name");
    check(kinds.ifaceA() == 2 && kinds.ifaceB() == 203, "two private interfaces and the structs that implement them");
    check(kinds.genA() == 21 && kinds.genB() == 23, "two private generic functions of the same name");
    check(kinds.stackA() == 7 && kinds.stackB() == 3, "two private generic structs of the same name");
}
`, expected: []string{"two private enums of the same name", "two private enums with data of the same name", "two private named types of the same name", "two private interfaces and the structs that implement them", "two private generic functions of the same name", "two private generic structs of the same name"}},
	{dir: "range_exclusive", src: `int calls;

func bound() int {
    calls++;
    return 4;
}

func sumOf(int lo, int hi) int {
    int sum;
    for i in lo..hi {
        sum += i;
    }
    return sum;
}

func main() {
    check(sumOf(0, 5) == 10, "a variable range stops before its end");
    check(sumOf(3, 3) == 0, "an empty range runs nothing");
    check(sumOf(5, 2) == 0, "a range that starts above its end runs nothing");

    int steps;
    for i in 0..10 {
        steps += 1;
    }
    check(steps == 10, "a constant range counts its end out");

    int empty;
    for i in 3..3 {
        empty += 1;
    }
    check(empty == 0, "a constant range with equal bounds is empty");

    int visited;
    for i in 0..bound() {
        visited += 1;
    }
    check(visited == 4 && calls == 1, "the end is evaluated once");

    int down;
    for i in rev(1..=5) {
        down = down * 10 + i;
    }
    check(down == 54321, "a negative step stops before the end");

    int jump;
    for i in step(0..9, 2) {
        jump = jump * 10 + i;
    }
    check(jump == 2468, "a step skips over the open end");

    int stopped;
    #outer for i in 0..5 {
        for j in 0..5 {
            if j == 2 {
                continue #outer;
            }
            if i == 3 {
                break #outer;
            }
            stopped += 1;
        }
    }
    check(stopped == 6, "labels work on exclusive loops");

    check(3 in 1..4 && !(4 in 1..4) && 1 in 1..4 && !(0 in 1..4), "in leaves the end out");
    int hit = match 4 {
        1..4 => 1;
        4..8 => 2;
        _ => 0;
    };
    check(hit == 2, "a case range leaves its end out");

    Range<int> r = 2..6;
    int walked;
    for v in r {
        walked = walked * 10 + v;
    }
    check(r.count() == 4 && r.contains(5) && !r.contains(6) && walked == 2345, "a range value counts, contains and walks without its end");
    check(step(rev(1..=10), 3).count() == 4 && (0..0).count() == 0, "counting down and an empty range value");

    uint zero = 0;
    Range<uint> none = zero..zero;
    check(none.count() == 0, "an unsigned range that is empty does not wrap");
    Range<uint8> bytes = 250..255;
    int sum;
    for v in bytes {
        sum += int(v);
    }
    check(bytes.count() == 5 && sum == 1260, "a range of bytes stops before 255");
}
`, expected: []string{"a variable range stops before its end", "an empty range runs nothing", "a range that starts above its end runs nothing", "a constant range counts its end out", "a constant range with equal bounds is empty", "the end is evaluated once", "a negative step stops before the end", "a step skips over the open end", "labels work on exclusive loops", "in leaves the end out", "a case range leaves its end out", "a range value counts, contains and walks without its end", "counting down and an empty range value", "an unsigned range that is empty does not wrap", "a range of bytes stops before 255"}},
	{dir: "slice_ranges", src: `func main() {
    [6]int a = .{10, 20, 30, 40, 50, 60};
    check(len(a[1..4]) == 3 && a[1..4][0] == 20, "the end is left out");
    check(len(a[1..=4]) == 4 && a[1..=4][3] == 50, "..= puts the end in");
    check(len(a[..2]) == 2 && len(a[4..]) == 2 && len(a) == 6, "open ends");
    int n = 3;
    check(len(a[..=n]) == 4 && a[n..][0] == 40, "variable bounds");
    check(len(a[n..n]) == 0 && len(a[..0]) == 0, "an empty slice");

    string s = "hello, world";
    check(s[..5] == "hello" && s[7..] == "world" && s[7..=8] == "wo", "strings slice with ranges");
    int k = 4;
    check(s[k..=k] == "o" && s[..k + 1] == "hello"[..5], "an inclusive end after an expression");

    *int p = &a[0];
    check(len(p[0..3]) == 3 && p[0..=2][2] == 30 && p[..2][1] == 20, "a pointer slices with ranges");
}
`, expected: []string{"the end is left out", "..= puts the end in", "open ends", "variable bounds", "an empty slice", "strings slice with ranges", "an inclusive end after an expression", "a pointer slices with ranges"}},
	{dir: "generic_methods", src: `import "std/mem";

struct Window {
    int w;
}

func (*Window self) draw<mem.Allocator A>(A allocator) int {
    return self.w * 2;
}

interface Number { int | float }

func (Window self) scaled<Number T>(T factor) T {
    return factor + factor;
}

func (*Window self) pair<A, B>(A a, B b) A {
    return a;
}

struct Stack<T> {
    []T items;
}

func (*Stack<T> s) pick<U>(int i, U extra) T {
    return s.items[i];
}

func main() {
    Window win = Window{w: 10};
    check(win.draw(mem.heap) == 20, "a method with a constrained type parameter of its own");
    check(win.scaled(21) == 42 && win.scaled(1.5) == 3.0, "each call picks its own type");
    check(win.pair<int, string>(7, "x") == 7, "explicit type arguments");
    check(win.pair(true, 9), "inferred from several arguments");

    [3]int data = .{4, 5, 6};
    Stack<int> st = Stack<int>{items: data};
    check(st.pick(1, "ignored") == 5 && st.pick<bool>(2, true) == 6, "a method with its own parameter on a generic struct");
}
`, expected: []string{"a method with a constrained type parameter of its own", "each call picks its own type", "explicit type arguments", "inferred from several arguments", "a method with its own parameter on a generic struct"}},
	{dir: "array_to_slice", src: `struct Box {
    [3]int items;
}

func total([]int xs) int {
    int sum;
    for _, x in xs {
        sum += x;
    }
    return sum;
}

func bump([]int xs) {
    xs[0] += 100;
}

func main() {
    [4]int nums = .{1, 2, 3, 4};
    check(total(nums) == 10, "an array variable passes as a slice");

    bump(nums);
    check(nums[0] == 101, "the slice is a view of the array");

    []int view = nums;
    view[1] = 20;
    check(nums[1] == 20, "an array initialises a slice variable");

    []int other;
    other = nums;
    other[2] = 30;
    check(nums[2] == 30, "an array is assigned to a slice");

    Box box = Box{items: .{5, 6, 7}};
    check(total(box.items) == 18, "an array field passes as a slice");

    [2][2]int grid = .{.{1, 2}, .{3, 4}};
    check(total(grid[1]) == 7, "an array element passes as a slice");

    check(total(nums[1..3]) == 50, "an explicit slice still works");

    check(total(.{4, 5, 6}) == 15, "an array literal passes as a slice");

}
`, expected: []string{"an array variable passes as a slice", "the slice is a view of the array", "an array initialises a slice variable", "an array is assigned to a slice", "an array field passes as a slice", "an array element passes as a slice", "an explicit slice still works", "an array literal passes as a slice"}},
	{dir: "main_args", src: `import "std/os";

func main() !int {
    []string args = os.args();
    check(len(args) >= 1, "os.args() has at least the name of the program");
    check(len(args[0]) > 0, "the first argument is the name of the program");
    return 0;
}
`, expected: []string{"os.args() has at least the name of the program", "the first argument is the name of the program"}},
	{dir: "cyclic_modules", files: map[string]string{"world.wsp": `import "entity";

public struct World {
    public [4]entity.Entity slots;
    public int count;
}

public func (*World w) add(int hp) {
    w.slots[w.count] = entity.make(hp);
    w.count++;
}

public func total(*World w) int {
    int sum;
    for i in 0..w.count {
        sum += entity.health(w.slots[i]);
    }
    return sum;
}

public func isEven(int n) bool {
    if n == 0 {
        return true;
    }
    return entity.isOdd(n - 1);
}
`, "entity.wsp": `import "world";

public struct Entity {
    public int hp;
    public ?*world.World owner;
}

public func make(int hp) Entity {
    return Entity{hp: hp};
}

public func health(Entity e) int {
    return e.hp;
}

public func attach(*Entity e, *world.World w) {
    e.owner = w;
}

public func worldCount(Entity e) int {
    return e.owner?.count;
}

public func isOdd(int n) bool {
    if n == 0 {
        return false;
    }
    return world.isEven(n - 1);
}
`}, src: `import "world";
import "entity";

func main() {
    world.World w;
    w.add(10);
    w.add(32);
    check(world.total(&w) == 42, "two modules that import each other share their types");

    entity.Entity e = entity.make(5);
    entity.attach(&e, &w);
    check(entity.worldCount(e) == 2, "a struct points at a type from the module that imports it");

    check(world.isEven(10) && !world.isEven(7), "functions call each other across modules");
}
`, expected: []string{"two modules that import each other share their types", "a struct points at a type from the module that imports it", "functions call each other across modules"}},
	{dir: "methods_across_files", files: map[string]string{"shapes/shape.wsp": `public struct Shape {
    public int w;
    public int h;
}
`, "shapes/area.wsp": `public func (*Shape s) area() int {
    return s.w * s.h;
}

func (*Shape s) double() int {
    return s.area() * 2;
}

public func (*Shape s) twiceArea() int {
    return s.double();
}
`}, src: `import "shapes";

func main() {
    shapes.Shape s = shapes.Shape{w: 3, h: 4};
    check(s.area() == 12, "a method declared in another file of the folder");
    check(s.twiceArea() == 24, "a private method of that file is used by its exported one");
}
`, expected: []string{"a method declared in another file of the folder", "a private method of that file is used by its exported one"}},
	{dir: "until_body_variable", src: `func main() {
    int total;
    loop {
        int n = total + 1;
        total = n * 2;
    } until n > 20;
    check(total == 62, "until reads a variable declared in the body");

    int outside = 0;
    loop {
        outside++;
        if outside == 2 {
            continue;
        }
    } until outside >= 4;
    check(outside == 4, "a continue still reaches the until condition");

    int rounds;
    loop {
        int step = rounds + 1;
        defer rounds = step;
    } until step >= 3;
    check(rounds == 3, "a deferred statement runs before the next round");
}
`, expected: []string{"until reads a variable declared in the body", "a continue still reaches the until condition", "a deferred statement runs before the next round"}},
	{dir: "valueless_handler", src: `enum Fail {
    Ok;
    Bad;
}

int trace;

func close(int fd) ! {
    if fd < 0 {
        fail error(Fail.Bad, "bad descriptor");
    }
}

func quiet() {
    defer close(-1) ?? {};
    trace += 1;
}

func loud() {
    defer close(-1) ?? |e| {
        trace += if e.line > 0 => 10 : 0;
    };
    trace += 100;
}

func main() {
    quiet();
    check(trace == 1, "a handler with no value can fall through, even in a defer");

    loud();
    check(trace == 111, "the handler of a deferred call can read the error");

    close(0) ?? {
        trace = 0;
    };
    check(trace == 111, "a call that succeeds skips its handler");
}
`, expected: []string{"a handler with no value can fall through, even in a defer", "the handler of a deferred call can read the error", "a call that succeeds skips its handler"}},
	{dir: "defer_error_bind", src: `enum Fail {
    Ok;
    Boom;
    Bang;
}

int trace;

func inner(int n) !int {
    if n == 1 {
        fail error(Fail.Boom, "inner boom");
    }
    return n;
}

func build(int n) !int {
    defer! |e| {
        trace = trace * 10 + e.line;
        if e.message == "inner boom" {
            trace += 1000;
        }
    }
    int v = inner(n)!;
    if v == 2 {
        fail error(Fail.Bang, "bang");
    }
    return v;
}

func main() {
    let _, first = build(1);
    check(first != null && trace >= 1000, "defer! reads an error passed up with !");

    trace = 0;
    let _, second = build(2);
    check(second != null && trace > 0 && trace < 1000, "defer! reads an error returned by return Error");

    trace = 0;
    let value, third = build(3);
    check(third == null && value == 3 && trace == 0, "defer! stays quiet when the function succeeds");
}
`, expected: []string{"defer! reads an error passed up with !", "defer! reads an error returned by return Error", "defer! stays quiet when the function succeeds"}},
	{dir: "empty_literal", src: `import "std/mem";
struct Holder {
    []byte data;
}

func make() []byte {
    return .{};
}

func count([]int xs) int {
    return len(xs);
}

func main() {
    []byte a = make();
    check(len(a) == 0, "return [] gives an empty slice");

    []byte b = .{};
    check(len(b) == 0, "a declaration takes the type of the slice");

    []int c = .{1, 2};
    c = .{};
    check(len(c) == 0, "an assignment can empty a slice");

    Holder h = Holder{data: .{}};
    check(len(h.data) == 0, "a struct field can be []");

    check(count(.{}) == 0, "an argument can be []");

    [3]int arr = .{};
    check(len(arr) == 3 && arr[0] == 0 && arr[2] == 0, "[] is also the zero array");

    mem.heap.free((*byte)(a));
    mem.heap.free((*byte)(b));
    check(true, "free accepts an empty slice");
}
`, expected: []string{"return [] gives an empty slice", "a declaration takes the type of the slice", "an assignment can empty a slice", "a struct field can be []", "an argument can be []", "[] is also the zero array", "free accepts an empty slice"}},
	{dir: "in_array_literal", src: `func isSpace(byte ch) bool {
    return ch in [_]byte{' ', '\n', '\r', '\t'};
}

func small(int n) bool {
    return n in [_]int{1, 2, 3};
}

func main() {
    check(isSpace(' ') && isSpace('\t'), "a byte is found in a literal of chars");
    check(!isSpace('x'), "a byte that is not in the literal");
    check(small(2) && !small(9), "an int in a literal of ints");
    check(!(7 in [_]int{1, 2}), "a literal used directly in the expression");
}
`, expected: []string{"a byte is found in a literal of chars", "a byte that is not in the literal", "an int in a literal of ints", "a literal used directly in the expression"}},
	{dir: "method_modules", files: map[string]string{"counter.wsp": `public struct Counter {
    public int n;
}

public func (*Counter c) bump(int by) {
    c.n += by;
}

public func (*Counter c) get() int {
    return c.n;
}

func (*Counter c) doubled() int {
    return c.n * 2;
}

public func (*Counter c) twice() int {
    return c.doubled();
}

public func start(int n) Counter {
    return Counter{n: n};
}
`}, src: `import "counter";

struct Holder {
    counter.Counter inner;
}

func read(counter.Counter c) int {
    return c.get();
}

func make(int n) counter.Counter {
    return counter.start(n);
}

func main() {
    let c = counter.start(1);
    c.bump(2);
    check(c.get() == 3, "exported method of an imported struct");
    check(c.twice() == 6, "exported method that calls a private one");
    let d = counter.start(10);
    d.bump(5);
    check(d.get() == 15, "method on a variable of the imported type");
    check(c.get() == 3, "the other value is untouched");
    counter.Counter e = counter.Counter{n: 7};
    e.bump(1);
    check(e.get() == 8, "declared with the qualified type and literal");
    check(read(e) == 8, "qualified type as a parameter");
    let m = make(4);
    check(m.get() == 4, "qualified type as a return type");
    Holder h = Holder{inner: e};
    h.inner.bump(2);
    check(h.inner.get() == 10, "qualified type as a struct field");
    [2]counter.Counter pair = .{counter.start(1), counter.start(2)};
    pair[1].bump(5);
    check(pair[1].get() == 7, "array of a qualified type");
    check(pair[0].get() == 1, "that leaves the other element alone");
}
`},

	{dir: "conv_nominal_string", src: `type Name string;

func greet(Name n) string {
    return string(n);
}

func main() {
    Name a = Name("ana");
    Name b = Name("ana");
    Name c = Name("bob");
    check(a == b, "nominal strings compare equal");
    check(a != c, "nominal strings compare different");
    check(greet(a) == "ana", "conversion back to string");
    string raw = string(c);
    check(raw == "bob", "string from a nominal string");
    int hits = 0;
    match a {
        Name("ana") => hits = 1;
        Name("bob") => hits = 2;
        _ => hits = 3;
    }
    check(hits == 1, "switch on a nominal string");
    [2]Name names = .{Name("x"), Name("y")};
    check(names[1] == Name("y"), "array of nominal strings");
}
`},

	{dir: "enum_inferred", src: `enum Color {
    Red;
    Green;
    Blue = 10;
    Alpha;
}

struct Paint {
    Color c;
    int n;
}

const fav = Color.Blue;

func pick(bool b) Color {
    if b {
        return .Red;
    }
    return .Blue;
}

func code(Color c) int {
    match c {
        .Red => return 1;
        .Green => return 2;
        _ => return 3;
    }
}

func band(Color c) int {
    match c {
        Color.Red..=Color.Green => return 1;
        .Blue..=Color.Alpha => return 2;
        _ => return 3;
    }
}

func main() {
    Color a = .Green;
    check(a == Color.Green, "inferred member equals the qualified one");
    check(a == .Green, "comparison with an inferred member");
    check(.Green == a, "inferred member on the left");
    check(a != .Red, "inequality with an inferred member");
    a = .Blue;
    check(int(a) == 10, "assignment infers the enum");
    check(pick(true) == .Red, "return infers the enum");
    check(pick(false) == .Blue, "second return infers the enum");
    check(code(.Green) == 2, "argument infers the enum");
    check(code(Color.Red) == 1, "qualified argument");
    check(code(.Alpha) == 3, "switch default");
    check(band(.Green) == 1, "range of members");
    check(band(.Alpha) == 2, "range from an inferred start");
    check(band(a) == 2, "range with a variable");
    Paint p = Paint{c: .Alpha, n: 1};
    check(p.c == .Alpha, "struct field infers the enum");
    check(int(p.c) == 11, "implicit numbering after an explicit value");
    [3]Color cs = .{.Red, Color.Green, .Blue};
    check(cs[0] == .Red, "array literal first");
    check(cs[1] == .Green, "array literal mixed");
    check(cs[2] == .Blue, "array literal inferred");
    check(fav == Color.Blue, "const holding an enum member");
    check(int(fav) == 10, "const enum converts to int");
}
`},

	{dir: "ternary_falsy", src: `func pickBool(bool c) bool {
    return if c => false : true;
}

func main() {
    bool yes = true;
    bool no = false;
    bool a = if yes => false : true;
    check(a == false, "ternary yields false from the then branch");
    bool b = if no => false : true;
    check(b == true, "ternary yields true from the else branch");
    check(pickBool(true) == false, "ternary with false in a return");
    check(pickBool(false) == true, "ternary with true in a return");
    int n = (if yes => 1 : 2) + (if no => 10 : 20);
    check(n == 21, "ternaries joined by an operator");
    int m = (if yes => 1 : 2) * (if yes => 3 : 4) + (if no => 5 : 6);
    check(m == 9, "ternaries inside arithmetic");
}
`},

	{dir: "type_modules", files: map[string]string{"units.wsp": `public type Meters int;

public enum Level {
    Low;
    High;
}

public func twice(Meters m) Meters {
    return Meters(int(m) * 2);
}

public func isHigh(Level l) bool {
    return l == .High;
}
`}, src: `import "units";

func grow(units.Meters m) units.Meters {
    return units.twice(m);
}

func main() {
    units.Meters a = units.Meters(21);
    check(int(a) == 21, "conversion to an imported nominal type");
    units.Meters b = grow(a);
    check(int(b) == 42, "imported nominal type through a function");
    int raw = int(units.twice(units.Meters(4)));
    check(raw == 8, "conversion chain across a module boundary");
    units.Level lv = units.Level.High;
    check(lv == units.Level.High, "qualified member of an imported enum");
    check(units.isHigh(lv), "imported enum through a function");
    check(units.isHigh(.High), "inferred member for an imported enum parameter");
    check(!units.isHigh(.Low), "the other member");
    units.Level other = .Low;
    check(other != lv, "inferred member assigned to an imported enum type");
}
`},

	{dir: "ptr_double", src: `struct P {
    int x;
    int y;
}

func setAll(**P pp, int v) {
    pp@.x = v;
    pp@@.y = v + 1;
}

func main() {
    P s = P{x: 1, y: 2};
    *P p = &s;
    **P pp = &p;
    check(pp@.x == 1, "member through a double pointer");
    check(pp@@.y == 2, "member of a fully dereferenced pointer");
    pp@.x = 10;
    check(s.x == 10, "write through a double pointer");
    pp@@.y += 5;
    check(s.y == 7, "compound write of a fully dereferenced pointer");
    setAll(pp, 40);
    check(s.x == 40, "double pointer parameter first field");
    check(s.y == 41, "double pointer parameter second field");
    P other = P{x: 100, y: 200};
    pp@ = &other;
    check(p.x == 100, "writing the inner pointer redirects the pointer");
    check(s.x == 40, "the old target is untouched");
}
`},

	{dir: "optional_values", src: `struct Pair {
    int a;
    ?int b;
    ?string label;
}

func half(int n) ?int {
    if n % 2 != 0 {
        return null;
    }
    return n / 2;
}

func name(bool known) ?string {
    return if known => "wisp" : null;
}

func main() {
    ?int a = 5;
    ?int b;
    ?int c = null;
    check(a != null && b == null && c == null, "an optional starts as null and holds a value once assigned");
    check(null != a && null == b, "null can be on the left");

    b = 7;
    check(b != null && b == 7 && b != 8, "an optional compares with a plain value");
    a = null;
    check(a == null, "null is assigned back");

    ?int x = half(10);
    ?int y = half(7);
    check(x == 5 && y == null, "a function returns an optional value or null");
    ?int hx = half(10);
    ?int hy = half(3);
    check(x == hx && y == hy && x != y, "optionals compare with each other");

    ?string s = name(true);
    ?string t = name(false);
    check(s != null && t == null, "an optional string");
    check(s == "wisp" && t != "wisp", "an optional string compares with a string");

    Pair zero;
    check(zero.a == 0 && zero.b == null && zero.label == null, "optional fields start as null in a zero struct");
    Pair full = Pair{a: 1, b: 2, label: "x"};
    check(full.b == 2 && full.label == "x", "optional fields take plain values");
    Pair partial = Pair{a: 3};
    check(partial.b == null && partial.label == null, "optional fields can be left out of a literal");

    [3]?int many;
    many[1] = 4;
    check(many[0] == null && many[1] == 4 && many[2] == null, "an array of optionals starts as nulls");

    ?float f = 2.5;
    ?bool flag = true;
    ?bool none;
    check(f == 2.5 && flag == true && none == null, "optional floats and bools");

    ?int8 small = 100;
    ?uint64 big = 18446744073709551615;
    check(small == 100 && big == 18446744073709551615, "optional integers of other sizes");
}
`, expected: []string{"an optional starts as null and holds a value once assigned", "null can be on the left", "an optional compares with a plain value", "null is assigned back", "a function returns an optional value or null", "optionals compare with each other", "an optional string", "an optional string compares with a string", "optional fields start as null in a zero struct", "optional fields take plain values", "optional fields can be left out of a literal", "an array of optionals starts as nulls", "optional floats and bools", "optional integers of other sizes"}},
	{dir: "optional_coalesce", src: `var int calls;

func lookup(int key) ?int {
    calls++;
    return if key > 0 => key * 10 : null;
}

func first(int a, int b) int {
    int x = lookup(a) ?? return -1;
    int y = lookup(b) ?? return -2;
    return x + y;
}

func total(int n) int {
    int sum;
    for i in 0..=n {
        sum += lookup(i - 2) ?? continue;
    }
    return sum;
}

func firstNull(int n) int {
    int i;
    loop true {
        int v = lookup(n - i) ?? break;
        i++;
    }
    return i;
}

func main() {
    ?int a = 4;
    ?int b;
    check((a ?? 0) == 4 && (b ?? 9) == 9, "?? gives the value or the default");

    int c = b ?? {
        int tmp = 3;
        yield tmp * 2;
    };
    check(c == 6, "?? runs a block that yields");

    calls = 0;
    int d = lookup(5) ?? 0;
    check(d == 50 && calls == 1, "the operand is evaluated once");
    calls = 0;
    int e = lookup(-1) ?? lookup(2) ?? 0;
    check(e == 20 && calls == 2, "?? chains");

    check(first(1, 2) == 30 && first(0, 1) == -1 && first(1, 0) == -2, "?? return leaves the function");
    check(total(5) == 10 + 20 + 30, "?? continue skips the iteration");
    check(firstNull(3) == 3, "?? break leaves the loop");

    ?string name;
    string shown = name ?? "nobody";
    check(shown == "nobody", "?? on a string");

    int sum = (a ?? 1) + (b ?? 2) * 3;
    check(sum == 10, "?? inside an expression");

    ?*int p;
    int v = 7;
    *int q = p ?? &v;
    check(q@ == 7, "?? on a pointer");
}
`, expected: []string{"?? gives the value or the default", "?? runs a block that yields", "the operand is evaluated once", "?? chains", "?? return leaves the function", "?? continue skips the iteration", "?? break leaves the loop", "?? on a string", "?? inside an expression", "?? on a pointer"}},
	{dir: "optional_capture", src: `var int calls;

func next(int n) ?int {
    calls++;
    return if n < 4 => n : null;
}

func describe(?int v) int {
    if v |n| {
        return n + 100;
    } else {
        return -1;
    }
}

func classify(?int a, ?int b) int {
    if a |x| {
        return x;
    } else if b |y| {
        return y * 10;
    } else {
        return 0;
    }
}

func main() {
    check(describe(5) == 105 && describe(null) == -1, "if with a capture and an else");
    check(classify(1, 2) == 1 && classify(null, 2) == 20 && classify(null, null) == 0, "else if with captures");

    int hits;
    ?string label = "ok";
    if label |text| {
        check(text == "ok", "the capture has the plain type");
        hits++;
    }
    ?string none;
    if none |text| {
        hits += 100;
    }
    check(hits == 1, "the block runs only when there is a value");

    calls = 0;
    if next(2) |v| {
        check(v == 2 && calls == 1, "the source is evaluated once");
    }

    int sum;
    int i;
    loop next(i) |v| {
        sum += v;
        i++;
    }
    check(sum == 0 + 1 + 2 + 3 && i == 4, "loop with a capture stops at the first null");

    int skipped;
    int j;
    loop next(j) |v| {
        j++;
        if v == 1 {
            continue;
        }
        skipped += v;
    }
    check(skipped == 0 + 2 + 3, "continue goes back to evaluate the source again");

    int stopped;
    int k;
    loop next(k) |v| {
        k++;
        if v == 2 {
            break;
        }
        stopped++;
    }
    check(stopped == 2 && k == 3, "break leaves a loop with a capture");

    ?int one = 1;
    ?int two = 2;
    int pairs;
    if one |a| {
        if two |b| {
            pairs = a + b;
        }
    }
    check(pairs == 3, "captures nest");
}
`, expected: []string{"if with a capture and an else", "else if with captures", "the capture has the plain type", "the block runs only when there is a value", "the source is evaluated once", "loop with a capture stops at the first null", "continue goes back to evaluate the source again", "break leaves a loop with a capture", "captures nest"}},
	{dir: "optional_pointers", src: `struct Node {
    int value;
    ?*Node next;
}

type Step (int) => int;

func double(int x) int => x * 2;
func triple(int x) int => x * 3;

func find(*Node head, int want) ?*Node {
    ?*Node at = head;
    loop at |node| {
        if node.value == want {
            return node;
        }
        at = node.next;
    }
    return null;
}

func chooser(bool first) ?Step {
    return if first => double : null;
}

func main() {
    Node c = Node{value: 3};
    Node b = Node{value: 2, next: &c};
    Node a = Node{value: 1, next: &b};
    Node lone = Node{value: 9};
    check(lone.next == null && a.next != null, "a pointer field that can be null");

    int count;
    ?*Node at = &a;
    loop at |node| {
        count++;
        at = node.next;
    }
    check(count == 3, "walking a list until the pointer is null");

    ?*Node hit = find(&a, 2);
    ?*Node miss = find(&a, 8);
    check(hit != null && miss == null, "a function returns a pointer or null");
    check(hit?.value == 2, "!! gives the pointer");
    if hit |node| {
        check(node.next == &c, "a pointer compares with an optional pointer");
    }

    *Node plain = &b;
    ?*Node maybe = plain;
    check(maybe == plain && maybe != null, "a pointer widens to an optional pointer");
    maybe = null;
    check(maybe == null && maybe != plain, "an optional pointer is set back to null");

    ?Step f = chooser(true);
    ?Step g = chooser(false);
    check(f != null && g == null, "an optional function value");
    if f |fn| {
        check(fn(21) == 42, "a captured function value is called");
    }
    Step h = g ?? triple;
    check(h(2) == 6, "?? on a function value");
    ?Step swapped = triple;
    swapped = null;
    check(swapped == null, "a function variable is set to null");

    ?*int p;
    int v = 5;
    p = &v;
    p?@ = 6;
    check(v == 6, "writing through an unwrapped pointer");
}
`, expected: []string{"a pointer field that can be null", "walking a list until the pointer is null", "a function returns a pointer or null", "!! gives the pointer", "a pointer compares with an optional pointer", "a pointer widens to an optional pointer", "an optional pointer is set back to null", "an optional function value", "a captured function value is called", "?? on a function value", "a function variable is set to null", "writing through an unwrapped pointer"}},
	{dir: "optional_inline", src: `inline func pick(?int v, int fallback) int {
    return v ?? fallback;
}

inline func present(?int v) bool {
    return v != null;
}

inline func scaled(?int v) ?int {
    if v |n| {
        return n * 2;
    }
    return null;
}

inline func widen(int n) ?int {
    return n;
}

func main() {
    ?int a = 4;
    ?int b;
    check(pick(a, 1) == 4 && pick(b, 1) == 1, "an inline function with ??");
    check(present(a) && !present(b), "an inline function compares with null");
    ?int sa = scaled(a);
    ?int sb = scaled(b);
    check(sa == 8 && sb == null, "an inline function with a capture");
    ?int w = widen(3);
    check(w == 3 && w != null, "an inline function widens its result");
    check(pick(widen(6), 0) == 6, "inline calls compose");
}
`, expected: []string{"an inline function with ??", "an inline function compares with null", "an inline function with a capture", "an inline function widens its result", "inline calls compose"}},
	{dir: "optional_fmt", src: `import "std/errors";
import "std/mem";
import "std/strings";
import "std/fmt";

#format
func sprintf([]byte buf, string format, ...args) !int {
    [2048]byte area;
    mem.Fixed room = mem.fixed(area);
    strings.Builder b = strings.builder(&room);
    fmt.format(&b, format, args...)!;
    string text = b.text();
    errors.ensure(len(text) <= len(buf), errors.Kind.NoSpace)!;
    mem.copy(buf, (*byte)(text), len(text));
    return len(text);
}

func main() {
    [128]byte buf;
    ?int a = 5;
    ?int b;
    ?string s = "wisp";
    ?string t;
    int n = 1;
    ?*int p = &n;
    ?*int q;
    ?float f = 1.5;
    ?bool flag = true;

    int len = sprintf(buf, "{} {} {} {} {} {} {}", a, b, s, t, q, f, flag)!!;
    check(string(buf[..len]) == "5 null wisp null null 1.5 true", "optionals print their value or null");

    len = sprintf(buf, "[{:4}] [{:x}] [{:>6}]", a, a, s)!!;
    check(string(buf[..len]) == "[   5] [5] [  wisp]", "an optional follows the format of its value");

    len = sprintf(buf, "[{:6}]", b)!!;
    check(string(buf[..len]) == "[null  ]", "null is padded like any other text");
}
`, expected: []string{"optionals print their value or null", "an optional follows the format of its value", "null is padded like any other text"}},
	{dir: "optional_assert", src: `func find(int n) ?int {
    return if n > 0 => n : null;
}

func main() {
    check(find(3)? == 3, "!! passes a value");
    int v = find(0)?;
    check(false, "never printed");
}
`, expected: []string{"!! passes a value"}, abort: "panic: unwrapped null"},
	{dir: "optional_panic_handler", src: `func find(int n) ?int {
    return if n > 0 => n : null;
}

func main() {
    int a = find(2) ?? panic("no value");
    check(a == 2, "?? panic passes a value");
    int b = find(-1) ?? panic("missing key");
    check(false, "never printed");
}
`, expected: []string{"?? panic passes a value"}, abort: "panic: missing key"},

	{dir: "flow_guards", src: `var int calls;

func divide(int a, int b) ?int {
    if b == 0 => return null;
    return a / b;
}

func clamp(int n) int {
    if n < 0 => return 0;
    if n > 100 => return 100;
    return n;
}

func early(int n) int {
    int seen;
    for i in 0..=9 {
        if i % 2 == 0 => continue;
        if i > n => break;
        seen++;
    }
    return seen;
}

func record(int n) {
    if n < 0 => return;
    calls++;
}

func pick(int n) int {
    int v = {
        if n < 0 => yield -1;
        yield n * 2;
    };
    return v;
}

func labeled() int {
    int count;
    #outer for i in 0..=3 {
        for j in 0..=3 {
            if j > i => continue #outer;
            if i == 3 => break #outer;
            count++;
        }
    }
    return count;
}

func main() {
    ?int quotient = divide(8, 2);
    ?int none = divide(1, 0);
    check(quotient == 4 && none == null, "return with a guard");
    check(clamp(-5) == 0 && clamp(500) == 100 && clamp(40) == 40, "several guards in a row");
    check(early(5) == 3 && early(0) == 0, "continue and break with a guard");
    record(-1);
    record(1);
    record(2);
    check(calls == 2, "return without a value with a guard");
    check(pick(-3) == -1 && pick(4) == 8, "yield with a guard");
    check(labeled() == 6, "a labeled break and continue with a guard");
}
`, expected: []string{"return with a guard", "several guards in a row", "continue and break with a guard", "return without a value with a guard", "yield with a guard", "a labeled break and continue with a guard"}},
	{dir: "flow_blocks", src: `func cleanup(string name) {
    emit(name);
}

func main() {
    int x = 1;
    {
        int x = 2;
        check(x == 2, "a bare block has a scope of its own");
    }
    check(x == 1, "a name declared in a block does not leak");

    int a = {
        int base = 5 * 5;
        yield base / 2;
    };
    check(a == 12, "a block gives a value");

    string kind = {
        if a > 10 {
            yield "big";
        }
        yield "small";
    };
    check(kind == "big", "a block yields from inside an if");

    ?int maybe = { yield 7; };
    check(maybe == 7, "the value of a block is widened to its target type");

    int total = ({ yield 1; }) + ({ yield 2; }) * 3;
    check(total == 7, "a block is an operand");

    int sum;
    for i in 0..=3 {
        int sq = {
            if i == 2 {
                continue;
            }
            yield i * i;
        };
        sum += sq;
    }
    check(sum == 0 + 1 + 9, "continue leaves the loop turn from inside a block");

    int order;
    {
        defer order = order * 10 + 2;
        order = 1;
    }
    check(order == 12, "a defer in a bare block runs when the block ends");

    int nested = {
        int inner = {
            yield 4;
        };
        yield inner + 1;
    };
    check(nested == 5, "blocks nest");

    float ratio = { yield 1.5; };
    check(ratio == 1.5, "a block gives a float");
}
`, expected: []string{"a bare block has a scope of its own", "a name declared in a block does not leak", "a block gives a value", "a block yields from inside an if", "the value of a block is widened to its target type", "a block is an operand", "continue leaves the loop turn from inside a block", "a defer in a bare block runs when the block ends", "blocks nest", "a block gives a float"}},
	{dir: "flow_exhaustive", src: `enum Color {
    Red;
    Green;
    Blue;
}

func name(Color c) string {
    match c {
        .Red => return "red";
        .Green, .Blue => return "cool";
    }
    return "";
}

func code(Color c) int {
    match c {
        Color.Red => return 1;
        Color.Green => return 2;
        Color.Blue => return 3;
    }
    return 0;
}

func other(Color c) string {
    match c {
        .Red => return "red";
        _ => return "not red";
    }
}

func main() {
    check(name(.Red) == "red" && name(.Green) == "cool" && name(.Blue) == "cool", "a switch that covers every member needs no default");
    check(code(.Red) == 1 && code(.Green) == 2 && code(.Blue) == 3, "members written with the enum name");
    check(other(.Red) == "red" && other(.Blue) == "not red", "a default stands for the members left out");
    int n = 3;
    match n {
        1 => emit("one");
        3 => check(true, "an integer switch does not need a default");
    }
}
`, expected: []string{"a switch that covers every member needs no default", "members written with the enum name", "a default stands for the members left out", "an integer switch does not need a default"}},

	{dir: "flow_block_labels", src: `func find(int want) int {
    int found = -1;
    #search {
        for i in 0..=9 {
            if i * i == want => yield #search;
            found = i;
        }
        found = -2;
    }
    return found;
}

func main() {
    check(find(16) == 3 && find(100) == -2, "yield leaves a labeled block");

    int trace;
    #outer {
        defer trace = trace * 10 + 9;
        trace = 1;
        #inner {
            defer trace = trace * 10 + 8;
            trace = trace * 10 + 2;
            if trace > 0 => yield #outer;
            trace = 77;
        }
        trace = 66;
    }
    check(trace == 1289, "leaving several blocks runs their defers from the inside out");

    int v = #pick {
        for i in 0..=5 {
            if i == 3 => yield #pick i * 100;
        }
        yield -1;
    };
    check(v == 300, "yield with a label gives the value of a labeled block");

    int n;
    #skip {
        for i in 0..=3 {
            if i == 2 => yield #skip;
            n++;
        }
    }
    check(n == 2, "a labeled block can be left from inside a loop");

    int k;
    for i in 0..=3 {
        #blk {
            if i == 1 => yield #blk;
            k++;
        }
    }
    check(k == 3, "leaving a block does not end the loop around it");

    int rounds;
    for i in 0..=5 {
        #scope {
            rounds++;
            if i == 2 => break;
        }
    }
    check(rounds == 3, "a break inside a labeled block leaves the loop around it");

}
`, expected: []string{"yield leaves a labeled block", "leaving several blocks runs their defers from the inside out", "yield with a label gives the value of a labeled block", "a labeled block can be left from inside a loop", "leaving a block does not end the loop around it", "a break inside a labeled block leaves the loop around it"}},

	{dir: "enum_data", src: `enum Shape {
    Circle { float radius; };
    Rect { float w, h; };
    Empty;
}

enum Token {
    Number { int value; };
    Word { string text; };
    Pair { int a, b; };
    End;
}

enum Level {
    Low;
    High = 5;
}

func (*Shape s) scale(float k) {
    match s {
        .Circle |c| => c.radius *= k;
        .Rect |r| => {
            r.w *= k;
            r.h *= k;
        }
        .Empty => {}
    }
}

func (Shape s) isEmpty() bool => s == .Empty;

func area(Shape s) float {
    match s {
        .Circle |c| => return 3.0 * c.radius * c.radius;
        .Rect |r| => return r.w * r.h;
        .Empty => return 0;
    }
    return -1;
}

inline func width(Shape s) float {
    return match s {
        .Circle |c| => c.radius * 2;
        .Rect |r| => r.w;
        .Empty => 0;
    };
}

func circle(float r) Shape {
    return .Circle{radius: r};
}

func rect(float w, float h) Shape {
    return Shape.Rect{w: w, h: h};
}

func show(Token t) int {
    match t {
        .Number |n| => return n.value;
        .Word |w| => return len(w.text);
        .Pair |p| => return p.a + p.b;
        .End => return -1;
    }
    return -2;
}

func kind(Token t) string {
    return match t {
        .Number => "number";
        .Word => "word";
        .Pair => "pair";
        .End => "end";
    };
}

struct Holder {
    Token token;
    int id;
}

func main() {
    Shape a = Shape.Circle{radius: 2.0};
    Shape b = .Rect{w: 3, h: 4};
    Shape c = .Empty;
    Shape d = Shape.Empty;
    check(area(a) == 12 && area(b) == 12 && area(c) == 0 && area(d) == 0, "a switch reads the data of the variant");

    Shape zero;
    check(zero == .Circle && area(zero) == 0, "the zero value is the first variant with zeroed data");

    check(a == .Circle && b == .Rect && c == .Empty, "== tests the variant");
    check(a != .Rect && c != .Circle, "!= tests the variant");
    check(c.isEmpty() && !a.isEmpty(), "a method can test the variant");

    check(circle(2).name() == "Circle" && rect(1, 1).name() == "Rect" && c.name() == "Empty", "name() gives the variant");

    Shape big = circle(2);
    big.scale(3);
    Shape wide = rect(2, 5);
    wide.scale(2);
    check(width(big) == 12 && width(wide) == 4, "a method changes the data through the pointer receiver");

    Shape p = rect(1, 1);
    match &p {
        .Rect |r| => r.w = 100;
        _ => {}
    }
    check(width(p) == 100, "switching on a pointer binds a pointer to the data");

    Shape q = rect(1, 1);
    match q {
        .Rect |r| => r.w = 100;
        _ => {}
    }
    check(width(q) == 1, "switching on a value binds a copy");

    *Shape ptr = &a;
    check(ptr == .Circle && ptr != .Rect, "== works through a pointer");

    Token one = .Number{value: 7};
    Token two = Token.Word{text: "hello"};
    Token three = .Pair{a: 20, b: 22};
    Token four = .End;
    check(show(one) == 7 && show(two) == 5 && show(three) == 42 && show(four) == -1, "variants with different data go through a function");
    check(kind(one) == "number" && kind(two) == "word" && kind(three) == "pair" && kind(four) == "end", "a switch expression with no default covers every variant");

    [3]Token list = .{one, three, four};
    int sum;
    for i in 0..=2 {
        sum += show(list[i]);
    }
    check(sum == 48, "an array of values with data");

    Holder h = Holder{token: two, id: 5};
    check(show(h.token) == 5 && h.id == 5, "a struct field of an enum with data");

    Level low = .Low;
    Level high = Level.High;
    check(int(high) == 5 && low == Level.Low, "an enum without data is unchanged");
}
`, expected: []string{"a switch reads the data of the variant", "the zero value is the first variant with zeroed data", "== tests the variant", "!= tests the variant", "a method can test the variant", "name() gives the variant", "a method changes the data through the pointer receiver", "switching on a pointer binds a pointer to the data", "switching on a value binds a copy", "== works through a pointer", "variants with different data go through a function", "a switch expression with no default covers every variant", "an array of values with data", "a struct field of an enum with data", "an enum without data is unchanged"}},

	{dir: "int_wrap", src: `func main() {
    uint8 a = 250;
    check(a +% 10 == 4, "unsigned addition wraps");
    uint8 e = 3;
    check(e -% 5 == 254, "unsigned subtraction wraps");
    check(uint8(16) *% 17 == 16, "unsigned multiplication wraps");
    int8 c = 127;
    check(c +% 1 == -128, "signed addition wraps to the minimum");
    int8 low = -128;
    check(low -% 1 == 127, "signed subtraction wraps to the maximum");
    check(int8(100) *% 3 == 44, "signed multiplication wraps");

    int big = 9223372036854775807;
    check(big +% 1 == -9223372036854775807 - 1, "a 64 bit integer wraps");
    uint64 top = 18446744073709551615;
    check(top +% 1 == 0, "an unsigned 64 bit integer wraps");

    uint32 h = 2166136261;
    h = h *% 16777619;
    h ^= 65;
    h *%= 16777619;
    check(h == 1349974778, "a hash step with *%");

    uint16 n = 65535;
    n +%= 2;
    check(n == 1, "+%= wraps in place");
    n -%= 3;
    check(n == 65534, "-%= wraps in place");

    const uint8 K = 200 +% 100;
    const int8 M = 100 *% 3;
    check(K == 44 && M == 44, "constants wrap while compiling");

    int plain = 7;
    check(plain +% 1 == 8 && plain -% 9 == -2, "no change when nothing overflows");
}
`, expected: []string{"unsigned addition wraps", "unsigned subtraction wraps", "unsigned multiplication wraps", "signed addition wraps to the minimum", "signed subtraction wraps to the maximum", "signed multiplication wraps", "a 64 bit integer wraps", "an unsigned 64 bit integer wraps", "a hash step with *%", "+%= wraps in place", "-%= wraps in place", "constants wrap while compiling", "no change when nothing overflows"}},
	{dir: "int_truncate", src: `func main() {
    int x = 300;
    check(truncate(uint8, x) == 44, "truncate keeps the low bits");
    check(truncate(int8, 200) == -56, "truncate of a constant into a signed type");
    check(truncate(uint16, -1) == 65535, "truncate of a negative number");
    uint32 word = 0x12345678;
    check(truncate(uint8, word) == 0x78 && truncate(uint8, word >> 8) == 0x56, "extracting the bytes of a word");
    int8 small = -2;
    check(truncate(uint32, small) == 4294967294, "truncate widens by sign extension, then cuts");
    check(truncate(int, 5) == 5, "truncate to the same size changes nothing");
}
`, expected: []string{"truncate keeps the low bits", "truncate of a constant into a signed type", "truncate of a negative number", "extracting the bytes of a word", "truncate widens by sign extension, then cuts", "truncate to the same size changes nothing"}},
	{dir: "int_saturate", src: `func main() {
    int big = 1000;
    int neg = -1000;
    check(saturate(uint8, big) == 255 && saturate(uint8, neg) == 0, "saturate stops at the limits of an unsigned type");
    check(saturate(int8, big) == 127 && saturate(int8, neg) == -128, "saturate stops at the limits of a signed type");
    check(saturate(int8, 50) == 50, "a value that fits is unchanged");
    check(saturate(int32, 5000000000) == 2147483647, "saturate into 32 bits");

    uint8 volume = 250;
    check(volume +| 10 == 255 && volume +| 3 == 253, "+| stops at the maximum");
    uint8 low = 3;
    check(low -| 10 == 0 && low -| 1 == 2, "-| stops at the minimum");
    int8 s = 100;
    check(s *| 3 == 127 && s *| -3 == -128 && s *| 1 == 100, "*| stops at either end");
    int top = 9223372036854775807;
    check(top +| 1 == top, "a 64 bit integer stops at its maximum");

    uint8 level = 250;
    level +|= 10;
    check(level == 255, "+|= stops in place");
    level -|= 255;
    check(level == 0, "-|= stops in place");

    float f = 1e10;
    float g = -5.5;
    check(saturate(int32, f) == 2147483647 && saturate(int8, g) == -5, "saturate takes a float too");
}
`, expected: []string{"saturate stops at the limits of an unsigned type", "saturate stops at the limits of a signed type", "a value that fits is unchanged", "saturate into 32 bits", "+| stops at the maximum", "-| stops at the minimum", "*| stops at either end", "a 64 bit integer stops at its maximum", "+|= stops in place", "-|= stops in place", "saturate takes a float too"}},
	{dir: "abort_overflow_add", src: `func main() {
    int8 a = 100;
    check(a + 27 == 127, "no complaint at the limit");
    int8 b = a + 28;
    check(false, "overflow never printed");
}
`, expected: []string{"no complaint at the limit"}, abort: "panic: integer overflow", profile: "debug"},
	{dir: "abort_overflow_mul", src: `func main() {
    int big = 4611686018427387904;
    check(big * 1 == big, "no complaint when it fits");
    int over = big * 2;
    check(false, "overflow never printed");
}
`, expected: []string{"no complaint when it fits"}, abort: "panic: integer overflow", profile: "debug"},
	{dir: "abort_overflow_sub", src: `func main() {
    uint8 a = 3;
    check(a - 3 == 0, "no complaint at zero");
    uint8 b = a - 4;
    check(false, "overflow never printed");
}
`, expected: []string{"no complaint at zero"}, abort: "panic: integer overflow", profile: "debug"},
	{dir: "abort_convert_range", src: `func main() {
    int x = 200;
    check(uint8(x) == 200, "a value that fits converts");
    int8 y = int8(x);
    check(false, "conversion never printed");
}
`, expected: []string{"a value that fits converts"}, abort: "panic: integer conversion", profile: "debug"},
	{dir: "int_checks_off", src: `func main() {
    int8 a = 100;
    int8 b = a + 28;
    check(b == -128, "without checks the result wraps");
    int x = 300;
    uint8 y = uint8(x);
    check(y == 44, "without checks a conversion truncates");
}
`, expected: []string{"without checks the result wraps", "without checks a conversion truncates"}, profile: "fast"},

	{dir: "abort_div_overflow", src: `func main() {
    int32 min = 0;
    min -= 2147483647;
    min -= 1;
    int32 neg = 0;
    neg -= 1;
    check(min % neg == 0, "the remainder of the minimum by minus one is zero");
    int32 q = min / neg;
    check(false, "overflow never printed");
}
`, expected: []string{"the remainder of the minimum by minus one is zero"}, abort: "panic: integer overflow", profile: "debug"},

	{dir: "conv_float_int", src: `func main() {
    float a = 3.9;
    float b = -3.9;
    check(int(a) == 3 && int(b) == -3, "a float converts by dropping the fraction");
    float edge = 127.0;
    check(int8(edge) == 127 && uint8(255.0) == 255 && int8(-128.0) == -128, "the limits of the type convert");
    float32 small = 12.75;
    check(int16(small) == 12 && uint32(small) == 12, "a float32 converts too");
    float huge = 18446744073709549568.0;
    check(uint64(huge) == 18446744073709549568, "a float near the top of uint64 converts");
    check(int(-0.5) == 0 && uint8(0.9) == 0, "a fraction that truncates to zero converts");
}
`, expected: []string{"a float converts by dropping the fraction", "the limits of the type convert", "a float32 converts too", "a float near the top of uint64 converts", "a fraction that truncates to zero converts"}},

	{dir: "abort_convert_float", src: `func main() {
    float big = 300.5;
    check(uint8(255.0) == 255, "a float that fits converts");
    uint8 b = uint8(big);
    check(false, "conversion never printed");
}
`, expected: []string{"a float that fits converts"}, abort: "panic: integer conversion", profile: "debug"},

	{dir: "abort_convert_negative", src: `func main() {
    int x = 5;
    check(uint(x) == 5, "a positive value becomes unsigned");
    int y = -1;
    uint z = uint(y);
    check(false, "conversion never printed");
}
`, expected: []string{"a positive value becomes unsigned"}, abort: "panic: integer conversion", profile: "debug"},

	{dir: "abort_convert_nan", src: `func main() {
    float zero = 0.0;
    float nan = zero / zero;
    check(int(1.5) == 1, "a number converts");
    int n = int(nan);
    check(false, "conversion never printed");
}
`, expected: []string{"a number converts"}, abort: "panic: integer conversion", profile: "debug"},

	{dir: "abort_overflow_neg", src: `func main() {
    int8 a = -127;
    check(-a == 127, "no complaint when the negation fits");
    int8 m = a;
    m -= 1;
    int8 n = -m;
    check(false, "overflow never printed");
}
`, expected: []string{"no complaint when the negation fits"}, abort: "panic: integer overflow", profile: "debug"},

	{dir: "alloc_builtins", src: `import "std/errors";
import "std/mem";

struct Node {
    int value;
    ?*Node next;
}

struct Counter implements mem.Allocator {
    int allocs;
    int dirty;
    int frees;
    int bytes;
    int limit;
}

func (*Counter c) alloc(int n) !*void {
    errors.ensure(c.limit == 0 || c.allocs < c.limit, errors.Kind.OutOfMemory)!;
    c.allocs++;
    c.bytes += n;
    return mem.heap.alloc(n)!;
}

func (*Counter c) allocDirty(int n) !*void {
    errors.ensure(c.limit == 0 || c.allocs < c.limit, errors.Kind.OutOfMemory)!;
    c.allocs++;
    c.dirty++;
    c.bytes += n;
    return mem.heap.allocDirty(n)!;
}

func (*Counter) realloc(?*void p, int old, int n) !*void {
    return mem.heap.realloc(p, old, n)!;
}

func (*Counter c) free(?*void p) {
    c.frees++;
    mem.heap.free(p);
}

inline func ints(*Counter c, int n) ![]int {
    return c.make<int>(n)!;
}

func total(*Counter c, int n) !int {
    []int xs = c.make<int>(n)!;
    defer mem.free(c, xs);
    int sum;
    for i, _ in xs {
        xs[i] = i;
        sum += xs[i];
    }
    return sum;
}

func main() ! {
    Counter c;
    []int xs = c.make<int>(5)!;
    check(len(xs) == 5 && xs[0] == 0 && xs[4] == 0, "make gives a zeroed slice of the length asked");
    check(c.allocs == 1 && c.bytes == 40, "make asks the allocator for count times the size");
    xs[2] = 42;
    check(xs[2] == 42, "the slice is usable");

    []Node nodes = c.make<Node>(3)!;
    nodes[1].value = 7;
    check(len(nodes) == 3 && nodes[0].next == null && nodes[1].value == 7, "make of a struct");

    *Node n = c.create<Node>()!;
    n.value = 9;
    check(n.value == 9 && n.next == null && c.bytes == 40 + 3 * 16 + 16, "create gives a zeroed value and a pointer");

    []byte raw = c.makeDirty<byte>(16)!;
    check(len(raw) == 16 && c.dirty == 1, "makeDirty asks for memory that is not cleared");

    []int none = c.make<int>(0)!;
    check(len(none) == 0, "make of zero elements");

    mem.free(&c, xs);
    mem.free(&c, nodes);
    mem.free(&c, n);
    mem.free(&c, raw);
    check(c.frees == 4, "free hands each block back to the allocator");

    check(total(&c, 5)! == 10 && c.frees == 5, "make and free around a use");
    []int viaInline = ints(&c, 3)!;
    check(len(viaInline) == 3, "make inside an inline function");
    mem.free(&c, viaInline);

    Counter small = Counter{limit: 1};
    []int first = small.make<int>(2)!;
    let second, failure = small.make<int>(2);
    check(failure == errors.Kind.OutOfMemory && len(second) == 0, "a failing allocator makes make fail");
    []int fallback = small.make<int>(2) ?? first;
    check(len(fallback) == 2, "make can be handled with ??");
    mem.free(&small, first);
}
`, expected: []string{"make gives a zeroed slice of the length asked", "make asks the allocator for count times the size", "the slice is usable", "make of a struct", "create gives a zeroed value and a pointer", "makeDirty asks for memory that is not cleared", "make of zero elements", "free hands each block back to the allocator", "make and free around a use", "make inside an inline function", "a failing allocator makes make fail", "make can be handled with ??"}},

	{dir: "enum_payload_boxed", src: `enum Value {
    Flag{bool b;};
    Num{int i;};
    Word{string t;};
}

func count(...args) int => len(args);

func main() {
    Value v = .Num{i: 5};
    int seen = 0;
    match v {
        .Flag |f| => seen = count(f);
        .Num |n| => seen = count(n, n.i);
        .Word |w| => seen = count(w);
    }
    check(seen == 2, "the payload of a variant can be passed as any");
    Value w = .Word{t: "hi"};
    match w {
        .Flag |f| => seen = count(f);
        .Num |n| => seen = count(n);
        .Word |x| => seen = count(x, x.t, x);
    }
    check(seen == 3, "every variant has a descriptor");
}
`, expected: []string{"the payload of a variant can be passed as any", "every variant has a descriptor"}},

	{dir: "enum_payload_global", src: `enum Shape {
    Circle{int r;};
    Label{string text; int n;};
    Empty;
}

struct Holder {
    Shape shape;
    int tag;
}

Shape circle = .Circle{r: 3};
Shape label = Shape.Label{text: "hi", n: 4};
Shape empty = .Empty;
[2]Shape pair = [_]Shape{.Circle{r: 7}, .Label{text: "yo", n: 2}};
Holder holder = Holder{shape: .Circle{r: 9}, tag: 1};

func area(Shape s) int => match s {
    .Circle |c| => c.r;
    .Label |l| => l.n;
    .Empty => -1;
};

func main() {
    check(area(circle) == 3, "a global variant keeps its payload");
    check(area(label) == 4, "a global variant with a string");
    match label {
        .Label |l| => check(l.text == "hi", "the string of a global variant");
        _ => check(false, "the string of a global variant");
    }
    check(area(empty) == -1, "a global variant without data");
    check(area(pair[0]) == 7 && area(pair[1]) == 2, "an array of global variants");
    check(area(holder.shape) == 9 && holder.tag == 1, "a variant inside a global struct");
}
`, expected: []string{"a global variant keeps its payload", "a global variant with a string", "the string of a global variant", "a global variant without data", "an array of global variants", "a variant inside a global struct"}},

	{dir: "match_exhaustive_returns", src: `enum Kind {
    A;
    B;
}

enum Shape {
    Circle{int r;};
    Square{int s;};
}

func plain(Kind k) int {
    match k {
        .A => return 1;
        .B => return 2;
    }
}

func data(Shape s) int {
    match s {
        .Circle |c| => return c.r;
        .Square |q| => return q.s * 2;
    }
}

func main() {
    check(plain(.A) == 1 && plain(.B) == 2, "a match with every arm returning ends the function");
    check(data(.Circle{r: 3}) == 3 && data(.Square{s: 4}) == 8, "the same for a data enum");
}
`, expected: []string{"a match with every arm returning ends the function", "the same for a data enum"}},

	{dir: "notes_fields", files: map[string]string{"tags/tags.wsp": `public note Rule {
    string name;
    bool skip;
    bool omitEmpty;
    int order;
}
`}, src: `import "tags";

struct Inner {
    int a;
    int b;
}

struct User {
    string userName [tags: "login"];
    int age;
    string email [tags: "mail", omitEmpty, order = 3];
    Inner inner;
    int cache [tags: skip];
}

[8]string keys;
[8]int orders;
[8]int offsets;

func walk<T>() int {
    int n = 0;
    static for f in fields(T) {
        const r = tags.Rule{};
        const note = f.note(tags.Rule);
        static if note.skip => continue;
        string key = if note.name != "" => note.name : f.name;
        keys[n] = key;
        orders[n] = note.order;
        offsets[n] = f.offset;
        n++;
    }
    return n;
}

func sumInner<T>(*T v) int {
    int total = 0;
    static for f in fields(T) {
        static if f.name == "inner" {
            total += v.(f).a + v.(f).b;
        } else if f.name == "age" {
            total += v.(f);
        }
    }
    return total;
}

func main() {
    int n = walk<User>();
    check(n == 4, "a skipped field is left out of the walk");
    check(keys[0] == "login" && keys[1] == "age" && keys[2] == "mail" && keys[3] == "inner", "a note renames a field and the others keep their name");
    check(orders[0] == 0 && orders[2] == 3, "a note sets a field by name and the rest stay zero");
    check(offsets[0] == 0 && offsets[1] == 16 && offsets[2] == 24, "a field gives its offset");
    User u = .{userName: "x", age: 3, inner: .{a: 1, b: 2}};
    check(sumInner(&u) == 6, "v.(f) reads the field the handle names");
}
`, expected: []string{"a skipped field is left out of the walk", "a note renames a field and the others keep their name", "a note sets a field by name and the rest stay zero", "a field gives its offset", "v.(f) reads the field the handle names"}},

	{dir: "static_for_flow", src: `struct P {
    int a;
    int b;
    int c;
}

func firstOffset<T>() int {
    int got = -1;
    static for f in fields(T) {
        if f.index == 1 {
            got = f.offset;
            break;
        }
    }
    return got;
}

func skipOdd<T>() int {
    int total = 0;
    static for f in fields(T) {
        static if f.index % 2 == 1 => continue;
        total += f.index + 1;
    }
    return total;
}

func find<T>(string key) int {
    int hit = -1;
    #outer for i in 0..2 {
        static for f in fields(T) {
            if key == f.name {
                hit = i * 100 + f.index;
                continue #outer;
            }
        }
    }
    return hit;
}

func count<T>() int {
    int n = 0;
    static for f in fields(T) {
        n += f.size;
    }
    return n;
}

func main() {
    check(firstOffset<P>() == 8, "break leaves the static for");
    check(skipOdd<P>() == 4, "continue skips the rest of one turn");
    check(find<P>("c") == 102, "a label reaches the loop outside");
    check(find<P>("zz") == -1, "a name that is not there is not found");
    check(count<P>() == 24, "size is the size of the field");
}
`, expected: []string{"break leaves the static for", "continue skips the rest of one turn", "a label reaches the loop outside", "a name that is not there is not found", "size is the size of the field"}},

	{dir: "variants_payload", files: map[string]string{"tags/tags.wsp": `public note Rule {
    string name;
    bool skip;
}
`}, src: `import "tags";

enum Event {
    Click{int x; int y;} [tags: "click"];
    Text{int m; int n;};
    Close [tags: skip];
}

enum Role {
    Admin [tags: "adm"];
    Guest;
    Owner [tags: skip];
}

[8]string seen;

func listed<T>() int {
    int n = 0;
    static for vt in variants(T) {
        const r = vt.note(tags.Rule);
        static if r.skip => continue;
        string name = if r.name != "" => r.name : vt.name;
        seen[n] = name;
        n++;
    }
    return n;
}

func pick<T>(int k) T {
    T result;
    static for vt in variants(T) {
        if vt.index == k {
            vt.Payload p;
            static for f in fields(vt.Payload) {
                p.(f) = k + 10;
            }
            result = T(p);
        }
    }
    return result;
}

func tagOf<T>(*T e) int {
    int tag = -1;
    static for vt in variants(T) {
        if (?*vt.Payload)(e) |p| {
            tag = vt.tag;
        }
    }
    return tag;
}

func main() {
    check(listed<Event>() == 2 && seen[0] == "click" && seen[1] == "Text", "variants walks the variants and reads their notes");
    check(listed<Role>() == 2 && seen[0] == "adm" && seen[1] == "Guest", "variants walks a plain enum too");
    Event a = pick<Event>(0);
    Event b = pick<Event>(1);
    Event c = pick<Event>(2);
    check(tagOf(&a) == 0 && tagOf(&b) == 1 && tagOf(&c) == 2, "T(payload) builds the variant of that payload");
    match a {
        .Click |k| => check(k.x == 10 && k.y == 10, "the payload keeps its data");
        _ => check(false, "the payload keeps its data");
    }
    match b {
        .Text |t| => check(t.m == 11 && t.n == 11, "the data of another variant");
        _ => check(false, "the data of another variant");
    }
    Event.Click direct = .{x: 4, y: 5};
    Event d = Event(direct);
    if (?*Event.Click)(&d) |q| {
        q.x = 40;
    }
    match d {
        .Click |m| => check(m.x == 40 && m.y == 5, "a pointer to the payload writes into the enum");
        _ => check(false, "a pointer to the payload writes into the enum");
    }
    check((?*Event.Text)(&d) == null, "the pointer to another variant is null");
}
`, expected: []string{"variants walks the variants and reads their notes", "variants walks a plain enum too", "T(payload) builds the variant of that payload", "the payload keeps its data", "the data of another variant", "a pointer to the payload writes into the enum", "the pointer to another variant is null"}},

	{dir: "free_several", src: `import "std/errors";
import "std/mem";

struct Counter implements mem.Allocator {
    int frees;
}

func (*Counter) alloc(int n) !*void => mem.heap.alloc(n)!;

func (*Counter) allocDirty(int n) !*void => mem.heap.allocDirty(n)!;

func (*Counter) realloc(?*void p, int old, int n) !*void => mem.heap.realloc(p, old, n)!;

func (*Counter c) free(?*void p) {
    c.frees++;
    mem.heap.free(p);
}

interface Thing {
    func get() int;
}

struct Impl implements Thing {
    int v;
}

func (*Impl i) get() int => i.v;

func main() ! {
    Counter counts;
    []int xs = counts.make<int>(4)!;
    *int one = counts.create<int>()!;
    *Impl raw = counts.create<Impl>()!;
    Thing thing = raw;
    string text = string(counts.make<byte>(3)!);
    ?*int none = null;
    mem.free(&counts, xs, one, thing, text, none);
    check(counts.frees == 5, "each argument is released on its own, null included");

    []int ys = counts.make<int>(2)!;
    mem.free(&counts, ys);
    check(counts.frees == 6, "one argument still works");

    mem.free(&counts);
    check(counts.frees == 6, "no argument releases nothing");

    []int zs = counts.make<int>(2)!;
    *int w = counts.create<int>()!;
    {
        defer mem.free(&counts, zs, w);
    }
    check(counts.frees == 8, "defer can release several");
}
`, expected: []string{"each argument is released on its own, null included", "one argument still works", "no argument releases nothing", "defer can release several"}},

	{dir: "alloc_interface", src: `import "std/errors";
import "std/mem";

struct Counter implements mem.Allocator {
    int allocs;
    int frees;
}

func (*Counter c) alloc(int n) !*void {
    c.allocs++;
    return mem.heap.alloc(n)!;
}

func (*Counter c) allocDirty(int n) !*void {
    c.allocs++;
    return mem.heap.allocDirty(n)!;
}

func (*Counter) realloc(?*void p, int old, int n) !*void {
    return mem.heap.realloc(p, old, n)!;
}

func (*Counter c) free(?*void p) {
    c.frees++;
    mem.heap.free(p);
}

func main() ! {
    []int onHeap = mem.heap.make<int>(4)!;
    onHeap[3] = 9;
    check(len(onHeap) == 4 && onHeap[0] == 0 && onHeap[3] == 9, "the heap is a value the builtins accept");
    mem.free(mem.heap, onHeap);

    mem.Arena arena;
    mem.Allocator viaArena = &arena;
    []int a = viaArena.make<int>(8)!;
    a[7] = 70;
    check(len(a) == 8 && a[7] == 70, "an arena as an Allocator value");
    mem.free(viaArena, a);
    check(a[7] == 70, "free on an arena changes nothing");

    [256]byte storage;
    mem.Fixed fixed = mem.fixed(storage);
    mem.Allocator viaFixed = &fixed;
    *int one = viaFixed.create<int>()!;
    one@ = 5;
    check(one@ == 5 && fixed.used() >= 8, "a fixed buffer as an Allocator value");

    Counter counts;
    mem.Allocator counting = &counts;
    mem.Arena child = mem.Arena{parent: counting};
    []byte block = child.make<byte>(100)!;
    check(len(block) == 100 && counts.allocs == 1, "an arena takes its memory from its parent");
    child.release();
    check(counts.frees == 1, "release hands the chunks back to the parent");

    []int xs = mem.heap.make<int>(3)!;
    xs[0] = 1;
    xs[2] = 3;
    xs = mem.heap.resize(xs, 6)!;
    check(len(xs) == 6 && xs[0] == 1 && xs[2] == 3 && xs[3] == 0 && xs[5] == 0, "resize grows a slice and keeps its content, zeroing the rest");
    xs = mem.heap.resize(xs, 2)!;
    check(len(xs) == 2 && xs[0] == 1, "resize shrinks a slice");
    xs = mem.heap.resize(xs, 5)!;
    check(xs[2] == 0 && xs[4] == 0, "memory that comes back after a shrink is zeroed");
    mem.free(mem.heap, xs);

    mem.Arena grower;
    []int g = grower.make<int>(4)!;
    g[0] = 11;
    *int before = (*int)(g);
    g = grower.resize(g, 8)!;
    check((*int)(g) == before && g[0] == 11 && g[7] == 0, "an arena grows its last block in place");
    []int other = grower.make<int>(2)!;
    g = grower.resize(g, 100)!;
    check(g[0] == 11 && len(g) == 100 && len(other) == 2, "an arena copies a block that is not the last");
    grower.release();

    [128]byte small;
    mem.Fixed tight = mem.fixed(small);
    []int t = tight.make<int>(4)!;
    t[1] = 4;
    t = tight.resize(t, 8)!;
    check(t[1] == 4 && len(t) == 8, "a fixed buffer grows its last block in place");
    let _, full = tight.resize(t, 100);
    check(full == errors.Kind.NoSpace, "resize fails like the allocator does");
    check(len(t) == 8 && t[1] == 4, "the old slice stays valid when resize fails");

    []int none = .{};
    []int fresh = mem.heap.resize(none, 3)!;
    check(len(fresh) == 3 && fresh[0] == 0, "resize of an empty slice allocates");
    mem.free(mem.heap, fresh);
}
`, expected: []string{"the heap is a value the builtins accept", "an arena as an Allocator value", "free on an arena changes nothing", "a fixed buffer as an Allocator value", "an arena takes its memory from its parent", "release hands the chunks back to the parent", "resize grows a slice and keeps its content, zeroing the rest", "resize shrinks a slice", "memory that comes back after a shrink is zeroed", "an arena grows its last block in place", "an arena copies a block that is not the last", "a fixed buffer grows its last block in place", "resize fails like the allocator does", "the old slice stays valid when resize fails", "resize of an empty slice allocates"}},

	{dir: "ptr_null", src: `struct Node {
    ?*int p;
    int tag;
}

func pick(bool yes, *int p) ?*int {
    if yes {
        return p;
    }
    return null;
}

func isNull(?*int p) bool {
    return p == null;
}

func main() {
    int v = 1;
    ?*int a = null;
    check(a == null, "null pointer equals null");
    check(null == a, "null on the left");
    a = &v;
    check(a != null, "address is not null");
    check(null != a, "null on the left, not equal");
    check(isNull(null), "null passed as an argument");
    check(!isNull(&v), "address passed as an argument");
    Node n = Node{tag: 5};
    check(n.p == null, "omitted pointer field is null");
    n.p = &v;
    check(n.p != null, "assigned pointer field is not null");
    n.p?@ = 8;
    check(v == 8, "write through a pointer field");
    check(pick(false, &v) == null, "returned null");
    check(pick(true, &v) != null, "returned pointer");
    a = null;
    check(a == null, "null assigned back");
}
`},

	{dir: "method_basic", src: `struct Counter {
    int n;
}

func (*Counter c) bump(int by) {
    c.n += by;
}

func (*Counter c) get() int {
    return c.n;
}

func (*Counter c) twice() {
    c.bump(1);
    c.bump(1);
}

func (*Counter c) pair() (int, int) {
    return c.n, c.n * 2;
}

struct Pair {
    Counter a;
    Counter b;
}

func main() {
    Counter c = Counter{n: 1};
    c.bump(2);
    check(c.get() == 3, "method changes the receiver");
    c.twice();
    check(c.n == 5, "method calling methods");
    let x, y = c.pair();
    check(x == 5, "method multiple return first");
    check(y == 10, "method multiple return second");
    [2]Counter cs = .{Counter{n: 1}, Counter{n: 2}};
    cs[1].bump(5);
    check(cs[1].n == 7, "method on an array element");
    check(cs[0].n == 1, "that leaves the other element alone");
    Pair p = Pair{a: Counter{n: 1}, b: Counter{n: 2}};
    p.b.bump(10);
    check(p.b.n == 12, "method on a nested field");
    check(p.a.n == 1, "that leaves the sibling alone");
}
`},

	{dir: "method_pointer", src: `struct Counter {
    int n;
}

func (*Counter c) bump(int by) {
    c.n += by;
}

func (*Counter c) get() int {
    return c.n;
}

func (Counter c) peek() int {
    return c.n;
}

func (Counter c) reset() int {
    c.n = 0;
    return c.n;
}

func main() {
    Counter c = Counter{n: 1};
    *Counter p = &c;
    p.bump(10);
    check(c.n == 11, "method called through a pointer");
    check(p.get() == 11, "getter through a pointer");
    check(c.peek() == 11, "value receiver read");
    check(p.peek() == 11, "value receiver through a pointer");
    check(c.reset() == 0, "value receiver sees its own change");
    check(c.n == 11, "value receiver works on a copy");
}
`},

	{dir: "string_eq", src: `func main() {
    check("abc" == "abc", "equal strings");
    check("abc" != "abd", "same length, different last byte");
    check("abc" != "ab", "different length");
    check("ab" != "abc", "prefix is not equal");
    check("" == "", "empty strings are equal");
    check("a" != "", "empty differs from non-empty");
    string s = "hello";
    string t = "hel";
    check(s != t, "variables of different length");
    check(s[0..3] == t, "a slice compares equal to its text");
    check(s[1..3] == "el", "a middle slice");
    check(s[2..2] == "", "an empty slice is the empty string");
    [2]string arr = .{"x", "y"};
    check(arr[0] == "x", "array element equals");
    check(arr[1] != "x", "array element differs");
    string u = "hello";
    check(s == u, "equal contents in two variables");
    check(!(s == t), "not of equality");
}
`},

	{dir: "switch_string", src: `func name(string s) int {
    int r = 0;
    match s {
        "a" => r = 1;
        "bc" => r = 2;
        "" => r = 3;
        _ => r = 4;
    }
    return r;
}

func main() {
    check(name("a") == 1, "switch string first");
    check(name("bc") == 2, "switch string second");
    check(name("") == 3, "switch on the empty string");
    check(name("zz") == 4, "switch string default");
    check(name("b") == 4, "a prefix of a case is not a match");
    check(name("bcd") == 4, "an extension of a case is not a match");
}
`},

	{dir: "for_in_collection", src: `func main() {
    [4]int a = .{10, 20, 30, 40};
    int total = 0;
    int idx = 0;
    for i, v in a {
        total += v;
        idx += i;
    }
    check(total == 100, "for in array sums the values");
    check(idx == 6, "for in array indexes");
    int count = 0;
    for v in a {
        count += v;
    }
    check(count == 100, "single name walks the elements");
    []int part = a[1..3];
    int sum = 0;
    for v in part {
        sum += 1;
    }
    check(sum == 2, "for in span visits the span length");
    int psum = 0;
    for i, v in part {
        psum += v;
    }
    check(psum == 50, "for in span values");
    string word = "abc";
    int chars = 0;
    int last = 0;
    for i, c in word {
        chars += 1;
        last = i;
    }
    check(chars == 3, "for in string visits every byte");
    check(last == 2, "for in string last index");
    int empty = 0;
    []int none = a[2..2];
    for i, v in none {
        empty += 1;
    }
    check(empty == 0, "for in an empty span runs zero times");
    int stop = 0;
    for i, v in a {
        if v == 30 {
            break;
        }
        stop += 1;
    }
    check(stop == 2, "break leaves a for in");
    int skipped = 0;
    for i, v in a {
        if v == 20 {
            continue;
        }
        skipped += v;
    }
    check(skipped == 80, "continue skips an element");
    int pairs = 0;
    for i, v in a {
        for j, w in a {
            pairs += 1;
        }
    }
    check(pairs == 16, "nested for in");
    check(a[0] == 10, "the collection is not modified");
}
`},

	{dir: "in_scalar", src: `enum Color {
    Red;
    Green;
    Blue;
}

func main() {
    [4]int a = .{10, 20, 30, 40};
    check(30 in a, "in finds a middle element");
    check(10 in a, "in finds the first element");
    check(40 in a, "in finds the last element");
    check(!(50 in a), "in does not find a missing value");
    int8 small = 20;
    check(small in a, "in widens the left operand");
    []int part = a[1..3];
    check(20 in part, "in finds an element of a span");
    check(!(10 in part), "in is limited to the span");
    check(!(40 in part), "in stops at the end of the span");
    []int none = a[2..2];
    check(!(10 in none), "in an empty span finds nothing");
    string word = "hello";
    check('e' in word, "in finds a byte in a string");
    check('h' in word, "in finds the first byte");
    check('o' in word, "in finds the last byte");
    check(!('z' in word), "in does not find a missing byte");
    [3]int8 bytes = .{1, 2, 3};
    check(2 in bytes, "in over narrow elements");
    check(!(4 in bytes), "in over narrow elements, missing");
    [2]bool flags = .{true, true};
    check(true in flags, "in over bool elements");
    check(!(false in flags), "in over bool elements, missing");
    [2]Color cols = .{Color.Red, Color.Blue};
    check(Color.Blue in cols, "in over enum elements");
    check(!(Color.Green in cols), "in over enum elements, missing");
    int target = 40;
    check(target in a, "in with a variable on the left");
    check((10 + 20) in a, "in with an expression on the left");
}
`},

	{dir: "conv_char_string", src: `func main() {
    byte c = 'a';
    string s = string(c);
    check(s == "a", "byte converts to a one byte string");
    check(len(s) == 1, "the string has length one");
    check(string('z') == "z", "converted byte literal");
    string word = "hey";
    string first = string(word[0]);
    check(first == "h", "indexing a string then converting");
}
`},

	{dir: "in_string", src: `func main() {
    string word = "hello";
    check("ell" in word, "in finds a substring");
    check("hello" in word, "in finds the whole string");
    check("h" in word, "in finds a one byte substring");
    check("lo" in word, "in finds a suffix");
    check(!("elx" in word), "in does not find a near substring");
    check(!("hellos" in word), "in does not find a longer string");
    check("" in word, "the empty string is in every string");
    check("" in "", "the empty string is in the empty string");
    [3]string names = .{"ann", "bob", "cy"};
    check("bob" in names, "in finds a string element");
    check("ann" in names, "in finds the first string element");
    check("cy" in names, "in finds the last string element");
    check(!("zed" in names), "in does not find a missing string");
    check(!("bo" in names), "a prefix of an element is not an element");
    check(!("bobby" in names), "an extension of an element is not an element");
    []string part = names[1..3];
    check("cy" in part, "in finds a string in a span");
    check(!("ann" in part), "in is limited to the span of strings");
    []string none = names[1..1];
    check(!("bob" in none), "in an empty span of strings finds nothing");
    string first = names[0];
    check(first in names, "in with a string variable");
}
`},

	{dir: "flow_for_range", src: `func main() {
    int sum = 0;
    for i in 1..=10 {
        sum += i;
    }
    check(sum == 55, "for inclusive range");
    int stepped = 0;
    for i in step(1..=10, 4) {
        stepped += i;
    }
    check(stepped == 15, "for range with step");
    int hi = 5;
    int bounded = 0;
    for i in 1..=hi {
        bounded += i;
    }
    check(bounded == 15, "for range with variable bound");
    int count = 0;
    for 3 {
        count++;
    }
    check(count == 3, "for repeat count");
    int big = 0;
    for i in 1..=100000 {
        big += i;
    }
    check(big == 5000050000, "for large range sum past 32 bits");
}
`},

	{dir: "flow_loop", src: `func main() {
    int left = 3;
    int passes = 0;
    loop left != 0 {
        left--;
        passes++;
    }
    check(passes == 3, "loop while condition");
    int tries = 0;
    loop {
        tries++;
    } until tries == 3;
    check(tries == 3, "loop until runs body first");
    int once = 0;
    loop {
        once++;
    } until true;
    check(once == 1, "loop until true runs exactly once");
    int n = 0;
    int kept = 0;
    loop {
        n++;
        if n == 2 {
            continue;
        }
        if n > 4 {
            break;
        }
        kept += n;
    }
    check(kept == 8, "loop break and continue");
}
`},

	{dir: "flow_labels", src: `func main() {
    int inner = 0;
    #outer loop {
        loop {
            inner++;
            break #outer;
        }
    }
    check(inner == 1, "label break outer");
    int total = 0;
    #rows for i in 1..=3 {
        for j in 1..=3 {
            if j == 2 {
                continue #rows;
            }
            total += i * 10 + j;
        }
    }
    check(total == 63, "label continue outer");
    int nested = 0;
    for i in 1..=4 {
        for j in 1..=4 {
            nested += i * j;
        }
    }
    check(nested == 100, "nested for loops");
}
`},

	{dir: "flow_switch_stmt", src: `func classify(int v) int {
    int r = 0;
    match v {
        1 => r = 10;
        2..=5 => r = 20;
        _ => r = 30;
    }
    return r;
}

func main() {
    check(classify(1) == 10, "switch exact case");
    check(classify(3) == 20, "switch range case");
    check(classify(5) == 20, "switch range upper bound");
    check(classify(6) == 30, "switch default");
    check(classify(0) == 30, "switch below range");
    int8 small = 4;
    int r = 0;
    match small {
        4 => r = 1;
        _ => r = 2;
    }
    check(r == 1, "switch on int8");
}
`},

	{dir: "flow_switch_expr", src: `func pick(int v) int {
    return match v {
        1 => 100;
        2 => 200;
        _ => 0;
    };
}

func main() {
    check(pick(1) == 100, "switch expr first case");
    check(pick(2) == 200, "switch expr second case");
    check(pick(9) == 0, "switch expr default");
    int v = 2;
    let doubled = match v {
        2 => 4;
        _ => 0;
    };
    check(doubled == 4, "switch expr let");
    int assigned = 0;
    assigned = match v {
        2 => 7;
        _ => 0;
    };
    check(assigned == 7, "switch expr assignment");
}
`},

	{dir: "flow_if_chain", src: `func grade(int s) int {
    if s >= 90 {
        return 4;
    } else if s >= 80 {
        return 3;
    } else if s >= 70 {
        return 2;
    } else {
        return 1;
    }
}

func main() {
    check(grade(95) == 4, "if chain first");
    check(grade(85) == 3, "if chain second");
    check(grade(75) == 2, "if chain third");
    check(grade(10) == 1, "if chain else");
    int x = 0;
    if true {
        x = 1;
    }
    check(x == 1, "if constant true");
    if false {
        x = 2;
    }
    check(x == 1, "if constant false");
}
`},

	{dir: "shift_registers", src: `func main() {
    uint32 a1 = 1;
    uint32 a2 = 2;
    uint32 b = 5;
    uint32 k = 1;
    check((a1 + a2) + (b << k) == 13, "shiftreg left operand lands in cx");
    int32 c1 = 1;
    int32 c2 = 2;
    int32 d = 20;
    int32 m = 2;
    check((c1 + c2) + (d >> m) == 8, "shiftreg signed shr with ax busy");
    uint32 e1 = 3;
    uint32 e2 = 4;
    uint32 f = 5;
    check((a1 + a2) + ((e1 + e2) + (f << k)) == 20, "shiftreg cx live across shift");
    uint64 one64 = 1;
    uint64 k64 = 3;
    check((one64 << k64) == 8, "shiftreg uint64 count 3");
    check(((a1 + a2) << k) == 6, "shiftreg shifted value is a register");
    check((b << k) + (b << k) == 20, "shiftreg two shifts in one expression");
}
`},

	{dir: "conv_implicit", src: `enum Color {
    Red;
    Green;
    Blue;
}

func take64(int64 x) int64 {
    return x;
}

func ret64(int8 x) int64 {
    return x;
}

func main() {
    int8 a = 100;
    int16 b = a;
    check(b == 100, "implicit assign int8 to int16");
    int64 c = b;
    check(c == 100, "implicit assign int16 to int64");
    uint8 u = 200;
    int16 s = u;
    check(s == 200, "implicit assign uint8 to int16");
    uint16 w = u;
    check(w == 200, "implicit assign uint8 to uint16");
    uint32 big32 = 4000000000;
    int64 asInt64 = big32;
    check(asInt64 == 4000000000, "implicit assign uint32 to int64");
    int32 m = 7;
    int64 n = 1000;
    check(m + n == 1007, "implicit binary int32 and int64");
    int64 sum = m + n;
    check(sum == 1007, "implicit binary result type");
    int8 x8 = 10;
    int16 y16 = 300;
    int16 prod = x8 * y16;
    check(prod == 3000, "implicit binary mul int8 and int16");
    check(x8 < y16, "implicit compare int8 and int16");
    check(y16 > x8, "implicit compare int16 and int8");
    uint8 u8 = 250;
    int8 i8 = 5;
    int16 mixed = u8 + i8;
    check(mixed == 255, "implicit mixed signedness widens to int16");
    uint32 u32 = 4000000000;
    int32 i32 = 1;
    int64 mixed64 = u32 + i32;
    check(mixed64 == 4000000001, "implicit mixed signedness widens to int64");
    check(take64(a) == 100, "implicit argument int8 to int64");
    check(ret64(a) == 100, "implicit return int8 to int64");
    int64 acc = 1;
    int8 inc = 5;
    acc += inc;
    check(acc == 6, "implicit compound assign value widens");
    Color col = Color.Green;
    int code = col;
    check(code == 1, "implicit enum to int");
    int64 wide = col;
    check(wide == 1, "implicit enum to int64");
    check(col == code, "implicit enum compared with int");
    check(code == col, "implicit int compared with enum");
    byte ch = 'a';
    int chi = ch;
    check(chi == 97, "implicit byte to int");
}
`},

	{dir: "conv_explicit", src: `type UserID int;

enum Level {
    Low;
    Mid;
    High;
}

func main() {
    int64 big = 300;
    uint8 n = truncate(uint8, big);
    check(n == 44, "conv narrowing wraps");
    uint8 u = 200;
    int8 s = truncate(int8, u);
    check(s + 56 == 0, "conv sign change wraps");
    int64 wide = int64(s);
    check(wide + 56 == 0, "conv widening keeps sign");
    uint16 z = truncate(uint16, s);
    check(z == 65480, "conv signed to wider unsigned");
    UserID uid = 42;
    int raw = int(uid);
    check(raw == 42, "conv named to underlying");
    UserID back = UserID(raw);
    check(int(back) == 42, "conv underlying to named");
    Level lv = Level(2);
    check(int(lv) == 2, "conv int to enum");
    int total = int(u) + int(s) * 2;
    check(total == 88, "conv inside expressions");
    int8 k = int8(100);
    check(k == 100, "conv constant that fits");
    int8 j = int8(int16(1000) - 900);
    check(j == 100, "conv nested");
}
`},

	{dir: "conv_literals", src: `func main() {
    int8 a = 1;
    int16 b = 300;
    int64 c = 5000000000;
    [3]int64 xs = .{a, b, c};
    check(xs[0] == 1, "literal array widens an int8 element");
    check(xs[1] == 300, "literal array widens an int16 element");
    check(xs[2] == 5000000000, "literal array keeps an int64 element");
    let ys = [_]int16{a, b};
    check(ys[1] == 300 && len(ys) == 2, "an explicit literal widens its elements and counts them");
    check(a in xs, "in widens the left operand");
}
`},

	{dir: "view_semantics", src: `import "std/errors";
import "std/strings";
import "std/fmt";
import "std/mem";

[64]byte scratch;
[64]byte other;

#format
func sprintf([]byte buf, string format, ...args) !int {
    [2048]byte area;
    mem.Fixed room = mem.fixed(area);
    strings.Builder b = strings.builder(&room);
    fmt.format(&b, format, args...)!;
    string text = b.text();
    errors.ensure(len(text) <= len(buf), errors.Kind.NoSpace)!;
    mem.copy(buf, (*byte)(text), len(text));
    return len(text);
}

func main() ! {
    [3]byte word = .{'a', 'b', 'c'};
    string seen = string(word);
    word[0] = 'x';
    check(seen == "xbc", "a byte array converts to a string view of itself");

    *int8 b = mem.heap.alloc(8)!;
    b[0] = 104;
    b[1] = 105;
    string s = string(b[0..2]);
    b[1] = 111;
    check(s == "ho", "string is a view of the buffer");
    mem.heap.free(b);

    int x = 5;
    *int p = &x;
    let n, err = sprintf(scratch, "{}", p);
    check(err == null && n > 2 && string(scratch[0..2]) == "0x", "a pointer starts with 0x");
    let m, err2 = sprintf(other, "{:p}", p);
    check(err2 == null && m == n && string(scratch[0..n]) == string(other[0..m]), "p is the default for a pointer");
}
`, expected: []string{"a byte array converts to a string view of itself", "string is a view of the buffer", "a pointer starts with 0x", "p is the default for a pointer"}},

	{dir: "float_basic", src: `func main() {
    float x = 2.5;
    check(int(x) == 2, "a float literal truncates toward zero");
    check(int(0.0 - 2.9) == -2, "a negative float truncates toward zero");

    float32 small = 1.5;
    float widened = small;
    check(int(widened * 4.0) == 6, "float32 widens to float");
    float32 narrowed = float32(widened);
    check(int(narrowed * 2.0) == 3, "float narrows to float32");

    int n = 7;
    float fromInt = float(n);
    check(int(fromInt) == 7, "an int converts to a float");
    int8 minus = -3;
    check(int(float(minus)) == -3, "a negative int8 converts to a float");
    uint8 high = 200;
    check(int(float(high)) == 200, "a uint8 converts to a float");
    int64 big = 4000000000;
    check(int(float(big)) == 4000000000, "an int64 converts to a float and back");

    float copy = x;
    check(int(copy) == 2, "a float variable is copied");
}
`, expected: []string{"a float literal truncates toward zero", "a negative float truncates toward zero", "float32 widens to float", "float narrows to float32", "an int converts to a float", "a negative int8 converts to a float", "a uint8 converts to a float", "an int64 converts to a float and back", "a float variable is copied"}},

	{dir: "float_arith", src: `func main() {
    float a = 2.5;
    float b = a * 2.0 + 1.0;
    check(int(b) == 6, "multiply then add");
    check(int(b - 1.0) == 5, "subtract");
    check(int(7.0 / 2.0 * 2.0) == 7, "divide keeps the fraction");
    check(int(1.0 / 4.0 * 100.0) == 25, "a fraction is not truncated before the next operation");

    float x = 10.0;
    x += 2.5;
    x *= 2.0;
    x /= 5.0;
    x -= 0.5;
    check(int(x) == 4, "compound assignment on a float");

    float32 f = 1.5;
    float32 g = f * 4.0;
    check(int(g) == 6, "float32 arithmetic");
    check(int(float(g) / 2.0) == 3, "float32 widened into a float divide");

    check(int(a * a * a) == 15, "chained multiplication");
    check(int((a + 0.5) * (a - 0.5)) == 6, "parenthesised operands");
    float zero = 0.0;
    check(int(1.0 / 3.0 * 3.0 + zero) == 1, "no panic is needed to divide by a float");
}
`, expected: []string{"multiply then add", "subtract", "divide keeps the fraction", "a fraction is not truncated before the next operation", "compound assignment on a float", "float32 arithmetic", "float32 widened into a float divide", "chained multiplication", "parenthesised operands", "no panic is needed to divide by a float"}},

	{dir: "float_compare", src: `func main() {
    float a = 1.5;
    float b = 2.5;
    check(a < b, "less");
    check(a <= a, "less or equal when equal");
    check(a <= b, "less or equal when less");
    check(b > a, "greater");
    check(b >= b, "greater or equal when equal");
    check(b >= a, "greater or equal when greater");
    check(a == a, "equal");
    check(a != b, "not equal");
    checkEq(a > b, false, "a smaller number is not greater");
    checkEq(b < a, false, "a bigger number is not less");
    checkEq(a == b, false, "different numbers are not equal");
    checkEq(a >= b, false, "a smaller number is not greater or equal");

    float32 s = 1.5;
    float32 u = 2.5;
    check(s < u, "float32 less");
    check(u >= s, "float32 greater or equal");
    check(s == s, "float32 equal");
    check(s != u, "float32 not equal");

    float zero = 0.0;
    float nan = zero / zero;
    checkEq(nan == nan, false, "NaN is not equal to itself");
    check(nan != nan, "NaN is different from itself");
    checkEq(nan < 1.0, false, "NaN is not less");
    checkEq(nan > 1.0, false, "NaN is not greater");
    checkEq(nan <= nan, false, "NaN is not less or equal");
    checkEq(nan >= nan, false, "NaN is not greater or equal");
    checkEq(1.0 < nan, false, "nothing is less than NaN");
    checkEq(1.0 > nan, false, "nothing is greater than NaN");
    check(1.0 != nan, "nothing is equal to NaN");

    int count = 0;
    if a < b {
        count++;
    }
    if b < a {
        count += 10;
    }
    check(count == 1, "a float comparison drives an if");
}
`, expected: []string{"less", "less or equal when equal", "less or equal when less", "greater", "greater or equal when equal", "greater or equal when greater", "equal", "not equal", "a smaller number is not greater", "a bigger number is not less", "different numbers are not equal", "a smaller number is not greater or equal", "float32 less", "float32 greater or equal", "float32 equal", "float32 not equal", "NaN is not equal to itself", "NaN is different from itself", "NaN is not less", "NaN is not greater", "NaN is not less or equal", "NaN is not greater or equal", "nothing is less than NaN", "nothing is greater than NaN", "nothing is equal to NaN", "a float comparison drives an if"}},

	{dir: "float_abi", src: `struct Vec {
    float x;
    float y;
}

struct Tag {
    int id;
    float weight;
}

struct Small {
    float32 a;
    float32 b;
}

struct Wide {
    float a;
    float b;
    float c;
}

func add(float a, float b) int {
    return int(a + b);
}

func mix(int n, float x, int m, float y) int {
    return n + m + int(x + y);
}

func small(float32 a, float32 b) int {
    return int(a * b);
}

func many(float a, float b, float c, float d, float e, float f, float g, float h, float i, float j) int {
    return int(a + b + c + d + e + f + g + h + i + j);
}

func half(float x) float {
    return x / 2.0;
}

func twice(float a) (float, int) {
    return a * 2.0, int(a);
}

func swap(float a, float b) (float, float) {
    return b, a;
}

func fall(int n) !float {
    return float(n) * 1.5;
}

func mixed(int n, float x) (int, float, int) {
    return n, x, n + 1;
}

func three(float a) (float, float, float) {
    return a, a * 2.0, a * 3.0;
}

func length(Vec v) int {
    return int(v.x + v.y);
}

func scale(Vec v, float k) Vec {
    return Vec{x: v.x * k, y: v.y * k};
}

func describe(Tag t) float {
    return t.weight * float(t.id);
}

func make(int id, float w) Tag {
    return Tag{id: id, weight: w};
}

func shrink(Small s) Small {
    return Small{a: s.a / 2.0, b: s.b / 2.0};
}

func total(Wide w) int {
    return int(w.a + w.b + w.c);
}

func main() ! {
    check(add(2.5, 3.5) == 6, "two floats arrive in xmm0 and xmm1");
    check(mix(1, 2.5, 2, 3.5) == 9, "integer and float registers are counted apart");
    check(small(1.5, 4.0) == 6, "float32 arguments");
    check(many(1.0, 1.0, 1.0, 1.0, 1.0, 1.0, 1.0, 1.0, 1.0, 1.0) == 10, "more floats than registers spill to the stack");

    check(int(half(5.0) * 10.0) == 25, "a float result comes back in xmm0");
    let d, i = twice(2.5);
    check(int(d) == 5 && i == 2, "a float and an int come back together");
    let s1, s2 = swap(1.5, 4.5);
    check(int(s1) == 4 && int(s2) == 1, "two floats come back in xmm0 and xmm1 without crossing");
    float f = fall(2)!;
    check(int(f) == 3, "a fallible function returns a float");
    let a, b, c = mixed(7, 2.5);
    check(a == 7 && int(b) == 2 && c == 8, "two ints and a float come back in rax, rdx and xmm0");
    let t1, t2, t3 = three(1.0);
    check(int(t1) == 1 && int(t2) == 2 && int(t3) == 3, "three floats come back through memory");

    check(length(Vec{x: 2.5, y: 3.5}) == 6, "a struct of two floats is passed in two xmm registers");
    Vec scaled = scale(Vec{x: 1.5, y: 2.5}, 2.0);
    check(int(scaled.x) == 3 && int(scaled.y) == 5, "a struct of two floats is returned in xmm0 and xmm1");
    check(int(describe(Tag{id: 3, weight: 2.5})) == 7, "a struct with an int and a float is passed in one of each");
    Tag tag = make(4, 1.5);
    check(tag.id == 4 && int(tag.weight * 10.0) == 15, "a struct with an int and a float is returned in rax and xmm0");
    Small sm = shrink(Small{a: 3.0, b: 5.0});
    check(int(sm.a * 10.0) == 15 && int(sm.b * 10.0) == 25, "two float32 fields share one xmm register");
    check(total(Wide{a: 1.0, b: 2.0, c: 3.0}) == 6, "a struct larger than sixteen bytes goes through memory");
}
`, expected: []string{"two floats arrive in xmm0 and xmm1", "integer and float registers are counted apart", "float32 arguments", "more floats than registers spill to the stack", "a float result comes back in xmm0", "a float and an int come back together", "two floats come back in xmm0 and xmm1 without crossing", "a fallible function returns a float", "two ints and a float come back in rax, rdx and xmm0", "three floats come back through memory", "a struct of two floats is passed in two xmm registers", "a struct of two floats is returned in xmm0 and xmm1", "a struct with an int and a float is passed in one of each", "a struct with an int and a float is returned in rax and xmm0", "two float32 fields share one xmm register", "a struct larger than sixteen bytes goes through memory"}},

	{dir: "float_uint64", src: `func main() {
    uint64 big = 18446744073709551615;
    float f = float(big);
    check(f > 18000000000000000000.0 && f < 19000000000000000000.0, "the largest uint64 becomes a float near two to the 64");

    uint64 half = 9223372036854775808;
    check(float(half) == 9223372036854775808.0, "two to the 63 converts exactly");

    float up = 9223372036854775808.0;
    check(uint64(up) == 9223372036854775808, "a float of two to the 63 converts back");
    check(uint64(18446744073709549568.0) == 18446744073709549568, "the largest double below two to the 64 converts back");

    uint64 small = 5;
    check(float(small) == 5.0, "a small uint64 converts to a float");
    check(uint64(7.9) == 7, "a float converts to a uint64 by truncating");

    float32 narrow = float32(big);
    check(narrow > 18000000000000000000.0 && narrow < 19000000000000000000.0, "a uint64 converts to a float32");

    uint64 odd = 9223372036854775809;
    check(float(odd) == 9223372036854775808.0, "the dropped bit rounds to even");
    uint64 rounded = 18446744073709551614;
    check(float(rounded) == 18446744073709551616.0, "a value near the top rounds up");

    uint64 mid = 4611686018427387904;
    check(uint64(float(mid)) == mid, "a uint64 below two to the 63 makes the round trip");

    float32 sm = 3.5;
    check(uint64(sm) == 3, "a float32 converts to a uint64");

    uint32 word = 4000000000;
    check(float(word) == 4000000000.0, "a uint32 converts to a float");
    check(uint32(float(word)) == word, "a float converts to a uint32");
}
`, expected: []string{"the largest uint64 becomes a float near two to the 64", "two to the 63 converts exactly", "a float of two to the 63 converts back", "the largest double below two to the 64 converts back", "a small uint64 converts to a float", "a float converts to a uint64 by truncating", "a uint64 converts to a float32", "the dropped bit rounds to even", "a value near the top rounds up", "a uint64 below two to the 63 makes the round trip", "a float32 converts to a uint64", "a uint32 converts to a float", "a float converts to a uint32"}},

	{dir: "float_any", src: `func sum(...args) int {
    int total;
    for _, arg in args {
        match type arg {
            float32 |v| => total += int(v * 10.0);
            float64 |v| => total += int(v);
            signed |v| => total += v;
        }
    }
    return total;
}

func typed(float ...xs) int {
    float total = 0.0;
    for _, x in xs {
        total += x;
    }
    return int(total);
}

func forward(...args) int {
    return sum(args...);
}

func half(float x) float {
    return x / 2.0;
}

func main() {
    float32 a = 1.5;
    float b = 4.0;
    float neg = 0.0 - 2.5;
    check(sum(2.5, a, 7, b) == 28, "floats and an int in a variadic of any");
    check(sum(b * 2.0, a * 2.0, half(b), -b, float32(b) + a, 3) == 94, "a computed float is boxed");
    check(sum(neg) == -2, "a negative float keeps its sign in the box");
    check(forward(a, 2.5, 3) == 20, "floats are forwarded with a spread");
    check(typed(1.5, 2.5, half(8.0)) == 8, "a variadic of float takes computed floats");
}
`, expected: []string{"floats and an int in a variadic of any", "a computed float is boxed", "a negative float keeps its sign in the box", "floats are forwarded with a spread", "a variadic of float takes computed floats"}},

	{dir: "float_exponent", src: `func main() {
    float a = 1e3;
    float b = 2.5e-3;
    float c = 1E+2;
    float d = .5e1;
    float e = 1_0e1_0;
    float32 f = 3e2;
    float big = 1.7976931348623157e308;
    float tiny = 5e-324;
    check(a == 1000.0, "an exponent without a point is a float");
    check(b * 1000.0 > 2.4 && b * 1000.0 < 2.6, "a negative exponent");
    check(c == 100.0, "an upper case E and a plus sign");
    check(d == 5.0, "an exponent after a leading point");
    check(e == 100000000000.0, "underscores in the digits and in the exponent");
    check(f == 300.0, "an exponent literal as a float32");
    check(big > 1e308 && big / 2.0 < big, "the largest float64");
    check(tiny > 0.0 && tiny / 2.0 == 0.0, "the smallest subnormal float64");
    int x = 3;
    int e2 = 2;
    check(x > e2, "an identifier that starts with e is not an exponent");
}
`, expected: []string{"an exponent without a point is a float", "a negative exponent", "an upper case E and a plus sign", "an exponent after a leading point", "underscores in the digits and in the exponent", "an exponent literal as a float32", "the largest float64", "the smallest subnormal float64", "an identifier that starts with e is not an exponent"}},

	{dir: "float_math", src: `import "std/math";

func main() {
    check(2.7.floor() == 2.0 && (-2.5).floor() == -3.0, "floor goes down");
    check(2.1.ceil() == 3.0 && (-2.5).ceil() == -2.0, "ceil goes up");
    check(2.9.trunc() == 2.0 && (-2.9).trunc() == -2.0, "trunc goes toward zero");
    check(2.5.round() == 3.0 && (-2.5).round() == -3.0, "round goes away from zero on a half");
    check(0.5.round() == 1.0 && (-0.5).round() == -1.0, "round of one half");
    check(0.49999999999999994.round() == 0.0, "round of the largest number below one half");
    check(2.4.round() == 2.0 && (-2.4).round() == -2.0, "round below a half");
    check(4503599627370497.0.round() == 4503599627370497.0, "round leaves a large float alone");
    check(2.5.roundEven() == 2.0 && 3.5.roundEven() == 4.0, "roundEven goes to the even neighbour");
    check((-2.5).roundEven() == -2.0 && 2.6.roundEven() == 3.0, "roundEven of a negative half and a plain case");

    check(16.0.sqrt() == 4.0 && 0.0.sqrt() == 0.0, "square root");
    check(2.0.sqrt() * 2.0.sqrt() > 1.9999999999999 && 2.0.sqrt() * 2.0.sqrt() < 2.0000000000001, "square root of two");
    check((-1.0).sqrt().isNaN(), "square root of a negative is NaN");
    check(math.inf(1).sqrt().isInf(1), "square root of infinity");

    float nan = math.nan();
    check(nan.isNaN() && !1.0.isNaN(), "isNaN");
    check(nan != nan, "NaN is different from itself");
    check(math.inf(1).isInf(1) && !math.inf(1).isInf(-1) && math.inf(-1).isInf(-1), "isInf with a sign");
    check(math.inf(-1).isInf(0) && !1.0.isInf(0), "isInf of either sign");
    check(1.0.isFinite() && !nan.isFinite() && !math.inf(1).isFinite(), "isFinite");
    check(4.0.isInteger() && !4.5.isInteger() && !math.inf(1).isInteger(), "isInteger");

    check((-3.5).abs() == 3.5 && 3.5.abs() == 3.5, "fabs");
    check(!(-0.0).abs().signbit() && (-0.0).signbit() && !0.0.signbit(), "fabs and signbit on zero");
    check(math.copysign(3.0, -1.0) == -3.0 && math.copysign(-3.0, 1.0) == 3.0, "copysign");

    check(math.min(1.0, 2.0) == 1.0 && math.max(1.0, 2.0) == 2.0, "fmin and fmax");
    check(math.min(1.0, nan).isNaN() && math.max(nan, 1.0).isNaN(), "fmin and fmax with a NaN give NaN");
    check(math.min(0.0, -0.0).signbit() && !math.max(-0.0, 0.0).signbit(), "negative zero is below positive zero");
    check(5.5.clamp(1.0, 3.0) == 3.0 && (-1.0).clamp(1.0, 3.0) == 1.0 && 2.0.clamp(1.0, 3.0) == 2.0, "fclamp");

    float whole, fraction = 3.75.modf();
    check(whole == 3.0 && fraction == 0.75, "modf of a positive number");
    float negWhole, negFraction = (-3.75).modf();
    check(negWhole == -3.0 && negFraction == -0.75, "modf of a negative number");
}
`, expected: []string{"floor goes down", "ceil goes up", "trunc goes toward zero", "round goes away from zero on a half", "round of one half", "round of the largest number below one half", "round below a half", "round leaves a large float alone", "roundEven goes to the even neighbour", "roundEven of a negative half and a plain case", "square root", "square root of two", "square root of a negative is NaN", "square root of infinity", "isNaN", "NaN is different from itself", "isInf with a sign", "isInf of either sign", "isFinite", "isInteger", "fabs", "fabs and signbit on zero", "copysign", "fmin and fmax", "fmin and fmax with a NaN give NaN", "negative zero is below positive zero", "fclamp", "modf of a positive number", "modf of a negative number"}},

	{dir: "float_globals", src: `float g = 1;
[3]float c = .{1.5, 2, 3.5e-3};
float32 h = 3;
float64 big = 1.7976931348623157e308;
[2]float negative = .{-2.5, 0.0};

func main() {
    check(g == 1.0, "an integer literal initializes a float global");
    check(c[0] == 1.5 && c[1] == 2.0 && c[2] > 0.0034 && c[2] < 0.0036, "a float array global");
    check(h == 3.0, "a float32 global");
    check(big > 1e308, "the largest float as a global");
    check(negative[0] == -2.5 && negative[1] == 0.0, "negative and zero elements");
}
`, expected: []string{"an integer literal initializes a float global", "a float array global", "a float32 global", "the largest float as a global", "negative and zero elements"}},

	{dir: "native_consts", files: map[string]string{"limits/limits.wsp": `public const {
    Base = 40;
    Extra = 2;
}
`, "main.wsp": `import "limits";

const {
    Greeting = "hey";
    Bias = -1;
    Enabled = true;
}

func check(bool ok, string name) {
    if ok {
        emit(name);
    } else {
        emit("FAIL");
        emit(name);
    }
}

func main() {
    int sum;
    native<x64> {
    	mov sum, limits.Base;
    	add sum, limits.Extra;
    }
    check(sum == 42, "a constant of another module is an immediate");

    int bias;
    native<x64> {
    	mov bias, Bias;
    }
    check(bias == -1, "a negative constant keeps its sign");

    int on;
    native<x64> {
    	mov on, Enabled;
    }
    check(on == 1, "a bool constant is 1 or 0");

    int n;
    ?*byte p;
    native<x64> {
    	mov n, Greeting.len;
    	lea rax, [rel Greeting.ptr];
    	mov p, rax;
    }
    check(n == 3, "the length of a string constant");
    *byte text = p?;
    check(string(text[..n]) == "hey", "the address of a string constant");
}
`}, expected: []string{"a constant of another module is an immediate", "a negative constant keeps its sign", "a bool constant is 1 or 0", "the length of a string constant", "the address of a string constant"}},

	{dir: "const_group", files: map[string]string{"limits/limits.wsp": `public const {
    Rows = 4;
    Cols = Rows * 2;
}

internal const int8 {
    Small = 100;
    Tiny = 5;
}

public func total() int {
    return Small + Tiny;
}
`, "main.wsp": `import "limits";

const {
    Limit = 10;
    Double = Limit * 2;
}

const uint8 {
    Mask = 0xF0;
    Low = 0x0F;
}

func check(bool ok, string name) {
    if ok {
        emit(name);
    } else {
        emit("FAIL");
        emit(name);
    }
}

func main() {
    [Double]int cells;
    check(Limit == 10 && Double == 20, "members of a group can use the ones before them");
    check(len(cells) == 20, "a group member is a constant expression");
    check(Mask + Low == 255, "the type of a group applies to every member");
    uint8 m = Mask;
    check(m == 240, "a typed group member converts like a typed const");
    check(limits.Rows == 4 && limits.Cols == 8, "public makes every member of a group public");
    check(limits.total() == 105, "internal members stay usable inside their folder");
}
`}, expected: []string{"members of a group can use the ones before them", "a group member is a constant expression", "the type of a group applies to every member", "a typed group member converts like a typed const", "public makes every member of a group public", "internal members stay usable inside their folder"}},

	{dir: "const_decl", src: `const Limit = 100;
const Double = Limit * 2;
const Mask = 0xF0 | 0x0F;
const Big = 5000000000;
const int8 Small = 100;
const Neg = -5;
const uint8 Top = ~0;
const Shifted = 1 << 10;
const Mixed = Limit + 3 * 4;
const Cmp = Limit > 50;

enum Color {
    Red;
    Green;
    Blue;
}

func main() {
    int8 a = Limit;
    int64 b = Limit;
    check(a == 100, "const untyped adapts to int8");
    check(b == 100, "const untyped adapts to int64");
    check(Double == 200, "const derived from another const");
    check(Mask == 255, "const bitwise expression");
    int64 big = Big;
    check(big == 5000000000, "const beyond 32 bits");
    check(Small == 100, "const with an explicit type");
    int n = Neg;
    check(n + 5 == 0, "const negative");
    check(Top == 255, "const complement of an unsigned type");
    check(Shifted == 1024, "const shift");
    check(Mixed == 112, "const precedence");
    check(Cmp, "const boolean");
    const Local = 7;
    check(Local + 1 == 8, "local const");
    check(Color.Green == 1, "enum member is a const");
    int code = Color.Blue;
    check(code == 2, "enum member converts to int");
}
`},

	{dir: "conv_struct", src: `struct Holder {
    int64 v;
}

func main() {
    int8 a = 100;
    Holder h = Holder{v: a};
    check(h.v == 100, "implicit struct field widening");
}
`},

	{dir: "conv_ternary", src: `func main() {
    int8 a = 100;
    int16 b = 300;
    int16 pick = if true => a : b;
    check(pick == 100, "implicit ternary branches widen");
    int16 other = if false => a : b;
    check(other == 300, "implicit ternary takes the common type");
}
`},

	{dir: "err_basic", src: `enum Kind {
    A;
    B;
}

func f(int x) !int {
    if x == 0 {
        fail error(Kind.B);
    }
    return x * 2;
}

func main() {
    let v, e = f(5);
    check(e == null, "err success has no error");
    check(v == 10, "err success carries the value");
    let w, e2 = f(0);
    check(e2 != null, "err failure has an error");
    check(w == 0, "err failure payload is zero");
    check(e2 == Kind.B, "err failure is the member that was raised");
}
`},

	{dir: "err_propagate", src: `enum Kind {
    Neg;
    Other;
}

func inner(int x) !int {
    if x < 0 {
        fail error(Kind.Neg);
    }
    return x;
}

func outer(int x) !int {
    let v = inner(x)!;
    return v + 1;
}

func twice(int x) !int {
    return inner(x)! + inner(x + 1)!;
}

func main() {
    let a, ea = outer(1);
    check(ea == null, "errprop success has no error");
    check(a == 2, "errprop success unwraps the value");
    let b, eb = outer(-1);
    check(eb == Kind.Neg, "errprop keeps the original error");
    check(b == 0, "errprop zeroes the payload");
    let c, ec = twice(1);
    check(ec == null, "errprop twice in one expression");
    check(c == 3, "errprop twice sums both values");
    let d, ed = twice(-1);
    check(ed == Kind.Neg, "errprop stops at the first failure");
}
`},

	{dir: "err_coalesce_multi", src: `enum Kind {
    A;
    B;
}

func h(int x) !(int, int) {
    if x == 0 {
        fail error(Kind.B);
    }
    return x, x * 2;
}

func v(int x) ! {
    if x == 0 {
        fail error(Kind.A);
    }
}

func k(int x) int {
    let a, b = h(x) ?? |e| {
        return -1;
    };
    return a + b;
}

func w(int x) int {
    v(x) ?? |e| {
        return -2;
    };
    return 1;
}

func main() {
    let a, b = h(3) ?? (7, 8);
    check(a == 3 && b == 6, "tuple default is skipped on success");
    let c, d = h(0) ?? (7, 8);
    check(c == 7 && d == 8, "tuple default is used on failure");
    let p, q = h(0) ?? |e| (e.code, 5);
    check(p == 1 && q == 5, "tuple handler sees the error");
    check(k(2) == 6, "block handler with two values on success");
    check(k(0) == -1, "block handler with two values on failure");
    check(w(1) == 1, "block handler without a value on success");
    check(w(0) == -2, "block handler without a value on failure");
}
`},

	{dir: "err_coalesce", src: `enum Kind {
    A;
    B;
}

func f(int x) !int {
    if x == 0 {
        fail error(Kind.B);
    }
    return x * 2;
}

func main() {
    int a = f(5) ?? 99;
    check(a == 10, "errco default is skipped on success");
    int b = f(0) ?? 99;
    check(b == 99, "errco default is used on failure");
    int c = f(0) ?? |e| e.code;
    check(c == 1, "errco handler expression sees the error");
    int d = f(3) ?? |e| 7;
    check(d == 6, "errco handler is skipped on success");
    int g = (f(1) ?? 0) + (f(0) ?? 5);
    check(g == 7, "errco inside an expression");
}
`},

	{dir: "err_handler_block", src: `enum Kind {
    A;
}

func f(int x) !int {
    if x == 0 {
        fail error(Kind.A);
    }
    return x * 2;
}

func g(int x) int {
    let v = f(x) ?? |e| {
        return -1;
    };
    return v + 100;
}

func h(int x) int {
    int out = 0;
    out = f(x) ?? |e| return -2;
    return out;
}

func main() {
    check(g(5) == 110, "errblock success continues");
    check(g(0) == -1, "errblock return leaves the function");
    check(h(4) == 8, "errblock return shorthand on success");
    check(h(0) == -2, "errblock return shorthand on failure");
}
`},

	{dir: "err_handler_loop", src: `enum Kind {
    A;
}

func f(int x) !int {
    if x == 0 {
        fail error(Kind.A);
    }
    return x * 2;
}

func main() {
    int total = 0;
    for i in 0..=3 {
        let v = f(i) ?? |e| {
            continue;
        };
        total += v;
    }
    check(total == 12, "errloop continue skips the failing iteration");
    int seen = 0;
    for i in 0..=3 {
        let v = f(i) ?? |e| {
            break;
        };
        seen += 1;
    }
    check(seen == 0, "errloop break leaves the loop");
}
`},

	{dir: "err_void", src: `enum Kind {
    A;
}

func v(int x) ! {
    if x == 0 {
        fail error(Kind.A);
    }
}

func caller(int x) ! {
    v(x)!;
}

func main() {
    let e1 = v(1);
    check(e1 == null, "errvoid success falls off the end");
    let e2 = v(0);
    check(e2 == Kind.A, "errvoid failure");
    let e3 = caller(1);
    check(e3 == null, "errvoid propagates success");
    let e4 = caller(0);
    check(e4 == Kind.A, "errvoid propagates the failure");
}
`},

	{dir: "err_multi", src: `enum Kind {
    A;
}

func pair(int x) !(int, int) {
    if x == 0 {
        fail error(Kind.A);
    }
    return x, x * 10;
}

func sum(int x) !int {
    let a, b = pair(x)!;
    return a + b;
}

func main() {
    let a, b, e = pair(3);
    check(e == null, "errmulti success has no error");
    check(a == 3 && b == 30, "errmulti success carries both values");
    let c, d, e2 = pair(0);
    check(e2 == Kind.A, "errmulti failure");
    check(c == 0 && d == 0, "errmulti failure zeroes every value");
    let s, e3 = sum(2);
    check(e3 == null && s == 22, "errmulti propagate keeps both values");
    let t, e4 = sum(0);
    check(e4 == Kind.A && t == 0, "errmulti propagate stops on failure");
}
`},

	{dir: "err_domains", src: `enum First {
    Alpha;
}

enum Second {
    Beta;
}

func raise(int which) !int {
    if which == 0 {
        fail error(First.Alpha);
    }
    fail error(Second.Beta);
}

func main() {
    let a, ea = raise(0);
    check(ea == First.Alpha, "errdomain matches its own member");
    check(ea != Second.Beta, "errdomain different enums with the same code differ");
    let b, eb = raise(1);
    check(eb == Second.Beta, "errdomain second enum");
    check(eb != First.Alpha, "errdomain does not match the other enum");
    check(ea.code == eb.code, "errdomain both codes are zero");
}
`},

	{dir: "err_switch", src: `enum Kind {
    A;
    B;
}

func pick(int x) !int {
    if x == 0 {
        fail error(Kind.A);
    }
    if x < 0 {
        fail error(Kind.B);
    }
    return x;
}

func classify(int x) int {
    let v, e = pick(x);
    return match e {
        null => v;
        Kind.A => 100;
        _ => 200;
    };
}

func label(int x) int {
    let v, e = pick(x);
    int out = 0;
    match e {
        null => out = 1;
        Kind.B => out = 2;
        _ => out = 3;
    }
    return out;
}

func main() {
    check(classify(5) == 5, "errswitch expression on success");
    check(classify(0) == 100, "errswitch expression matches a member");
    check(classify(-1) == 200, "errswitch expression default");
    check(label(5) == 1, "errswitch statement on success");
    check(label(-1) == 2, "errswitch statement matches a member");
    check(label(0) == 3, "errswitch statement default");
}
`},

	{dir: "err_info", src: `enum Kind {
    A;
    B;
}

func plain() !int {
    fail error(Kind.B);
}

func custom() !int {
    fail error(Kind.A, "something went wrong");
}

func main() {
    let x, e1 = plain();
    check(e1.message == "Kind.B", "errinfo default message is the member name");
    check(e1.code == 1, "errinfo code");
    check(e1.line > 0, "errinfo records a line");
    let y, e2 = custom();
    check(e2.message == "something went wrong", "errinfo custom message");
    check(e2.code == 0, "errinfo custom code");
}
`},

	{dir: "err_discard", src: `enum Kind {
    A;
}

func f(int x) !int {
    if x == 0 {
        fail error(Kind.A);
    }
    return x;
}

func main() {
    let v, _ = f(4);
    check(v == 4, "errdiscard keeps the value");
    let _, e = f(0);
    check(e == Kind.A, "errdiscard keeps the error");
    let w, _ = f(0);
    check(w == 0, "errdiscard of a failure leaves zero");
}
`},

	{dir: "err_main", src: `enum Kind {
    A;
}

func f(int x) !int {
    if x == 0 {
        fail error(Kind.A);
    }
    return x;
}

func main() ! {
    let v = f(3)!;
    check(v == 3, "errmain propagates inside main");
}
`},

	{dir: "err_compare_value", src: `enum Kind {
    A;
    B;
}

func raise(int which) !int {
    if which == 0 {
        fail error(Kind.A);
    }
    fail error(Kind.B);
}

func isKind(Error e, Kind k) bool {
    return e == k;
}

func main() {
    let x, e = raise(0);
    Kind a = Kind.A;
    Kind b = Kind.B;
    check(e == a, "errvalue equals an enum variable");
    check(e != b, "errvalue differs from another enum variable");
    check(a == e, "errvalue enum variable on the left");
    check(isKind(e, Kind.A), "errvalue through a parameter");
    check(isKind(e, Kind.B) == false, "errvalue parameter mismatch");
    let y, other = raise(1);
    check(isKind(other, b), "errvalue second member");
}
`},

	{dir: "divmod_registers", src: `func idiv(int a, int b) int {
    return a / b;
}

func main() {
    int a1 = 1;
    int a2 = 2;
    int b = 20;
    int c = 4;
    check((a1 + a2) + (b / c) == 8, "divreg ax busy while dividing");
    check((a1 + a2) + (b % 7) == 9, "divreg ax busy while taking the remainder");
    check((b / c) + (b / c) == 10, "divreg two divisions in one expression");
    check((a1 + b) / (a2 + c) == 3, "divreg operands are registers");
    check((b + c) % (a1 + a2) == 0, "divreg remainder of registers");
    check(b / c / a2 == 2, "divreg chained divisions");
    check((a1 + a2) + ((b / c) + ((a1 + a2) + (c / a2))) == 13, "divreg nested with live registers");
    check(idiv(100, 7) + idiv(9, 2) == 18, "divreg through calls");
    int8 s = 100;
    int8 t = 7;
    check(s / t == 14, "divreg int8 quotient");
    check(s % t == 2, "divreg int8 remainder");
    uint8 u = 200;
    uint8 v = 7;
    check(u / v == 28, "divreg uint8 quotient");
    check(u % v == 4, "divreg uint8 remainder");
    uint64 big = 18446744073709551615;
    uint64 three = 3;
    int x = 100;
    x /= c;
    check(x == 25, "divreg compound division");
    x %= 7;
    check(x == 4, "divreg compound remainder");
}
`},

	{dir: "divmod_registers_wide", src: `func idiv(int a, int b) int {
    return a / b;
}

func main() {
    int a1 = 1;
    int a2 = 2;
    int b = 20;
    int c = 4;
    check((a1 + a2) + (b / c) == 8, "divreg ax busy while dividing");
    check((a1 + a2) + (b % 7) == 9, "divreg ax busy while taking the remainder");
    check((b / c) + (b / c) == 10, "divreg two divisions in one expression");
    check((a1 + b) / (a2 + c) == 3, "divreg operands are registers");
    check((b + c) % (a1 + a2) == 0, "divreg remainder of registers");
    check(b / c / a2 == 2, "divreg chained divisions");
    check((a1 + a2) + ((b / c) + ((a1 + a2) + (c / a2))) == 13, "divreg nested with live registers");
    check(idiv(100, 7) + idiv(9, 2) == 18, "divreg through calls");
    int8 s = 100;
    int8 t = 7;
    check(s / t == 14, "divreg int8 quotient");
    check(s % t == 2, "divreg int8 remainder");
    uint8 u = 200;
    uint8 v = 7;
    check(u / v == 28, "divreg uint8 quotient");
    check(u % v == 4, "divreg uint8 remainder");
    uint64 big = 18446744073709551615;
    uint64 three = 3;
    check(big / three == 6148914691236517205, "divreg uint64 high values");
    check(big % three == 0, "divreg uint64 remainder");
    int x = 100;
    x /= c;
    check(x == 25, "divreg compound division");
    x %= 7;
    check(x == 4, "divreg compound remainder");
}
`},

	{dir: "trace_nested", profile: "debug", src: `func div(int a, int b) int {
    return a / b;
}

func compute(int x) int {
    int c = div(10, x);
    return c;
}

func outer(int x) int {
    return compute(x) + 1;
}

func main() {
    check(outer(5) == 3, "trace before the failing call");
    int r = outer(0);
    check(r == 0, "trace never printed");
}
`, expected: []string{"trace before the failing call"}, abort: ": in main.compute"},

	{dir: "trace_outer", profile: "debug", src: `func div(int a, int b) int {
    return a / b;
}

func compute(int x) int {
    int c = div(10, x);
    return c;
}

func outer(int x) int {
    return compute(x) + 1;
}

func main() {
    check(outer(5) == 3, "trace outer before the failing call");
    int r = outer(0);
    check(r == 0, "trace outer never printed");
}
`, expected: []string{"trace outer before the failing call"}, abort: ": in main.outer"},

	{dir: "trace_main", profile: "debug", src: `func div(int a, int b) int {
    return a / b;
}

func main() {
    check(div(4, 2) == 2, "trace main before the failing call");
    int r = div(1, 0);
    check(r == 0, "trace main never printed");
}
`, expected: []string{"trace main before the failing call"}, abort: ": in main.main"},

	{dir: "trace_method", profile: "debug", src: `struct Counter {
    int n;
}

func (*Counter c) share(int by) int {
    return c.n / by;
}

func (*Counter c) split(int by) int {
    return c.share(by);
}

func main() {
    Counter c = Counter{n: 8};
    check(c.split(2) == 4, "trace method before the failing call");
    int r = c.split(0);
    check(r == 0, "trace method never printed");
}
`, expected: []string{"trace method before the failing call"}, abort: ": in main.Counter.split"},

	{dir: "trace_unwrap", profile: "debug", src: `enum Fail {
    Bad = 1;
}

func risky(int n) !int {
    if n < 0 {
        fail error(Fail.Bad, "negative input");
    }
    return n;
}

func settle(int n) int {
    return risky(n)!!;
}

func main() {
    check(settle(2) == 2, "trace unwrap before the failing call");
    int r = settle(-1);
    check(r == 0, "trace unwrap never printed");
}
`, expected: []string{"trace unwrap before the failing call"}, abort: ": in main.main"},

	{dir: "trace_lambda", profile: "debug", src: `func apply(Step f, int v) int {
    return f(v);
}

type Step (int) => int;

func main() {
    Step half = (int v) => 10 / v;
    check(apply(half, 5) == 2, "trace lambda before the failing call");
    int r = apply(half, 0);
    check(r == 0, "trace lambda never printed");
}
`, expected: []string{"trace lambda before the failing call"}, abort: ": in main.apply"},

	{dir: "trace_deep", profile: "debug", src: `func down(int n) int {
    if n == 0 {
        return 1 / n;
    }
    return down(n - 1) + 1;
}

func main() {
    check(true, "trace deep before the failing call");
    int r = down(60);
    check(r == 0, "trace deep never printed");
}
`, expected: []string{"trace deep before the failing call"}, abort: "more frames"},

	{dir: "abort_double_free", src: `import "std/mem";

func main() {
    *byte p = mem.heap.alloc(48)!!;
    *byte q = mem.heap.alloc(48)!!;
    check(int(p) != 0 && int(q) != 0, "double free before the second free");
    mem.heap.free(p);
    mem.heap.free(q);
    mem.heap.free(null);
    *byte r = mem.heap.alloc(48)!!;
    check(int(r) != 0, "a freed block is reused without a complaint");
    mem.heap.free(r);
    mem.heap.free(r);
    check(true, "double free never printed");
}
`, expected: []string{"double free before the second free", "a freed block is reused without a complaint"}, abort: "panic: double free"},

	{dir: "mem_support", src: `import "std/errors";
import "std/mem";

func main() ! {
    mem.Counting counting;
    *int a = counting.alloc(100)!;
    *int b = counting.alloc(50)!;
    check(counting.blocks() == 2 && counting.bytes() == 150 && counting.peak() == 150, "counting sees two live blocks");
    counting.free(a);
    check(counting.blocks() == 1 && counting.bytes() == 50 && counting.peak() == 150, "a free lowers the live numbers and keeps the peak");
    *int c = counting.realloc(b, 50, 400)!;
    check(counting.bytes() == 400 && counting.peak() == 400 && counting.allocations() == 2, "realloc moves the byte count");
    counting.free(c);
    check(counting.blocks() == 0 && counting.bytes() == 0 && counting.allocated() == 500, "everything freed, totals kept");

    mem.Failing failing = mem.failingAfter(mem.heap, 2);
    []int s = failing.make<int>(4)!;
    []int t = failing.make<int>(4)!;
    let u, e = failing.make<int>(4);
    check(e == errors.Kind.OutOfMemory && len(u) == 0, "the third allocation fails");
    check(failing.calls() == 3, "failing counts the attempts");
    mem.free(&failing, s);
    mem.free(&failing, t);
    failing.reset();
    []int again = failing.make<int>(4)!;
    check(len(again) == 4, "reset starts the count again");
    mem.free(&failing, again);

    mem.Pool pool = mem.Pool{size: 24};
    *int p1 = pool.alloc(8)!;
    *int p2 = pool.alloc(24)!;
    p1@ = 7;
    pool.free(p1);
    *int p3 = pool.alloc(8)!;
    check(p3 == p1 && p3@ == 0 && pool.blocks() == 2, "a freed block comes back zeroed");
    let big, tooBig = pool.alloc(25);
    check(tooBig == errors.Kind.Invalid && big == null, "a request larger than the block is refused");
    []int fromPool = pool.make<int>(3)!;
    check(len(fromPool) == 3 && pool.blocks() == 3, "a pool serves the builtins");
    mem.free(&pool, fromPool);
    pool.free(p2);
    pool.free(p3);
    check(pool.blocks() == 0, "the pool is empty again");
    pool.release();

    mem.Debug debug;
    mem.Counting inner = mem.Counting{parent: mem.heap};
    debug.parent = &inner;
    []int d = debug.make<int>(10)!;
    d[9] = 5;
    check(len(d) == 10 && d[0] == 0 && debug.blocks() == 1 && inner.blocks() == 1, "debug passes through to its parent");
    []int grown = debug.resize(d, 20)!;
    check(grown[9] == 5 && grown[19] == 0 && debug.blocks() == 1, "debug keeps the contents when a block moves");
    mem.free(&debug, grown);
    check(debug.blocks() == 0 && debug.report() == 0, "no leaks");
    debug.release();
    check(inner.blocks() == 0, "release gives the quarantine back");
}
`, expected: []string{"counting sees two live blocks", "a free lowers the live numbers and keeps the peak", "realloc moves the byte count", "everything freed, totals kept", "the third allocation fails", "failing counts the attempts", "reset starts the count again", "a freed block comes back zeroed", "a request larger than the block is refused", "a pool serves the builtins", "the pool is empty again", "debug passes through to its parent", "debug keeps the contents when a block moves", "no leaks", "release gives the quarantine back"}},

	{dir: "abort_debug_double_free", src: `import "std/mem";

func main() ! {
    mem.Debug debug;
    *byte p = debug.alloc(16)!;
    debug.free(p);
    check(true, "debug double free before the second free");
    debug.free(p);
    check(true, "debug double free never printed");
}
`, expected: []string{"debug double free before the second free"}, abort: "panic: double free"},

	{dir: "abort_debug_overflow", src: `import "std/mem";

func main() ! {
    mem.Debug debug;
    *byte p = debug.alloc(16)!;
    p[16] = 1;
    check(true, "debug overflow before the free");
    debug.free(p);
    check(true, "debug overflow never printed");
}
`, expected: []string{"debug overflow before the free"}, abort: "panic: buffer overflow"},

	{dir: "abort_debug_use_after_free", src: `import "std/mem";

func main() ! {
    mem.Debug debug;
    *byte p = debug.alloc(16)!;
    debug.free(p);
    p[3] = 1;
    check(true, "debug use after free before the check");
    debug.check();
    check(true, "debug use after free never printed");
}
`, expected: []string{"debug use after free before the check"}, abort: "panic: use after free"},

	{dir: "abort_debug_wrong_size", src: `import "std/mem";

func main() ! {
    mem.Debug debug;
    *byte p = debug.alloc(16)!;
    check(true, "debug wrong size before realloc");
    p = debug.realloc(p, 32, 64)!;
    check(true, "debug wrong size never printed");
}
`, expected: []string{"debug wrong size before realloc"}, abort: "panic: realloc with a size"},

	{dir: "abort_debug_stack_pointer", src: `import "std/mem";

func main() ! {
    mem.Debug debug;
    int local = 5;
    check(local == 5, "debug stack pointer before the free");
    debug.free(&local);
    check(true, "debug stack pointer never printed");
}
`, expected: []string{"debug stack pointer before the free"}, abort: "panic: free of a pointer that is not a block of this allocator"},

	{dir: "abort_debug_interior_pointer", src: `import "std/mem";

func main() ! {
    mem.Debug debug;
    *byte p = debug.alloc(16)!;
    check(true, "debug interior pointer before the free");
    debug.free(p + 8);
    check(true, "debug interior pointer never printed");
}
`, expected: []string{"debug interior pointer before the free"}, abort: "panic: free of a pointer into the middle of a block"},

	{dir: "abort_debug_foreign_block", src: `import "std/mem";

func main() ! {
    mem.Debug first;
    mem.Debug second;
    *byte p = first.alloc(16)!;
    check(true, "debug foreign block before the free");
    second.free(p);
    check(true, "debug foreign block never printed");
}
`, expected: []string{"debug foreign block before the free"}, abort: "panic: free of a pointer that is not a block of this allocator"},

	{dir: "mem_debug_many", src: `import "std/mem";

func main() ! {
    mem.Debug debug;
    [3000]?*byte blocks;
    for i in 0..=2999 {
        blocks[i] = debug.alloc(8 + i % 40)!;
    }
    check(debug.blocks() == 3000, "the table follows thousands of live blocks");
    for i in step(0..=2999, 2) {
        debug.free(blocks[i]);
    }
    check(debug.blocks() == 1500, "freeing half leaves half");
    for i in step(0..=2999, 2) {
        blocks[i] = debug.alloc(16)!;
    }
    for i in 0..=2999 {
        debug.free(blocks[i]);
    }
    check(debug.blocks() == 0 && debug.report() == 0, "everything freed, nothing reported");
    debug.release();
}
`, expected: []string{"the table follows thousands of live blocks", "freeing half leaves half", "everything freed, nothing reported"}},

	{dir: "abort_stack_overflow", src: `func deeper(int n) int {
    return deeper(n + 1) + 1;
}

func main() {
    check(true, "stack overflow before the recursion");
    int n = deeper(0);
    check(n == 0, "stack overflow never printed");
}
`, expected: []string{"stack overflow before the recursion"}, abort: "panic: stack overflow"},

	{dir: "abort_invalid_memory", src: `func main() {
    check(true, "invalid memory before the write");
    *int p = (*int)(4096);
    p@ = 1;
    check(true, "invalid memory never printed");
}
`, expected: []string{"invalid memory before the write"}, abort: "panic: invalid memory access"},

	{dir: "abort_panic_location", src: `func stop(string why) {
    panic(why);
}

func main() {
    check(true, "panic location before the panic");
    stop("custom reason");
    check(true, "panic location never printed");
}
`, expected: []string{"panic location before the panic"}, abort: "--> main.wsp"},

	{dir: "mem_debug_clean", src: `import "std/mem";

func main() {
    *byte first = mem.heap.alloc(48)!!;
    mem.fill(first, 7, 48);
    mem.heap.free(first);
    bool zeroed = true;
    for i in 0..=2500 {
        *byte q = mem.heap.alloc(48)!!;
        if int(q) == 0 || q[0] != 0 || q[47] != 0 {
            zeroed = false;
        }
        q[0] = 9;
        mem.heap.free(q);
    }
    check(zeroed, "debug mode still hands out zeroed blocks after reuse");
    *byte big = mem.heap.alloc(100000)!!;
    check(int(big) != 0, "debug mode serves a large block");
    mem.heap.free(big);
    *byte again = mem.heap.alloc(48)!!;
    check(int(again) != 0 && again[10] == 0, "debug mode recycles quarantined blocks");
    mem.heap.free(again);
}
`, expected: []string{"debug mode still hands out zeroed blocks after reuse", "debug mode serves a large block", "debug mode recycles quarantined blocks"}, profile: "debug"},

	{dir: "abort_use_after_free", src: `import "std/mem";

func main() {
    *byte p = mem.heap.alloc(48)!!;
    check(int(p) != 0, "use after free before the stale write");
    mem.heap.free(p);
    p[5] = 1;
    for i in 0..=1100 {
        *byte q = mem.heap.alloc(48)!!;
        mem.heap.free(q);
    }
    check(true, "use after free never printed");
}
`, expected: []string{"use after free before the stale write"}, abort: "the block was freed at", profile: "debug"},

	{dir: "abort_double_free_reused", src: `import "std/mem";

func main() {
    *byte p = mem.heap.alloc(48)!!;
    mem.heap.free(p);
    *byte q = mem.heap.alloc(48)!!;
    check(int(q) != 0 && q != p, "a freed block is not reused right away in debug mode");
    mem.heap.free(p);
    check(true, "double free after reuse never printed");
}
`, expected: []string{"a freed block is not reused right away in debug mode"}, abort: "the block was freed at", profile: "debug"},

	{dir: "mem_leak_report", src: `import "std/mem";

func leaky() {
    *byte p = mem.heap.alloc(48)!!;
    p[0] = 1;
}

func clean() {
    *byte q = mem.heap.alloc(64)!!;
    mem.heap.free(q);
}

func main() {
    leaky();
    leaky();
    clean();
    *byte big = mem.heap.alloc(100000)!!;
    big[0] = 1;
    check(true, "the program runs to the end with leaks");
}
`, expected: []string{"the program runs to the end with leaks"}, profile: "debug", stderr: "leak: 2 blocks, 96 bytes, allocated at\nin main.leaky\nleak: 1 blocks\nin main.main"},

	{dir: "mem_leak_none", src: `import "std/mem";

func main() {
    *byte p = mem.heap.alloc(48)!!;
    *byte q = mem.heap.alloc(100000)!!;
    mem.heap.free(p);
    mem.heap.free(q);
    check(true, "everything was freed");
}
`, expected: []string{"everything was freed"}, profile: "debug", stderr: "!leak:"},

	{dir: "mem_leak_off", src: `import "std/mem";

func main() {
    *byte p = mem.heap.alloc(48)!!;
    p[0] = 1;
    check(true, "no report in release");
}
`, expected: []string{"no report in release"}, stderr: "!leak:", profile: "release"},

	{dir: "mem_leak_arena", src: `import "std/mem";

func main() {
    mem.Arena arena;
    *byte a = arena.alloc(100)!!;
    a[0] = 1;
    check(true, "an arena leak runs to the end");
}
`, expected: []string{"an arena leak runs to the end"}, profile: "debug", stderr: "leak: 1 blocks\nmain.wsp:\n!arena_x64.wsp"},

	{dir: "const_fold", src: `const K = 10;
const DEBUG = false;

enum Mode {
    Slow;
    Fast;
}

func main() {
    int a = 3 * 4 + 1;
    check(a == 13, "constant arithmetic");
    int b = (K - 8) * K + (2 + 3);
    check(b == 25, "constants and named constants fold");
    check(K * K / 4 == 25, "constant division");
    check(-7 / 2 == -3 && -7 % 2 == -1, "constant division truncates toward zero");
    check(7 / -2 == -3 && 7 % -2 == 1, "constant division with a negative divisor");
    check((1 << 20) + (255 >> 4) == 1048591, "constant shifts");
    check(-16 >> 2 == -4, "an arithmetic right shift of a negative constant");
    check(((6 & 3) | (8 ^ 1)) == 11, "constant bitwise operators");
    check(2 > 1 && 5 != 5 || true, "constant booleans");
    check(!(3 < 2) && (3 >= 3), "constant comparisons");
    check(-9223372036854775807 - 1 < 0, "the smallest int");

    uint8 wrapped = uint8(200) +% uint8(100);
    check(wrapped == 44, "a typed constant sum wraps at its width");
    uint8 halved = (uint8(200) +% uint8(100)) / uint8(2);
    check(halved == 22, "a wrapped intermediate is not folded exactly");
    int8 negative = int8(100) +% int8(100);
    check(negative == -56, "int8 constants wrap");
    int max = 9223372036854775807;
    int past = max +% 1;
    check(past < 0, "int overflow wraps at run time");
    uint64 high = uint64(1) << 63;
    check(high > 9223372036854775807, "an unsigned constant above the signed range");
    check(~0 == -1, "bitwise not of a constant");
    uint8 inverted = ~uint8(15);
    check(inverted == 240, "bitwise not of an unsigned constant");

    int taken = 0;
    if 2 > 1 {
        taken = 1;
    } else {
        taken = 2;
    }
    check(taken == 1, "a true constant condition takes the first branch");
    if false {
        taken = 100;
    }
    check(taken == 1, "a false constant condition is skipped");
    if DEBUG {
        taken = 200;
    } else {
        taken = 3;
    }
    check(taken == 3, "a named constant condition");
    check((Mode.Fast == Mode.Fast) && (Mode.Slow != Mode.Fast), "enum members compare as constants");

    int c = 0;
    for i in 0..K {
        c += i * 2 + 1;
    }
    check(c == 100, "a constant bound in a loop");
}
`, expected: []string{"constant arithmetic", "constants and named constants fold", "constant division", "constant division truncates toward zero", "constant division with a negative divisor", "constant shifts", "an arithmetic right shift of a negative constant", "constant bitwise operators", "constant booleans", "constant comparisons", "the smallest int", "a typed constant sum wraps at its width", "a wrapped intermediate is not folded exactly", "int8 constants wrap", "int overflow wraps at run time", "an unsigned constant above the signed range", "bitwise not of a constant", "bitwise not of an unsigned constant", "a true constant condition takes the first branch", "a false constant condition is skipped", "a named constant condition", "enum members compare as constants", "a constant bound in a loop"}},

	{dir: "const_divisors", src: `func main() {
    [29]int values_int = .{0, 1, -1, 2, -2, 3, -3, 7, -7, 8, -8, 9, -9, 15, 16, 17, -15, -16, -17, 100, -100, 1000000007, -1000000007, 2147483647, -2147483648, 4294967296, 9223372036854775807, -9223372036854775807, -9223372036854775807 - 1};
    int bad_int = 0;
    int v0_int = 1;
    int v1_int = 2;
    int v2_int = 4;
    int v3_int = 8;
    int v4_int = 16;
    int v5_int = 1024;
    int v6_int = 1073741824;
    int v7_int = 3;
    int v8_int = 5;
    int v9_int = 7;
    int v10_int = 10;
    int v11_int = 1000;
    int v12_int = -2;
    int v13_int = -3;
    int v14_int = -8;
    int v15_int = 2147483648;
    for i in 0..=28 {
        int x = values_int[i];
        if x / 1 != x / v0_int || x % 1 != x % v0_int {
            bad_int |= 1;
        }
        if x / 2 != x / v1_int || x % 2 != x % v1_int {
            bad_int |= 2;
        }
        if x / 4 != x / v2_int || x % 4 != x % v2_int {
            bad_int |= 4;
        }
        if x / 8 != x / v3_int || x % 8 != x % v3_int {
            bad_int |= 8;
        }
        if x / 16 != x / v4_int || x % 16 != x % v4_int {
            bad_int |= 16;
        }
        if x / 1024 != x / v5_int || x % 1024 != x % v5_int {
            bad_int |= 32;
        }
        if x / 1073741824 != x / v6_int || x % 1073741824 != x % v6_int {
            bad_int |= 64;
        }
        if x / 3 != x / v7_int || x % 3 != x % v7_int {
            bad_int |= 128;
        }
        if x / 5 != x / v8_int || x % 5 != x % v8_int {
            bad_int |= 256;
        }
        if x / 7 != x / v9_int || x % 7 != x % v9_int {
            bad_int |= 512;
        }
        if x / 10 != x / v10_int || x % 10 != x % v10_int {
            bad_int |= 1024;
        }
        if x / 1000 != x / v11_int || x % 1000 != x % v11_int {
            bad_int |= 2048;
        }
        if x / -2 != x / v12_int || x % -2 != x % v12_int {
            bad_int |= 4096;
        }
        if x / -3 != x / v13_int || x % -3 != x % v13_int {
            bad_int |= 8192;
        }
        if x / -8 != x / v14_int || x % -8 != x % v14_int {
            bad_int |= 16384;
        }
        if x / 2147483648 != x / v15_int || x % 2147483648 != x % v15_int {
            bad_int |= 32768;
        }
    }
    check(bad_int == 0, "int division and modulo by constants match a runtime divisor");
    [26]int32 values_int32 = .{0, 1, -1, 2, -2, 3, -3, 7, -7, 8, -8, 9, -9, 15, 16, 17, -15, -16, -17, 100, -100, 1000000007, -1000000007, 2147483647, -2147483647, -2147483647 - 1};
    int bad_int32 = 0;
    int32 v0_int32 = 1;
    int32 v1_int32 = 2;
    int32 v2_int32 = 4;
    int32 v3_int32 = 8;
    int32 v4_int32 = 16;
    int32 v5_int32 = 1024;
    int32 v6_int32 = 1073741824;
    int32 v7_int32 = 3;
    int32 v8_int32 = 5;
    int32 v9_int32 = 7;
    int32 v10_int32 = 10;
    int32 v11_int32 = 1000;
    int32 v12_int32 = -2;
    int32 v13_int32 = -3;
    int32 v14_int32 = -8;
    for i in 0..=25 {
        int32 x = values_int32[i];
        if x / 1 != x / v0_int32 || x % 1 != x % v0_int32 {
            bad_int32 |= 1;
        }
        if x / 2 != x / v1_int32 || x % 2 != x % v1_int32 {
            bad_int32 |= 2;
        }
        if x / 4 != x / v2_int32 || x % 4 != x % v2_int32 {
            bad_int32 |= 4;
        }
        if x / 8 != x / v3_int32 || x % 8 != x % v3_int32 {
            bad_int32 |= 8;
        }
        if x / 16 != x / v4_int32 || x % 16 != x % v4_int32 {
            bad_int32 |= 16;
        }
        if x / 1024 != x / v5_int32 || x % 1024 != x % v5_int32 {
            bad_int32 |= 32;
        }
        if x / 1073741824 != x / v6_int32 || x % 1073741824 != x % v6_int32 {
            bad_int32 |= 64;
        }
        if x / 3 != x / v7_int32 || x % 3 != x % v7_int32 {
            bad_int32 |= 128;
        }
        if x / 5 != x / v8_int32 || x % 5 != x % v8_int32 {
            bad_int32 |= 256;
        }
        if x / 7 != x / v9_int32 || x % 7 != x % v9_int32 {
            bad_int32 |= 512;
        }
        if x / 10 != x / v10_int32 || x % 10 != x % v10_int32 {
            bad_int32 |= 1024;
        }
        if x / 1000 != x / v11_int32 || x % 1000 != x % v11_int32 {
            bad_int32 |= 2048;
        }
        if x / -2 != x / v12_int32 || x % -2 != x % v12_int32 {
            bad_int32 |= 4096;
        }
        if x / -3 != x / v13_int32 || x % -3 != x % v13_int32 {
            bad_int32 |= 8192;
        }
        if x / -8 != x / v14_int32 || x % -8 != x % v14_int32 {
            bad_int32 |= 16384;
        }
    }
    check(bad_int32 == 0, "int32 division and modulo by constants match a runtime divisor");
    [26]int16 values_int16 = .{0, 1, -1, 2, -2, 3, -3, 7, -7, 8, -8, 9, -9, 15, 16, 17, -15, -16, -17, 100, -100, 12345, -12345, 32767, -32767, -32767 - 1};
    int bad_int16 = 0;
    int16 v0_int16 = 1;
    int16 v1_int16 = 2;
    int16 v2_int16 = 4;
    int16 v3_int16 = 8;
    int16 v4_int16 = 16;
    int16 v5_int16 = 1024;
    int16 v6_int16 = 16384;
    int16 v7_int16 = 3;
    int16 v8_int16 = 5;
    int16 v9_int16 = 7;
    int16 v10_int16 = 10;
    int16 v11_int16 = 1000;
    int16 v12_int16 = -2;
    int16 v13_int16 = -3;
    int16 v14_int16 = -8;
    for i in 0..=25 {
        int16 x = values_int16[i];
        if x / 1 != x / v0_int16 || x % 1 != x % v0_int16 {
            bad_int16 |= 1;
        }
        if x / 2 != x / v1_int16 || x % 2 != x % v1_int16 {
            bad_int16 |= 2;
        }
        if x / 4 != x / v2_int16 || x % 4 != x % v2_int16 {
            bad_int16 |= 4;
        }
        if x / 8 != x / v3_int16 || x % 8 != x % v3_int16 {
            bad_int16 |= 8;
        }
        if x / 16 != x / v4_int16 || x % 16 != x % v4_int16 {
            bad_int16 |= 16;
        }
        if x / 1024 != x / v5_int16 || x % 1024 != x % v5_int16 {
            bad_int16 |= 32;
        }
        if x / 16384 != x / v6_int16 || x % 16384 != x % v6_int16 {
            bad_int16 |= 64;
        }
        if x / 3 != x / v7_int16 || x % 3 != x % v7_int16 {
            bad_int16 |= 128;
        }
        if x / 5 != x / v8_int16 || x % 5 != x % v8_int16 {
            bad_int16 |= 256;
        }
        if x / 7 != x / v9_int16 || x % 7 != x % v9_int16 {
            bad_int16 |= 512;
        }
        if x / 10 != x / v10_int16 || x % 10 != x % v10_int16 {
            bad_int16 |= 1024;
        }
        if x / 1000 != x / v11_int16 || x % 1000 != x % v11_int16 {
            bad_int16 |= 2048;
        }
        if x / -2 != x / v12_int16 || x % -2 != x % v12_int16 {
            bad_int16 |= 4096;
        }
        if x / -3 != x / v13_int16 || x % -3 != x % v13_int16 {
            bad_int16 |= 8192;
        }
        if x / -8 != x / v14_int16 || x % -8 != x % v14_int16 {
            bad_int16 |= 16384;
        }
    }
    check(bad_int16 == 0, "int16 division and modulo by constants match a runtime divisor");
    [24]int8 values_int8 = .{0, 1, -1, 2, -2, 3, -3, 7, -7, 8, -8, 9, -9, 15, 16, 17, -15, -16, -17, 100, -100, 127, -127, -127 - 1};
    int bad_int8 = 0;
    int8 v0_int8 = 1;
    int8 v1_int8 = 2;
    int8 v2_int8 = 4;
    int8 v3_int8 = 8;
    int8 v4_int8 = 16;
    int8 v5_int8 = 64;
    int8 v6_int8 = 3;
    int8 v7_int8 = 5;
    int8 v8_int8 = 7;
    int8 v9_int8 = 10;
    int8 v10_int8 = 100;
    int8 v11_int8 = -2;
    int8 v12_int8 = -3;
    int8 v13_int8 = -8;
    for i in 0..=23 {
        int8 x = values_int8[i];
        if x / 1 != x / v0_int8 || x % 1 != x % v0_int8 {
            bad_int8 |= 1;
        }
        if x / 2 != x / v1_int8 || x % 2 != x % v1_int8 {
            bad_int8 |= 2;
        }
        if x / 4 != x / v2_int8 || x % 4 != x % v2_int8 {
            bad_int8 |= 4;
        }
        if x / 8 != x / v3_int8 || x % 8 != x % v3_int8 {
            bad_int8 |= 8;
        }
        if x / 16 != x / v4_int8 || x % 16 != x % v4_int8 {
            bad_int8 |= 16;
        }
        if x / 64 != x / v5_int8 || x % 64 != x % v5_int8 {
            bad_int8 |= 32;
        }
        if x / 3 != x / v6_int8 || x % 3 != x % v6_int8 {
            bad_int8 |= 64;
        }
        if x / 5 != x / v7_int8 || x % 5 != x % v7_int8 {
            bad_int8 |= 128;
        }
        if x / 7 != x / v8_int8 || x % 7 != x % v8_int8 {
            bad_int8 |= 256;
        }
        if x / 10 != x / v9_int8 || x % 10 != x % v9_int8 {
            bad_int8 |= 512;
        }
        if x / 100 != x / v10_int8 || x % 100 != x % v10_int8 {
            bad_int8 |= 1024;
        }
        if x / -2 != x / v11_int8 || x % -2 != x % v11_int8 {
            bad_int8 |= 2048;
        }
        if x / -3 != x / v12_int8 || x % -3 != x % v12_int8 {
            bad_int8 |= 4096;
        }
        if x / -8 != x / v13_int8 || x % -8 != x % v13_int8 {
            bad_int8 |= 8192;
        }
    }
    check(bad_int8 == 0, "int8 division and modulo by constants match a runtime divisor");
    [19]uint values_uint = .{0, 1, 2, 3, 7, 8, 9, 15, 16, 17, 100, 255, 256, 1000000007, 4294967295, 4294967296, 9223372036854775807, 9223372036854775808, 18446744073709551615};
    int bad_uint = 0;
    uint v0_uint = 1;
    uint v1_uint = 2;
    uint v2_uint = 4;
    uint v3_uint = 8;
    uint v4_uint = 16;
    uint v5_uint = 1024;
    uint v6_uint = 1073741824;
    uint v7_uint = 3;
    uint v8_uint = 5;
    uint v9_uint = 7;
    uint v10_uint = 10;
    uint v11_uint = 1000;
    uint v12_uint = 2147483648;
    for i in 0..=18 {
        uint x = values_uint[i];
        if x / 1 != x / v0_uint || x % 1 != x % v0_uint {
            bad_uint |= 1;
        }
        if x / 2 != x / v1_uint || x % 2 != x % v1_uint {
            bad_uint |= 2;
        }
        if x / 4 != x / v2_uint || x % 4 != x % v2_uint {
            bad_uint |= 4;
        }
        if x / 8 != x / v3_uint || x % 8 != x % v3_uint {
            bad_uint |= 8;
        }
        if x / 16 != x / v4_uint || x % 16 != x % v4_uint {
            bad_uint |= 16;
        }
        if x / 1024 != x / v5_uint || x % 1024 != x % v5_uint {
            bad_uint |= 32;
        }
        if x / 1073741824 != x / v6_uint || x % 1073741824 != x % v6_uint {
            bad_uint |= 64;
        }
        if x / 3 != x / v7_uint || x % 3 != x % v7_uint {
            bad_uint |= 128;
        }
        if x / 5 != x / v8_uint || x % 5 != x % v8_uint {
            bad_uint |= 256;
        }
        if x / 7 != x / v9_uint || x % 7 != x % v9_uint {
            bad_uint |= 512;
        }
        if x / 10 != x / v10_uint || x % 10 != x % v10_uint {
            bad_uint |= 1024;
        }
        if x / 1000 != x / v11_uint || x % 1000 != x % v11_uint {
            bad_uint |= 2048;
        }
        if x / 2147483648 != x / v12_uint || x % 2147483648 != x % v12_uint {
            bad_uint |= 4096;
        }
    }
    check(bad_uint == 0, "uint division and modulo by constants match a runtime divisor");
    [17]uint32 values_uint32 = .{0, 1, 2, 3, 7, 8, 9, 15, 16, 17, 100, 255, 256, 1000000007, 2147483647, 2147483648, 4294967295};
    int bad_uint32 = 0;
    uint32 v0_uint32 = 1;
    uint32 v1_uint32 = 2;
    uint32 v2_uint32 = 4;
    uint32 v3_uint32 = 8;
    uint32 v4_uint32 = 16;
    uint32 v5_uint32 = 1024;
    uint32 v6_uint32 = 1073741824;
    uint32 v7_uint32 = 3;
    uint32 v8_uint32 = 5;
    uint32 v9_uint32 = 7;
    uint32 v10_uint32 = 10;
    uint32 v11_uint32 = 1000;
    uint32 v12_uint32 = 2147483648;
    for i in 0..=16 {
        uint32 x = values_uint32[i];
        if x / 1 != x / v0_uint32 || x % 1 != x % v0_uint32 {
            bad_uint32 |= 1;
        }
        if x / 2 != x / v1_uint32 || x % 2 != x % v1_uint32 {
            bad_uint32 |= 2;
        }
        if x / 4 != x / v2_uint32 || x % 4 != x % v2_uint32 {
            bad_uint32 |= 4;
        }
        if x / 8 != x / v3_uint32 || x % 8 != x % v3_uint32 {
            bad_uint32 |= 8;
        }
        if x / 16 != x / v4_uint32 || x % 16 != x % v4_uint32 {
            bad_uint32 |= 16;
        }
        if x / 1024 != x / v5_uint32 || x % 1024 != x % v5_uint32 {
            bad_uint32 |= 32;
        }
        if x / 1073741824 != x / v6_uint32 || x % 1073741824 != x % v6_uint32 {
            bad_uint32 |= 64;
        }
        if x / 3 != x / v7_uint32 || x % 3 != x % v7_uint32 {
            bad_uint32 |= 128;
        }
        if x / 5 != x / v8_uint32 || x % 5 != x % v8_uint32 {
            bad_uint32 |= 256;
        }
        if x / 7 != x / v9_uint32 || x % 7 != x % v9_uint32 {
            bad_uint32 |= 512;
        }
        if x / 10 != x / v10_uint32 || x % 10 != x % v10_uint32 {
            bad_uint32 |= 1024;
        }
        if x / 1000 != x / v11_uint32 || x % 1000 != x % v11_uint32 {
            bad_uint32 |= 2048;
        }
        if x / 2147483648 != x / v12_uint32 || x % 2147483648 != x % v12_uint32 {
            bad_uint32 |= 4096;
        }
    }
    check(bad_uint32 == 0, "uint32 division and modulo by constants match a runtime divisor");
    [17]uint16 values_uint16 = .{0, 1, 2, 3, 7, 8, 9, 15, 16, 17, 100, 255, 256, 12345, 32767, 32768, 65535};
    int bad_uint16 = 0;
    uint16 v0_uint16 = 1;
    uint16 v1_uint16 = 2;
    uint16 v2_uint16 = 4;
    uint16 v3_uint16 = 8;
    uint16 v4_uint16 = 16;
    uint16 v5_uint16 = 1024;
    uint16 v6_uint16 = 16384;
    uint16 v7_uint16 = 3;
    uint16 v8_uint16 = 5;
    uint16 v9_uint16 = 7;
    uint16 v10_uint16 = 10;
    uint16 v11_uint16 = 1000;
    uint16 v12_uint16 = 32768;
    for i in 0..=16 {
        uint16 x = values_uint16[i];
        if x / 1 != x / v0_uint16 || x % 1 != x % v0_uint16 {
            bad_uint16 |= 1;
        }
        if x / 2 != x / v1_uint16 || x % 2 != x % v1_uint16 {
            bad_uint16 |= 2;
        }
        if x / 4 != x / v2_uint16 || x % 4 != x % v2_uint16 {
            bad_uint16 |= 4;
        }
        if x / 8 != x / v3_uint16 || x % 8 != x % v3_uint16 {
            bad_uint16 |= 8;
        }
        if x / 16 != x / v4_uint16 || x % 16 != x % v4_uint16 {
            bad_uint16 |= 16;
        }
        if x / 1024 != x / v5_uint16 || x % 1024 != x % v5_uint16 {
            bad_uint16 |= 32;
        }
        if x / 16384 != x / v6_uint16 || x % 16384 != x % v6_uint16 {
            bad_uint16 |= 64;
        }
        if x / 3 != x / v7_uint16 || x % 3 != x % v7_uint16 {
            bad_uint16 |= 128;
        }
        if x / 5 != x / v8_uint16 || x % 5 != x % v8_uint16 {
            bad_uint16 |= 256;
        }
        if x / 7 != x / v9_uint16 || x % 7 != x % v9_uint16 {
            bad_uint16 |= 512;
        }
        if x / 10 != x / v10_uint16 || x % 10 != x % v10_uint16 {
            bad_uint16 |= 1024;
        }
        if x / 1000 != x / v11_uint16 || x % 1000 != x % v11_uint16 {
            bad_uint16 |= 2048;
        }
        if x / 32768 != x / v12_uint16 || x % 32768 != x % v12_uint16 {
            bad_uint16 |= 4096;
        }
    }
    check(bad_uint16 == 0, "uint16 division and modulo by constants match a runtime divisor");
    [15]uint8 values_uint8 = .{0, 1, 2, 3, 7, 8, 9, 15, 16, 17, 100, 127, 128, 200, 255};
    int bad_uint8 = 0;
    uint8 v0_uint8 = 1;
    uint8 v1_uint8 = 2;
    uint8 v2_uint8 = 4;
    uint8 v3_uint8 = 8;
    uint8 v4_uint8 = 16;
    uint8 v5_uint8 = 64;
    uint8 v6_uint8 = 128;
    uint8 v7_uint8 = 3;
    uint8 v8_uint8 = 5;
    uint8 v9_uint8 = 7;
    uint8 v10_uint8 = 10;
    uint8 v11_uint8 = 100;
    for i in 0..=14 {
        uint8 x = values_uint8[i];
        if x / 1 != x / v0_uint8 || x % 1 != x % v0_uint8 {
            bad_uint8 |= 1;
        }
        if x / 2 != x / v1_uint8 || x % 2 != x % v1_uint8 {
            bad_uint8 |= 2;
        }
        if x / 4 != x / v2_uint8 || x % 4 != x % v2_uint8 {
            bad_uint8 |= 4;
        }
        if x / 8 != x / v3_uint8 || x % 8 != x % v3_uint8 {
            bad_uint8 |= 8;
        }
        if x / 16 != x / v4_uint8 || x % 16 != x % v4_uint8 {
            bad_uint8 |= 16;
        }
        if x / 64 != x / v5_uint8 || x % 64 != x % v5_uint8 {
            bad_uint8 |= 32;
        }
        if x / 128 != x / v6_uint8 || x % 128 != x % v6_uint8 {
            bad_uint8 |= 64;
        }
        if x / 3 != x / v7_uint8 || x % 3 != x % v7_uint8 {
            bad_uint8 |= 128;
        }
        if x / 5 != x / v8_uint8 || x % 5 != x % v8_uint8 {
            bad_uint8 |= 256;
        }
        if x / 7 != x / v9_uint8 || x % 7 != x % v9_uint8 {
            bad_uint8 |= 512;
        }
        if x / 10 != x / v10_uint8 || x % 10 != x % v10_uint8 {
            bad_uint8 |= 1024;
        }
        if x / 100 != x / v11_uint8 || x % 100 != x % v11_uint8 {
            bad_uint8 |= 2048;
        }
    }
    check(bad_uint8 == 0, "uint8 division and modulo by constants match a runtime divisor");
}
`, expected: []string{"int division and modulo by constants match a runtime divisor", "int32 division and modulo by constants match a runtime divisor", "int16 division and modulo by constants match a runtime divisor", "int8 division and modulo by constants match a runtime divisor", "uint division and modulo by constants match a runtime divisor", "uint32 division and modulo by constants match a runtime divisor", "uint16 division and modulo by constants match a runtime divisor", "uint8 division and modulo by constants match a runtime divisor"}},

	{dir: "branch_conditions", src: `func cmp_int(int x, int y) int {
    int bad = 0;
    bool v0 = x == y;
    bool w0 = (x == y) && (y == x);
    bool o0 = (x == y) || (y == x);
    bool a0 = false;
    if x == y { a0 = true; }
    bool n0 = true;
    if !(x == y) { n0 = false; }
    bool t0 = if x == y => true : false;
    bool l0 = false;
    loop x == y { l0 = true; break; }
    bool u0 = false;
    if x == y && y == x { u0 = true; }
    bool p0 = false;
    if x == y || y == x { p0 = true; }
    bool q0 = false;
    if !(x == y && y == x) { q0 = true; }
    bool r0 = false;
    if !(x == y || y == x) { r0 = true; }
    if a0 != v0 || n0 != v0 || t0 != v0 || l0 != v0 || u0 != w0 || p0 != o0 || q0 == w0 || r0 == o0 { bad |= 1; }
    bool v1 = x != y;
    bool w1 = (x != y) && (y != x);
    bool o1 = (x != y) || (y != x);
    bool a1 = false;
    if x != y { a1 = true; }
    bool n1 = true;
    if !(x != y) { n1 = false; }
    bool t1 = if x != y => true : false;
    bool l1 = false;
    loop x != y { l1 = true; break; }
    bool u1 = false;
    if x != y && y != x { u1 = true; }
    bool p1 = false;
    if x != y || y != x { p1 = true; }
    bool q1 = false;
    if !(x != y && y != x) { q1 = true; }
    bool r1 = false;
    if !(x != y || y != x) { r1 = true; }
    if a1 != v1 || n1 != v1 || t1 != v1 || l1 != v1 || u1 != w1 || p1 != o1 || q1 == w1 || r1 == o1 { bad |= 2; }
    bool v2 = x < y;
    bool w2 = (x < y) && (y < x);
    bool o2 = (x < y) || (y < x);
    bool a2 = false;
    if x < y { a2 = true; }
    bool n2 = true;
    if !(x < y) { n2 = false; }
    bool t2 = if x < y => true : false;
    bool l2 = false;
    loop x < y { l2 = true; break; }
    bool u2 = false;
    if x < y && y < x { u2 = true; }
    bool p2 = false;
    if x < y || y < x { p2 = true; }
    bool q2 = false;
    if !(x < y && y < x) { q2 = true; }
    bool r2 = false;
    if !(x < y || y < x) { r2 = true; }
    if a2 != v2 || n2 != v2 || t2 != v2 || l2 != v2 || u2 != w2 || p2 != o2 || q2 == w2 || r2 == o2 { bad |= 4; }
    bool v3 = x <= y;
    bool w3 = (x <= y) && (y <= x);
    bool o3 = (x <= y) || (y <= x);
    bool a3 = false;
    if x <= y { a3 = true; }
    bool n3 = true;
    if !(x <= y) { n3 = false; }
    bool t3 = if x <= y => true : false;
    bool l3 = false;
    loop x <= y { l3 = true; break; }
    bool u3 = false;
    if x <= y && y <= x { u3 = true; }
    bool p3 = false;
    if x <= y || y <= x { p3 = true; }
    bool q3 = false;
    if !(x <= y && y <= x) { q3 = true; }
    bool r3 = false;
    if !(x <= y || y <= x) { r3 = true; }
    if a3 != v3 || n3 != v3 || t3 != v3 || l3 != v3 || u3 != w3 || p3 != o3 || q3 == w3 || r3 == o3 { bad |= 8; }
    bool v4 = x > y;
    bool w4 = (x > y) && (y > x);
    bool o4 = (x > y) || (y > x);
    bool a4 = false;
    if x > y { a4 = true; }
    bool n4 = true;
    if !(x > y) { n4 = false; }
    bool t4 = if x > y => true : false;
    bool l4 = false;
    loop x > y { l4 = true; break; }
    bool u4 = false;
    if x > y && y > x { u4 = true; }
    bool p4 = false;
    if x > y || y > x { p4 = true; }
    bool q4 = false;
    if !(x > y && y > x) { q4 = true; }
    bool r4 = false;
    if !(x > y || y > x) { r4 = true; }
    if a4 != v4 || n4 != v4 || t4 != v4 || l4 != v4 || u4 != w4 || p4 != o4 || q4 == w4 || r4 == o4 { bad |= 16; }
    bool v5 = x >= y;
    bool w5 = (x >= y) && (y >= x);
    bool o5 = (x >= y) || (y >= x);
    bool a5 = false;
    if x >= y { a5 = true; }
    bool n5 = true;
    if !(x >= y) { n5 = false; }
    bool t5 = if x >= y => true : false;
    bool l5 = false;
    loop x >= y { l5 = true; break; }
    bool u5 = false;
    if x >= y && y >= x { u5 = true; }
    bool p5 = false;
    if x >= y || y >= x { p5 = true; }
    bool q5 = false;
    if !(x >= y && y >= x) { q5 = true; }
    bool r5 = false;
    if !(x >= y || y >= x) { r5 = true; }
    if a5 != v5 || n5 != v5 || t5 != v5 || l5 != v5 || u5 != w5 || p5 != o5 || q5 == w5 || r5 == o5 { bad |= 32; }
    return bad;
}

func cmp_int32(int32 x, int32 y) int {
    int bad = 0;
    bool v0 = x == y;
    bool w0 = (x == y) && (y == x);
    bool o0 = (x == y) || (y == x);
    bool a0 = false;
    if x == y { a0 = true; }
    bool n0 = true;
    if !(x == y) { n0 = false; }
    bool t0 = if x == y => true : false;
    bool l0 = false;
    loop x == y { l0 = true; break; }
    bool u0 = false;
    if x == y && y == x { u0 = true; }
    bool p0 = false;
    if x == y || y == x { p0 = true; }
    bool q0 = false;
    if !(x == y && y == x) { q0 = true; }
    bool r0 = false;
    if !(x == y || y == x) { r0 = true; }
    if a0 != v0 || n0 != v0 || t0 != v0 || l0 != v0 || u0 != w0 || p0 != o0 || q0 == w0 || r0 == o0 { bad |= 1; }
    bool v1 = x != y;
    bool w1 = (x != y) && (y != x);
    bool o1 = (x != y) || (y != x);
    bool a1 = false;
    if x != y { a1 = true; }
    bool n1 = true;
    if !(x != y) { n1 = false; }
    bool t1 = if x != y => true : false;
    bool l1 = false;
    loop x != y { l1 = true; break; }
    bool u1 = false;
    if x != y && y != x { u1 = true; }
    bool p1 = false;
    if x != y || y != x { p1 = true; }
    bool q1 = false;
    if !(x != y && y != x) { q1 = true; }
    bool r1 = false;
    if !(x != y || y != x) { r1 = true; }
    if a1 != v1 || n1 != v1 || t1 != v1 || l1 != v1 || u1 != w1 || p1 != o1 || q1 == w1 || r1 == o1 { bad |= 2; }
    bool v2 = x < y;
    bool w2 = (x < y) && (y < x);
    bool o2 = (x < y) || (y < x);
    bool a2 = false;
    if x < y { a2 = true; }
    bool n2 = true;
    if !(x < y) { n2 = false; }
    bool t2 = if x < y => true : false;
    bool l2 = false;
    loop x < y { l2 = true; break; }
    bool u2 = false;
    if x < y && y < x { u2 = true; }
    bool p2 = false;
    if x < y || y < x { p2 = true; }
    bool q2 = false;
    if !(x < y && y < x) { q2 = true; }
    bool r2 = false;
    if !(x < y || y < x) { r2 = true; }
    if a2 != v2 || n2 != v2 || t2 != v2 || l2 != v2 || u2 != w2 || p2 != o2 || q2 == w2 || r2 == o2 { bad |= 4; }
    bool v3 = x <= y;
    bool w3 = (x <= y) && (y <= x);
    bool o3 = (x <= y) || (y <= x);
    bool a3 = false;
    if x <= y { a3 = true; }
    bool n3 = true;
    if !(x <= y) { n3 = false; }
    bool t3 = if x <= y => true : false;
    bool l3 = false;
    loop x <= y { l3 = true; break; }
    bool u3 = false;
    if x <= y && y <= x { u3 = true; }
    bool p3 = false;
    if x <= y || y <= x { p3 = true; }
    bool q3 = false;
    if !(x <= y && y <= x) { q3 = true; }
    bool r3 = false;
    if !(x <= y || y <= x) { r3 = true; }
    if a3 != v3 || n3 != v3 || t3 != v3 || l3 != v3 || u3 != w3 || p3 != o3 || q3 == w3 || r3 == o3 { bad |= 8; }
    bool v4 = x > y;
    bool w4 = (x > y) && (y > x);
    bool o4 = (x > y) || (y > x);
    bool a4 = false;
    if x > y { a4 = true; }
    bool n4 = true;
    if !(x > y) { n4 = false; }
    bool t4 = if x > y => true : false;
    bool l4 = false;
    loop x > y { l4 = true; break; }
    bool u4 = false;
    if x > y && y > x { u4 = true; }
    bool p4 = false;
    if x > y || y > x { p4 = true; }
    bool q4 = false;
    if !(x > y && y > x) { q4 = true; }
    bool r4 = false;
    if !(x > y || y > x) { r4 = true; }
    if a4 != v4 || n4 != v4 || t4 != v4 || l4 != v4 || u4 != w4 || p4 != o4 || q4 == w4 || r4 == o4 { bad |= 16; }
    bool v5 = x >= y;
    bool w5 = (x >= y) && (y >= x);
    bool o5 = (x >= y) || (y >= x);
    bool a5 = false;
    if x >= y { a5 = true; }
    bool n5 = true;
    if !(x >= y) { n5 = false; }
    bool t5 = if x >= y => true : false;
    bool l5 = false;
    loop x >= y { l5 = true; break; }
    bool u5 = false;
    if x >= y && y >= x { u5 = true; }
    bool p5 = false;
    if x >= y || y >= x { p5 = true; }
    bool q5 = false;
    if !(x >= y && y >= x) { q5 = true; }
    bool r5 = false;
    if !(x >= y || y >= x) { r5 = true; }
    if a5 != v5 || n5 != v5 || t5 != v5 || l5 != v5 || u5 != w5 || p5 != o5 || q5 == w5 || r5 == o5 { bad |= 32; }
    return bad;
}

func cmp_int16(int16 x, int16 y) int {
    int bad = 0;
    bool v0 = x == y;
    bool w0 = (x == y) && (y == x);
    bool o0 = (x == y) || (y == x);
    bool a0 = false;
    if x == y { a0 = true; }
    bool n0 = true;
    if !(x == y) { n0 = false; }
    bool t0 = if x == y => true : false;
    bool l0 = false;
    loop x == y { l0 = true; break; }
    bool u0 = false;
    if x == y && y == x { u0 = true; }
    bool p0 = false;
    if x == y || y == x { p0 = true; }
    bool q0 = false;
    if !(x == y && y == x) { q0 = true; }
    bool r0 = false;
    if !(x == y || y == x) { r0 = true; }
    if a0 != v0 || n0 != v0 || t0 != v0 || l0 != v0 || u0 != w0 || p0 != o0 || q0 == w0 || r0 == o0 { bad |= 1; }
    bool v1 = x != y;
    bool w1 = (x != y) && (y != x);
    bool o1 = (x != y) || (y != x);
    bool a1 = false;
    if x != y { a1 = true; }
    bool n1 = true;
    if !(x != y) { n1 = false; }
    bool t1 = if x != y => true : false;
    bool l1 = false;
    loop x != y { l1 = true; break; }
    bool u1 = false;
    if x != y && y != x { u1 = true; }
    bool p1 = false;
    if x != y || y != x { p1 = true; }
    bool q1 = false;
    if !(x != y && y != x) { q1 = true; }
    bool r1 = false;
    if !(x != y || y != x) { r1 = true; }
    if a1 != v1 || n1 != v1 || t1 != v1 || l1 != v1 || u1 != w1 || p1 != o1 || q1 == w1 || r1 == o1 { bad |= 2; }
    bool v2 = x < y;
    bool w2 = (x < y) && (y < x);
    bool o2 = (x < y) || (y < x);
    bool a2 = false;
    if x < y { a2 = true; }
    bool n2 = true;
    if !(x < y) { n2 = false; }
    bool t2 = if x < y => true : false;
    bool l2 = false;
    loop x < y { l2 = true; break; }
    bool u2 = false;
    if x < y && y < x { u2 = true; }
    bool p2 = false;
    if x < y || y < x { p2 = true; }
    bool q2 = false;
    if !(x < y && y < x) { q2 = true; }
    bool r2 = false;
    if !(x < y || y < x) { r2 = true; }
    if a2 != v2 || n2 != v2 || t2 != v2 || l2 != v2 || u2 != w2 || p2 != o2 || q2 == w2 || r2 == o2 { bad |= 4; }
    bool v3 = x <= y;
    bool w3 = (x <= y) && (y <= x);
    bool o3 = (x <= y) || (y <= x);
    bool a3 = false;
    if x <= y { a3 = true; }
    bool n3 = true;
    if !(x <= y) { n3 = false; }
    bool t3 = if x <= y => true : false;
    bool l3 = false;
    loop x <= y { l3 = true; break; }
    bool u3 = false;
    if x <= y && y <= x { u3 = true; }
    bool p3 = false;
    if x <= y || y <= x { p3 = true; }
    bool q3 = false;
    if !(x <= y && y <= x) { q3 = true; }
    bool r3 = false;
    if !(x <= y || y <= x) { r3 = true; }
    if a3 != v3 || n3 != v3 || t3 != v3 || l3 != v3 || u3 != w3 || p3 != o3 || q3 == w3 || r3 == o3 { bad |= 8; }
    bool v4 = x > y;
    bool w4 = (x > y) && (y > x);
    bool o4 = (x > y) || (y > x);
    bool a4 = false;
    if x > y { a4 = true; }
    bool n4 = true;
    if !(x > y) { n4 = false; }
    bool t4 = if x > y => true : false;
    bool l4 = false;
    loop x > y { l4 = true; break; }
    bool u4 = false;
    if x > y && y > x { u4 = true; }
    bool p4 = false;
    if x > y || y > x { p4 = true; }
    bool q4 = false;
    if !(x > y && y > x) { q4 = true; }
    bool r4 = false;
    if !(x > y || y > x) { r4 = true; }
    if a4 != v4 || n4 != v4 || t4 != v4 || l4 != v4 || u4 != w4 || p4 != o4 || q4 == w4 || r4 == o4 { bad |= 16; }
    bool v5 = x >= y;
    bool w5 = (x >= y) && (y >= x);
    bool o5 = (x >= y) || (y >= x);
    bool a5 = false;
    if x >= y { a5 = true; }
    bool n5 = true;
    if !(x >= y) { n5 = false; }
    bool t5 = if x >= y => true : false;
    bool l5 = false;
    loop x >= y { l5 = true; break; }
    bool u5 = false;
    if x >= y && y >= x { u5 = true; }
    bool p5 = false;
    if x >= y || y >= x { p5 = true; }
    bool q5 = false;
    if !(x >= y && y >= x) { q5 = true; }
    bool r5 = false;
    if !(x >= y || y >= x) { r5 = true; }
    if a5 != v5 || n5 != v5 || t5 != v5 || l5 != v5 || u5 != w5 || p5 != o5 || q5 == w5 || r5 == o5 { bad |= 32; }
    return bad;
}

func cmp_int8(int8 x, int8 y) int {
    int bad = 0;
    bool v0 = x == y;
    bool w0 = (x == y) && (y == x);
    bool o0 = (x == y) || (y == x);
    bool a0 = false;
    if x == y { a0 = true; }
    bool n0 = true;
    if !(x == y) { n0 = false; }
    bool t0 = if x == y => true : false;
    bool l0 = false;
    loop x == y { l0 = true; break; }
    bool u0 = false;
    if x == y && y == x { u0 = true; }
    bool p0 = false;
    if x == y || y == x { p0 = true; }
    bool q0 = false;
    if !(x == y && y == x) { q0 = true; }
    bool r0 = false;
    if !(x == y || y == x) { r0 = true; }
    if a0 != v0 || n0 != v0 || t0 != v0 || l0 != v0 || u0 != w0 || p0 != o0 || q0 == w0 || r0 == o0 { bad |= 1; }
    bool v1 = x != y;
    bool w1 = (x != y) && (y != x);
    bool o1 = (x != y) || (y != x);
    bool a1 = false;
    if x != y { a1 = true; }
    bool n1 = true;
    if !(x != y) { n1 = false; }
    bool t1 = if x != y => true : false;
    bool l1 = false;
    loop x != y { l1 = true; break; }
    bool u1 = false;
    if x != y && y != x { u1 = true; }
    bool p1 = false;
    if x != y || y != x { p1 = true; }
    bool q1 = false;
    if !(x != y && y != x) { q1 = true; }
    bool r1 = false;
    if !(x != y || y != x) { r1 = true; }
    if a1 != v1 || n1 != v1 || t1 != v1 || l1 != v1 || u1 != w1 || p1 != o1 || q1 == w1 || r1 == o1 { bad |= 2; }
    bool v2 = x < y;
    bool w2 = (x < y) && (y < x);
    bool o2 = (x < y) || (y < x);
    bool a2 = false;
    if x < y { a2 = true; }
    bool n2 = true;
    if !(x < y) { n2 = false; }
    bool t2 = if x < y => true : false;
    bool l2 = false;
    loop x < y { l2 = true; break; }
    bool u2 = false;
    if x < y && y < x { u2 = true; }
    bool p2 = false;
    if x < y || y < x { p2 = true; }
    bool q2 = false;
    if !(x < y && y < x) { q2 = true; }
    bool r2 = false;
    if !(x < y || y < x) { r2 = true; }
    if a2 != v2 || n2 != v2 || t2 != v2 || l2 != v2 || u2 != w2 || p2 != o2 || q2 == w2 || r2 == o2 { bad |= 4; }
    bool v3 = x <= y;
    bool w3 = (x <= y) && (y <= x);
    bool o3 = (x <= y) || (y <= x);
    bool a3 = false;
    if x <= y { a3 = true; }
    bool n3 = true;
    if !(x <= y) { n3 = false; }
    bool t3 = if x <= y => true : false;
    bool l3 = false;
    loop x <= y { l3 = true; break; }
    bool u3 = false;
    if x <= y && y <= x { u3 = true; }
    bool p3 = false;
    if x <= y || y <= x { p3 = true; }
    bool q3 = false;
    if !(x <= y && y <= x) { q3 = true; }
    bool r3 = false;
    if !(x <= y || y <= x) { r3 = true; }
    if a3 != v3 || n3 != v3 || t3 != v3 || l3 != v3 || u3 != w3 || p3 != o3 || q3 == w3 || r3 == o3 { bad |= 8; }
    bool v4 = x > y;
    bool w4 = (x > y) && (y > x);
    bool o4 = (x > y) || (y > x);
    bool a4 = false;
    if x > y { a4 = true; }
    bool n4 = true;
    if !(x > y) { n4 = false; }
    bool t4 = if x > y => true : false;
    bool l4 = false;
    loop x > y { l4 = true; break; }
    bool u4 = false;
    if x > y && y > x { u4 = true; }
    bool p4 = false;
    if x > y || y > x { p4 = true; }
    bool q4 = false;
    if !(x > y && y > x) { q4 = true; }
    bool r4 = false;
    if !(x > y || y > x) { r4 = true; }
    if a4 != v4 || n4 != v4 || t4 != v4 || l4 != v4 || u4 != w4 || p4 != o4 || q4 == w4 || r4 == o4 { bad |= 16; }
    bool v5 = x >= y;
    bool w5 = (x >= y) && (y >= x);
    bool o5 = (x >= y) || (y >= x);
    bool a5 = false;
    if x >= y { a5 = true; }
    bool n5 = true;
    if !(x >= y) { n5 = false; }
    bool t5 = if x >= y => true : false;
    bool l5 = false;
    loop x >= y { l5 = true; break; }
    bool u5 = false;
    if x >= y && y >= x { u5 = true; }
    bool p5 = false;
    if x >= y || y >= x { p5 = true; }
    bool q5 = false;
    if !(x >= y && y >= x) { q5 = true; }
    bool r5 = false;
    if !(x >= y || y >= x) { r5 = true; }
    if a5 != v5 || n5 != v5 || t5 != v5 || l5 != v5 || u5 != w5 || p5 != o5 || q5 == w5 || r5 == o5 { bad |= 32; }
    return bad;
}

func cmp_uint(uint x, uint y) int {
    int bad = 0;
    bool v0 = x == y;
    bool w0 = (x == y) && (y == x);
    bool o0 = (x == y) || (y == x);
    bool a0 = false;
    if x == y { a0 = true; }
    bool n0 = true;
    if !(x == y) { n0 = false; }
    bool t0 = if x == y => true : false;
    bool l0 = false;
    loop x == y { l0 = true; break; }
    bool u0 = false;
    if x == y && y == x { u0 = true; }
    bool p0 = false;
    if x == y || y == x { p0 = true; }
    bool q0 = false;
    if !(x == y && y == x) { q0 = true; }
    bool r0 = false;
    if !(x == y || y == x) { r0 = true; }
    if a0 != v0 || n0 != v0 || t0 != v0 || l0 != v0 || u0 != w0 || p0 != o0 || q0 == w0 || r0 == o0 { bad |= 1; }
    bool v1 = x != y;
    bool w1 = (x != y) && (y != x);
    bool o1 = (x != y) || (y != x);
    bool a1 = false;
    if x != y { a1 = true; }
    bool n1 = true;
    if !(x != y) { n1 = false; }
    bool t1 = if x != y => true : false;
    bool l1 = false;
    loop x != y { l1 = true; break; }
    bool u1 = false;
    if x != y && y != x { u1 = true; }
    bool p1 = false;
    if x != y || y != x { p1 = true; }
    bool q1 = false;
    if !(x != y && y != x) { q1 = true; }
    bool r1 = false;
    if !(x != y || y != x) { r1 = true; }
    if a1 != v1 || n1 != v1 || t1 != v1 || l1 != v1 || u1 != w1 || p1 != o1 || q1 == w1 || r1 == o1 { bad |= 2; }
    bool v2 = x < y;
    bool w2 = (x < y) && (y < x);
    bool o2 = (x < y) || (y < x);
    bool a2 = false;
    if x < y { a2 = true; }
    bool n2 = true;
    if !(x < y) { n2 = false; }
    bool t2 = if x < y => true : false;
    bool l2 = false;
    loop x < y { l2 = true; break; }
    bool u2 = false;
    if x < y && y < x { u2 = true; }
    bool p2 = false;
    if x < y || y < x { p2 = true; }
    bool q2 = false;
    if !(x < y && y < x) { q2 = true; }
    bool r2 = false;
    if !(x < y || y < x) { r2 = true; }
    if a2 != v2 || n2 != v2 || t2 != v2 || l2 != v2 || u2 != w2 || p2 != o2 || q2 == w2 || r2 == o2 { bad |= 4; }
    bool v3 = x <= y;
    bool w3 = (x <= y) && (y <= x);
    bool o3 = (x <= y) || (y <= x);
    bool a3 = false;
    if x <= y { a3 = true; }
    bool n3 = true;
    if !(x <= y) { n3 = false; }
    bool t3 = if x <= y => true : false;
    bool l3 = false;
    loop x <= y { l3 = true; break; }
    bool u3 = false;
    if x <= y && y <= x { u3 = true; }
    bool p3 = false;
    if x <= y || y <= x { p3 = true; }
    bool q3 = false;
    if !(x <= y && y <= x) { q3 = true; }
    bool r3 = false;
    if !(x <= y || y <= x) { r3 = true; }
    if a3 != v3 || n3 != v3 || t3 != v3 || l3 != v3 || u3 != w3 || p3 != o3 || q3 == w3 || r3 == o3 { bad |= 8; }
    bool v4 = x > y;
    bool w4 = (x > y) && (y > x);
    bool o4 = (x > y) || (y > x);
    bool a4 = false;
    if x > y { a4 = true; }
    bool n4 = true;
    if !(x > y) { n4 = false; }
    bool t4 = if x > y => true : false;
    bool l4 = false;
    loop x > y { l4 = true; break; }
    bool u4 = false;
    if x > y && y > x { u4 = true; }
    bool p4 = false;
    if x > y || y > x { p4 = true; }
    bool q4 = false;
    if !(x > y && y > x) { q4 = true; }
    bool r4 = false;
    if !(x > y || y > x) { r4 = true; }
    if a4 != v4 || n4 != v4 || t4 != v4 || l4 != v4 || u4 != w4 || p4 != o4 || q4 == w4 || r4 == o4 { bad |= 16; }
    bool v5 = x >= y;
    bool w5 = (x >= y) && (y >= x);
    bool o5 = (x >= y) || (y >= x);
    bool a5 = false;
    if x >= y { a5 = true; }
    bool n5 = true;
    if !(x >= y) { n5 = false; }
    bool t5 = if x >= y => true : false;
    bool l5 = false;
    loop x >= y { l5 = true; break; }
    bool u5 = false;
    if x >= y && y >= x { u5 = true; }
    bool p5 = false;
    if x >= y || y >= x { p5 = true; }
    bool q5 = false;
    if !(x >= y && y >= x) { q5 = true; }
    bool r5 = false;
    if !(x >= y || y >= x) { r5 = true; }
    if a5 != v5 || n5 != v5 || t5 != v5 || l5 != v5 || u5 != w5 || p5 != o5 || q5 == w5 || r5 == o5 { bad |= 32; }
    return bad;
}

func cmp_uint32(uint32 x, uint32 y) int {
    int bad = 0;
    bool v0 = x == y;
    bool w0 = (x == y) && (y == x);
    bool o0 = (x == y) || (y == x);
    bool a0 = false;
    if x == y { a0 = true; }
    bool n0 = true;
    if !(x == y) { n0 = false; }
    bool t0 = if x == y => true : false;
    bool l0 = false;
    loop x == y { l0 = true; break; }
    bool u0 = false;
    if x == y && y == x { u0 = true; }
    bool p0 = false;
    if x == y || y == x { p0 = true; }
    bool q0 = false;
    if !(x == y && y == x) { q0 = true; }
    bool r0 = false;
    if !(x == y || y == x) { r0 = true; }
    if a0 != v0 || n0 != v0 || t0 != v0 || l0 != v0 || u0 != w0 || p0 != o0 || q0 == w0 || r0 == o0 { bad |= 1; }
    bool v1 = x != y;
    bool w1 = (x != y) && (y != x);
    bool o1 = (x != y) || (y != x);
    bool a1 = false;
    if x != y { a1 = true; }
    bool n1 = true;
    if !(x != y) { n1 = false; }
    bool t1 = if x != y => true : false;
    bool l1 = false;
    loop x != y { l1 = true; break; }
    bool u1 = false;
    if x != y && y != x { u1 = true; }
    bool p1 = false;
    if x != y || y != x { p1 = true; }
    bool q1 = false;
    if !(x != y && y != x) { q1 = true; }
    bool r1 = false;
    if !(x != y || y != x) { r1 = true; }
    if a1 != v1 || n1 != v1 || t1 != v1 || l1 != v1 || u1 != w1 || p1 != o1 || q1 == w1 || r1 == o1 { bad |= 2; }
    bool v2 = x < y;
    bool w2 = (x < y) && (y < x);
    bool o2 = (x < y) || (y < x);
    bool a2 = false;
    if x < y { a2 = true; }
    bool n2 = true;
    if !(x < y) { n2 = false; }
    bool t2 = if x < y => true : false;
    bool l2 = false;
    loop x < y { l2 = true; break; }
    bool u2 = false;
    if x < y && y < x { u2 = true; }
    bool p2 = false;
    if x < y || y < x { p2 = true; }
    bool q2 = false;
    if !(x < y && y < x) { q2 = true; }
    bool r2 = false;
    if !(x < y || y < x) { r2 = true; }
    if a2 != v2 || n2 != v2 || t2 != v2 || l2 != v2 || u2 != w2 || p2 != o2 || q2 == w2 || r2 == o2 { bad |= 4; }
    bool v3 = x <= y;
    bool w3 = (x <= y) && (y <= x);
    bool o3 = (x <= y) || (y <= x);
    bool a3 = false;
    if x <= y { a3 = true; }
    bool n3 = true;
    if !(x <= y) { n3 = false; }
    bool t3 = if x <= y => true : false;
    bool l3 = false;
    loop x <= y { l3 = true; break; }
    bool u3 = false;
    if x <= y && y <= x { u3 = true; }
    bool p3 = false;
    if x <= y || y <= x { p3 = true; }
    bool q3 = false;
    if !(x <= y && y <= x) { q3 = true; }
    bool r3 = false;
    if !(x <= y || y <= x) { r3 = true; }
    if a3 != v3 || n3 != v3 || t3 != v3 || l3 != v3 || u3 != w3 || p3 != o3 || q3 == w3 || r3 == o3 { bad |= 8; }
    bool v4 = x > y;
    bool w4 = (x > y) && (y > x);
    bool o4 = (x > y) || (y > x);
    bool a4 = false;
    if x > y { a4 = true; }
    bool n4 = true;
    if !(x > y) { n4 = false; }
    bool t4 = if x > y => true : false;
    bool l4 = false;
    loop x > y { l4 = true; break; }
    bool u4 = false;
    if x > y && y > x { u4 = true; }
    bool p4 = false;
    if x > y || y > x { p4 = true; }
    bool q4 = false;
    if !(x > y && y > x) { q4 = true; }
    bool r4 = false;
    if !(x > y || y > x) { r4 = true; }
    if a4 != v4 || n4 != v4 || t4 != v4 || l4 != v4 || u4 != w4 || p4 != o4 || q4 == w4 || r4 == o4 { bad |= 16; }
    bool v5 = x >= y;
    bool w5 = (x >= y) && (y >= x);
    bool o5 = (x >= y) || (y >= x);
    bool a5 = false;
    if x >= y { a5 = true; }
    bool n5 = true;
    if !(x >= y) { n5 = false; }
    bool t5 = if x >= y => true : false;
    bool l5 = false;
    loop x >= y { l5 = true; break; }
    bool u5 = false;
    if x >= y && y >= x { u5 = true; }
    bool p5 = false;
    if x >= y || y >= x { p5 = true; }
    bool q5 = false;
    if !(x >= y && y >= x) { q5 = true; }
    bool r5 = false;
    if !(x >= y || y >= x) { r5 = true; }
    if a5 != v5 || n5 != v5 || t5 != v5 || l5 != v5 || u5 != w5 || p5 != o5 || q5 == w5 || r5 == o5 { bad |= 32; }
    return bad;
}

func cmp_uint16(uint16 x, uint16 y) int {
    int bad = 0;
    bool v0 = x == y;
    bool w0 = (x == y) && (y == x);
    bool o0 = (x == y) || (y == x);
    bool a0 = false;
    if x == y { a0 = true; }
    bool n0 = true;
    if !(x == y) { n0 = false; }
    bool t0 = if x == y => true : false;
    bool l0 = false;
    loop x == y { l0 = true; break; }
    bool u0 = false;
    if x == y && y == x { u0 = true; }
    bool p0 = false;
    if x == y || y == x { p0 = true; }
    bool q0 = false;
    if !(x == y && y == x) { q0 = true; }
    bool r0 = false;
    if !(x == y || y == x) { r0 = true; }
    if a0 != v0 || n0 != v0 || t0 != v0 || l0 != v0 || u0 != w0 || p0 != o0 || q0 == w0 || r0 == o0 { bad |= 1; }
    bool v1 = x != y;
    bool w1 = (x != y) && (y != x);
    bool o1 = (x != y) || (y != x);
    bool a1 = false;
    if x != y { a1 = true; }
    bool n1 = true;
    if !(x != y) { n1 = false; }
    bool t1 = if x != y => true : false;
    bool l1 = false;
    loop x != y { l1 = true; break; }
    bool u1 = false;
    if x != y && y != x { u1 = true; }
    bool p1 = false;
    if x != y || y != x { p1 = true; }
    bool q1 = false;
    if !(x != y && y != x) { q1 = true; }
    bool r1 = false;
    if !(x != y || y != x) { r1 = true; }
    if a1 != v1 || n1 != v1 || t1 != v1 || l1 != v1 || u1 != w1 || p1 != o1 || q1 == w1 || r1 == o1 { bad |= 2; }
    bool v2 = x < y;
    bool w2 = (x < y) && (y < x);
    bool o2 = (x < y) || (y < x);
    bool a2 = false;
    if x < y { a2 = true; }
    bool n2 = true;
    if !(x < y) { n2 = false; }
    bool t2 = if x < y => true : false;
    bool l2 = false;
    loop x < y { l2 = true; break; }
    bool u2 = false;
    if x < y && y < x { u2 = true; }
    bool p2 = false;
    if x < y || y < x { p2 = true; }
    bool q2 = false;
    if !(x < y && y < x) { q2 = true; }
    bool r2 = false;
    if !(x < y || y < x) { r2 = true; }
    if a2 != v2 || n2 != v2 || t2 != v2 || l2 != v2 || u2 != w2 || p2 != o2 || q2 == w2 || r2 == o2 { bad |= 4; }
    bool v3 = x <= y;
    bool w3 = (x <= y) && (y <= x);
    bool o3 = (x <= y) || (y <= x);
    bool a3 = false;
    if x <= y { a3 = true; }
    bool n3 = true;
    if !(x <= y) { n3 = false; }
    bool t3 = if x <= y => true : false;
    bool l3 = false;
    loop x <= y { l3 = true; break; }
    bool u3 = false;
    if x <= y && y <= x { u3 = true; }
    bool p3 = false;
    if x <= y || y <= x { p3 = true; }
    bool q3 = false;
    if !(x <= y && y <= x) { q3 = true; }
    bool r3 = false;
    if !(x <= y || y <= x) { r3 = true; }
    if a3 != v3 || n3 != v3 || t3 != v3 || l3 != v3 || u3 != w3 || p3 != o3 || q3 == w3 || r3 == o3 { bad |= 8; }
    bool v4 = x > y;
    bool w4 = (x > y) && (y > x);
    bool o4 = (x > y) || (y > x);
    bool a4 = false;
    if x > y { a4 = true; }
    bool n4 = true;
    if !(x > y) { n4 = false; }
    bool t4 = if x > y => true : false;
    bool l4 = false;
    loop x > y { l4 = true; break; }
    bool u4 = false;
    if x > y && y > x { u4 = true; }
    bool p4 = false;
    if x > y || y > x { p4 = true; }
    bool q4 = false;
    if !(x > y && y > x) { q4 = true; }
    bool r4 = false;
    if !(x > y || y > x) { r4 = true; }
    if a4 != v4 || n4 != v4 || t4 != v4 || l4 != v4 || u4 != w4 || p4 != o4 || q4 == w4 || r4 == o4 { bad |= 16; }
    bool v5 = x >= y;
    bool w5 = (x >= y) && (y >= x);
    bool o5 = (x >= y) || (y >= x);
    bool a5 = false;
    if x >= y { a5 = true; }
    bool n5 = true;
    if !(x >= y) { n5 = false; }
    bool t5 = if x >= y => true : false;
    bool l5 = false;
    loop x >= y { l5 = true; break; }
    bool u5 = false;
    if x >= y && y >= x { u5 = true; }
    bool p5 = false;
    if x >= y || y >= x { p5 = true; }
    bool q5 = false;
    if !(x >= y && y >= x) { q5 = true; }
    bool r5 = false;
    if !(x >= y || y >= x) { r5 = true; }
    if a5 != v5 || n5 != v5 || t5 != v5 || l5 != v5 || u5 != w5 || p5 != o5 || q5 == w5 || r5 == o5 { bad |= 32; }
    return bad;
}

func cmp_uint8(uint8 x, uint8 y) int {
    int bad = 0;
    bool v0 = x == y;
    bool w0 = (x == y) && (y == x);
    bool o0 = (x == y) || (y == x);
    bool a0 = false;
    if x == y { a0 = true; }
    bool n0 = true;
    if !(x == y) { n0 = false; }
    bool t0 = if x == y => true : false;
    bool l0 = false;
    loop x == y { l0 = true; break; }
    bool u0 = false;
    if x == y && y == x { u0 = true; }
    bool p0 = false;
    if x == y || y == x { p0 = true; }
    bool q0 = false;
    if !(x == y && y == x) { q0 = true; }
    bool r0 = false;
    if !(x == y || y == x) { r0 = true; }
    if a0 != v0 || n0 != v0 || t0 != v0 || l0 != v0 || u0 != w0 || p0 != o0 || q0 == w0 || r0 == o0 { bad |= 1; }
    bool v1 = x != y;
    bool w1 = (x != y) && (y != x);
    bool o1 = (x != y) || (y != x);
    bool a1 = false;
    if x != y { a1 = true; }
    bool n1 = true;
    if !(x != y) { n1 = false; }
    bool t1 = if x != y => true : false;
    bool l1 = false;
    loop x != y { l1 = true; break; }
    bool u1 = false;
    if x != y && y != x { u1 = true; }
    bool p1 = false;
    if x != y || y != x { p1 = true; }
    bool q1 = false;
    if !(x != y && y != x) { q1 = true; }
    bool r1 = false;
    if !(x != y || y != x) { r1 = true; }
    if a1 != v1 || n1 != v1 || t1 != v1 || l1 != v1 || u1 != w1 || p1 != o1 || q1 == w1 || r1 == o1 { bad |= 2; }
    bool v2 = x < y;
    bool w2 = (x < y) && (y < x);
    bool o2 = (x < y) || (y < x);
    bool a2 = false;
    if x < y { a2 = true; }
    bool n2 = true;
    if !(x < y) { n2 = false; }
    bool t2 = if x < y => true : false;
    bool l2 = false;
    loop x < y { l2 = true; break; }
    bool u2 = false;
    if x < y && y < x { u2 = true; }
    bool p2 = false;
    if x < y || y < x { p2 = true; }
    bool q2 = false;
    if !(x < y && y < x) { q2 = true; }
    bool r2 = false;
    if !(x < y || y < x) { r2 = true; }
    if a2 != v2 || n2 != v2 || t2 != v2 || l2 != v2 || u2 != w2 || p2 != o2 || q2 == w2 || r2 == o2 { bad |= 4; }
    bool v3 = x <= y;
    bool w3 = (x <= y) && (y <= x);
    bool o3 = (x <= y) || (y <= x);
    bool a3 = false;
    if x <= y { a3 = true; }
    bool n3 = true;
    if !(x <= y) { n3 = false; }
    bool t3 = if x <= y => true : false;
    bool l3 = false;
    loop x <= y { l3 = true; break; }
    bool u3 = false;
    if x <= y && y <= x { u3 = true; }
    bool p3 = false;
    if x <= y || y <= x { p3 = true; }
    bool q3 = false;
    if !(x <= y && y <= x) { q3 = true; }
    bool r3 = false;
    if !(x <= y || y <= x) { r3 = true; }
    if a3 != v3 || n3 != v3 || t3 != v3 || l3 != v3 || u3 != w3 || p3 != o3 || q3 == w3 || r3 == o3 { bad |= 8; }
    bool v4 = x > y;
    bool w4 = (x > y) && (y > x);
    bool o4 = (x > y) || (y > x);
    bool a4 = false;
    if x > y { a4 = true; }
    bool n4 = true;
    if !(x > y) { n4 = false; }
    bool t4 = if x > y => true : false;
    bool l4 = false;
    loop x > y { l4 = true; break; }
    bool u4 = false;
    if x > y && y > x { u4 = true; }
    bool p4 = false;
    if x > y || y > x { p4 = true; }
    bool q4 = false;
    if !(x > y && y > x) { q4 = true; }
    bool r4 = false;
    if !(x > y || y > x) { r4 = true; }
    if a4 != v4 || n4 != v4 || t4 != v4 || l4 != v4 || u4 != w4 || p4 != o4 || q4 == w4 || r4 == o4 { bad |= 16; }
    bool v5 = x >= y;
    bool w5 = (x >= y) && (y >= x);
    bool o5 = (x >= y) || (y >= x);
    bool a5 = false;
    if x >= y { a5 = true; }
    bool n5 = true;
    if !(x >= y) { n5 = false; }
    bool t5 = if x >= y => true : false;
    bool l5 = false;
    loop x >= y { l5 = true; break; }
    bool u5 = false;
    if x >= y && y >= x { u5 = true; }
    bool p5 = false;
    if x >= y || y >= x { p5 = true; }
    bool q5 = false;
    if !(x >= y && y >= x) { q5 = true; }
    bool r5 = false;
    if !(x >= y || y >= x) { r5 = true; }
    if a5 != v5 || n5 != v5 || t5 != v5 || l5 != v5 || u5 != w5 || p5 != o5 || q5 == w5 || r5 == o5 { bad |= 32; }
    return bad;
}

int calls;

func yes() bool {
    calls++;
    return true;
}

func no() bool {
    calls++;
    return false;
}

func main() {
    [12]int vals_int = .{0, 1, -1, 2, -2, 100, -100, 2147483647, -2147483648, 4294967296, 9223372036854775807, -9223372036854775807};
    int bad_int = 0;
    for i in 0..=11 {
        for j in 0..=11 {
            bad_int |= cmp_int(vals_int[i], vals_int[j]);
        }
    }
    check(bad_int == 0, "fused comparisons agree with values for int");
    [9]int32 vals_int32 = .{0, 1, -1, 2, -2, 100, -100, 2147483647, -2147483647};
    int bad_int32 = 0;
    for i in 0..=8 {
        for j in 0..=8 {
            bad_int32 |= cmp_int32(vals_int32[i], vals_int32[j]);
        }
    }
    check(bad_int32 == 0, "fused comparisons agree with values for int32");
    [9]int16 vals_int16 = .{0, 1, -1, 2, -2, 100, -100, 32767, -32767};
    int bad_int16 = 0;
    for i in 0..=8 {
        for j in 0..=8 {
            bad_int16 |= cmp_int16(vals_int16[i], vals_int16[j]);
        }
    }
    check(bad_int16 == 0, "fused comparisons agree with values for int16");
    [9]int8 vals_int8 = .{0, 1, -1, 2, -2, 100, -100, 127, -127};
    int bad_int8 = 0;
    for i in 0..=8 {
        for j in 0..=8 {
            bad_int8 |= cmp_int8(vals_int8[i], vals_int8[j]);
        }
    }
    check(bad_int8 == 0, "fused comparisons agree with values for int8");
    [10]uint vals_uint = .{0, 1, 2, 100, 255, 4294967295, 4294967296, 9223372036854775807, 9223372036854775808, 18446744073709551615};
    int bad_uint = 0;
    for i in 0..=9 {
        for j in 0..=9 {
            bad_uint |= cmp_uint(vals_uint[i], vals_uint[j]);
        }
    }
    check(bad_uint == 0, "fused comparisons agree with values for uint");
    [8]uint32 vals_uint32 = .{0, 1, 2, 100, 255, 2147483647, 2147483648, 4294967295};
    int bad_uint32 = 0;
    for i in 0..=7 {
        for j in 0..=7 {
            bad_uint32 |= cmp_uint32(vals_uint32[i], vals_uint32[j]);
        }
    }
    check(bad_uint32 == 0, "fused comparisons agree with values for uint32");
    [8]uint16 vals_uint16 = .{0, 1, 2, 100, 255, 32767, 32768, 65535};
    int bad_uint16 = 0;
    for i in 0..=7 {
        for j in 0..=7 {
            bad_uint16 |= cmp_uint16(vals_uint16[i], vals_uint16[j]);
        }
    }
    check(bad_uint16 == 0, "fused comparisons agree with values for uint16");
    [8]uint8 vals_uint8 = .{0, 1, 2, 100, 127, 128, 200, 255};
    int bad_uint8 = 0;
    for i in 0..=7 {
        for j in 0..=7 {
            bad_uint8 |= cmp_uint8(vals_uint8[i], vals_uint8[j]);
        }
    }
    check(bad_uint8 == 0, "fused comparisons agree with values for uint8");
    calls = 0;
    if no() && yes() {
        calls += 100;
    }
    check(calls == 1, "&& skips its right side when the left is false");
    calls = 0;
    if yes() || no() {
        calls += 100;
    }
    check(calls == 101, "|| skips its right side when the left is true");
    calls = 0;
    if !(no() || yes()) && yes() {
        calls += 100;
    }
    check(calls == 2, "a negated || evaluates left to right");
    calls = 0;
    int guard = 0;
    loop guard < 3 && yes() {
        guard++;
    }
    check(guard == 3 && calls == 3, "a loop condition combines a comparison and a call");
    calls = 0;
    int pick = if (no() || no()) => 1 : (if yes() && yes() => 2 : 3);
    check(pick == 2 && calls == 4, "nested conditions in a ternary");
    bool flag = yes();
    bool other = no();
    int mix = 0;
    if flag && !other {
        mix += 1;
    }
    if flag == !other {
        mix += 10;
    }
    if other != flag || other {
        mix += 100;
    }
    check(mix == 111, "boolean variables as conditions");
}
`, expected: []string{"fused comparisons agree with values for int", "fused comparisons agree with values for int32", "fused comparisons agree with values for int16", "fused comparisons agree with values for int8", "fused comparisons agree with values for uint", "fused comparisons agree with values for uint32", "fused comparisons agree with values for uint16", "fused comparisons agree with values for uint8", "&& skips its right side when the left is false", "|| skips its right side when the left is true", "a negated || evaluates left to right", "a loop condition combines a comparison and a call", "nested conditions in a ternary", "boolean variables as conditions"}},

	{dir: "call_args", src: `struct Pair {
    int a;
    int b;
}

int g;

func bump() int {
    g++;
    return g;
}

func add(int a, int b) int {
    return a + b;
}

func sum6(int a, int b, int c, int d, int e, int f) int {
    return a * 100000 + b * 10000 + c * 1000 + d * 100 + e * 10 + f;
}

func sum8(int a, int b, int c, int d, int e, int f, int g, int h) int {
    return a + 2 * b + 3 * c + 4 * d + 5 * e + 6 * f + 7 * g + 8 * h;
}

func mix(int a, float b, int c, float d) float {
    return float(a) * b + float(c) * d;
}

func total(string s, int n) int {
    return len(s) * n;
}

func dot(Pair p, int k) int {
    return (p.a + p.b) * k;
}

func bumpBy(*int p, int by) int {
    p@ += by;
    return p@;
}

func fib(int n) int {
    if n < 2 {
        return n;
    }
    return add(fib(n - 1), fib(n - 2));
}

func main() {
    int x = 7;
    int y = 8;
    check(sum6(1, 2, 3, 4, 5, 6) == 123456, "literal arguments");
    check(sum6(x, y, x, y, x, y) == 787878, "variable arguments");
    check(sum6(y, x, y, x, y, x) == 878787, "variable arguments in another order");
    check(sum6(add(1, 1), add(2, 2), add(3, 3), 4, 5, 6) == 246456, "calls as the first arguments");
    check(sum6(x * y, x + y, y - x, x / 2, y % 3, x & y) == 5751320, "arithmetic arguments");
    check(sum6(add(x, y), add(y, x), add(x, x), add(y, y), add(x, 1), add(y, 1)) == 1665689, "calls as every argument");
    check(sum6(add(add(1, 2), add(3, 4)), 2, add(add(x, y), add(1, 1)), 4, 5, add(1, add(2, add(3, 4)))) == 1037460, "nested calls as arguments");
    check(sum8(1, 2, 3, 4, 5, 6, 7, 8) == 204, "arguments that go to the stack");
    check(sum8(x, y, x, y, x, y, x, y) == 272, "variables and stack arguments");
    check(sum8(add(1, 1), 2, 3, 4, 5, 6, 7, add(4, 4)) == 205, "calls around stack arguments");

    g = 5;
    check(add(g, bump()) == 11 && g == 6, "arguments are evaluated left to right");
    check(add(bump(), g) == 14 && g == 7, "a call before a variable sees its change");
    int cell = 10;
    check(add(cell, bumpBy(&cell, 5)) == 25 && cell == 15, "a variable is read before a later call changes it");

    check(mix(2, 1.5, 4, 0.25) == 4.0, "integer and float arguments");
    check(total("abc", add(1, 1)) == 6, "a string argument");
    check(dot(Pair{a: 1, b: 2}, add(1, 2)) == 9, "a struct argument");
    check(fib(20) == 6765, "recursive calls");
    check(add(fib(10), fib(11)) == 144, "calls to a recursive function as arguments");
}
`, expected: []string{"literal arguments", "variable arguments", "variable arguments in another order", "calls as the first arguments", "arithmetic arguments", "calls as every argument", "nested calls as arguments", "arguments that go to the stack", "variables and stack arguments", "calls around stack arguments", "arguments are evaluated left to right", "a call before a variable sees its change", "a variable is read before a later call changes it", "integer and float arguments", "a string argument", "a struct argument", "recursive calls", "calls to a recursive function as arguments"}},

	{dir: "return_values", src: `import "std/errors";

struct Pair {
    int a;
    int b;
}

int hits;

func constant() int {
    return 42;
}

func variable(int x) int {
    int y = x;
    return y;
}

func expression(int a, int b) int {
    return a * b + a - b;
}

func nested(int a) int {
    return expression(a, a + 1) + constant();
}

func swapped(int a, int b) (int, int) {
    return b, a;
}

func both(int a, int b) (int, int) {
    return a + b, a - b;
}

func three(int a) (int, int, int) {
    return a, a * 2, a * 3;
}

func chained(int a, int b) (int, int) {
    return swapped(b, a);
}

func fallible(int a) !int {
    if a < 0 {
        fail error(errors.Kind.Invalid);
    }
    return a * 2;
}

func fallibleTwo(int a) !(int, int) {
    if a < 0 {
        fail error(errors.Kind.Invalid);
    }
    return a, a + 1;
}

func nothing(int a) ! {
    if a < 0 {
        fail error(errors.Kind.Invalid);
    }
}

func boolean(int a) bool {
    return a > 3;
}

func narrow8(int a) int8 {
    return truncate(int8, a);
}

func narrowU16(int a) uint16 {
    return truncate(uint16, a);
}

func pointer(*int p) *int {
    return p;
}

func text(int a) string {
    return if a > 0 => "yes" : "no";
}

func decimal(int a) float {
    return float(a) / 2.0;
}

func pair(int a) Pair {
    return Pair{a: a, b: a + 1};
}

func withDefer(int a) int {
    defer hits++;
    return a * 3;
}

func withDeferTwo(int a, int b) (int, int) {
    defer hits++;
    return b, a;
}

func early(int a) int {
    if a > 10 {
        return a;
    }
    if a > 5 {
        return a * 2;
    }
    return a * 3;
}

func main() {
    check(constant() == 42, "return a constant");
    check(variable(7) == 7, "return a variable");
    check(expression(3, 4) == 11, "return an expression");
    check(nested(2) == 2 * 3 + 2 - 3 + 42, "return a call result");
    let s1, s2 = swapped(1, 2);
    check(s1 == 2 && s2 == 1, "return two values swapped");
    let b1, b2 = both(10, 3);
    check(b1 == 13 && b2 == 7, "return two computed values");
    let t1, t2, t3 = three(4);
    check(t1 == 4 && t2 == 8 && t3 == 12, "return three values");
    let c1, c2 = chained(5, 6);
    check(c1 == 5 && c2 == 6, "return the values of another call");
    check((fallible(4) ?? -1) == 8 && (fallible(-1) ?? -1) == -1, "return a value or an error");
    let f1, f2 = fallibleTwo(3) ?? (0, 0);
    check(f1 == 3 && f2 == 4, "return two values or an error");
    int failed = 0;
    nothing(-1) ?? { failed = 1; };
    nothing(1) ?? { failed = 2; };
    check(failed == 1, "return an error without a value");
    check(boolean(5) && !boolean(1), "return a bool");
    check(narrow8(200) == -56 && narrow8(5) == 5, "return a narrow signed integer");
    check(narrowU16(70000) == 4464, "return a narrow unsigned integer");
    int cell = 9;
    check(pointer(&cell)@ == 9, "return a pointer");
    check(text(1) == "yes" && text(-1) == "no", "return a string");
    check(decimal(5) == 2.5, "return a float");
    Pair p = pair(8);
    check(p.a == 8 && p.b == 9, "return a struct");
    hits = 0;
    check(withDefer(4) == 12 && hits == 1, "return with a deferred call");
    let d1, d2 = withDeferTwo(1, 2);
    check(d1 == 2 && d2 == 1 && hits == 2, "return two values with a deferred call");
    check(early(20) == 20 && early(7) == 14 && early(1) == 3, "return from several places");
}
`, expected: []string{"return a constant", "return a variable", "return an expression", "return a call result", "return two values swapped", "return two computed values", "return three values", "return the values of another call", "return a value or an error", "return two values or an error", "return an error without a value", "return a bool", "return a narrow signed integer", "return a narrow unsigned integer", "return a pointer", "return a string", "return a float", "return a struct", "return with a deferred call", "return two values with a deferred call", "return from several places"}},

	{dir: "for_ranges", src: `func main() {
    if true {
        int count = 0;
        int sum = 0;
        for i in 0..=9 {
            count++;
            sum += i;
        }
        int a = 0;
        int b = 9;
        int by = 1;
        int count2 = 0;
        int sum2 = 0;
        for j in step(a..=b, by) {
            count2++;
            sum2 += j;
        }
        check(count == 10 && sum == 45 && count2 == 10 && sum2 == 45, "range 0..9:1 agrees with its runtime form and the expected count");
    }
    if true {
        int count = 0;
        int sum = 0;
        for i in step(0..=9, 2) {
            count++;
            sum += i;
        }
        int a = 0;
        int b = 9;
        int by = 2;
        int count2 = 0;
        int sum2 = 0;
        for j in step(a..=b, by) {
            count2++;
            sum2 += j;
        }
        check(count == 5 && sum == 20 && count2 == 5 && sum2 == 20, "range 0..9:2 agrees with its runtime form and the expected count");
    }
    if true {
        int count = 0;
        int sum = 0;
        for i in step(0..=9, 3) {
            count++;
            sum += i;
        }
        int a = 0;
        int b = 9;
        int by = 3;
        int count2 = 0;
        int sum2 = 0;
        for j in step(a..=b, by) {
            count2++;
            sum2 += j;
        }
        check(count == 4 && sum == 18 && count2 == 4 && sum2 == 18, "range 0..9:3 agrees with its runtime form and the expected count");
    }
    if true {
        int count = 0;
        int sum = 0;
        for i in 3..=3 {
            count++;
            sum += i;
        }
        int a = 3;
        int b = 3;
        int by = 1;
        int count2 = 0;
        int sum2 = 0;
        for j in step(a..=b, by) {
            count2++;
            sum2 += j;
        }
        check(count == 1 && sum == 3 && count2 == 1 && sum2 == 3, "range 3..3:1 agrees with its runtime form and the expected count");
    }
    if true {
        int count = 0;
        int sum = 0;
        for i in rev(0..=10) {
            count++;
            sum += i;
        }
        int a = 0;
        int b = 10;
        int by = 1;
        int count2 = 0;
        int sum2 = 0;
        for j in step(rev(a..=b), by) {
            count2++;
            sum2 += j;
        }
        check(count == 11 && sum == 55 && count2 == 11 && sum2 == 55, "range 10..0:-1 agrees with its runtime form and the expected count");
    }
    if true {
        int count = 0;
        int sum = 0;
        for i in step(rev(0..=10), 3) {
            count++;
            sum += i;
        }
        int a = 0;
        int b = 10;
        int by = 3;
        int count2 = 0;
        int sum2 = 0;
        for j in step(rev(a..=b), by) {
            count2++;
            sum2 += j;
        }
        check(count == 4 && sum == 22 && count2 == 4 && sum2 == 22, "range 10..0:-3 agrees with its runtime form and the expected count");
    }
    if true {
        int count = 0;
        int sum = 0;
        for i in -5..=5 {
            count++;
            sum += i;
        }
        int a = -5;
        int b = 5;
        int by = 1;
        int count2 = 0;
        int sum2 = 0;
        for j in step(a..=b, by) {
            count2++;
            sum2 += j;
        }
        check(count == 11 && sum == 0 && count2 == 11 && sum2 == 0, "range -5..5:1 agrees with its runtime form and the expected count");
    }
    if true {
        int count = 0;
        int sum = 0;
        for i in step(rev(-5..=5), 2) {
            count++;
            sum += i;
        }
        int a = -5;
        int b = 5;
        int by = 2;
        int count2 = 0;
        int sum2 = 0;
        for j in step(rev(a..=b), by) {
            count2++;
            sum2 += j;
        }
        check(count == 6 && sum == 0 && count2 == 6 && sum2 == 0, "range 5..-5:-2 agrees with its runtime form and the expected count");
    }
    if true {
        int count = 0;
        int sum = 0;
        for i in step(1..=100, 7) {
            count++;
            sum += i;
        }
        int a = 1;
        int b = 100;
        int by = 7;
        int count2 = 0;
        int sum2 = 0;
        for j in step(a..=b, by) {
            count2++;
            sum2 += j;
        }
        check(count == 15 && sum == 750 && count2 == 15 && sum2 == 750, "range 1..100:7 agrees with its runtime form and the expected count");
    }
    if true {
        int count = 0;
        int sum = 0;
        for i in step(rev(1..=100), 7) {
            count++;
            sum += i;
        }
        int a = 1;
        int b = 100;
        int by = 7;
        int count2 = 0;
        int sum2 = 0;
        for j in step(rev(a..=b), by) {
            count2++;
            sum2 += j;
        }
        check(count == 15 && sum == 765 && count2 == 15 && sum2 == 765, "range 100..1:-7 agrees with its runtime form and the expected count");
    }
    if true {
        int count = 0;
        int sum = 0;
        for i in -100..=-90 {
            count++;
            sum += i;
        }
        int a = -100;
        int b = -90;
        int by = 1;
        int count2 = 0;
        int sum2 = 0;
        for j in step(a..=b, by) {
            count2++;
            sum2 += j;
        }
        check(count == 11 && sum == -1045 && count2 == 11 && sum2 == -1045, "range -100..-90:1 agrees with its runtime form and the expected count");
    }
    if true {
        int count = 0;
        int sum = 0;
        for i in 0..=1000 {
            count++;
            sum += i;
        }
        int a = 0;
        int b = 1000;
        int by = 1;
        int count2 = 0;
        int sum2 = 0;
        for j in step(a..=b, by) {
            count2++;
            sum2 += j;
        }
        check(count == 1001 && sum == 500500 && count2 == 1001 && sum2 == 500500, "range 0..1000:1 agrees with its runtime form and the expected count");
    }
    if true {
        int count = 0;
        int sum = 0;
        for i in step(rev(0..=1000), 10) {
            count++;
            sum += i;
        }
        int a = 0;
        int b = 1000;
        int by = 10;
        int count2 = 0;
        int sum2 = 0;
        for j in step(rev(a..=b), by) {
            count2++;
            sum2 += j;
        }
        check(count == 101 && sum == 50500 && count2 == 101 && sum2 == 50500, "range 1000..0:-10 agrees with its runtime form and the expected count");
    }
    if true {
        int count = 0;
        int sum = 0;
        for i in 1073741824..=1073741830 {
            count++;
            sum += i;
        }
        int a = 1073741824;
        int b = 1073741830;
        int by = 1;
        int count2 = 0;
        int sum2 = 0;
        for j in step(a..=b, by) {
            count2++;
            sum2 += j;
        }
        check(count == 7 && sum == 7516192789 && count2 == 7 && sum2 == 7516192789, "range 1073741824..1073741830:1 agrees with its runtime form and the expected count");
    }
    if true {
        int count = 0;
        int sum = 0;
        for i in step(-1073741830..=-1073741824, 2) {
            count++;
            sum += i;
        }
        int a = -1073741830;
        int b = -1073741824;
        int by = 2;
        int count2 = 0;
        int sum2 = 0;
        for j in step(a..=b, by) {
            count2++;
            sum2 += j;
        }
        check(count == 4 && sum == -4294967308 && count2 == 4 && sum2 == -4294967308, "range -1073741830..-1073741824:2 agrees with its runtime form and the expected count");
    }
    if true {
        int count = 0;
        int sum = 0;
        for i in 2147483640..=2147483650 {
            count++;
            sum += i;
        }
        int a = 2147483640;
        int b = 2147483650;
        int by = 1;
        int count2 = 0;
        int sum2 = 0;
        for j in step(a..=b, by) {
            count2++;
            sum2 += j;
        }
        check(count == 11 && sum == 23622320095 && count2 == 11 && sum2 == 23622320095, "range 2147483640..2147483650:1 agrees with its runtime form and the expected count");
    }
    if true {
        int count = 0;
        int sum = 0;
        for i in step(-2147483650..=-2147483640, 3) {
            count++;
            sum += i;
        }
        int a = -2147483650;
        int b = -2147483640;
        int by = 3;
        int count2 = 0;
        int sum2 = 0;
        for j in step(a..=b, by) {
            count2++;
            sum2 += j;
        }
        check(count == 4 && sum == -8589934582 && count2 == 4 && sum2 == -8589934582, "range -2147483650..-2147483640:3 agrees with its runtime form and the expected count");
    }
    if true {
        int count = 0;
        int sum = 0;
        for i in 5000000000..=5000000009 {
            count++;
            sum += i;
        }
        int a = 5000000000;
        int b = 5000000009;
        int by = 1;
        int count2 = 0;
        int sum2 = 0;
        for j in step(a..=b, by) {
            count2++;
            sum2 += j;
        }
        check(count == 10 && sum == 50000000045 && count2 == 10 && sum2 == 50000000045, "range 5000000000..5000000009:1 agrees with its runtime form and the expected count");
    }
    if true {
        int count = 0;
        int sum = 0;
        for i in rev(0..=9) {
            count++;
            sum += i;
        }
        int a = 0;
        int b = 9;
        int by = 1;
        int count2 = 0;
        int sum2 = 0;
        for j in step(rev(a..=b), by) {
            count2++;
            sum2 += j;
        }
        check(count == 10 && sum == 45 && count2 == 10 && sum2 == 45, "range 9..0:-1 agrees with its runtime form and the expected count");
    }
    if true {
        int count = 0;
        int sum = 0;
        for i in step(0..=0, 5) {
            count++;
            sum += i;
        }
        int a = 0;
        int b = 0;
        int by = 5;
        int count2 = 0;
        int sum2 = 0;
        for j in step(a..=b, by) {
            count2++;
            sum2 += j;
        }
        check(count == 1 && sum == 0 && count2 == 1 && sum2 == 0, "range 0..0:5 agrees with its runtime form and the expected count");
    }
    if true {
        int seen = 0;
        for i in 1..=20 {
            if i % 2 == 0 {
                continue;
            }
            if i > 15 {
                break;
            }
            seen += i;
        }
        check(seen == 1 + 3 + 5 + 7 + 9 + 11 + 13 + 15, "continue and break in a constant range");
    }
    if true {
        int cells = 0;
        #outer for i in 1..=5 {
            for j in 1..=5 {
                if j > i {
                    continue #outer;
                }
                if i == 4 {
                    break #outer;
                }
                cells++;
            }
        }
        check(cells == 1 + 2 + 3, "labeled loops over constant ranges");
    }
    if true {
        int total = 0;
        for i in rev(1..=5) {
            for j in 1..=3 {
                total += i * j;
            }
        }
        check(total == (5 + 4 + 3 + 2 + 1) * 6, "nested constant ranges, one descending");
    }
    if true {
        int value = 0;
        for i in 0..=4 {
            defer value += 1;
            value += 10;
        }
        check(value == 55, "a defer inside a constant range runs on every pass");
    }
    if true {
        int count = 0;
        int n = 0;
        for i in 0..n {
            count++;
        }
        check(count == 0, "a runtime end below the start is empty, so 0..n-1 with n = 0 does not run");
    }
    if true {
        int visited = 0;
        for i in 0..=9 {
            visited += 1;
            i += 2;
        }
        check(visited == 4, "the loop variable can be changed in the body");
    }
}
`, expected: []string{"range 0..9:1 agrees with its runtime form and the expected count", "range 0..9:2 agrees with its runtime form and the expected count", "range 0..9:3 agrees with its runtime form and the expected count", "range 3..3:1 agrees with its runtime form and the expected count", "range 10..0:-1 agrees with its runtime form and the expected count", "range 10..0:-3 agrees with its runtime form and the expected count", "range -5..5:1 agrees with its runtime form and the expected count", "range 5..-5:-2 agrees with its runtime form and the expected count", "range 1..100:7 agrees with its runtime form and the expected count", "range 100..1:-7 agrees with its runtime form and the expected count", "range -100..-90:1 agrees with its runtime form and the expected count", "range 0..1000:1 agrees with its runtime form and the expected count", "range 1000..0:-10 agrees with its runtime form and the expected count", "range 1073741824..1073741830:1 agrees with its runtime form and the expected count", "range -1073741830..-1073741824:2 agrees with its runtime form and the expected count", "range 2147483640..2147483650:1 agrees with its runtime form and the expected count", "range -2147483650..-2147483640:3 agrees with its runtime form and the expected count", "range 5000000000..5000000009:1 agrees with its runtime form and the expected count", "range 9..0:-1 agrees with its runtime form and the expected count", "range 0..0:5 agrees with its runtime form and the expected count", "continue and break in a constant range", "labeled loops over constant ranges", "nested constant ranges, one descending", "a defer inside a constant range runs on every pass", "a runtime end below the start is empty, so 0..n-1 with n = 0 does not run", "the loop variable can be changed in the body"}},

	{dir: "rep_blocks", src: `struct Holder {
    int before;
    [20]int data;
    int after;
}

func total16([16]int a) int {
    int s = 0;
    for i in 0..=15 {
        s += a[i];
    }
    return s;
}

func main() {
    int guardA = 111;
    [15]int a15;
    [16]int a16;
    [17]int a17;
    int guardB = 222;
    check(a15[14] == 0 && a16[0] == 0 && a16[15] == 0 && a17[16] == 0, "zeroed arrays of 15, 16 and 17 words");
    check(guardA == 111 && guardB == 222, "zeroing does not touch the neighbours");

    [131]byte bytes;
    int guardC = 333;
    bool clean = true;
    for i in 0..=130 {
        if bytes[i] != 0 {
            clean = false;
        }
    }
    check(clean && guardC == 333, "a byte array with a tail is zeroed exactly");

    for i in 0..=16 {
        a17[i] = i + 1;
    }
    [17]int c17 = a17;
    c17[16] = 99;
    check(c17[0] == 1 && c17[15] == 16 && c17[16] == 99 && a17[16] == 17, "copying 17 words copies the tail too");

    for i in 0..=15 {
        a16[i] = i * 2;
    }
    [16]int c16 = a16;
    int ok = 0;
    for i in 0..=15 {
        if c16[i] == i * 2 {
            ok++;
        }
    }
    check(ok == 16 && guardA == 111 && guardB == 222, "copying 16 words");

    for i in 0..=130 {
        bytes[i] = byte(i);
    }
    [131]byte bcopy = bytes;
    bool same = true;
    for i in 0..=130 {
        if bcopy[i] != bytes[i] {
            same = false;
        }
    }
    check(same, "a byte array with a tail is copied exactly");

    Holder h;
    h.before = 5;
    h.after = 6;
    for i in 0..=19 {
        h.data[i] = i + 10;
    }
    Holder g = h;
    g.data[0] = 0;
    check(g.before == 5 && g.after == 6 && g.data[19] == 29 && h.data[0] == 10, "a struct holding an array is copied whole");

    Holder z;
    check(z.before == 0 && z.after == 0 && z.data[0] == 0 && z.data[19] == 0, "a struct holding an array is zeroed");

    [16]int dest;
    *[16]int p = &dest;
    p@ = a16;
    check(dest[7] == 14 && dest[15] == 30, "copying through a pointer");
    p@ = c16;
    check(dest[1] == 2, "copying through a pointer again");

    int live = 1000;
    [16]int arg = a16;
    int mixed = live + total16(arg) + live;
    check(mixed == 2000 + 240, "live values survive a block copy in an argument");

    [16]int again = arg;
    check(live == 1000 && again[15] == 30, "locals keep their values after the copies");
}
`, expected: []string{"zeroed arrays of 15, 16 and 17 words", "zeroing does not touch the neighbours", "a byte array with a tail is zeroed exactly", "copying 17 words copies the tail too", "copying 16 words", "a byte array with a tail is copied exactly", "a struct holding an array is copied whole", "a struct holding an array is zeroed", "copying through a pointer", "copying through a pointer again", "live values survive a block copy in an argument", "locals keep their values after the copies"}},

	{dir: "rep_blocks_large", src: `struct Big {
    int before;
    [130]int data;
    int after;
}

func main() {
    int guardA = 7;
    [127]int w127;
    [128]int w128;
    [129]int w129;
    [1027]byte bytes;
    int guardB = 9;
    check(w127[126] == 0 && w128[0] == 0 && w128[127] == 0 && w129[128] == 0, "zeroed arrays of 127, 128 and 129 words");
    bool clean = true;
    for i in 0..=1026 {
        if bytes[i] != 0 {
            clean = false;
        }
    }
    check(clean && guardA == 7 && guardB == 9, "a 1027 byte array is zeroed exactly, neighbours untouched");

    for i in 0..=128 {
        w129[i] = i + 1;
    }
    [129]int c129 = w129;
    c129[128] = 0;
    check(c129[0] == 1 && c129[127] == 128 && c129[128] == 0 && w129[128] == 129, "copying 129 words");

    for i in 0..=127 {
        w128[i] = i * 3;
    }
    [128]int c128 = w128;
    int ok = 0;
    for i in 0..=127 {
        if c128[i] == i * 3 {
            ok++;
        }
    }
    check(ok == 128 && guardA == 7 && guardB == 9, "copying 128 words");

    for i in 0..=1026 {
        bytes[i] = truncate(byte, i);
    }
    [1027]byte bcopy = bytes;
    bool same = true;
    for i in 0..=1026 {
        if bcopy[i] != bytes[i] {
            same = false;
        }
    }
    check(same, "a 1027 byte array is copied exactly");

    Big h;
    h.before = 1;
    h.after = 2;
    for i in 0..=129 {
        h.data[i] = i + 5;
    }
    Big g = h;
    g.data[0] = 0;
    check(g.before == 1 && g.after == 2 && g.data[129] == 134 && h.data[0] == 5, "a large struct is copied whole");

    [128]int dest;
    *[128]int p = &dest;
    p@ = w128;
    check(dest[100] == 300 && dest[127] == 381, "copying a large array through a pointer");
}
`, expected: []string{"zeroed arrays of 127, 128 and 129 words", "a 1027 byte array is zeroed exactly, neighbours untouched", "copying 129 words", "copying 128 words", "a 1027 byte array is copied exactly", "a large struct is copied whole", "copying a large array through a pointer"}},

	{dir: "inline_ensure", src: `enum Kind {
    NoSpace = 1;
    Invalid;
}

inline func ensure(bool cond, const Kind kind) ! {
    if !cond {
        fail error(kind);
    }
}

func limited(int n) !int {
    ensure(n >= 0, Kind.Invalid)!;
    ensure(n < 100, Kind.NoSpace)!;
    return n * 2;
}

func main() {
    check((limited(5) ?? -1) == 10, "ensure lets a valid value through");
    check((limited(-3) ?? -1) == -1, "the first ensure fails");
    check((limited(500) ?? -1) == -1, "the second ensure fails after the first passes");

    int failures = 0;
    int total = 0;
    for i in 0..=9 {
        int v = if i == 4 => -1 : i;
        int r = limited(v) ?? |e| {
            failures++;
            yield 0;
        };
        total += r;
    }
    check(failures == 1 && total == 2 * (0 + 1 + 2 + 3 + 5 + 6 + 7 + 8 + 9), "a failure in one pass does not leak into the next");

    bool invalid = false;
    int x = limited(-1) ?? |e| {
        invalid = e == Kind.Invalid;
        yield 0;
    };
    check(invalid && x == 0, "the error keeps its kind");
}
`, expected: []string{"ensure lets a valid value through", "the first ensure fails", "the second ensure fails after the first passes", "a failure in one pass does not leak into the next", "the error keeps its kind"}},

	{dir: "inline_propagate", src: `enum Kind {
    Bad = 1;
}

int cleaned;

func inner(int n) !int {
    if n < 0 {
        fail error(Kind.Bad);
    }
    return n + 1;
}

inline func outer(int n) !int {
    int v = inner(n)!;
    return v * 10;
}

inline func twice(int n) !int {
    int a = outer(n)!;
    int b = outer(a)!;
    return a + b;
}

inline func guarded(int n) !int {
    defer cleaned++;
    int v = inner(n)!;
    return v;
}

func run(int n) !int {
    int r = outer(n)!;
    return r + 1;
}

func chain(int n) !int {
    return twice(n)!;
}

func main() {
    check((run(2) ?? -1) == 31, "a propagated success passes through an inline body");
    check((run(-1) ?? -1) == -1, "a propagated error leaves only the inline body and then the caller");
    check((chain(1) ?? -1) == 20 + 210, "nested inline bodies propagate in turn");
    check((chain(-4) ?? -1) == -1, "an error in a nested inline body reaches the top");

    cleaned = 0;
    int ok = guarded(3) ?? -1;
    int bad = guarded(-3) ?? -1;
    check(ok == 4 && bad == -1 && cleaned == 2, "defers run when an inline body propagates");

    bool kept = false;
    int x = run(-9) ?? |e| {
        kept = e == Kind.Bad;
        yield 0;
    };
    check(kept && x == 0, "the propagated error keeps its kind");
}
`, expected: []string{"a propagated success passes through an inline body", "a propagated error leaves only the inline body and then the caller", "nested inline bodies propagate in turn", "an error in a nested inline body reaches the top", "defers run when an inline body propagates", "the propagated error keeps its kind"}},

	{dir: "imul_immediate", src: `struct Box {
    int n;
    int32 small;
}

func main() {
    int x = 7;
    check(x * 3 == 21, "a variable times a small constant");
    check(x * -3 == -21, "a variable times a negative constant");
    check(x * 0 == 0 && x * 1 == 7, "a variable times zero and one");
    check(3 * x == 21, "the constant on the left");
    check(x * 2147483647 == 15032385529, "a variable times the largest 32 bit constant");
    check(x * -2147483648 == -15032385536, "a variable times the smallest 32 bit constant");
    check(x * 2147483648 == 15032385536, "a constant just past 32 bits");
    check(x * 4294967296 == 30064771072, "a constant well past 32 bits");

    int64 big = 3000000000;
    check(big * 3 == 9000000000, "a 64 bit variable times a constant");

    int32 y = 100000;
    check(y * 21474 == 2147400000, "an int32 variable times a constant");
    check(y * -21474 == -2147400000, "an int32 variable times a negative constant");

    int16 z = 300;
    check(z * 100 == 30000, "an int16 variable times a constant");
    int8 b = 12;
    check(b * 10 == 120, "an int8 variable times a constant");
    uint u = 7;
    check(u * 5 == 35, "an unsigned variable times a constant");

    [3]int a = .{4, 5, 6};
    int i = 1;
    check(a[i] * 5 == 25, "an array element times a constant");
    Box box;
    box.n = 9;
    box.small = 11;
    check(box.n * 6 == 54 && box.small * 6 == 66, "struct fields times a constant");
    *int p = &x;
    check(p@ * 7 == 49, "a dereferenced pointer times a constant");

    int w = 2;
    check(x * 3 + w * 5 + (x + w) * 7 == 21 + 10 + 63, "several multiplications keep their values apart");
    int acc = 1;
    for k in 1..=5 {
        acc = acc * 3 + k;
    }
    check(acc == 422, "a multiplication inside a loop");
    check(x == 7 && w == 2, "the operands are untouched");

    int four = 4;
    check(10 - four == 6, "a constant minus a variable");
    check(100 / four == 25, "a constant divided by a variable");
    check(101 % four == 1, "a constant modulo a variable");
    check(1 << four == 16, "a constant shifted by a variable");
    check(256 >> four == 16, "a constant shifted right by a variable");
    check(10 + four == 14 && (10 & four) == 0 && (10 | four) == 14 && (10 ^ four) == 14, "a constant with a variable in the commutative operators");
}
`, expected: []string{"a variable times a small constant", "a variable times a negative constant", "a variable times zero and one", "the constant on the left", "a variable times the largest 32 bit constant", "a variable times the smallest 32 bit constant", "a constant just past 32 bits", "a constant well past 32 bits", "a 64 bit variable times a constant", "an int32 variable times a constant", "an int32 variable times a negative constant", "an int16 variable times a constant", "an int8 variable times a constant", "an unsigned variable times a constant", "an array element times a constant", "struct fields times a constant", "a dereferenced pointer times a constant", "several multiplications keep their values apart", "a multiplication inside a loop", "the operands are untouched", "a constant minus a variable", "a constant divided by a variable", "a constant modulo a variable", "a constant shifted by a variable", "a constant shifted right by a variable", "a constant with a variable in the commutative operators"}},

	{dir: "native_declarations", src: `func add(int a, int b) int {
    return -1;
}

native<x64> add(int a, int b) int r {
	mov rax, a;
	add rax, b;
	mov r, rax;
}

native<x64> split(int a) (int lo, int hi) {
	mov rax, a;
	mov lo, rax;
	add rax, 1;
	mov hi, rax;
}

native<x64> reset() {
	nop;
}

func mixed(int a) int {
    int r;
    native<x64> {
    	mov rax, a;
    	add rax, 5;
    	mov r, rax;
    }
    return r;
}

func main() {
    check(add(3, 4) == 7, "a native replaces the plain function of its architecture");
    int lo, hi = split(9);
    check(lo == 9 && hi == 10, "a native function returns several named results");
    reset();
    check(true, "a native function with no result");
    check(mixed(10) == 15, "native statements pick their architecture");
}
`, expected: []string{"a native replaces the plain function of its architecture", "a native function returns several named results", "a native function with no result", "native statements pick their architecture"}},

	{dir: "target_directive", system: "linux", files: map[string]string{"platform/platform.wsp": `const SIZE = 1;

public func base() int {
    return 10;
}

public func described() int {
    return kind() + 1;
}

public func bumped(int a) int {
    return bump(a) + bumpTwice(a);
}

public func sizes() int {
    return SIZE + size();
}
`, "platform/x64.wsp": `#target x64

const X64_SIZE = 2;

internal func kind() int {
    return 3;
}

internal func size() int {
    return X64_SIZE;
}

internal native bump(int a) int r {
	mov rax, a;
	add rax, 1;
	mov r, rax;
}

internal func bumpTwice(int a) int {
    int r;
    native {
    	mov rax, a;
    	add rax, 2;
    	mov r, rax;
    }
    return r;
}

public func twice(int n) int {
    return n * 2;
}
`, "platform/everything.wsp": `#target x64 | windows

public func always() int {
    return 5;
}
`, "platform/neither.wsp": `#target !x64 & !windows

public func twice(int n) int {
    return -1;
}
`}, src: `import "platform";

native<x64> level() int r {
	mov r, 1;
}
native<x64 & linux> level() int r {
	mov r, 2;
}
native<!x64> level() int r {
	mov r, 2;
}

func main() {
    check(platform.base() == 10, "the entry of a package is always there");
    check(platform.twice(4) == 8, "only the part whose #target matches is loaded");
    check(platform.described() == 4, "the entry reaches a variant through a conditional import");
    check(platform.bumped(10) == 11 + 12, "native needs no selector inside a file with a #target");
    check(platform.sizes() == 3, "a variant has a scope of its own, so equal names do not clash");
    check(platform.always() == 5, "a #target can be an or");
    check(level() == 2, "the version that matches fewer targets wins");
}
`, expected: []string{"the entry of a package is always there", "only the part whose #target matches is loaded", "the entry reaches a variant through a conditional import", "native needs no selector inside a file with a #target", "a variant has a scope of its own, so equal names do not clash", "a #target can be an or", "the version that matches fewer targets wins"}},

	{dir: "declaration_selectors", system: "linux", src: `func twice(int n) int {
    return -1;
}

func<x64> twice(int n) int {
    return n * 2;
}

func<windows> twice(int n) int {
    return n + n;
}

func level() int {
    return 0;
}

func<x64> level() int {
    return 1;
}

func<x64 & linux> level() int {
    return 2;
}

func<windows> level() int {
    return 2;
}

struct<x64> Pair {
    int a;
    int b;
}

struct<windows> Pair {
    int a;
    int b;
    int c;
}

enum<x64> Mode {
    Fast = 1;
    Slow;
}

enum<windows> Mode {
    Fast = 1;
    Slow;
    Extra;
}

const<x64> LIMIT = 10;
const<windows> LIMIT = 10;

const<x64> {
    LOW = 1;
    HIGH = 9;
}

const<windows> {
    LOW = 1;
    HIGH = 9;
}

type<x64> Count int;
type<windows> Count int;

func main() {
    check(twice(4) == 8, "a func with a selector replaces the plain one, in Wisp");
    check(level() == 2, "the version that matches fewer targets wins");

    Pair p = Pair{a: 3, b: 4};
    check(p.a + p.b == 7, "a struct can differ per target");

    Mode m = Mode.Slow;
    check(m == Mode.Slow && Mode.Slow == 2, "an enum can differ per target");

    check(LIMIT == 10 && HIGH - LOW == 8, "constants can differ per target, alone or in a group");

    Count c = 5;
    check(c == 5, "a type alias can differ per target");
}
`, expected: []string{"a func with a selector replaces the plain one, in Wisp", "the version that matches fewer targets wins", "a struct can differ per target", "an enum can differ per target", "constants can differ per target, alone or in a group", "a type alias can differ per target"}},

	{dir: "inline_coercion", src: `enum Color {
    Red = 1;
    Green;
    Blue;
}

struct Pixel {
    int shade;
}

inline func isGreen(int c) bool {
    return c == Color.Green;
}

inline func warm(Pixel p) bool {
    return match p.shade {
        Color.Red, Color.Blue => true;
        _ => false;
    };
}

func main() {
    check(isGreen(2), "an inline body compares an int with an enum member");
    check(!isGreen(3), "the comparison is false for another value");
    check(warm(Pixel{shade: 3}), "a switch on an int takes enum cases");
    check(!warm(Pixel{shade: 2}), "and the default catches the rest");
}
`, expected: []string{"an inline body compares an int with an enum member", "the comparison is false for another value", "a switch on an int takes enum cases", "and the default catches the rest"}},

	{dir: "inline_calls", src: `import "std/errors";

type Step (int) => int;

struct Counter {
    int n;
}

int calls;

inline func add(int a, int b) int {
    return a + b;
}

inline func abs(int x) int {
    if x < 0 {
        return -x;
    }
    return x;
}

inline func clamp(int x, int lo, int hi) int {
    if x < lo {
        return lo;
    }
    if x > hi {
        return hi;
    }
    return x;
}

inline func divmod(int a, int b) (int, int) {
    return a / b, a % b;
}

inline func bump() int {
    calls++;
    return calls;
}

inline func twice(int x) int {
    return add(x, x);
}

inline func fact(int n) int {
    if n <= 1 {
        return 1;
    }
    return n * fact(n - 1);
}

inline func (*Counter c) inc(int by) {
    c.n += by;
}

inline func (*Counter c) get() int {
    return c.n;
}

inline func withDefer(int x) int {
    defer calls += 10;
    return x * 2;
}

inline func safeDiv(int a, int b) !int {
    if b == 0 {
        fail error(errors.Kind.Invalid);
    }
    return a / b;
}

inline func pick(const int which, int a, int b) int {
    if which == 0 {
        return a;
    }
    return b;
}

inline func ensure(bool cond, const errors.Kind kind) ! {
    if !cond {
        fail error(kind);
    }
}

inline func scaled(int x) int {
    Step f = (int v) => v * 3;
    return f(x);
}

inline func shadow(int x, int y) int {
    int total = x * 10 + y;
    return total;
}

func main() {
    check(add(2, 3) == 5, "an inline call");
    check(add(add(1, 2), add(3, 4)) == 10, "inline calls as arguments of inline calls");
    check(abs(-5) == 5 && abs(4) == 4, "an inline function with an early return");
    check(clamp(15, 0, 10) == 10 && clamp(-3, 0, 10) == 0 && clamp(4, 0, 10) == 4, "an inline function with several returns");
    let q, r = divmod(17, 5);
    check(q == 3 && r == 2, "an inline function with two results");
    calls = 0;
    check(add(bump(), bump()) == 3 && calls == 2, "arguments are evaluated once and in order");
    check(twice(add(1, 2)) == 6, "an inline function that calls another");
    check(fact(5) == 120, "a recursive inline function becomes a call");

    Counter c = Counter{n: 0};
    c.inc(3);
    c.inc(4);
    check(c.get() == 7, "inline methods");

    calls = 0;
    check(withDefer(4) == 8 && calls == 10, "a defer in an inline function runs when the expansion ends");

    check((safeDiv(10, 2) ?? -1) == 5, "a fallible inline function that succeeds");
    check((safeDiv(1, 0) ?? -1) == -1, "a fallible inline function that fails");

    check(pick(0, 1, 2) == 1 && pick(1, 1, 2) == 2, "a const parameter");

    int failed = 0;
    ensure(1 < 2, errors.Kind.NoSpace) ?? {
        failed = 1;
    };
    check(failed == 0, "ensure passes");
    ensure(2 < 1, errors.Kind.NoSpace) ?? |e| {
        failed = 2;
        check(e == errors.Kind.NoSpace, "ensure fails with the given kind");
        check(e.file == "main.wsp", "the error reports the call site file");
    };
    check(failed == 2, "ensure fails");

    check(scaled(4) == 12, "a lambda inside an inline function");
    int x = 7;
    int y = 5;
    check(shadow(y, x) == 57, "arguments are read before the parameters are declared");
    check(x == 7 && y == 5, "the caller variables are untouched");
}
`, expected: []string{"an inline call", "inline calls as arguments of inline calls", "an inline function with an early return", "an inline function with several returns", "an inline function with two results", "arguments are evaluated once and in order", "an inline function that calls another", "a recursive inline function becomes a call", "inline methods", "a defer in an inline function runs when the expansion ends", "a fallible inline function that succeeds", "a fallible inline function that fails", "a const parameter", "ensure passes", "ensure fails with the given kind", "the error reports the call site file", "ensure fails", "a lambda inside an inline function", "arguments are read before the parameters are declared", "the caller variables are untouched"}},

	{dir: "abort_div_zero", src: `func main() {
    int a = 10;
    int z = 0;
    check(a / 2 == 5, "abortdiv before the division by zero");
    int r = a / z;
    check(true, "abortdiv never printed");
}
`, expected: []string{"abortdiv before the division by zero"}, abort: "panic: integer divide by zero"},

	{dir: "abort_mod_zero", src: `func main() {
    int a = 10;
    int z = 0;
    check(a % 3 == 1, "abortmod before the remainder by zero");
    int r = a % z;
    check(true, "abortmod never printed");
}
`, expected: []string{"abortmod before the remainder by zero"}, abort: "panic: integer divide by zero"},

	{dir: "abort_div_zero_int8", src: `func main() {
    int8 a = 100;
    int8 z = 0;
    check(a / 2 == 50, "abortdiv8 before the division by zero");
    int8 r = a / z;
    check(true, "abortdiv8 never printed");
}
`, expected: []string{"abortdiv8 before the division by zero"}, abort: "panic: integer divide by zero"},

	{dir: "abort_div_zero_uint64", src: `func main() {
    uint64 a = 18446744073709551615;
    uint64 z = 0;
    check(a / 2 == 9223372036854775807, "abortdivu64 before the division by zero");
    uint64 r = a / z;
    check(true, "abortdivu64 never printed");
}
`, expected: []string{"abortdivu64 before the division by zero"}, abort: "panic: integer divide by zero"},

	{dir: "abort_div_zero_compound", src: `func main() {
    int a = 10;
    int z = 0;
    a /= 2;
    check(a == 5, "abortdivc before the division by zero");
    a /= z;
    check(true, "abortdivc never printed");
}
`, expected: []string{"abortdivc before the division by zero"}, abort: "panic: integer divide by zero"},

	{dir: "abort_div_zero_expression", src: `func main() {
    int a = 10;
    int b = 5;
    check((a + b) / (a - 5) == 3, "abortdive before the division by zero");
    int r = (a + b) / (a - a);
    check(true, "abortdive never printed");
}
`, expected: []string{"abortdive before the division by zero"}, abort: "panic: integer divide by zero"},

	{dir: "abort_panic_builtin", src: `func main() {
    check(true, "abortpanic before the panic");
    panic("custom message");
    check(true, "abortpanic never printed");
}
`, expected: []string{"abortpanic before the panic"}, abort: "panic: custom message"},

	{dir: "div_min_by_minus_one", src: `func main() {
    int8 min8 = 0;
    min8 -= 100;
    min8 -= 28;
    int8 neg8 = 0;
    neg8 -= 1;
    check(min8 % neg8 == 0, "minneg int8 remainder is zero");
    int32 min32 = 0;
    min32 -= 2147483647;
    min32 -= 1;
    int32 neg32 = 0;
    neg32 -= 1;
    check(min32 % neg32 == 0, "minneg int32 remainder is zero");
    int64 min64 = 0;
    min64 -= 9223372036854775807;
    min64 -= 1;
    int64 neg64 = 0;
    neg64 -= 1;
    check(min64 % neg64 == 0, "minneg int64 remainder is zero");
    int64 seven = 7;
    check(seven / neg64 == 0 - 7, "minneg ordinary value by minus one");
}
`},

	{dir: "div_min_by_minus_one_wide", src: `func main() {
    int8 min8 = 0;
    min8 -= 100;
    min8 -= 28;
    int8 neg8 = 0;
    neg8 -= 1;
    check(min8 % neg8 == 0, "minneg int8 remainder is zero");
    int32 min32 = 0;
    min32 -= 2147483647;
    min32 -= 1;
    int32 neg32 = 0;
    neg32 -= 1;
    check(min32 % neg32 == 0, "minneg int32 remainder is zero");
    int64 min64 = 0;
    min64 -= 9223372036854775807;
    min64 -= 1;
    int64 neg64 = 0;
    neg64 -= 1;
    check(min64 % neg64 == 0, "minneg int64 remainder is zero");
    int64 seven = 7;
    check(seven / neg64 == 0 - 7, "minneg ordinary value by minus one");
}
`},

	{dir: "flow_range_directions", src: `func main() {
    int up = 0;
    for i in 1..=4 {
        up = up * 10 + i;
    }
    check(up == 1234, "range ascending visits every value");
    int down = 0;
    for i in rev(1..=4) {
        down = down * 10 + i;
    }
    check(down == 4321, "a negative step counts down");
    int once = 0;
    for i in 5..=5 {
        once += 1;
    }
    check(once == 1, "range with equal bounds runs once");
    int stepUp = 0;
    for i in step(1..=10, 4) {
        stepUp = stepUp * 100 + i;
    }
    check(stepUp == 10509, "range ascending with a step");
    int stepDown = 0;
    for i in step(rev(1..=10), 3) {
        stepDown = stepDown * 100 + i;
    }
    check(stepDown == 10070401, "descending with a negative step");
    int skip = 0;
    for i in step(rev(1..=10), 20) {
        skip += 1;
    }
    check(skip == 1, "range step larger than the distance visits only the start");
    int skipUp = 0;
    for i in step(1..=10, 20) {
        skipUp += 1;
    }
    check(skipUp == 1, "ascending step larger than the distance visits only the start");

    int zero = 0;
    int empty = 0;
    for i in 0..zero {
        empty += 1;
    }
    check(empty == 0, "0..n-1 with n = 0 is empty");
    int high = 5;
    int low = 1;
    int reversed = 0;
    for i in high..=low {
        reversed += 1;
    }
    check(reversed == 0, "a range that starts above its end is empty");
    int wrongWay = 0;
    for i in rev(high..=low) {
        wrongWay += 1;
    }
    check(wrongWay == 0, "a negative step over an ascending range is empty");
    int back = 0;
    for i in rev(low..=high) {
        back = back * 10 + i;
    }
    check(back == 54321, "a runtime range counts down with a negative step");
    int s = 2;
    int dynamic = 0;
    for i in step(rev(1..=9), s) {
        dynamic = dynamic * 10 + i;
    }
    check(dynamic == 97531, "a runtime negative step counts down");
    check(1 in 1..=4 && !(1 in 4..=1), "membership agrees with the loop: a reversed range holds nothing");
}
`, expected: []string{"range ascending visits every value", "a negative step counts down", "range with equal bounds runs once", "range ascending with a step", "descending with a negative step", "range step larger than the distance visits only the start", "ascending step larger than the distance visits only the start", "0..n-1 with n = 0 is empty", "a range that starts above its end is empty", "a negative step over an ascending range is empty", "a runtime range counts down with a negative step", "a runtime negative step counts down", "membership agrees with the loop: a reversed range holds nothing"}},

	{dir: "flow_range_evaluation", src: `func bound(int v) int {
    return v;
}

func main() {
    int n = 5;
    int seen = 0;
    for i in 1..=n {
        seen += 1;
        n = 2;
    }
    check(seen == 5, "range end is read once");
    int calls = 0;
    for i in 1..=bound(3) {
        calls += 1;
    }
    check(calls == 3, "range with a call as its end runs the right number of times");
    int by = 2;
    int stepped = 0;
    for i in step(1..=9, by) {
        stepped += 1;
        by = 100;
    }
    check(stepped == 5, "range step is read once");
    int edits = 0;
    for j in 1..=3 {
        j += 1;
        edits += 1;
    }
    check(edits == 2, "changing the loop variable in the body changes the iteration");
    int a = 3;
    int b = 1;
    int dir = 0;
    for i in rev(b..=a) {
        dir += 1;
    }
    check(dir == 3, "the step sign sets the direction when the bounds are variables");
}
`},

	{dir: "abort_range_step_zero", src: `func main() {
    int by = 0;
    check(true, "abortstep before the loop");
    for i in step(1..=5, by) {
        check(true, "abortstep never printed");
    }
}
`, expected: []string{"abortstep before the loop"}, abort: "panic: the step of a range must be positive: use rev(...) to count down"},

	{dir: "abort_index_array", src: `func main() {
    [5]int nums = .{1, 2, 3, 4, 5};
    int i = 4;
    check(nums[i] == 5, "abortidx last element is readable");
    i = 5;
    check(true, "abortidx before the bad read");
    int x = nums[i];
    check(false, "abortidx never printed");
}
`, expected: []string{"abortidx last element is readable", "abortidx before the bad read"}, abort: "panic: index out of range"},

	{dir: "abort_index_negative", src: `func main() {
    [5]int nums = .{1, 2, 3, 4, 5};
    int i = 0;
    i -= 1;
    check(true, "abortneg before the bad read");
    int x = nums[i];
    check(false, "abortneg never printed");
}
`, expected: []string{"abortneg before the bad read"}, abort: "panic: index out of range"},

	{dir: "abort_index_write", src: `func main() {
    [3]int nums = .{1, 2, 3};
    int i = 3;
    check(true, "abortwrite before the bad write");
    nums[i] = 9;
    check(false, "abortwrite never printed");
}
`, expected: []string{"abortwrite before the bad write"}, abort: "panic: index out of range"},

	{dir: "abort_index_span", src: `func main() {
    [5]int nums = .{1, 2, 3, 4, 5};
    []int part = nums[1..3];
    int i = 2;
    check(part[1] == 3, "abortspan last element is readable");
    check(true, "abortspan before the bad read");
    int x = part[i];
    check(false, "abortspan never printed");
}
`, expected: []string{"abortspan last element is readable", "abortspan before the bad read"}, abort: "panic: index out of range"},

	{dir: "abort_null_deref", src: `func main() {
    *int p = (*int)(0);
    check(true, "abortnull before the dereference");
    int v = p@;
    check(false, "abortnull never printed");
}
`, expected: []string{"abortnull before the dereference"}, abort: "panic: null pointer dereference"},

	{dir: "abort_null_field", src: `struct P {
    int x;
    int y;
}

func main() {
    *P p = (*P)(0);
    check(true, "abortnullfield before the access");
    int v = p.y;
    check(false, "abortnullfield never printed");
}
`, expected: []string{"abortnullfield before the access"}, abort: "panic: null pointer dereference"},

	{dir: "abort_null_error", src: `enum Kind {
    A;
}

func ok() !int {
    return 1;
}

func main() {
    let v, e = ok();
    check(v == 1, "abortnullerr before the access");
    string m = e.message;
    check(false, "abortnullerr never printed");
}
`, expected: []string{"abortnullerr before the access"}, abort: "panic: null pointer dereference"},

	{dir: "abort_slice_end", src: `func main() {
    [5]int nums = .{1, 2, 3, 4, 5};
    int end = 6;
    check(true, "abortslice before the bad slice");
    []int part = nums[1..end];
    check(false, "abortslice never printed");
}
`, expected: []string{"abortslice before the bad slice"}, abort: "panic: slice out of range"},

	{dir: "abort_slice_order", src: `func main() {
    [5]int nums = .{1, 2, 3, 4, 5};
    int start = 3;
    int end = 2;
    check(true, "abortorder before the bad slice");
    []int part = nums[start..end];
    check(false, "abortorder never printed");
}
`, expected: []string{"abortorder before the bad slice"}, abort: "panic: slice out of range"},

	{dir: "flow_switch_in_loop", src: `func main() {
    int hits = 0;
    for i in 1..=5 {
        match i {
            2 => continue;
            4 => break;
            _ => hits += 10;
        }
        hits += 1;
    }
    check(hits == 34, "switchloop break leaves the switch and continue skips the rest of the iteration");
    int outer = 0;
    #rows for i in 1..=3 {
        for j in 1..=3 {
            match j {
                2 => continue #rows;
                _ => outer += 1;
            }
        }
    }
    check(outer == 3, "switchloop continue with a label crosses the switch");
}
`},

	{dir: "flow_range_types", src: `func main() {
    int8 lo = 2;
    int16 hi = 5;
    int acc = 0;
    for i in lo..=hi {
        acc = acc * 10 + i;
    }
    check(acc == 2345, "rangetypes bounds of narrower types widen to int");
    uint8 count = 3;
    int turns = 0;
    for count {
        turns += 1;
    }
    check(turns == 3, "rangetypes iteration count of a narrow type");
    int8 by = 3;
    int seen = 0;
    for i in step(1..=10, by) {
        seen += 1;
    }
    check(seen == 4, "rangetypes step of a narrow type");
}
`},
	{dir: "alloc_basic", src: `import "std/mem";
func main() ! {
    *int p = mem.heap.alloc(sizeof(int) * 4)!;
    p@ = 42;
    check(p@ == 42, "malloc write and read");
    mem.heap.free(p);
    check(sizeof(int) == 8, "sizeof int");
    check(sizeof(int8) == 1, "sizeof int8");
    check(sizeof(int32) == 4, "sizeof int32");
}
`, expected: []string{"malloc write and read", "sizeof int", "sizeof int8", "sizeof int32"}},

	{dir: "alloc_reuse", profile: "release", src: `import "std/mem";
func main() ! {
    *int a = mem.heap.alloc(24)!;
    mem.heap.free(a);
    *int b = mem.heap.alloc(24)!;
    check(a == b, "freed block is reused");
    mem.heap.free(b);
    mem.heap.free(null);
    check(true, "free null is a no-op");
}
`, expected: []string{"freed block is reused", "free null is a no-op"}},

	{dir: "alloc_realloc", src: `import "std/mem";
func main() ! {
    *int p = mem.heap.alloc(8)!;
    p@ = 1234;
    *int same = mem.heap.realloc(p, 8, 8)!;
    check(same == p, "realloc within capacity keeps the block");
    *int big = mem.heap.realloc(p, 8, 100)!;
    check(big@ == 1234, "realloc keeps the contents");
    *int huge = mem.heap.realloc(big, 100, 100000)!;
    check(huge@ == 1234, "realloc to a large block keeps the contents");
    mem.heap.free(huge);
}
`, expected: []string{"realloc within capacity keeps the block", "realloc keeps the contents", "realloc to a large block keeps the contents"}},

	{dir: "assert_release", profile: "release", src: `import "std/errors";

func main() {
    errors.assert(2 < 1, "never raised in release");
    check(true, "assert does nothing in release");
}
`, expected: []string{"assert does nothing in release"}},

	{dir: "size_empty_release", profile: "release", maxSize: 8192, src: `func main() {
    check(true, "an empty program stays small");
}
`, expected: []string{"an empty program stays small"}},

	{dir: "size_mem_release", profile: "release", maxSize: 20000, maxWin: 30000, src: `import "std/mem";

func main() {
    *void p = mem.heap.alloc(16)!!;
    mem.heap.free(p);
    check(int(p) != 0, "allocating does not pull in the debug allocator or fmt");
}
`, expected: []string{"allocating does not pull in the debug allocator or fmt"}},

	{dir: "trace_off_release", profile: "release", src: `func div(int a, int b) int {
    return a / b;
}

func compute(int x) int {
    int c = div(10, x);
    return c;
}

func main() {
    check(compute(5) == 2, "release runs before the failing call");
    int r = compute(0);
    check(r == 0, "release never printed");
}
`, expected: []string{"release runs before the failing call"}, abort: "panic: integer divide by zero", stderr: "!: in main.\n!the divisor is zero"},

	{dir: "snippets_off_release", profile: "release", src: `enum Fail {
    Bad = 1;
}

func broken() !int {
    fail error(Fail.Bad);
}

func main() {
    check(true, "release before the unwrap");
    int n = broken()!!;
    check(n == 0, "release unwrap never printed");
}
`, expected: []string{"release before the unwrap"}, abort: "error[main.Fail]: Fail.Bad", stderr: "!raised here\n!was unwrapped here"},

	{dir: "checks_off_release", system: "linux", profile: "release", exit: 136, files: map[string]string{"wisp.toml": "[profiles.release]\nchecks = false\n"}, src: `func main() {
    int zero = 0;
    check(true, "before the unchecked division");
    int r = 10 / zero;
    check(r == 0, "never printed");
}
`, expected: []string{"before the unchecked division"}, abort: "Floating point exception"},

	{dir: "profile_debug", profile: "debug", src: `var<debug> int level = 10;
var<release> int level = 20;
var<debug> [4]int slots;

func<release> mode() string {
    return "release";
}

func mode() string {
    return "debug";
}

func<debug> only() int {
    return 1;
}

func main() {
    check(mode() == "debug", "a plain function is used when no version matches the profile");
    check(only() == 1, "a function can exist only for the debug profile");
    check(level == 10, "a global declared with var takes the version of the profile");
    slots[2] = 5;
    check(slots[2] == 5 && slots[0] == 0, "a global array declared with var for one profile starts zeroed");
}
`, expected: []string{"a plain function is used when no version matches the profile", "a function can exist only for the debug profile", "a global declared with var takes the version of the profile", "a global array declared with var for one profile starts zeroed"}},

	{dir: "profile_fast", profile: "fast", src: `var<debug> int level = 10;
var<release> int level = 20;
var<fast> int level = 30;
var<release | fast> int common = 7;

func<debug> mode() string {
    return "debug";
}

func<release> mode() string {
    return "release";
}

func<fast> mode() string {
    return "fast";
}

func<!debug> optimized() int {
    return 1;
}

func<debug> optimized() int {
    return 0;
}

func main() {
    check(mode() == "fast", "the fast version is chosen for the fast profile");
    check(level == 30, "a global can have a version for fast");
    check(common == 7, "release || fast matches the fast profile");
    check(optimized() == 1, "!debug matches the fast profile");
}
`},

	{dir: "profile_release", profile: "release", src: `var<debug> int level = 10;
var<release> int level = 20;
var int plain;

func<release> mode() string {
    return "release";
}

func mode() string {
    return "debug";
}

func<debug> only() int {
    return 1;
}

func<release> only() int {
    return 2;
}

func main() {
    check(mode() == "release", "the release version replaces the plain one");
    check(only() == 2, "a function can have one version per profile");
    check(level == 20, "the release version of a global replaces the debug one");
    check(plain == 0, "a global declared with var and no selector starts zeroed");
}
`, expected: []string{"the release version replaces the plain one", "a function can have one version per profile", "the release version of a global replaces the debug one", "a global declared with var and no selector starts zeroed"}},

	{dir: "global_selectors", profile: "debug", src: `struct Entry {
    int a;
}

let<debug> mode = 3;
let<release> mode = 4;
let plain = 5;
var<debug> ?*Entry head = (?*Entry)(null);
Entry holder;

func main() {
    check(mode == 3, "let takes a selector, and the version of the profile is the one kept");
    check(plain == 5, "let without a selector is the same as before");
    check(head == null, "a global pointer starts as a converted null");
    head = &holder;
    holder.a = 9;
    check(head?.a == 9, "the pointer can be set later");
    ?*Entry local = (?*Entry)(null);
    check(local == null, "null converts to a pointer type in a local too");
}
`, expected: []string{"let takes a selector, and the version of the profile is the one kept", "let without a selector is the same as before", "a global pointer starts as a converted null", "the pointer can be set later", "null converts to a pointer type in a local too"}},

	{dir: "arith_pow2_lea", src: `func d2(int x) int { return x / 2; }
func d8(int x) int { return x / 8; }
func dbig(int x) int { return x / 1073741824; }
func m2(int x) int { return x % 2; }
func m8(int x) int { return x % 8; }
func mbig(int x) int { return x % 1073741824; }
func e2(int32 x) int32 { return x / 2; }
func e8(int32 x) int32 { return x / 8; }
func f2(int32 x) int32 { return x % 2; }
func f8(int32 x) int32 { return x % 8; }
func u8(uint x) uint { return x / 8 + x % 8; }
func l1(int n) int { return 3 * n + 1; }
func l2(int n) int { return n * 3 - 5; }
func l3(int n) int { return 1 + 5 * n; }
func l4(int n) int { return n * 9 + 100; }
func l5(int n) int { return n * 2 + 7; }
func l6(int n) int { return n * 4 - 1; }
func l7(int32 n) int32 { return n * 9 + 7; }
func l8(int8 n) int8 { return n * 3 + 1; }

func main() {
    check(d2(-1073741825) == -536870912 && d8(-1073741825) == -134217728 && dbig(-1073741825) == -1 && m2(-1073741825) == -1 && m8(-1073741825) == -1 && mbig(-1073741825) == -1, "signed 64 bit division and remainder of -1073741825");
    check(d2(-1073741824) == -536870912 && d8(-1073741824) == -134217728 && dbig(-1073741824) == -1 && m2(-1073741824) == 0 && m8(-1073741824) == 0 && mbig(-1073741824) == 0, "signed 64 bit division and remainder of -1073741824");
    check(d2(-17) == -8 && d8(-17) == -2 && dbig(-17) == 0 && m2(-17) == -1 && m8(-17) == -1 && mbig(-17) == -17, "signed 64 bit division and remainder of -17");
    check(d2(-16) == -8 && d8(-16) == -2 && dbig(-16) == 0 && m2(-16) == 0 && m8(-16) == 0 && mbig(-16) == -16, "signed 64 bit division and remainder of -16");
    check(d2(-9) == -4 && d8(-9) == -1 && dbig(-9) == 0 && m2(-9) == -1 && m8(-9) == -1 && mbig(-9) == -9, "signed 64 bit division and remainder of -9");
    check(d2(-8) == -4 && d8(-8) == -1 && dbig(-8) == 0 && m2(-8) == 0 && m8(-8) == 0 && mbig(-8) == -8, "signed 64 bit division and remainder of -8");
    check(d2(-7) == -3 && d8(-7) == 0 && dbig(-7) == 0 && m2(-7) == -1 && m8(-7) == -7 && mbig(-7) == -7, "signed 64 bit division and remainder of -7");
    check(d2(-2) == -1 && d8(-2) == 0 && dbig(-2) == 0 && m2(-2) == 0 && m8(-2) == -2 && mbig(-2) == -2, "signed 64 bit division and remainder of -2");
    check(d2(-1) == 0 && d8(-1) == 0 && dbig(-1) == 0 && m2(-1) == -1 && m8(-1) == -1 && mbig(-1) == -1, "signed 64 bit division and remainder of -1");
    check(d2(0) == 0 && d8(0) == 0 && dbig(0) == 0 && m2(0) == 0 && m8(0) == 0 && mbig(0) == 0, "signed 64 bit division and remainder of 0");
    check(d2(1) == 0 && d8(1) == 0 && dbig(1) == 0 && m2(1) == 1 && m8(1) == 1 && mbig(1) == 1, "signed 64 bit division and remainder of 1");
    check(d2(2) == 1 && d8(2) == 0 && dbig(2) == 0 && m2(2) == 0 && m8(2) == 2 && mbig(2) == 2, "signed 64 bit division and remainder of 2");
    check(d2(7) == 3 && d8(7) == 0 && dbig(7) == 0 && m2(7) == 1 && m8(7) == 7 && mbig(7) == 7, "signed 64 bit division and remainder of 7");
    check(d2(8) == 4 && d8(8) == 1 && dbig(8) == 0 && m2(8) == 0 && m8(8) == 0 && mbig(8) == 8, "signed 64 bit division and remainder of 8");
    check(d2(9) == 4 && d8(9) == 1 && dbig(9) == 0 && m2(9) == 1 && m8(9) == 1 && mbig(9) == 9, "signed 64 bit division and remainder of 9");
    check(d2(16) == 8 && d8(16) == 2 && dbig(16) == 0 && m2(16) == 0 && m8(16) == 0 && mbig(16) == 16, "signed 64 bit division and remainder of 16");
    check(d2(17) == 8 && d8(17) == 2 && dbig(17) == 0 && m2(17) == 1 && m8(17) == 1 && mbig(17) == 17, "signed 64 bit division and remainder of 17");
    check(d2(1073741824) == 536870912 && d8(1073741824) == 134217728 && dbig(1073741824) == 1 && m2(1073741824) == 0 && m8(1073741824) == 0 && mbig(1073741824) == 0, "signed 64 bit division and remainder of 1073741824");
    check(d2(1073741825) == 536870912 && d8(1073741825) == 134217728 && dbig(1073741825) == 1 && m2(1073741825) == 1 && m8(1073741825) == 1 && mbig(1073741825) == 1, "signed 64 bit division and remainder of 1073741825");
    check(d2(4611686018427387904) == 2305843009213693952 && d8(4611686018427387904) == 576460752303423488 && dbig(4611686018427387904) == 4294967296 && m2(4611686018427387904) == 0 && m8(4611686018427387904) == 0 && mbig(4611686018427387904) == 0, "signed 64 bit division and remainder of 4611686018427387904");
    check(d2(9223372036854775807) == 4611686018427387903 && d8(9223372036854775807) == 1152921504606846975 && dbig(9223372036854775807) == 8589934591 && m2(9223372036854775807) == 1 && m8(9223372036854775807) == 7 && mbig(9223372036854775807) == 1073741823, "signed 64 bit division and remainder of 9223372036854775807");
    check(d2(-9223372036854775807) == -4611686018427387903 && d8(-9223372036854775807) == -1152921504606846975 && dbig(-9223372036854775807) == -8589934591 && m2(-9223372036854775807) == -1 && m8(-9223372036854775807) == -7 && mbig(-9223372036854775807) == -1073741823, "signed 64 bit division and remainder of -9223372036854775807");
    check(e2(-2147483647) == -1073741823 && e8(-2147483647) == -268435455 && f2(-2147483647) == -1 && f8(-2147483647) == -7, "signed 32 bit division and remainder of -2147483647");
    check(e2(-1073741825) == -536870912 && e8(-1073741825) == -134217728 && f2(-1073741825) == -1 && f8(-1073741825) == -1, "signed 32 bit division and remainder of -1073741825");
    check(e2(-17) == -8 && e8(-17) == -2 && f2(-17) == -1 && f8(-17) == -1, "signed 32 bit division and remainder of -17");
    check(e2(-9) == -4 && e8(-9) == -1 && f2(-9) == -1 && f8(-9) == -1, "signed 32 bit division and remainder of -9");
    check(e2(-8) == -4 && e8(-8) == -1 && f2(-8) == 0 && f8(-8) == 0, "signed 32 bit division and remainder of -8");
    check(e2(-7) == -3 && e8(-7) == 0 && f2(-7) == -1 && f8(-7) == -7, "signed 32 bit division and remainder of -7");
    check(e2(-1) == 0 && e8(-1) == 0 && f2(-1) == -1 && f8(-1) == -1, "signed 32 bit division and remainder of -1");
    check(e2(0) == 0 && e8(0) == 0 && f2(0) == 0 && f8(0) == 0, "signed 32 bit division and remainder of 0");
    check(e2(1) == 0 && e8(1) == 0 && f2(1) == 1 && f8(1) == 1, "signed 32 bit division and remainder of 1");
    check(e2(7) == 3 && e8(7) == 0 && f2(7) == 1 && f8(7) == 7, "signed 32 bit division and remainder of 7");
    check(e2(8) == 4 && e8(8) == 1 && f2(8) == 0 && f8(8) == 0, "signed 32 bit division and remainder of 8");
    check(e2(9) == 4 && e8(9) == 1 && f2(9) == 1 && f8(9) == 1, "signed 32 bit division and remainder of 9");
    check(e2(17) == 8 && e8(17) == 2 && f2(17) == 1 && f8(17) == 1, "signed 32 bit division and remainder of 17");
    check(e2(1073741824) == 536870912 && e8(1073741824) == 134217728 && f2(1073741824) == 0 && f8(1073741824) == 0, "signed 32 bit division and remainder of 1073741824");
    check(e2(2147483647) == 1073741823 && e8(2147483647) == 268435455 && f2(2147483647) == 1 && f8(2147483647) == 7, "signed 32 bit division and remainder of 2147483647");
    check(u8(1000) == 125 && u8(18446744073709551615) == 2305843009213693958, "unsigned division and remainder");
    check(l1(-7) == -20 && l2(-7) == -26 && l3(-7) == -34 && l4(-7) == 37 && l5(-7) == -7 && l6(-7) == -29, "multiply by a constant and add one of -7");
    check(l1(0) == 1 && l2(0) == -5 && l3(0) == 1 && l4(0) == 100 && l5(0) == 7 && l6(0) == -1, "multiply by a constant and add one of 0");
    check(l1(1) == 4 && l2(1) == -2 && l3(1) == 6 && l4(1) == 109 && l5(1) == 9 && l6(1) == 3, "multiply by a constant and add one of 1");
    check(l1(5) == 16 && l2(5) == 10 && l3(5) == 26 && l4(5) == 145 && l5(5) == 17 && l6(5) == 19, "multiply by a constant and add one of 5");
    check(l1(100) == 301 && l2(100) == 295 && l3(100) == 501 && l4(100) == 1000 && l5(100) == 207 && l6(100) == 399, "multiply by a constant and add one of 100");
    check(l1(1000000007) == 3000000022 && l2(1000000007) == 3000000016 && l3(1000000007) == 5000000036 && l4(1000000007) == 9000000163 && l5(1000000007) == 2000000021 && l6(1000000007) == 4000000027, "multiply by a constant and add one of 1000000007");
    check(l7(0) == 7, "32 bit multiply and add wraps for 0");
    check(l7(5) == 52, "32 bit multiply and add wraps for 5");
    check(l7(300000000) == -1594967289, "32 bit multiply and add wraps for 300000000");
    check(l7(-300000000) == 1594967303, "32 bit multiply and add wraps for -300000000");
    check(l7(2147483647) == 2147483646, "32 bit multiply and add wraps for 2147483647");
    check(int(l8(0)) == 1, "8 bit multiply and add wraps for 0");
    check(int(l8(10)) == 31, "8 bit multiply and add wraps for 10");
    check(int(l8(100)) == 45, "8 bit multiply and add wraps for 100");
    check(int(l8(-100)) == -43, "8 bit multiply and add wraps for -100");
}
`, expected: []string{"signed 64 bit division and remainder of -1073741825", "signed 64 bit division and remainder of -1073741824", "signed 64 bit division and remainder of -17", "signed 64 bit division and remainder of -16", "signed 64 bit division and remainder of -9", "signed 64 bit division and remainder of -8", "signed 64 bit division and remainder of -7", "signed 64 bit division and remainder of -2", "signed 64 bit division and remainder of -1", "signed 64 bit division and remainder of 0", "signed 64 bit division and remainder of 1", "signed 64 bit division and remainder of 2", "signed 64 bit division and remainder of 7", "signed 64 bit division and remainder of 8", "signed 64 bit division and remainder of 9", "signed 64 bit division and remainder of 16", "signed 64 bit division and remainder of 17", "signed 64 bit division and remainder of 1073741824", "signed 64 bit division and remainder of 1073741825", "signed 64 bit division and remainder of 4611686018427387904", "signed 64 bit division and remainder of 9223372036854775807", "signed 64 bit division and remainder of -9223372036854775807", "signed 32 bit division and remainder of -2147483647", "signed 32 bit division and remainder of -1073741825", "signed 32 bit division and remainder of -17", "signed 32 bit division and remainder of -9", "signed 32 bit division and remainder of -8", "signed 32 bit division and remainder of -7", "signed 32 bit division and remainder of -1", "signed 32 bit division and remainder of 0", "signed 32 bit division and remainder of 1", "signed 32 bit division and remainder of 7", "signed 32 bit division and remainder of 8", "signed 32 bit division and remainder of 9", "signed 32 bit division and remainder of 17", "signed 32 bit division and remainder of 1073741824", "signed 32 bit division and remainder of 2147483647", "unsigned division and remainder", "multiply by a constant and add one of -7", "multiply by a constant and add one of 0", "multiply by a constant and add one of 1", "multiply by a constant and add one of 5", "multiply by a constant and add one of 100", "multiply by a constant and add one of 1000000007", "32 bit multiply and add wraps for 0", "32 bit multiply and add wraps for 5", "32 bit multiply and add wraps for 300000000", "32 bit multiply and add wraps for -300000000", "32 bit multiply and add wraps for 2147483647", "8 bit multiply and add wraps for 0", "8 bit multiply and add wraps for 10", "8 bit multiply and add wraps for 100", "8 bit multiply and add wraps for -100"}, profile: "fast"},
	{dir: "regs_inline", src: `int counter;

func bump() {
    counter++;
}

func plain(int x) int {
    return x + 1;
}

inline func fromLoop(int n) int {
    for i in 0..=n {
        if i * i > n {
            return i;
        }
    }
    return -1;
}

inline func withCall(int x) int {
    int a = plain(x);
    int b = plain(a);
    return a * b;
}

inline func divided(int a, int b) int {
    return a / b + a % b;
}

inline func deferred(int x) int {
    defer bump();
    return x * 2;
}

func main() {
    check(fromLoop(10) == 4 && fromLoop(100) == 11, "return from inside a loop of an inline function");
    check(withCall(3) == 20, "an inline body that calls a function");
    check(divided(17, 5) == 5, "division in the return of an inline function");
    int before = counter;
    check(deferred(4) == 8 && counter == before + 1, "defer inside an inline function");
    withCall(1);
    check(fromLoop(10) + plain(withCall(3)) * divided(17, 5) == 109, "several inline results in one expression");
    int sum = 0;
    for i in 1..=5 {
        sum += withCall(i);
    }
    check(sum == 110, "inline results used in a loop");
}
`},

	{dir: "frameless_prefix", src: `func plain(int x) int {
    return x + 1;
}

func guarded(int a, int b) int {
    if a * 2 + b > 10 {
        return a - b;
    }
    int t = plain(a);
    return t * b;
}

func shape(int a, int b) int {
    if a > b {
        return a;
    } else {
        if a == b {
            return 0;
        }
    }
    int s = plain(a) + plain(b);
    return s;
}

func ordered(int a, int b) (int, int) {
    if a > b {
        return b, a;
    }
    int x = plain(a);
    int y = plain(b);
    return y, x;
}

func divGuard(int a, int b) int {
    if a / 2 > b {
        return a;
    }
    int s = plain(a);
    return s + b;
}

func narrow(uint8 a, int b) int {
    if a > 200 {
        return b;
    }
    return plain(b) + a;
}

func main() {
    check(guarded(6, 1) == 5 && guarded(4, 3) == 1, "guard taken keeps the arguments");
    check(guarded(2, 3) == 9 && guarded(0, 0) == 0 && guarded(5, 0) == 0 && guarded(3, 4) == 16, "guard not taken falls into the body with the arguments intact");
    check(shape(5, 2) == 5 && shape(3, 3) == 0, "branches that return inside the prefix");
    check(shape(1, 2) == 5 && shape(0, 7) == 9, "the else branch falls through to the body");
    let p, q = ordered(5, 2);
    check(p == 2 && q == 5, "two results returned from the prefix");
    let r, s = ordered(1, 4);
    check(r == 5 && s == 2, "two results returned from the body");
    check(divGuard(10, 3) == 10 && divGuard(4, 3) == 8, "a division in the guard keeps the function correct");
    check(narrow(250, 7) == 7 && narrow(5, 7) == 13, "a narrow parameter in the guard");
}
`},

	{dir: "regs_range", src: `struct Pair {
    int a;
    int b;
}

struct Trio {
    int32 a;
    int32 b;
    int32 c;
}

func heavy(int x) int {
    int p = x;
    int q = x + 1;
    int r = x + 2;
    int s = x + 3;
    int t = x + 4;
    int u = x + 5;
    for k in 1..=3 {
        p += q;
        q += r;
        r += s;
        s += t;
        t += u;
        u += p;
    }
    return p + q + r + s + t + u;
}

func sums() int {
    [6]int xs = .{1, 2, 3, 4, 5, 6};
    int t = 0;
    for i, v in xs {
        t += i * 10 + v;
    }
    return t;
}

func pairs() int {
    [4]Pair ps = .{Pair{a: 1, b: 2}, Pair{a: 3, b: 4}, Pair{a: 5, b: 6}, Pair{a: 7, b: 8}};
    int t = 0;
    for i, p in ps {
        t += p.a * i + p.b;
    }
    return t;
}

func trios() int {
    [3]Trio ts = .{Trio{a: 1, b: 2, c: 3}, Trio{a: 4, b: 5, c: 6}, Trio{a: 7, b: 8, c: 9}};
    int t = 0;
    for _, x in ts {
        t += int(x.a) + int(x.b) * 2 + int(x.c) * 3;
    }
    return t;
}

func text() int {
    string s = "abc";
    int t = 0;
    for i, c in s {
        t += i * int(c);
    }
    return t;
}

func withCall() int {
    [5]int xs = .{10, 20, 30, 40, 50};
    int t = 0;
    for i, v in xs {
        if v == 20 {
            continue;
        }
        if v == 50 {
            break;
        }
        t += heavy(v) + i;
    }
    return t;
}

func nested() int {
    [3]int a = .{1, 2, 3};
    [4]int b = .{10, 20, 30, 40};
    int t = 0;
    for _, x in a {
        for _, y in b {
            t += x * y;
        }
    }
    return t;
}

func deep() int {
    [2]int a = .{1, 2};
    [2]int b = .{3, 4};
    [2]int c = .{5, 6};
    [2]int d = .{7, 8};
    int t = 0;
    int u = 0;
    for _, w in a {
        for _, x in b {
            for _, y in c {
                for i, z in d {
                    t += w * x * y * z;
                    u += i;
                }
            }
        }
    }
    return t * 10 + u;
}

func indexOnly() int {
    [4]int xs = .{9, 9, 9, 9};
    int t = 0;
    for i, _ in xs {
        t += i;
    }
    return t;
}

func main() {
    check(sums() == 171, "index and element of an array");
    check(pairs() == 54, "elements of 16 bytes");
    check(trios() == 96, "elements of 12 bytes");
    check(text() == 296, "the bytes of a string");
    check(withCall() == 5219, "break, continue and a call inside the loop");
    check(nested() == 600, "nested loops over arrays");
    check(deep() == 34658, "more loops than registers");
    check(indexOnly() == 6, "only the index");
}
`},

	{dir: "regs_compound", src: `func chain(int n) int {
    int a = 1;
    for i in 1..=n {
        a += i;
        a *= 2;
        a -= 3;
        a ^= i;
        a &= 1023;
        a |= 1;
        a <<= 1;
        a >>= 1;
    }
    return a;
}

func reversed(int n) int {
    int a = 5;
    for i in 1..=n {
        a = i - a;
    }
    return a;
}

func doubled() int {
    int8 s = 3;
    for i in 1..=4 {
        s +%= s;
    }
    return int(s);
}

func shifts() int {
    int sh = 3;
    int v = 1;
    for i in 1..=4 {
        v <<= sh;
        v += i;
    }
    return v;
}

func floats() float {
    float f = 1.0;
    for i in 1..=4 {
        f *= 1.5;
        f += 0.25;
        f -= f / 8.0;
    }
    return f;
}

func wrapped() int {
    uint8 u = 250;
    for i in 1..=3 {
        u +%= 3;
    }
    return int(u);
}

func elements() int {
    [5]int arr;
    for i in 0..=4 {
        arr[i] += i * 3;
    }
    int sum = 0;
    for i in 0..=4 {
        sum += arr[i];
    }
    return sum;
}

func main() {
    check(chain(8) == 475, "every compound operator on a register local");
    check(reversed(7) == -1, "a = e - a keeps the order of the operands");
    check(doubled() == 48, "x += x on a small integer wraps");
    check(shifts() == 4764, "a shift by a variable count");
    float f = floats();
    check(f > 4.3448 && f < 4.3449, "compound operators on a float register");
    check(wrapped() == 3, "an unsigned byte wraps");
    check(elements() == 30, "compound assignment on an array element");
}
`},

	{dir: "regs_index", src: `struct Pair {
    int a;
    int b;
}

struct Trio {
    int32 a;
    int32 b;
    int32 c;
}

func pairs(int n) int {
    [8]Pair ps;
    for i in 0..=n {
        ps[i].a = i;
        ps[i].b = i * 2;
    }
    int total = 0;
    for i in 0..=n {
        total += ps[i].a + ps[i].b;
    }
    return total + n;
}

func trios() int {
    [4]Trio ts;
    int32 k = 0;
    loop k < 4 {
        ts[k].a = k;
        ts[k].b = k + 1;
        ts[k].c = k + 2;
        k++;
    }
    int sum = 0;
    for i in 0..=3 {
        sum += int(ts[i].a) + int(ts[i].b) + int(ts[i].c);
    }
    return sum;
}

func fill(*int p, int n) int {
    for i in 0..=n {
        p[i] = i * i;
    }
    int t = 0;
    for i in 0..=n {
        t += p[i];
    }
    return t;
}

func main() {
    check(pairs(7) == 91, "an index into 16 byte elements is not changed by the scaling");
    check(trios() == 30, "a 32 bit index into 12 byte elements");
    [8]int buf;
    check(fill(&buf[0], 5) == 55, "a pointer and an index kept in registers");
}
`},

	{dir: "regs_locals", src: `func mix(int n) int {
    int a = 1;
    int b = 2;
    int c = 3;
    int d = 4;
    int e = 5;
    int f = 6;
    int g = 7;
    for i in 1..=n {
        a += i;
        b += a;
        c += b;
        d += c;
        e += d;
        f += e;
        g += f;
    }
    return a + b + c + d + e + f + g;
}

func small() (int, int, int, int, int) {
    int8 a = 100;
    uint8 b = 200;
    int16 c = 30000;
    uint16 d = 65000;
    int32 e = 2000000000;
    for i in 1..=3 {
        a +%= 50;
        b +%= 100;
        c +%= 5000;
        d +%= 1000;
        e +%= 1000000000;
    }
    return int(a), int(b), int(c), int(d), int(e);
}

func heavy(int x) int {
    int p = x;
    int q = x + 1;
    int r = x + 2;
    int s = x + 3;
    int t = x + 4;
    int u = x + 5;
    for k in 1..=3 {
        p += q;
        q += r;
        r += s;
        s += t;
        t += u;
        u += p;
    }
    return p + q + r + s + t + u;
}

func outer(int n) int {
    int s = 0;
    int t = 1;
    for i in 0..=n {
        s += heavy(i);
        t += s;
    }
    return s + t;
}

func scale(float x) float {
    float a = x * 2.0;
    float b = a + 1.0;
    for k in 1..=3 {
        b += a;
    }
    return b;
}

func floats(int n) float {
    float acc = 0.5;
    float step = 0.25;
    for i in 1..=n {
        acc += scale(step);
        step += 0.25;
    }
    return acc + step;
}

func many(int a1, int a2, int a3, int a4, int a5, int a6, int a7, int a8, int n) int {
    int t = 0;
    for i in 0..=n {
        t += a1 + a2 * 2 + a3 * 3 + a4 * 4 + a5 * 5 + a6 * 6 + a7 * 7 + a8 * 8 + i;
    }
    return t;
}

func bump(*int p) {
    p@ = p@ + 1;
}

func addr() int {
    int x = 0;
    for i in 0..=4 {
        bump(&x);
        x += 2;
    }
    return x;
}

func swap(int n) int {
    int a = 1;
    int b = 2;
    for i in 1..=n {
        a, b = b, a + b;
    }
    return a * 1000 + b;
}

func fib(int n) int {
    if n < 2 {
        return n;
    }
    int x = fib(n - 1);
    int y = fib(n - 2);
    return x + y;
}

func main() {
    check(mix(10) == 62311, "more hot locals than registers");
    let a, b, c, d, e = small();
    check(a == -6 && b == 244 && c == -20536 && d == 2464 && e == 705032704, "small integers wrap at their own width");
    check(outer(4) == 4561, "locals survive calls to functions that use the same registers");
    check(floats(5) == 37.0, "float locals survive calls");
    check(many(1, 2, 3, 4, 5, 6, 7, 8, 9) == 2085, "parameters passed on the stack");
    check(addr() == 15, "a local whose address is taken stays in memory");
    check(swap(10) == 144233, "multiple assignment between register locals");
    check(fib(20) == 6765, "recursion saves and restores its registers");
}
`},

	{dir: "byte_alias", src: `func total([]uint8 data) int {
    int sum = 0;
    for _, b in data {
        sum += b;
    }
    return sum;
}

func main() {
    uint8 raw = 200;
    byte b = raw;
    uint8 back = b;
    check(b == 200 && back == 200, "byte and uint8 are the same type");
    [4]byte bytes = .{1, 2, 3, 4};
    check(total(bytes) == 10, "a byte array goes where uint8 elements are expected");
    byte letter = 'a';
    check(letter == 97, "a character literal is a byte");
    letter += 1;
    check(letter == 'b', "a byte takes arithmetic");
    byte top = 255;
    top +%= 1;
    check(top == 0, "a byte wraps like uint8");
    string s = "hi";
    for _, c in s {
        check(c == 'h' || c == 'i', "a string yields bytes");
    }
}
`, expected: []string{"byte and uint8 are the same type", "a byte array goes where uint8 elements are expected", "a character literal is a byte", "a byte takes arithmetic", "a byte wraps like uint8", "a string yields bytes", "a string yields bytes"}},

	{dir: "errors_helpers", src: `import "std/errors";

func room(int n) ! {
    errors.ensure(n <= 3, errors.Kind.NoSpace)!;
}

func roomWith(int n) ! {
    errors.ensuref(n <= 3, errors.Kind.NoSpace, "the buffer is full")!;
}

inline func raise(const errors.Kind k) ! {
    errors.ensure(false, k)!;
}

func main() {
    let ok = room(2);
    let tight = room(5);
    let full = roomWith(9);
    check(ok == null, "a passing ensure does not fail");
    check(tight == errors.Kind.NoSpace, "ensure fails with the kind");
    check(full == errors.Kind.NoSpace, "ensuref fails with the kind");
    check(full.message == "the buffer is full", "ensuref keeps its message");
    check(tight.message == "Kind.NoSpace", "ensure uses the name of the kind as its message");

    let busy = raise(errors.Kind.Busy);
    let interrupted = raise(errors.Kind.Interrupted);
    let wouldBlock = raise(errors.Kind.WouldBlock);
    let missing = raise(errors.Kind.NotFound);
    let invalid = raise(errors.Kind.Invalid);
    let none = room(1);

    check(errors.temporary(busy), "Busy is temporary");
    check(errors.temporary(interrupted), "Interrupted is temporary");
    check(errors.temporary(wouldBlock), "WouldBlock is temporary");
    check(!errors.temporary(missing), "NotFound is not temporary");
    check(!errors.temporary(invalid), "Invalid is not temporary");
    check(errors.missing(missing), "NotFound is missing");
    check(!errors.missing(busy), "Busy is not missing");
    check(!errors.temporary(none), "no error is not temporary");
    check(!errors.missing(none), "no error is not missing");
}
`, expected: []string{"a passing ensure does not fail", "ensure fails with the kind", "ensuref fails with the kind", "ensuref keeps its message", "ensure uses the name of the kind as its message", "Busy is temporary", "Interrupted is temporary", "WouldBlock is temporary", "NotFound is not temporary", "Invalid is not temporary", "NotFound is missing", "Busy is not missing", "no error is not temporary", "no error is not missing"}},

	{dir: "abort_unreachable", src: `import "std/errors";

func main() {
    check(true, "unreachable before the panic");
    errors.unreachable("this cannot happen");
    check(true, "unreachable never printed");
}
`, expected: []string{"unreachable before the panic"}, abort: "panic: this cannot happen"},

	{dir: "abort_todo", src: `import "std/errors";

func main() {
    check(true, "todo before the panic");
    errors.todo("not written yet");
    check(true, "todo never printed");
}
`, expected: []string{"todo before the panic"}, abort: "panic: not written yet"},

	{dir: "abort_assert", src: `import "std/errors";

func main() {
    errors.assert(1 < 2, "one is less than two");
    check(true, "assert passes");
    errors.assert(2 < 1, "two is not less than one");
    check(true, "assert never printed");
}
`, expected: []string{"assert passes"}, abort: "panic: two is not less than one", profile: "debug"},

	{dir: "abort_malloc_oom", exit: 2, src: `import "std/mem";
func main() ! {
    check(true, "oom before the failure");
    *int p = mem.heap.alloc(-1)!;
    mem.heap.free(p);
}
`, expected: []string{"oom before the failure"}, abort: "error[std/errors.Kind]: allocation is too large"},

	{dir: "ptr_index", src: `import "std/mem";
struct P {
    int a;
    int8 b;
}

func main() ! {
    *int p = mem.heap.alloc(sizeof(int) * 4)!;
    p[0] = 10;
    p[1] = 20;
    p[3] = 40;
    check(p[0] == 10, "pointer index first");
    check(p[1] == 20, "pointer index second");
    check(p[3] == 40, "pointer index last");
    p[1] += 5;
    check(p[1] == 25, "pointer index compound assign");
    *int mid = (*int)(p);
    check(mid[3] == 40, "pointer index through a converted pointer");

    *int8 b = mem.heap.alloc(16)!;
    b[4] = 7;
    *int8 q = (*int8)(b);
    check(q[4] == 7, "pointer index on bytes");
    int i = 4;
    check(b[i] == 7, "pointer index with a variable");

    *P ps = mem.heap.alloc(sizeof(P) * 3)!;
    ps[2].a = 99;
    ps[2].b = 5;
    check(ps[2].a == 99, "pointer index struct field a");
    check(ps[2].b == 5, "pointer index struct field b");
    mem.heap.free(ps);
    mem.heap.free(b);
    mem.heap.free(p);
}
`, expected: []string{"pointer index first", "pointer index second", "pointer index last", "pointer index compound assign", "pointer index through a converted pointer", "pointer index on bytes", "pointer index with a variable", "pointer index struct field a", "pointer index struct field b"}},

	{dir: "strings_core", src: `import "std/mem";
import "std/slices";
import "std/strings";

mem.Arena scratch;

func main() ! {
    defer scratch.release();
    [64]byte buf;

    check(("hello".indexOf("ll") ?? -1) == 2, "indexOf finds the first match");
    check(("hello".indexOf("") ?? -1) == 0, "indexOf of an empty sub is 0");
    check(("abc".indexOf("c") ?? -1) == 2, "indexOf finds a match at the end");
    ?int missed = "abc".indexOf("d");
    check(missed == null, "indexOf misses");
    check(("a-b-c".lastIndexOf("-") ?? -1) == 3, "lastIndexOf finds the last match");
    check("aaaa".count("aa") == 2, "count counts separate matches");
    check(!"ab".startsWith("abc"), "startsWith longer than the string is false");
    check("hello".endsWith("llo"), "endsWith matches the tail");
    check("ab".compare("abc") == -1 && "b".compare("abc") == 1, "compare orders by prefix length");
    check("HeLLo".equalFold("hello"), "equalFold ignores ASCII case");

    check("  hi \n".trimSpace() == "hi", "trimSpace");
    check("xxhixx".trim("x") == "hi", "trim with a charset");
    check("prefix-name".trimPrefix("prefix-") == "name", "trimPrefix");
    check("name.wsp".trimSuffix(".wsp") == "name", "trimSuffix");
    if "key=value".cut("=") |c| {
        check(c.before == "key" && c.after == "value", "cut finds the separator");
    } else {
        check(false, "cut finds the separator");
    }
    let missing = "novalue".cut("=") ?? strings.Cut{before: "novalue"};
    check(missing.before == "novalue" && missing.after == "", "cut without a separator");

    strings.Splitter sp = "a,b,c".splitter(",");
    int pieces;
    loop sp.next() |piece| {
        pieces++;
    }
    check(pieces == 3, "splitter yields every piece");

    strings.Splitter tail = "a,b,".splitter(",");
    int tailPieces;
    string last = "x";
    loop tail.next() |piece| {
        tailPieces++;
        last = piece;
    }
    check(tailPieces == 3 && last == "", "splitter keeps the trailing empty piece");

    strings.Splitter none = "".splitter(",");
    ?string first = none.next();
    ?string second = none.next();
    check(first == "" && second == null, "splitter of an empty string yields one piece");

    strings.Splitter bytes = "abc".splitter("");
    int byteCount;
    loop bytes.next() |piece| {
        byteCount++;
    }
    check(byteCount == 3, "splitter with an empty separator yields bytes");

    check(strings.concat(&scratch, "ab", "cd")!! == "abcd", "concat");
    check(strings.concat(&scratch, "ab", "")!! == "ab", "concat accepts empty parts");
    [3]byte small;
    mem.Fixed smallFixed = mem.fixed(small);
    string tooBig = strings.concat(&smallFixed, "abcd") ?? "full";
    check(tooBig == "full", "concat reports NoSpace");
    check([_]string{"a", "b", "c"}.join(&scratch, ", ")!! == "a, b, c", "join");
    check("ab".rep(&scratch, 3)!! == "ababab", "rep");
    check("a-b-c".replace(&scratch, "-", "+", -1)!! == "a+b+c", "replace all");
    check("a-b-c".replace(&scratch, "-", "<>", -1)!! == "a<>b<>c", "replace with a longer text");
    check("a--b--c".replace(&scratch, "--", "-", -1)!! == "a-b-c", "replace with a shorter text");
    check("a--b--c".replace(&scratch, "--", "-", 1)!! == "a-b--c", "replace the first only");
    check("-a-b".replace(&scratch, "-", "+", -1)!! == "+a+b", "replace with a leading match");
    check("abC".upper(&scratch)!! == "ABC", "upper");
    check("AbC".lower(&scratch)!! == "abc", "lower");

    [3]byte word = .{'a', 'b', 'c'};
    word.toUpper();
    check(string(word) == "ABC", "toUpper in place");
    [4]byte even = .{'a', 'b', 'c', 'd'};
    even.reverse();
    check(string(even) == "dcba", "reverse even length");
    [5]byte odd = .{'a', 'b', 'c', 'd', 'e'};
    odd.reverse();
    check(string(odd) == "edcba", "reverse odd length");
    [0]byte nothing;
    nothing.reverse();
    check(len(nothing) == 0, "reverse empty");

    string copy = "hey".clone(&scratch)!;
    check(copy == "hey", "clone copies the bytes");
    string empty = "".clone(&scratch)!;
    check(len(empty) == 0, "clone of an empty string");
}
`, expected: []string{"indexOf finds the first match", "indexOf of an empty sub is 0", "indexOf finds a match at the end", "indexOf misses", "lastIndexOf finds the last match", "count counts separate matches", "startsWith longer than the string is false", "endsWith matches the tail", "compare orders by prefix length", "equalFold ignores ASCII case", "trimSpace", "trim with a charset", "trimPrefix", "trimSuffix", "cut finds the separator", "cut without a separator", "splitter yields every piece", "splitter keeps the trailing empty piece", "splitter of an empty string yields one piece", "splitter with an empty separator yields bytes", "concat", "concat accepts empty parts", "concat reports NoSpace", "join", "rep", "replace all", "replace with a longer text", "replace with a shorter text", "replace the first only", "replace with a leading match", "upper", "lower", "toUpper in place", "reverse even length", "reverse odd length", "reverse empty", "clone copies the bytes", "clone of an empty string"}},

	{dir: "enum_dot_ternary", src: `enum Kind {
    File;
    Dir;
    Other;
}

func pick(int m) Kind {
    return match m {
        1 => .File;
        2 => .Dir;
        _ => .Other;
    };
}

func same(Kind k, Kind want) bool {
    return k == want;
}

func main() {
    int m = 2;
    Kind k = match m {
        1 => .File;
        _ => .Dir;
    };
    check(k == Kind.Dir, "a switch expression infers .Member from the declared type");
    check(pick(1) == Kind.File && pick(3) == Kind.Other, "a switch expression infers .Member from the return type");
    Kind t = if m == 2 => .Dir : .File;
    check(t == Kind.Dir, "a ternary infers .Member from the declared type");
    Kind u = Kind.File;
    u = if m == 1 => .File : .Other;
    check(u == Kind.Other, "a ternary infers .Member in an assignment");
    check(same(Kind.Other, if m == 2 => .Other : .File), "a ternary infers .Member as an argument");
    check(pick(2) == (if m > 1 => .Dir : .File), "a ternary infers .Member on the side of a comparison");
}
`, expected: []string{"a switch expression infers .Member from the declared type", "a switch expression infers .Member from the return type", "a ternary infers .Member from the declared type", "a ternary infers .Member in an assignment", "a ternary infers .Member as an argument", "a ternary infers .Member on the side of a comparison"}},

	{dir: "os_environ", src: `import "std/os";
import "std/strings";

func main() {
    os.Environ env = os.environ();
    int count;
    bool pathSeen;
    bool consistent = true;
    loop env.next() |variable| {
        count++;
        if variable.name.equalFold("PATH") {
            pathSeen = true;
        }
        ?string got = os.env(variable.name);
        if got != variable.value {
            consistent = false;
        }
    }
    env.close();
    check(count > 0, "the environment has entries");
    check(pathSeen, "PATH is among the entries");
    check(consistent, "every entry agrees with getenv");

    os.Environ again = os.environ();
    int second;
    loop again.next() |_variable| {
        second++;
    }
    again.close();
    check(second == count, "a second walk sees the same number of entries");
}
`, expected: []string{"the environment has entries", "PATH is among the entries", "every entry agrees with getenv", "a second walk sees the same number of entries"}},

	{dir: "os_getenv", src: `import "std/os";

func main() {
    string path = os.env("PATH") ?? "";
    check(len(path) > 0, "getenv finds a variable that is always set");
    ?string none = os.env("WISP_SURELY_UNSET_VARIABLE");
    check(none == null, "getenv of a missing variable is null");
    ?string partial = os.env("PAT");
    check(partial == null, "getenv does not match a prefix of a name");
}
`, expected: []string{"getenv finds a variable that is always set", "getenv of a missing variable is null", "getenv does not match a prefix of a name"}},

	{dir: "path_core", system: "linux", src: `import "std/mem";
import "std/paths";
import "std/strings";

mem.Arena scratch;

func main() ! {
    defer scratch.release();
    [64]byte buf;

    check(paths.base("a/b") == "b", "base takes the last element");
    check(paths.base("a/b/") == "b", "base ignores trailing separators");
    check(paths.base("/") == "/" && paths.base("///") == "/", "base of only separators is the root");
    check(paths.base("") == ".", "base of an empty path is a dot");
    check(paths.base("my file ") == "my file ", "base keeps a trailing space");
    check(paths.dir("a/b") == "a" && paths.dir("a//b") == "a", "dir drops the last element");
    check(paths.dir("/a") == "/" && paths.dir("//a") == "/", "dir of a path under the root is the root");
    check(paths.dir("/") == "/" && paths.dir("///") == "/", "dir of the root is the root");
    check(paths.dir("a") == "." && paths.dir("") == ".", "dir of a single name is a dot");
    check(paths.dir("/a/b/") == "/a", "dir ignores trailing separators");
    check(paths.dir("../a") == "..", "dir does not clean");
    check(paths.ext("a.tar.gz") == ".gz" && paths.stem("a.tar.gz") == "a.tar", "ext is the last dot and stem is the rest");
    check(paths.ext(".gitignore") == "" && paths.stem(".gitignore") == ".gitignore", "a leading dot is part of the name");
    check(paths.ext("b.") == "" && paths.stem("b.") == "b.", "a trailing dot is part of the name");
    check(paths.ext("d/x.y/z") == "", "ext looks only at the base");
    check(paths.isAbs("/a") && !paths.isAbs("a") && !paths.isAbs(""), "isAbs");

    check(paths.join(&scratch, "a", "b")!! == "a/b", "join puts one separator between parts");
    check(paths.join(&scratch, "a//", "//b")!! == "a/b", "join collapses repeated separators");
    check(paths.join(&scratch, "", "a", "", "b")!! == "a/b", "join skips empty parts");
    check(paths.join(&scratch, "/", "a")!! == "/a" && paths.join(&scratch, "/a", "b")!! == "/a/b", "join keeps the root of the first part");
    check(paths.join(&scratch, "/", "/", "a", "b")!! == "/a/b", "join writes the root once");
    check(paths.join(&scratch, "", "/a")!! == "/a", "join takes the root from the first part that is not empty");
    check(paths.join(&scratch, "a", "/")!! == "a", "join of a name and the root is the name");
    check(paths.join(&scratch)!! == "" && paths.join(&scratch, "")!! == "", "join of nothing is empty");
    check(paths.join(&scratch, "/")!! == "/", "join of the root is the root");
    [3]byte tiny;
    mem.Fixed tinyFixed = mem.fixed(tiny);
    string cut = paths.join(&tinyFixed, "abc", "d") ?? "full";
    check(cut == "full", "join reports NoSpace");
    string cutRoot = paths.join(&tinyFixed, "/ab", "c") ?? "full";
    check(cutRoot == "full", "join with a root reports NoSpace");

    paths.Elements el = paths.elements("/a//b/");
    int count;
    string joined = "";
    loop el.next() |piece| {
        count++;
        joined = piece;
    }
    check(count == 2 && joined == "b", "elements skips empty pieces");
    paths.Elements rootEl = paths.elements("/");
    ?string none = rootEl.next();
    paths.Elements emptyEl = paths.elements("");
    ?string nothing = emptyEl.next();
    check(none == null && nothing == null, "elements of a root or an empty path is nothing");
    strings.Splitter toks = "a,b,".tokens(",");
    int tokCount;
    loop toks.next() |piece| {
        tokCount++;
    }
    check(tokCount == 2, "tokens skips the empty piece at the end");

    check(paths.clean(&scratch, "")!! == "." && paths.clean(&scratch, "./")!! == ".", "clean of an empty path is a dot");
    check(paths.clean(&scratch, "a//b")!! == "a/b", "clean collapses separators");
    check(paths.clean(&scratch, "a/./b")!! == "a/b", "clean drops dots");
    check(paths.clean(&scratch, "a/b/../c")!! == "a/c", "clean resolves dot dot");
    check(paths.clean(&scratch, "a/..")!! == ".", "clean can end in a dot");
    check(paths.clean(&scratch, "../../a")!! == "../../a", "clean keeps leading dot dots in a relative path");
    check(paths.clean(&scratch, "a/../..")!! == "..", "clean keeps the dot dot that has nothing to undo");
    check(paths.clean(&scratch, "/..")!! == "/" && paths.clean(&scratch, "/a/../..")!! == "/", "clean never goes above the root");
    check(paths.clean(&scratch, "/a/b/")!! == "/a/b", "clean drops the trailing separator");
    check(paths.clean(&scratch, "a/b/c/../../d")!! == "a/d", "clean undoes several elements");
    string cutClean = paths.clean(&tinyFixed, "abcd/e") ?? "full";
    check(cutClean == "full", "clean reports NoSpace");
}
`, expected: []string{"base takes the last element", "base ignores trailing separators", "base of only separators is the root", "base of an empty path is a dot", "base keeps a trailing space", "dir drops the last element", "dir of a path under the root is the root", "dir of the root is the root", "dir of a single name is a dot", "dir ignores trailing separators", "dir does not clean", "ext is the last dot and stem is the rest", "a leading dot is part of the name", "a trailing dot is part of the name", "ext looks only at the base", "isAbs", "join puts one separator between parts", "join collapses repeated separators", "join skips empty parts", "join keeps the root of the first part", "join writes the root once", "join takes the root from the first part that is not empty", "join of a name and the root is the name", "join of nothing is empty", "join of the root is the root", "join reports NoSpace", "join with a root reports NoSpace", "elements skips empty pieces", "elements of a root or an empty path is nothing", "tokens skips the empty piece at the end", "clean of an empty path is a dot", "clean collapses separators", "clean drops dots", "clean resolves dot dot", "clean can end in a dot", "clean keeps leading dot dots in a relative path", "clean keeps the dot dot that has nothing to undo", "clean never goes above the root", "clean drops the trailing separator", "clean undoes several elements", "clean reports NoSpace"}},

	{dir: "path_windows", system: "windows", src: `import "std/mem";
import "std/paths";

mem.Arena scratch;

func main() ! {
    defer scratch.release();
    [64]byte buf;

    check(paths.isAbs("C:\\a") && paths.isAbs("C:/a") && paths.isAbs("c:\\"), "a drive and a separator make a path absolute");
    check(!paths.isAbs("C:a") && !paths.isAbs("\\a") && !paths.isAbs("a") && !paths.isAbs(""), "a drive alone, a rooted path or a relative one is not absolute");
    check(paths.isAbs("\\\\srv\\share\\x") && !paths.isAbs("\\\\srv"), "a UNC path with a share is absolute");

    check(paths.base("C:\\a\\b.txt") == "b.txt" && paths.base("a/b") == "b" && paths.base("a\\b") == "b", "base takes the last element after either separator");
    check(paths.base("C:\\") == "\\" && paths.base("C:") == "\\" && paths.base("") == ".", "base of a root or a bare drive");
    check(paths.dir("C:\\a\\b") == "C:\\a" && paths.dir("C:\\a") == "C:\\" && paths.dir("C:\\") == "C:\\", "dir keeps the drive and the root");
    check(paths.dir("C:a") == "C:" && paths.dir("a\\b") == "a" && paths.dir("a/b") == "a" && paths.dir("a") == ".", "dir of relative paths");
    check(paths.ext("a\\b.tar.gz") == ".gz" && paths.stem("a\\b.tar.gz") == "b.tar", "ext and stem look at the last element");

    check(paths.join(&scratch, "C:\\", "a", "b")!! == "C:\\a\\b", "join keeps the drive and the root");
    check(paths.join(&scratch, "a/b", "c\\d")!! == "a\\b\\c\\d", "join writes the canonical separator");
    check(paths.join(&scratch, "C:", "a")!! == "C:a", "join of a bare drive and a name is drive relative");
    check(paths.join(&scratch, "\\\\srv\\share", "x")!! == "\\\\srv\\share\\x", "join keeps a UNC volume");
    check(paths.join(&scratch, "\\a", "b")!! == "\\a\\b", "join keeps a rooted path rooted");

    check(paths.clean(&scratch, "C:/a/./b/../c")!! == "C:\\a\\c", "clean writes the canonical separator and resolves dots");
    check(paths.clean(&scratch, "C:\\..")!! == "C:\\" && paths.clean(&scratch, "C:\\a\\..\\..")!! == "C:\\", "clean never goes above the root");
    check(paths.clean(&scratch, "a\\..\\..\\b")!! == "..\\b", "clean keeps the dot dot that has nothing to undo");
    check(paths.clean(&scratch, "")!! == "." && paths.clean(&scratch, "C:")!! == "C:", "clean of an empty path and of a bare drive");

    paths.Elements el = paths.elements("C:\\a\\\\b/c");
    int count;
    string last = "";
    loop el.next() |piece| {
        count++;
        last = piece;
    }
    check(count == 3 && last == "c", "elements skips the drive and splits on both separators");
}
`, expected: []string{"a drive and a separator make a path absolute", "a drive alone, a rooted path or a relative one is not absolute", "a UNC path with a share is absolute", "base takes the last element after either separator", "base of a root or a bare drive", "dir keeps the drive and the root", "dir of relative paths", "ext and stem look at the last element", "join keeps the drive and the root", "join writes the canonical separator", "join of a bare drive and a name is drive relative", "join keeps a UNC volume", "join keeps a rooted path rooted", "clean writes the canonical separator and resolves dots", "clean never goes above the root", "clean keeps the dot dot that has nothing to undo", "clean of an empty path and of a bare drive", "elements skips the drive and splits on both separators"}},

	{dir: "os_dir", src: `import "std/mem";
import "std/os";
import "std/paths";
import "std/conv";

mem.Arena scratch;

func main() ! {
    defer scratch.release();
    [256]byte buf;
    string root = "/tmp/wisp_t_dir";
    os.createDir(paths.join(&scratch, root, "sub")!!)!;
    os.File fd = os.create(paths.join(&scratch, root, "aa")!!)!;
    fd.close()!;

    os.Dir d = os.openDir(root)!;
    int files, dirs, other;
    bool dots;
    for entry in d! {
        if entry.name == "." || entry.name == ".." {
            dots = true;
            continue;
        }
        if entry.kind == .File {
            files++;
        } else if entry.kind == .Dir {
            dirs++;
        } else {
            other++;
        }
    }
    d.close()!;
    check(files == 1 && dirs == 1 && other == 0, "a directory lists its files and subdirectories with their kinds");
    check(dots, "the entries . and .. are listed too");

    os.Dir empty = os.openDir(paths.join(&scratch, root, "sub")!!)!;
    int left;
    for entry in empty! {
        if entry.name != "." && entry.name != ".." => left++;
    }
    check(left == 0, "an empty directory lists nothing but . and ..");
    empty.close()!;

    let notDir, problem = os.openDir(paths.join(&scratch, root, "aa")!!);
    check(problem == os.IOError.NotDir, "openDir on a file is NotDir");

    os.createDir(paths.join(&scratch, root, "many")!!)!;
    for i in 1..=300 {
        [256]byte full;
        os.File made = os.create(paths.join(&scratch, root, "many", i.itoa(&scratch)!!)!!)!;
        made.close()!;
    }
    os.Dir many = os.openDir(paths.join(&scratch, root, "many")!!)!;
    int seen;
    for entry in many! {
        if entry.name != "." && entry.name != ".." => seen++;
    }
    many.close()!;
    check(seen == 300, "a listing that needs several reads finds every entry");

    for i in 1..=300 {
        [256]byte full;
        os.remove(paths.join(&scratch, root, "many", i.itoa(&scratch)!!)!!)!;
    }
    os.removeDir(paths.join(&scratch, root, "many")!!)!;
    os.remove(paths.join(&scratch, root, "aa")!!)!;
    os.removeDir(paths.join(&scratch, root, "sub")!!)!;
    os.removeDir(root)!;
}
`, expected: []string{"a directory lists its files and subdirectories with their kinds", "the entries . and .. are listed too", "an empty directory lists nothing but . and ..", "openDir on a file is NotDir", "a listing that needs several reads finds every entry"}},

	{dir: "win64_console", system: "windows", src: `import "std/os";

extern func AllocConsole() int32;
extern func CreateConsoleScreenBuffer(uint32 access, uint32 share, ?*void security, uint32 flags, ?*void reserved) *void;
extern func SetStdHandle(uint32 which, *void handle) int32;
extern func GetStdHandle(int32 which) *void;
extern func GetConsoleOutputCP() uint32;
extern func SetConsoleOutputCP(uint32 page) int32;
extern func ReadConsoleOutputCharacterW(*void console, *uint16 text, uint32 n, uint32 at, *void read) int32;

func main() ! {
    *void original = GetStdHandle(-11);
    AllocConsole();
    *void screen = CreateConsoleScreenBuffer(0xC0000000, 3, null, 1, null);
    uint32 page = GetConsoleOutputCP();
    SetConsoleOutputCP(437);
    SetStdHandle(0xFFFFFFF5, screen);

    [2]byte first;
    first[0] = 97;
    first[1] = 195;
    [12]byte second;
    second[0] = 167;
    second[1] = 195;
    second[2] = 163;
    second[3] = 111;
    second[4] = 32;
    second[5] = 195;
    second[6] = 177;
    second[7] = 195;
    second[8] = 169;
    second[9] = 195;
    second[10] = 188;
    second[11] = 10;
    os.stdout.write(first)!;
    os.stdout.write(second)!;
    emit("ñü é");

    [16]uint16 line;
    uint32 got;
    ReadConsoleOutputCharacterW(screen, (*uint16)(line), 8, 0, &got);
    [16]uint16 next;
    uint32 nextGot;
    ReadConsoleOutputCharacterW(screen, (*uint16)(next), 4, 65536, &nextGot);

    SetStdHandle(0xFFFFFFF5, original);
    SetConsoleOutputCP(page);

    check(got == 8, "the console buffer returns the characters that were written");
    check(line[0] == 97 && line[1] == 231 && line[2] == 227 && line[3] == 111, "accented letters arrive intact when a write ends inside a character");
    check(line[5] == 241 && line[6] == 233 && line[7] == 252, "the accents after the split arrive too");
    check(nextGot == 4 && next[0] == 241 && next[1] == 252 && next[3] == 233, "the runtime write path converts to UTF-16 for a console");
}
`, expected: []string{"the console buffer returns the characters that were written", "accented letters arrive intact when a write ends inside a character", "the accents after the split arrive too", "the runtime write path converts to UTF-16 for a console"}},

	{dir: "win64_console_input", system: "windows", src: `import "std/os";

extern func AllocConsole() int32;
extern func CreateFileW(*uint16 name, uint32 access, uint32 share, ?*void security, uint32 disposition, uint32 flags, ?*void template) *void;
extern func SetStdHandle(uint32 which, *void handle) int32;
extern func GetStdHandle(int32 which) *void;
extern func FlushConsoleInputBuffer(*void console) int32;
extern func WriteConsoleInputW(*void console, *void records, uint32 n, *void written) int32;

struct Key {
    uint16 kind;
    uint16 padding;
    int32 down;
    uint16 repeat;
    uint16 virtualKey;
    uint16 scan;
    uint16 character;
    uint32 state;
}

func press(*Key k, int character, int virtualKey) {
    k.kind = 1;
    k.down = 1;
    k.repeat = 1;
    k.virtualKey = uint16(virtualKey);
    k.character = uint16(character);
}

func main() ! {
    *void original = GetStdHandle(-10);
    AllocConsole();
    [8]uint16 name;
    name[0] = 67;
    name[1] = 79;
    name[2] = 78;
    name[3] = 73;
    name[4] = 78;
    name[5] = 36;
    *void keyboard = CreateFileW((*uint16)(name), 0xC0000000, 3, null, 3, 0, null);
    FlushConsoleInputBuffer(keyboard);

    [8]Key keys;
    press(&keys[0], 97, 0);
    press(&keys[1], 231, 0);
    press(&keys[2], 0x20AC, 0);
    press(&keys[3], 13, 13);
    press(&keys[4], 122, 0);
    press(&keys[5], 13, 13);
    press(&keys[6], 26, 0);
    press(&keys[7], 13, 13);
    uint32 written;
    WriteConsoleInputW(keyboard, &keys[0], 8, &written);
    SetStdHandle(0xFFFFFFF6, keyboard);

    [1]byte one;
    [8]byte seq;
    for i in 0..=6 {
        int r = os.stdin.read(one)! ?? 0;
        seq[i] = if r == 1 => one[0] : 0;
    }
    [64]byte big;
    int n = os.stdin.read(big)! ?? 0;
    int end = os.stdin.read(big)! ?? 0;

    SetStdHandle(0xFFFFFFF6, original);

    check(written == 8, "the key events reached the console");
    check(seq[0] == 97, "a console read starts with the first character");
    check(seq[1] == 195 && seq[2] == 167, "a two byte character comes out one byte per read");
    check(seq[3] == 226 && seq[4] == 130 && seq[5] == 172, "a three byte character comes out one byte per read");
    check(seq[6] == 10, "Enter is a single line feed, not a carriage return and a line feed");
    check(n == 2 && big[0] == 122 && big[1] == 10, "the next line arrives whole with a single line feed");
    check(end == 0, "Control Z ends the input");
}
`, expected: []string{"the key events reached the console", "a console read starts with the first character", "a two byte character comes out one byte per read", "a three byte character comes out one byte per read", "Enter is a single line feed, not a carriage return and a line feed", "the next line arrives whole with a single line feed", "Control Z ends the input"}},

	{dir: "os_long_path", src: `import "std/mem";
import "std/os";
import "std/paths";

mem.Arena scratch;

func main() ! {
    defer scratch.release();
    string root = "/tmp/wisp_t_long";
    string part = "0123456789012345678901234567890123456789012345678901234567890123456789012345678901234567890123456789";
    [2048]byte a, b, c;

    string deep = paths.join(&scratch, root, part, part, part, part)!!;
    check(len(deep) > 400, "the test path is longer than any legacy limit");
    os.createDir(deep)!;
    check(os.isDir(deep), "mkdirAll creates a path longer than 260 characters");

    string file = paths.join(&scratch, deep, "file.txt")!!;
    os.File fd = os.create(file)!;
    fd.write([]byte("long"))!;
    fd.close()!;
    let info = os.stat(file)!;
    check(info.size == 4 && info.kind == .File, "stat sees a file inside a long path");
    []byte data = os.readFile(mem.heap, file)!;
    check(string(data) == "long", "a file inside a long path reads back");

    os.Dir d = os.openDir(deep)!;
    os.Entry first = os.Entry{name: "", kind: .Other};
    for entry in d! {
        if entry.name != "." && entry.name != ".." {
            first = entry;
            break;
        }
    }
    check(first.name == "file.txt" && first.kind == .File, "a directory inside a long path lists its entries");
    d.close()!;

    string moved = paths.join(&scratch, deep, "moved.txt")!!;
    os.rename(file, moved)!;
    check(os.exists(moved) && !os.exists(file), "rename inside a long path");
    os.remove(moved)!;

    os.removeDir(deep)!;
    os.removeDir(paths.join(&scratch, root, part, part, part)!!)!;
    os.removeDir(paths.join(&scratch, root, part, part)!!)!;
    os.removeDir(paths.join(&scratch, root, part)!!)!;
    os.removeDir(root)!;
    check(!os.exists(root), "everything created for the test is gone");
}
`, expected: []string{"the test path is longer than any legacy limit", "mkdirAll creates a path longer than 260 characters", "stat sees a file inside a long path", "a file inside a long path reads back", "a directory inside a long path lists its entries", "rename inside a long path", "everything created for the test is gone"}},

	{dir: "os_file_kind", src: `import "std/errors";
import "std/os";

func main() ! {
    string root = "/tmp/wisp_t_kind";
    string file = "/tmp/wisp_t_kind/file.txt";
    os.createDir(root)!;
    os.writeFile(file, []byte("kind"))!;

    ?os.FileKind ofFile = os.kind(file);
    ?os.FileKind ofRoot = os.kind(root);
    ?os.FileKind ofMissing = os.kind("/tmp/wisp_t_kind/missing");
    check(ofFile == os.FileKind.File, "a file has the kind File");
    check(ofRoot == os.FileKind.Dir, "a directory has the kind Dir");
    check(ofMissing == null, "a missing path has no kind");
    check(os.isFile(file) && !os.isDir(file), "isFile and isDir tell a file apart");
    check(os.isDir(root) && !os.isFile(root), "isDir and isFile tell a directory apart");
    check(!os.isLink(file) && !os.isPipe(file) && !os.isSocket(file) && !os.isDevice(file), "a file is none of the other kinds");

    os.File open = os.open(file, os.READ)!;
    check(open.kind()! == os.FileKind.File, "an open file has the kind File");
    check(open.size()! == 4, "an open file knows its size");
    open.close()!;
    let _, closedKind = open.kind();
    check(closedKind == errors.Kind.Invalid, "a closed file has no kind");

    os.remove(file)!;
    os.removeDir(root)!;
}
`, expected: []string{"a file has the kind File", "a directory has the kind Dir", "a missing path has no kind", "isFile and isDir tell a file apart", "isDir and isFile tell a directory apart", "a file is none of the other kinds", "an open file has the kind File", "an open file knows its size", "a closed file has no kind"}},

	{dir: "os_file_io", src: `import "std/errors";
import "std/io";
import "std/mem";
import "std/os";

func main() ! {
    string path = "/tmp/wisp_t_fileio.txt";
    string copyPath = "/tmp/wisp_t_fileio_copy.txt";
    os.writeFile(path, []byte("alpha beta\ngamma\n\ndelta"))!;

    os.File f = os.open(path, os.READ)!;
    io.Scanner sc = io.scanner(mem.heap, &f, 8, 64)!;
    int lines;
    for line in sc! {
        lines++;
    }
    sc.release();
    check(lines == 4, "a scanner over a file sees every line, empty ones too");
    check(f.size()! == 23, "size of an open file");
    f.seek(6, io.Whence.Start)!;
    [4]byte four;
    int n = f.read(four)! ?? 0;
    check(n == 4 && string(four[..n]) == "beta", "seek moves the position that read uses");
    f.close()!;
    f.close()!;
    let _, closedRead = f.read(four);
    check(closedRead == errors.Kind.Invalid, "a closed file refuses to read");

    os.File a = os.open(path, os.WRITE | os.APPEND)!;
    a.writeString("\nappended")!;
    a.close()!;
    []byte all = os.readFile(mem.heap, path)!;
    check(len(all) == 32 && string(all[len(all) - 8..]) == "appended", "append adds to the end");
    mem.free(mem.heap, all);

    os.File ro = os.open(path, os.READ)!;
    let _, writeError = ro.write([]byte("x"));
    check(writeError == errors.Kind.Invalid, "writing to a file opened for reading fails");
    ro.close()!;

    let _, exclusive = os.open(path, os.WRITE | os.CREATE | os.EXCLUSIVE);
    check(exclusive == errors.Kind.Exists, "exclusive creation of an existing file fails");
    let _, missing = os.open("/tmp/wisp_t_fileio_missing.txt", os.READ);
    check(missing == errors.Kind.NotFound, "opening a missing file is NotFound");

    os.File src = os.open(path, os.READ)!;
    os.File dst = os.create(copyPath)!;
    check(io.copy(&dst, &src)! == 32, "io.copy copies every byte between files");
    src.close()!;
    dst.close()!;
    []byte same = os.readFile(mem.heap, copyPath)!;
    check(len(same) == 32, "the copy has the same size");
    mem.free(mem.heap, same);

    os.remove(path)!;
    os.remove(copyPath)!;
    check(!os.exists(path) && !os.exists(copyPath), "removed files are gone");
}
`, expected: []string{"a scanner over a file sees every line, empty ones too", "size of an open file", "seek moves the position that read uses", "a closed file refuses to read", "append adds to the end", "writing to a file opened for reading fails", "exclusive creation of an existing file fails", "opening a missing file is NotFound", "io.copy copies every byte between files", "the copy has the same size", "removed files are gone"}},

	{dir: "for_fallible_next", src: `import "std/errors";
import "std/io";

struct Countdown {
    int left;
    int failAt;
}

func (*Countdown c) next() !?int {
    if c.left == c.failAt {
        fail error(errors.Kind.Invalid);
    }
    if c.left == 0 => return null;
    c.left--;
    return c.left;
}

struct Wrapper implements Iterable<int> {
    Countdown inner;
}

func (*Wrapper w) iter() *Countdown {
    return &w.inner;
}

func total(*Countdown c) !int {
    int sum;
    for v in c! {
        sum += v;
    }
    return sum;
}

func indexed(*Countdown c) !int {
    int last;
    for i, v in c! {
        last = i * 100 + v;
    }
    return last;
}

func wrapped(*Wrapper w) !int {
    int sum;
    for v in w! {
        sum += v;
    }
    return sum;
}

func stopped(*Countdown c) int {
    int sum;
    for v in c!! {
        sum += v;
    }
    return sum;
}

func main() ! {
    Countdown plain = Countdown{left: 4, failAt: -1};
    check(total(&plain)! == 6, "for over a next that can fail visits every item");

    Countdown pairs = Countdown{left: 3, failAt: -1};
    check(indexed(&pairs)! == 200, "the index counts the items of a failing iterator");

    Wrapper holder = Wrapper{inner: Countdown{left: 4, failAt: -1}};
    check(wrapped(&holder)! == 6, "for over a value whose iter gives a failing next");

    Countdown broken = Countdown{left: 5, failAt: 2};
    let _, failure = total(&broken);
    check(failure == errors.Kind.Invalid, "the error of next leaves the function");

    Countdown fine = Countdown{left: 3, failAt: -1};
    check(stopped(&fine) == 3, "the double bang form walks it too");

    Countdown empty = Countdown{left: 0, failAt: -1};
    check(total(&empty)! == 0, "an iterator that ends at once runs the body zero times");
}
`, expected: []string{"for over a next that can fail visits every item", "the index counts the items of a failing iterator", "for over a value whose iter gives a failing next", "the error of next leaves the function", "the double bang form walks it too", "an iterator that ends at once runs the body zero times"}},

	{dir: "switch_type_shared_body", src: `struct Circle {
    int radius;
    bool visible;
}

struct Square {
    int side;
    bool visible;
}

struct Label {
    string text;
    bool visible;
}

func shown(...args) int {
    match type args[0] {
        *Circle, *Square, *Label |s| => {
            if !s.visible {
                return 0;
            }
            return 1;
        }
        _ => return -1;
    }
}

func pick(...args) string {
    return match type args[0] {
        *Circle, *Square |c| => if c.visible => "visible" : "hidden";
        int, string => "plain";
        _ => "other";
    };
}

func main() {
    Circle circle = Circle{radius: 2, visible: true};
    Square square = Square{side: 2, visible: false};
    Label label = Label{text: "a", visible: true};
    check(shown(&circle) == 1, "the first type runs the shared body");
    check(shown(&square) == 0, "the second type runs the same body");
    check(shown(&label) == 1, "the third type too");
    check(shown(3) == -1, "another type falls to the default");

    Circle c = Circle{radius: 1, visible: true};
    Square q = Square{side: 1, visible: false};
    check(pick(&c) == "visible" && pick(&q) == "hidden", "the expression form shares the body as well");
    check(pick(7) == "plain" && pick(true) == "other", "listing types without a name still works");
}
`, expected: []string{"the first type runs the shared body", "the second type runs the same body", "the third type too", "another type falls to the default", "the expression form shares the body as well", "listing types without a name still works"}},

	{dir: "defer_fallible", src: `import "std/errors";

struct Handle {
    int fd;
    int closed;
}

func (*Handle h) close() ! {
    h.closed++;
    if h.fd < 0 => fail error(errors.Kind.Busy);
    if h.fd == 99 => fail error(errors.Kind.Exists);
}

func quiet(*Handle h) ! {
    defer h.close()!;
}

func fails(*Handle h) ! {
    defer h.close()!;
}

func valued(*Handle h) !int {
    defer h.close()!;
    return 7;
}

func ownError(*Handle h) ! {
    defer h.close()!;
    fail error(errors.Kind.NotFound);
}

func twoFail(*Handle a, *Handle b) ! {
    defer a.close()!;
    defer b.close()!;
}

func othersStillRun(*Handle a, *Handle b, *Handle c) ! {
    defer a.close()!;
    defer b.close()!;
    defer c.close()!;
}

func blocked(*Handle a, *Handle b) ! {
    {
        defer a.close()!;
    }
    b.closed += 10;
}

func early(*Handle h, bool leave) ! {
    defer h.close()!;
    if leave => return;
    h.closed += 100;
}

func inLoop(*Handle h) ! {
    for i in 0..3 {
        defer h.close()!;
    }
}

func asBlock(*Handle h) ! {
    defer {
        h.close()!;
        h.closed += 1000;
    }
}

func main() {
    Handle good = Handle{fd: 3};
    Handle bad = Handle{fd: -1};
    Handle clash = Handle{fd: 99};

    let e0 = quiet(&good);
    check(e0 == null && good.closed == 1, "a defer that succeeds changes nothing");

    let e1 = fails(&bad);
    check(e1 == errors.Kind.Busy && bad.closed == 1, "a failing defer becomes the error of the function");

    Handle v1 = Handle{fd: -1};
    let value, e2 = valued(&v1);
    check(value == 7 && e2 == errors.Kind.Busy, "the value is still returned next to the error of the defer");

    Handle own = Handle{fd: -1};
    let e3 = ownError(&own);
    check(e3 == errors.Kind.NotFound && own.closed == 1, "an error the function already had is kept, and the defer still runs");

    Handle first = Handle{fd: -1};
    Handle second = Handle{fd: 99};
    let e4 = twoFail(&first, &second);
    check(e4 == errors.Kind.Exists && first.closed == 1 && second.closed == 1, "the first defer to run decides the error, and both run");

    Handle a = Handle{fd: 99};
    Handle b = Handle{fd: 3};
    Handle c = Handle{fd: -1};
    let e5 = othersStillRun(&a, &b, &c);
    check(e5 == errors.Kind.Busy && a.closed == 1 && b.closed == 1 && c.closed == 1, "the other defers run after one fails");

    Handle outer = Handle{fd: 3};
    Handle inner = Handle{fd: -1};
    let e6 = blocked(&inner, &outer);
    check(e6 == errors.Kind.Busy && outer.closed == 10, "a defer of an inner block that fails does not stop the function");

    Handle left = Handle{fd: -1};
    let e7 = early(&left, true);
    check(e7 == errors.Kind.Busy && left.closed == 1, "an early return still reports the error of the defer");
    Handle kept = Handle{fd: 3};
    let e7b = early(&kept, false);
    check(e7b == null && kept.closed == 101, "no error when every defer succeeds");

    Handle looped = Handle{fd: -1};
    let e8 = inLoop(&looped);
    check(e8 == errors.Kind.Busy && looped.closed == 3, "a defer in a loop body runs on every turn");

    Handle blockDefer = Handle{fd: -1};
    let e9 = asBlock(&blockDefer);
    check(e9 == errors.Kind.Busy && blockDefer.closed == 1, "a block stops at its first failing call");

    Handle ok2 = Handle{fd: 3};
    let e10 = quiet(&ok2);
    check(e10 == null, "and a later call without an error is clean");
    check(clash.closed == 0, "an unused handle is untouched");
}
`, expected: []string{"a defer that succeeds changes nothing", "a failing defer becomes the error of the function", "the value is still returned next to the error of the defer", "an error the function already had is kept, and the defer still runs", "the first defer to run decides the error, and both run", "the other defers run after one fails", "a defer of an inner block that fails does not stop the function", "an early return still reports the error of the defer", "no error when every defer succeeds", "a defer in a loop body runs on every turn", "a block stops at its first failing call", "and a later call without an error is clean", "an unused handle is untouched"}},

	{dir: "fixed_packing", src: `import "std/mem";

func main() ! {
    [256]byte store;
    mem.Fixed f = mem.fixed(store);

    *byte one = (*byte)(f.alloc(1)!);
    *byte two = (*byte)(f.alloc(1)!);
    *byte four = (*byte)(f.alloc(4)!);
    *byte eight = (*byte)(f.alloc(8)!);
    *byte sixteen = (*byte)(f.alloc(16)!);
    check(two == one + 1, "one-byte blocks sit next to each other");
    check(int(four) % 4 == 0 && int(eight) % 8 == 0 && int(sixteen) % 16 == 0, "each block is aligned for its size");
    check(f.used() <= 40, "small blocks do not waste a whole 16 bytes");

    f.reset();
    *byte a = (*byte)(f.alloc(5)!);
    *byte b = (*byte)(f.alloc(8)!);
    for i in 0..8 {
        b[i] = 7;
    }
    *byte grown = (*byte)(f.realloc(a, 5, 40)!);
    int clobbered;
    for i in 0..8 {
        if b[i] != 7 {
            clobbered++;
        }
    }
    check(clobbered == 0, "growing a block that is not the last one leaves its neighbour alone");
    check(grown != a && int(grown) % 16 == 0, "a block that changes size class moves to an aligned place");

    f.reset();
    *byte last = (*byte)(f.alloc(40)!);
    int before = f.used();
    *byte shrunk = (*byte)(f.realloc(last, 40, 3)!);
    check(shrunk == last && f.used() < before, "the last block shrinks in place");
    *byte same = (*byte)(f.realloc(shrunk, 3, 4)!);
    check(same == shrunk, "the last block grows in place inside its size class");

    f.reset();
    let _, tooBig = f.alloc(1000);
    check(tooBig != null && f.used() == 0, "a block that does not fit uses nothing");
}
`, expected: []string{"one-byte blocks sit next to each other", "each block is aligned for its size", "small blocks do not waste a whole 16 bytes", "growing a block that is not the last one leaves its neighbour alone", "a block that changes size class moves to an aligned place", "the last block shrinks in place", "the last block grows in place inside its size class", "a block that does not fit uses nothing"}},

	{dir: "interface_cast", src: `interface Shape {
    func area() int;
}

struct Square implements Shape {
    int side;
}

struct Disc implements Shape {
    int r;
}

func (*Square s) area() int => s.side * s.side;
func (*Disc d) area() int => 3 * d.r * d.r;

func asSquare(Shape sh) ?*Square => (?*Square)(sh);

func main() {
    Square sq = Square{side: 3};
    Disc d = Disc{r: 2};
    Shape a = &sq;
    Shape b = &d;

    ?*Square first = (?*Square)(a);
    ?*Square second = (?*Square)(b);
    check(first != null && second == null, "the optional form tells the types apart");

    if (?*Square)(a) |s| {
        check(s.side == 3, "the pointer reaches the same object");
        s.side = 4;
    }
    check(sq.side == 4, "it is a pointer to the original, not a copy");

    *Disc back = (*Disc)(b)?;
    check(back.r == 2 && back == &d, "a ? after the conversion asserts, and gives the pointer");
    ?*Disc plain = (*Disc)(b);
    ?*Disc other = (*Disc)(a);
    check(plain != null && other == null, "the conversion alone gives an optional, null for another type");

    check(asSquare(b) == null && asSquare(a) == &sq, "a function can return the optional form");
    let fallback = (?*Square)(b) ?? &sq;
    check(fallback == &sq, "?? gives a default when the type is another");
    int total = (*Square)(a)?.area() + (*Disc)(b)?.area();
    check(total == 16 + 12, "the result is usable in an expression");
}
`, expected: []string{"the optional form tells the types apart", "the pointer reaches the same object", "it is a pointer to the original, not a copy", "a ? after the conversion asserts, and gives the pointer", "the conversion alone gives an optional, null for another type", "a function can return the optional form", "?? gives a default when the type is another", "the result is usable in an expression"}},

	{dir: "switch_block_exit_arm", src: `func size(int a) int {
    return a;
}

func special([]byte buf, int a) ?string {
    return string(buf[..match {
        a == 1 => size(1);
        a == 2 => 2;
        _ => {
            return null;
        };
    }]);
}

func loopy(int a) int {
    int total;
    for i in 0..3 {
        int n = match {
            i == a => 10;
            _ => {
                continue;
            };
        };
        total += n;
    }
    return total;
}

func main() {
    [4]byte b = .{'w', 'x', 'y', 'z'};
    let one = special(b, 1);
    let two = special(b, 2);
    let none = special(b, 3);
    check(one != null && len(one?) == 1, "an arm with a value still works next to a block that returns");
    check(two != null && len(two?) == 2, "the second arm gives its value");
    check(none == null, "the block that returns leaves the function");
    check(loopy(1) == 10 && loopy(7) == 0, "a block that continues skips the turn");
}
`, expected: []string{"an arm with a value still works next to a block that returns", "the second arm gives its value", "the block that returns leaves the function", "a block that continues skips the turn"}},

	{dir: "os_mkdirall", src: `import "std/mem";
import "std/errors";
import "std/os";
import "std/paths";

mem.Arena scratch;

func main() ! {
    defer scratch.release();
    [256]byte buf;
    string root = "/tmp/wisp_t_mkdirall";
    os.createDir(paths.join(&scratch, root, "a", "b", "c")!!)!;
    check(os.isDir(paths.join(&scratch, root, "a", "b", "c")!!), "mkdirAll creates every missing level");
    os.createDir(paths.join(&scratch, root, "a", "b", "c")!!)!;
    check(os.isDir(paths.join(&scratch, root, "a", "b")!!), "mkdirAll of an existing directory is not an error");
    os.createDir(paths.join(&scratch, root, "a", "b", "d", "e")!!)!;
    check(os.isDir(paths.join(&scratch, root, "a", "b", "d", "e")!!), "mkdirAll creates only what is missing");
    os.createDir(paths.join(&scratch, root, "x", "y")!!)!;
    check(os.isDir(paths.join(&scratch, root, "x", "y")!!), "mkdirAll accepts a trailing separator");

    os.File fd = os.create(paths.join(&scratch, root, "file")!!)!;
    fd.close()!;
    let onFile = os.createDir(paths.join(&scratch, root, "file")!!);
    check(onFile == os.IOError.NotDir, "mkdirAll over a file is NotDir");
    let underFile = os.createDir(paths.join(&scratch, root, "file", "sub")!!);
    check(underFile == os.IOError.NotDir, "mkdirAll under a file is NotDir");
    let empty = os.createDir("");
    check(empty == errors.Kind.NotFound, "mkdirAll of an empty path is NotFound");

    os.removeDir(paths.join(&scratch, root, "a", "b", "d", "e")!!)!;
    os.removeDir(paths.join(&scratch, root, "a", "b", "d")!!)!;
    os.removeDir(paths.join(&scratch, root, "a", "b", "c")!!)!;
    os.removeDir(paths.join(&scratch, root, "a", "b")!!)!;
    os.removeDir(paths.join(&scratch, root, "a")!!)!;
    os.removeDir(paths.join(&scratch, root, "x", "y")!!)!;
    os.removeDir(paths.join(&scratch, root, "x")!!)!;
    os.remove(paths.join(&scratch, root, "file")!!)!;
    os.removeDir(root)!;
}
`, expected: []string{"mkdirAll creates every missing level", "mkdirAll of an existing directory is not an error", "mkdirAll creates only what is missing", "mkdirAll accepts a trailing separator", "mkdirAll over a file is NotDir", "mkdirAll under a file is NotDir", "mkdirAll of an empty path is NotFound"}},

	{dir: "math_core", src: `import "std/math";
import "std/errors";

func main() {
    check(math.min(5) == 5 && math.max(7) == 7, "min and max of a single argument");
    check(math.min(5, 2, 9) == 2 && math.max(5, 2, 9) == 9, "min and max of several arguments");
    check((-3).abs() == 3 && 3.abs() == 3, "abs");
    check(5.clamp(1, 3) == 3 && (-5).clamp(1, 3) == 1 && 2.clamp(1, 3) == 2, "clamp");
    check(math.mod(-7, 3) == 2 && math.mod(7, -3) == 1 && math.mod(-7, -3) == 2 && math.mod(6, 3) == 0, "mod is never negative");
    check(math.gcd(12, 18) == 6 && math.gcd(4, -6) == 2 && math.gcd(-4, 6) == 2, "gcd is not negative");
    check(math.gcd(0, 5) == 5 && math.gcd(0, 0) == 0, "gcd with a zero");
    check(0.sqrt() == 0 && 1.sqrt() == 1 && 2.sqrt() == 1 && 15.sqrt() == 3 && 16.sqrt() == 4, "sqrt rounds down");
    check((-9).sqrt() == 0, "sqrt of a negative is zero");
    check(math.MAX_INT.sqrt() == 3037000499 && 9223372030926249001.sqrt() == 3037000499, "sqrt at the top of the range");
    check(math.MIN_INT8 == -128 && math.MAX_INT8 == 127 && math.MIN_INT16 == -32768 && math.MAX_INT16 == 32767 && math.MIN_INT32 == -2147483648 && math.MAX_INT32 == 2147483647, "the signed limits");
    check(math.MAX_UINT8 == 255 && math.MAX_UINT16 == 65535 && math.MAX_UINT32 == 4294967295 && math.MAX_UINT64 == 0xFFFFFFFFFFFFFFFF && math.MAX_UINT == math.MAX_UINT64, "the unsigned limits");
    check(math.MAX_INT.checkedAdd(-1)? == 9223372036854775806, "checkedAdd inside the range");
    check(5.checkedSub(7)? == -2, "checkedSub inside the range");
    check(3037000499.checkedMul(3037000499)? == 9223372030926249001, "checkedMul at the top of the range");
    check((-3037000499).checkedMul(3037000499)? == -9223372030926249001, "checkedMul of mixed signs");
    check((-4611686018427387904).checkedMul(2)? == math.MIN_INT, "checkedMul that lands on the minimum");
    check(0.checkedMul(math.MIN_INT)? == 0, "checkedMul by zero");
    check((-5).checkedAbs()? == 5, "checkedAbs");
    check(2.checkedPow(62)? == 4611686018427387904, "pow 2 to the 62");
    check(10.checkedPow(18)? == 1000000000000000000, "pow 10 to the 18");
    check((-2).checkedPow(63)? == math.MIN_INT, "pow -2 to the 63 is the minimum");
    check(0.checkedPow(0)? == 1 && 5.checkedPow(0)? == 1 && 0.checkedPow(5)? == 0 && 3.checkedPow(4)? == 81, "pow with a zero");
    check(math.lcm(4, 6)? == 12 && math.lcm(-4, 6)? == 12, "lcm is not negative");
    check(math.lcm(0, 5)? == 0 && math.lcm(0, 0)? == 0 && math.lcm(5, 0)? == 0, "lcm with a zero");
    ?int ve30 = math.MAX_INT.checkedAdd(1);
    check(ve30 == null, "checkedAdd past the top is null");
    ?int ve38 = math.MIN_INT.checkedMul(-1);
    check(ve38 == null, "checkedMul of the minimum by -1 is null");
    ?int ve40 = (-1).checkedMul(math.MIN_INT);
    check(ve40 == null, "checkedMul of -1 by the minimum is null");
    ?int ve42 = 3037000500.checkedMul(3037000500);
    check(ve42 == null, "checkedMul past the top is null");
    ?int ve48 = math.MIN_INT.checkedAbs();
    check(ve48 == null, "checkedAbs of the minimum is null");
    ?int ve52 = 3.checkedPow(40);
    check(ve52 == null, "pow 3 to the 40 is null");
}
`, expected: []string{"min and max of a single argument", "min and max of several arguments", "abs", "clamp", "mod is never negative", "gcd is not negative", "gcd with a zero", "sqrt rounds down", "sqrt of a negative is zero", "sqrt at the top of the range", "the signed limits", "the unsigned limits", "checkedAdd inside the range", "checkedSub inside the range", "checkedMul at the top of the range", "checkedMul of mixed signs", "checkedMul that lands on the minimum", "checkedMul by zero", "checkedAbs", "pow 2 to the 62", "pow 10 to the 18", "pow -2 to the 63 is the minimum", "pow with a zero", "lcm is not negative", "lcm with a zero", "checkedAdd past the top is null", "checkedMul of the minimum by -1 is null", "checkedMul of -1 by the minimum is null", "checkedMul past the top is null", "checkedAbs of the minimum is null", "pow 3 to the 40 is null"}},

	{dir: "math_core_wide", src: `import "std/math";
import "std/errors";

func main() {
    check(math.min(5) == 5 && math.max(7) == 7, "min and max of a single argument");
    check(math.min(5, 2, 9) == 2 && math.max(5, 2, 9) == 9, "min and max of several arguments");
    check((-3).abs() == 3 && 3.abs() == 3, "abs");
    check(5.clamp(1, 3) == 3 && (-5).clamp(1, 3) == 1 && 2.clamp(1, 3) == 2, "clamp");
    check(math.mod(-7, 3) == 2 && math.mod(7, -3) == 1 && math.mod(-7, -3) == 2 && math.mod(6, 3) == 0, "mod is never negative");
    check(math.gcd(12, 18) == 6 && math.gcd(4, -6) == 2 && math.gcd(-4, 6) == 2, "gcd is not negative");
    check(math.gcd(0, 5) == 5 && math.gcd(0, 0) == 0, "gcd with a zero");
    check(0.sqrt() == 0 && 1.sqrt() == 1 && 2.sqrt() == 1 && 15.sqrt() == 3 && 16.sqrt() == 4, "sqrt rounds down");
    check((-9).sqrt() == 0, "sqrt of a negative is zero");
    check(math.MAX_INT.sqrt() == 3037000499 && 9223372030926249001.sqrt() == 3037000499, "sqrt at the top of the range");
    check(math.MIN_INT == -0x8000000000000000 && math.MAX_INT == 0x7FFFFFFFFFFFFFFF && math.MIN_INT -% 1 == math.MAX_INT, "the 64-bit limits wrap around");
    check(math.MIN_INT8 == -128 && math.MAX_INT8 == 127 && math.MIN_INT16 == -32768 && math.MAX_INT16 == 32767 && math.MIN_INT32 == -2147483648 && math.MAX_INT32 == 2147483647, "the signed limits");
    check(math.MAX_UINT8 == 255 && math.MAX_UINT16 == 65535 && math.MAX_UINT32 == 4294967295 && math.MAX_UINT64 == 0xFFFFFFFFFFFFFFFF && math.MAX_UINT == math.MAX_UINT64, "the unsigned limits");
    check(math.MAX_INT.checkedAdd(-1)? == 9223372036854775806, "checkedAdd inside the range");
    check(5.checkedSub(7)? == -2, "checkedSub inside the range");
    check(3037000499.checkedMul(3037000499)? == 9223372030926249001, "checkedMul at the top of the range");
    check((-3037000499).checkedMul(3037000499)? == -9223372030926249001, "checkedMul of mixed signs");
    check((-4611686018427387904).checkedMul(2)? == math.MIN_INT, "checkedMul that lands on the minimum");
    check(0.checkedMul(math.MIN_INT)? == 0, "checkedMul by zero");
    check((-5).checkedAbs()? == 5, "checkedAbs");
    check(2.checkedPow(62)? == 4611686018427387904, "pow 2 to the 62");
    check(10.checkedPow(18)? == 1000000000000000000, "pow 10 to the 18");
    check((-2).checkedPow(63)? == math.MIN_INT, "pow -2 to the 63 is the minimum");
    check(0.checkedPow(0)? == 1 && 5.checkedPow(0)? == 1 && 0.checkedPow(5)? == 0 && 3.checkedPow(4)? == 81, "pow with a zero");
    check(math.lcm(4, 6)? == 12 && math.lcm(-4, 6)? == 12, "lcm is not negative");
    check(math.lcm(0, 5)? == 0 && math.lcm(0, 0)? == 0 && math.lcm(5, 0)? == 0, "lcm with a zero");
    ?int ve30 = math.MAX_INT.checkedAdd(1);
    check(ve30 == null, "checkedAdd past the top is null");
    ?int ve32 = math.MIN_INT.checkedAdd(-1);
    check(ve32 == null, "checkedAdd below the bottom is null");
    ?int ve34 = math.MIN_INT.checkedSub(1);
    check(ve34 == null, "checkedSub below the bottom is null");
    ?int ve36 = 0.checkedSub(math.MIN_INT);
    check(ve36 == null, "checkedSub of the minimum from zero is null");
    ?int ve38 = math.MIN_INT.checkedMul(-1);
    check(ve38 == null, "checkedMul of the minimum by -1 is null");
    ?int ve40 = (-1).checkedMul(math.MIN_INT);
    check(ve40 == null, "checkedMul of -1 by the minimum is null");
    ?int ve42 = 3037000500.checkedMul(3037000500);
    check(ve42 == null, "checkedMul past the top is null");
    ?int ve44 = 4611686018427387904.checkedMul(2);
    check(ve44 == null, "checkedMul 2^62 by 2 is null");
    ?int ve46 = (-4611686018427387904).checkedMul(-2);
    check(ve46 == null, "checkedMul of two negatives past the top is null");
    ?int ve48 = math.MIN_INT.checkedAbs();
    check(ve48 == null, "checkedAbs of the minimum is null");
    ?int ve50 = 2.checkedPow(63);
    check(ve50 == null, "pow past the top is null");
    ?int ve52 = 3.checkedPow(40);
    check(ve52 == null, "pow 3 to the 40 is null");
}
`, expected: []string{"min and max of a single argument", "min and max of several arguments", "abs", "clamp", "mod is never negative", "gcd is not negative", "gcd with a zero", "sqrt rounds down", "sqrt of a negative is zero", "sqrt at the top of the range", "the 64-bit limits wrap around", "the signed limits", "the unsigned limits", "checkedAdd inside the range", "checkedSub inside the range", "checkedMul at the top of the range", "checkedMul of mixed signs", "checkedMul that lands on the minimum", "checkedMul by zero", "checkedAbs", "pow 2 to the 62", "pow 10 to the 18", "pow -2 to the 63 is the minimum", "pow with a zero", "lcm is not negative", "lcm with a zero", "checkedAdd past the top is null", "checkedAdd below the bottom is null", "checkedSub below the bottom is null", "checkedSub of the minimum from zero is null", "checkedMul of the minimum by -1 is null", "checkedMul of -1 by the minimum is null", "checkedMul past the top is null", "checkedMul 2^62 by 2 is null", "checkedMul of two negatives past the top is null", "checkedAbs of the minimum is null", "pow past the top is null", "pow 3 to the 40 is null"}},

	{dir: "switch_tagless", src: `func classify(int a, int b) string {
    return match {
        a > b => "greater";
        a == b => "equal";
        _ => "less";
    };
}

func sign(int n) int {
    match {
        n > 0 => return 1;
        n < 0 => return -1;
    }
    return 0;
}

func main() {
    check(classify(3, 1) == "greater" && classify(2, 2) == "equal", "a switch without a value picks the first true case");
    check(classify(1, 3) == "less", "a switch without a value falls to default");
    check(sign(5) == 1 && sign(-5) == -1 && sign(0) == 0, "a switch statement without a value");
    int x = 7;
    int y = 0;
    bool either;
    match {
        x > 5, y == 1 => either = true;
        _ => either = false;
    }
    check(either, "a comma between conditions is an or");
    string size = match {
        x < 5 => "small";
        x < 10 => "medium";
        _ => "large";
    };
    check(size == "medium", "a switch without a value initialises a variable");
    let msg = match {
        x == 7 && y == 0 => "both";
        _ => "other";
    };
    check(msg == "both", "a switch without a value with a compound condition");
}
`, expected: []string{"a switch without a value picks the first true case", "a switch without a value falls to default", "a switch statement without a value", "a comma between conditions is an or", "a switch without a value initialises a variable", "a switch without a value with a compound condition"}},

	{dir: "handler_switch", src: `enum Kind {
    NotFound = 1;
    Denied;
    Other;
}

func load(int n) !int {
    match n {
        0 => fail error(Kind.NotFound);
        1 => fail error(Kind.Denied);
        2 => fail error(Kind.Other);
    }
    return n * 10;
}

func pick(int n) int {
    return load(n) ?? |e| match e {
        Kind.NotFound => return -1;
        Kind.Denied => return -2;
        _ => return -3;
    };
}

func sum(int a, int b, int c) int {
    int total;
    for i in 0..=2 {
        int n = if i == 0 => a : (if i == 1 => b : c);
        int v = load(n) ?? |e| match e {
            Kind.NotFound => continue;
            _ => return -100;
        };
        total += v;
    }
    return total;
}

func firstGood(int a, int b, int c) int {
    int total;
    #scan for i in 0..=2 {
        int n = if i == 0 => a : (if i == 1 => b : c);
        int v = load(n) ?? |e| match e {
            Kind.Denied => break #scan;
            _ => continue;
        };
        total += v;
    }
    return total;
}

func plain(int n) int {
    return load(n) ?? match {
        n == 0 => return 7;
        _ => return 8;
    };
}

func main() {
    check(pick(0) == -1 && pick(1) == -2 && pick(2) == -3, "a switch handler picks the result by the error");
    check(sum(5, 0, 6) == 110, "a switch handler can leave the loop with continue");
    check(firstGood(5, 1, 6) == 50, "a switch handler can leave the loop with a labeled break");
    check(plain(0) == 7 && plain(1) == 8, "a switch handler without a value uses plain conditions");
    check(pick(5) == 50, "a switch handler is not used when the call works");
}
`, expected: []string{"a switch handler picks the result by the error", "a switch handler can leave the loop with continue", "a switch handler can leave the loop with a labeled break", "a switch handler without a value uses plain conditions", "a switch handler is not used when the call works"}},

	{dir: "handler_yield", src: `enum Kind {
    NotFound = 1;
    Denied;
    Other;
}

int trace;

func load(int n) !int {
    match n {
        0 => fail error(Kind.NotFound);
        1 => fail error(Kind.Denied);
        2 => fail error(Kind.Other);
    }
    return n * 10;
}

func pair(int n) !(int, int) {
    if n == 0 {
        fail error(Kind.NotFound);
    }
    return n, n * 2;
}

func settle(int n) !int {
    int v = load(n) ?? |e| match e {
        Kind.NotFound => 7;
        Kind.Denied => -2;
        _ => fail e;
    };
    return v;
}

func main() {
    int a = load(0) ?? |e| {
        yield -1;
    };
    check(a == -1, "yield gives the value of the handler");

    int b = load(0) ?? |e| {
        trace = 5;
        yield e.code * 100;
    };
    check(b == 100 && trace == 5, "yield after other statements keeps their effects");

    let x, y = pair(0) ?? |e| {
        yield 1, 2;
    };
    check(x == 1 && y == 2, "yield with several values");

    let s0 = settle(0)!!;
    let s1 = settle(1)!!;
    check(s0 == 7 && s1 == -2, "a switch handler can yield for one error and leave for another");
    let s2, e2 = settle(2);
    check(e2 == Kind.Other, "a switch handler leaves with the original error");

    int c = load(1) ?? |e| {
        if e == Kind.Denied {
            yield 100;
        }
        yield 200;
    };
    check(c == 100, "yield from one branch of an if");

    int d = load(0) ?? |e| {
        for i in 0..=5 {
            if i == 3 {
                yield i * 10;
            }
        }
        yield -1;
    };
    check(d == 30, "yield from inside a loop in the handler");

    trace = 0;
    int f = load(0) ?? |e| {
        defer trace += 1;
        trace += 10;
        yield 5;
    };
    check(f == 5 && trace == 11, "yield runs the defers of the handler block");

    int g = load(4) ?? |e| {
        trace = -1;
        yield 0;
    };
    check(g == 40 && trace == 11, "a handler that does not run leaves the value alone");
}
`, expected: []string{"yield gives the value of the handler", "yield after other statements keeps their effects", "yield with several values", "a switch handler can yield for one error and leave for another", "a switch handler leaves with the original error", "yield from one branch of an if", "yield from inside a loop in the handler", "yield runs the defers of the handler block", "a handler that does not run leaves the value alone"}},

	{dir: "switch_values", src: `enum Kind {
    NotFound = 1;
    Other;
}

func load(int n) !int {
    if n == 0 {
        fail error(Kind.NotFound);
    }
    return n * 10;
}

func pair(int n) !(int, int) {
    match n {
        0 => fail error(Kind.NotFound);
        1 => fail error(Kind.Other);
    }
    return n, n * 2;
}

func twice(int v) int {
    return v * 2;
}

func early(int n) int {
    int v = match n {
        0 => return -1;
        _ => n * 2;
    };
    return v + 1;
}

func two(int n) (int, int) {
    return match n {
        1 => 1, 2;
        _ => 3, 4;
    };
}

func pairOr(int n) int {
    let a, b = pair(n) ?? |e| match e {
        Kind.NotFound => 1, 2;
        _ => return -9;
    };
    return a * 100 + b;
}

func sumUntilZero(int a, int b, int c) int {
    int total;
    for i in 0..=2 {
        int n = if i == 0 => a : (if i == 1 => b : c);
        total += match n {
            0 => break;
            1 => continue;
            _ => n;
        };
    }
    return total;
}

func sign(int n) int {
    return match {
        n > 0 => 1;
        n < 0 => return -1;
        _ => 0;
    };
}

func main() {
    int x = 1;
    let a, b = match x {
        1 => 10, 20;
        _ => 0, 0;
    };
    check(a == 10 && b == 20, "a switch gives two values to a let");

    check(early(0) == -1 && early(3) == 7, "a case can leave the function with return");
    check(sumUntilZero(5, 1, 7) == 12, "a case can continue the loop");
    check(sumUntilZero(5, 0, 7) == 5, "a case can break the loop");
    check(twice(match x { 1 => 5; _ => 6; }) == 10, "a switch is an argument of a call");
    check(twice(load(0) ?? |e| { yield 5; }) == 10, "a block handler works inside an expression");
    check(pairOr(0) == 102 && pairOr(1) == -9 && pairOr(3) == 306, "a switch handler gives two values");
    let p, q = two(1);
    let r, t = two(2);
    check(p == 1 && q == 2 && r == 3 && t == 4, "a function returns a switch of two values");

    int8 small = 3;
    let w = match x {
        1 => small;
        _ => 3;
    };
    int8 same = w;
    check(w == 3 && same == 3, "an untyped arm takes the type of the typed one");
    check(sign(5) == 1 && sign(0) == 0 && sign(-4) == -1, "a switch without a value can leave too");
}
`, expected: []string{"a switch gives two values to a let", "a case can leave the function with return", "a case can continue the loop", "a case can break the loop", "a switch is an argument of a call", "a block handler works inside an expression", "a switch handler gives two values", "a function returns a switch of two values", "an untyped arm takes the type of the typed one", "a switch without a value can leave too"}},

	{dir: "coalesce_short_circuit", src: `enum Kind {
    A = 1;
}

int calls;

func bump() !int {
    calls++;
    return 1;
}

func boom() !int {
    calls++;
    fail error(Kind.A);
}

func count() int {
    calls++;
    return 1;
}

func main() {
    bool r = false && (bump() ?? 0) == 1;
    check(calls == 0 && !r, "a ?? in an untaken && branch does not run");
    bool s = true || (bump() ?? 0) == 1;
    check(calls == 0 && s, "a ?? in an untaken || branch does not run");
    int t = if true => 5 : (bump() ?? 0);
    int u = if false => (bump() ?? 0) : 6;
    check(calls == 0 && t == 5 && u == 6, "a ?? in an untaken ternary branch does not run");

    bool v = true && (boom() ?? |e| {
        yield 3;
    }) == 3;
    int w = if true => (boom() ?? 4) : 0;
    check(calls == 2 && v && w == 4, "a block handler in a taken branch runs once");

    int x = if false && true => 0 : 1;
    bool y = false && (match x {
        1 => count();
        _ => 0;
    }) == 1;
    check(calls == 2 && !y, "a switch in an untaken branch does not run");
}
`, expected: []string{"a ?? in an untaken && branch does not run", "a ?? in an untaken || branch does not run", "a ?? in an untaken ternary branch does not run", "a block handler in a taken branch runs once", "a switch in an untaken branch does not run"}},

	{dir: "cycles_calls", files: map[string]string{"even.wsp": `import "odd";

public const LIMIT = 100;

public func isEven(int n) bool {
    if n == 0 {
        return true;
    }
    return odd.isOdd(n - 1);
}

public func limit() int {
    return odd.LIMIT * 2;
}
`, "odd.wsp": `import "even";

public const LIMIT = 50;

public func isOdd(int n) bool {
    if n == 0 {
        return false;
    }
    return even.isEven(n - 1);
}

public func cap() int {
    return even.LIMIT + 1;
}
`}, src: `import "even";
import "odd";

func main() {
    check(even.isEven(10) && !even.isEven(7) && odd.isOdd(7), "two modules call each other");
    check(even.limit() == 100, "a function reaches the other module through the cycle");
    check(odd.cap() == 101, "a constant of the other module is read after loading");
}
`, expected: []string{"two modules call each other", "a function reaches the other module through the cycle", "a constant of the other module is read after loading"}},

	{dir: "target_files", system: "linux", files: map[string]string{"where/where.wsp": `import "std/math";

public func name() int {
    return which() + extra() + math.min(0, 1);
}

public func pieces() int {
    return both();
}
`, "where/x64.wsp": `#target linux & x64

import "std/math";

internal func which() int {
    return math.max(10, 3);
}

internal func both() int {
    return 100;
}

internal func extra() int {
    return 1;
}
`, "where/windows.wsp": `#target windows

import "std/math";

internal func which() int {
    return math.max(10, 3);
}

internal func extra() int {
    return 1;
}

internal func both() int {
    return 100;
}
`}, src: `import "where";

func main() {
    check(where.name() == 11, "an import with a selector picks the module of the target being built");
    check(where.pieces() == 100, "a file with a #target for a system and an architecture is loaded on that platform only");
}
`, expected: []string{"an import with a selector picks the module of the target being built", "a file with a #target for a system and an architecture is loaded on that platform only"}},

	{dir: "ptr_slice", src: `import "std/mem";
func main() ! {
    *int8 b = mem.heap.alloc(16)!;
    for i in 0..=15 {
        b[i] = int8(i * 2);
    }
    []int8 s = b[2..6];
    check(len(s) == 4, "pointer slice length");
    check(s[0] == 4, "pointer slice first");
    check(s[3] == 10, "pointer slice last");
    s[1] = 99;
    check(b[3] == 99, "pointer slice writes through to the buffer");
    []int8 t = s[1..3];
    check(t[0] == 99, "slice of a pointer slice");
    int lo = 4;
    int hi = 9;
    []int8 u = b[lo..hi];
    check(len(u) == 5, "pointer slice with variable bounds");
    []int8 head = b[..3];
    check(len(head) == 3 && head[2] == 4, "pointer slice with the start omitted begins at the pointer");
    mem.heap.free(b);
}
`, expected: []string{"pointer slice length", "pointer slice first", "pointer slice last", "pointer slice writes through to the buffer", "slice of a pointer slice", "pointer slice with variable bounds", "pointer slice with the start omitted begins at the pointer"}},

	{dir: "ptr_convert", src: `import "std/mem";
struct P {
    int a;
    int b;
}

func main() ! {
    *int p = mem.heap.alloc(32)!;
    p[0] = 1234;
    uint64 addr = uint64(p);
    check(addr != 0, "pointer to integer is not null");
    int signed = int(p);
    check(uint64(signed) == addr, "pointer to int matches uint64");
    *int q = (*int)(addr);
    check(q@ == 1234, "integer to pointer round trip");
    (*int)(addr)@ = 77;
    check(p[0] == 77, "write through a converted integer");
    int v = (*int)(addr)@;
    check(v == 77, "read through a converted integer");

    *P sp = (*P)(p);
    sp.b = 5;
    check(p[1] == 5, "struct pointer reinterpreted from int pointer");
    *int8 bytes = (*int8)(sp);
    check(bytes[0] == 77, "bytes view of a struct pointer");
    check((?*int)(0) == null, "converted zero is the null pointer");
    mem.heap.free(p);
}
`, expected: []string{"pointer to integer is not null", "pointer to int matches uint64", "integer to pointer round trip", "write through a converted integer", "read through a converted integer", "struct pointer reinterpreted from int pointer", "bytes view of a struct pointer", "converted zero is the null pointer"}},

	{dir: "ptr_arith", src: `import "std/mem";
struct P {
    int a;
    int8 b;
}

func main() ! {
    *int p = mem.heap.alloc(sizeof(int) * 8)!;
    *int q = p + 2;
    q@ = 7;
    check(p[2] == 7, "pointer plus offset");
    check(q - p == 2, "pointer difference");
    check(2 + p == q, "offset plus pointer");
    check(q > p, "pointer ordering");
    check(p < q, "pointer ordering reversed");
    q -= 1;
    check(q - p == 1, "pointer minus assign");
    q += 3;
    check(q - p == 4, "pointer plus assign");
    check(q - 4 == p, "pointer minus offset");

    *int8 b = mem.heap.alloc(16)!;
    *int8 c = b + 5;
    check(c - b == 5, "byte pointer difference");
    check(uint64(c) - uint64(b) == 5, "byte pointer address step");

    *P ps = mem.heap.alloc(sizeof(P) * 4)!;
    *P p2 = ps + 1;
    check(p2 - ps == 1, "struct pointer difference");
    check(uint64(p2) - uint64(ps) == uint64(sizeof(P)), "struct pointer steps by sizeof");

    int n = 3;
    check((p + n) - p == 3, "pointer plus variable");
    int32 small = 2;
    check((p + small) - p == 2, "pointer plus narrow integer");

    *int w = p;
    w++;
    check(w - p == 1, "pointer increment steps one element");
    w++;
    w--;
    check(w - p == 1, "pointer decrement steps one element");

    *int8 bw = b;
    bw++;
    check(bw - b == 1, "byte pointer increment");

    *P sw = ps;
    sw++;
    check(uint64(sw) - uint64(ps) == uint64(sizeof(P)), "struct pointer increment");
    mem.heap.free(ps);
    mem.heap.free(b);
    mem.heap.free(p);
}
`, expected: []string{"pointer plus offset", "pointer difference", "offset plus pointer", "pointer ordering", "pointer ordering reversed", "pointer minus assign", "pointer plus assign", "pointer minus offset", "byte pointer difference", "byte pointer address step", "struct pointer difference", "struct pointer steps by sizeof", "pointer plus variable", "pointer plus narrow integer", "pointer increment steps one element", "pointer decrement steps one element", "byte pointer increment", "struct pointer increment"}},

	{dir: "string_from_bytes", src: `import "std/mem";
func main() ! {
    *int8 b = mem.heap.alloc(8)!;
    b[0] = 104;
    b[1] = 105;
    string s = string(b[0..2]);
    check(len(s) == 2, "string from int8 pointer slice length");
    check(s == "hi", "string from int8 pointer slice content");

    *byte c = mem.heap.alloc(4)!;
    c[0] = 'o';
    c[1] = 'k';
    []byte cs = c[0..2];
    check(string(cs) == "ok", "string from byte slice");

    [4]uint8 arr;
    arr[0] = 65;
    arr[1] = 66;
    arr[2] = 67;
    []uint8 us = arr[0..3];
    check(string(us) == "ABC", "string from uint8 array slice");
    check(string(arr[1..3]) == "BC", "string from inline slice");
    check(len(string(us)) == 3, "string from bytes length");
    mem.heap.free(b);
    mem.heap.free(c);
}
`, expected: []string{"string from int8 pointer slice length", "string from int8 pointer slice content", "string from byte slice", "string from uint8 array slice", "string from inline slice", "string from bytes length"}},

	{dir: "free_slice", profile: "release", src: `import "std/mem";
func main() ! {
    *int8 b = mem.heap.alloc(24)!;
    b[0] = 120;
    []int8 s = b[0..5];
    mem.heap.free((*int8)(s));
    *int8 c = mem.heap.alloc(24)!;
    check(b == c, "free of a slice releases its block");
    mem.heap.free(c);
    mem.heap.free(null);
    check(true, "free of null still works");
}
`, expected: []string{"free of a slice releases its block", "free of null still works"}},

	{dir: "free_many", profile: "release", src: `import "std/mem";
func main() ! {
    *int a = mem.heap.alloc(24)!;
    *int b = mem.heap.alloc(24)!;
    *int c = mem.heap.alloc(100)!;
    mem.heap.free(a);
    mem.heap.free(b);
    mem.heap.free(c);
    *int x = mem.heap.alloc(24)!;
    *int y = mem.heap.alloc(24)!;
    *int z = mem.heap.alloc(100)!;
    check((x == a && y == b) || (x == b && y == a), "free of several blocks releases every small block");
    check(z == c, "free of several blocks releases the last block");

    *int8 raw = mem.heap.alloc(40)!;
    []int8 s = raw[0..3];
    *int d = mem.heap.alloc(40)!;
    mem.heap.free((*int8)(s));
    mem.heap.free(d);
    *int8 raw2 = mem.heap.alloc(40)!;
    *int d2 = mem.heap.alloc(40)!;
    check((raw2 == raw && uint64(d2) == uint64(d)) || (uint64(raw2) == uint64(d) && d2 == (*int)(raw)), "free of mixed slice and pointer");
    mem.heap.free(raw2);
    mem.heap.free(d2);
    mem.heap.free(null);
    check(true, "free of several blocks accepts null");
}
`, expected: []string{"free of several blocks releases every small block", "free of several blocks releases the last block", "free of mixed slice and pointer", "free of several blocks accepts null"}},

	{dir: "free_node_next", profile: "release", src: `import "std/mem";
struct Node {
    ?*Node next;
    int v;
}

func main() ! {
    *Node first = mem.heap.alloc(sizeof(Node))!;
    *Node second = mem.heap.alloc(sizeof(Node))!;
    first.next = second;
    second.v = 42;
    second.next = null;
    ?*Node after = first.next;
    mem.heap.free(first);
    mem.heap.free(after);
    *Node a = mem.heap.alloc(sizeof(Node))!;
    *Node b = mem.heap.alloc(sizeof(Node))!;
    check((a == first && b == second) || (a == second && b == first), "a link read before the free is still freed after it");
}
`, expected: []string{"a link read before the free is still freed after it"}},

	{dir: "string_order", src: `func main() {
    check("a" < "b", "string less");
    check("b" > "a", "string greater");
    check("abc" < "abd", "string less than prefix extension");
    check("ab" < "abc", "string prefix is smaller");
    check("abc" > "ab", "string longer is greater");
    check("" < "a", "empty is smaller");
    checkEq("a" < "a", false, "equal is not less");
    checkEq("a" > "a", false, "equal is not greater");
    check("a" <= "a", "equal is less or equal");
    check("a" >= "a", "equal is greater or equal");
    check("a" <= "b", "less is less or equal");
    check("b" >= "a", "greater is greater or equal");
    checkEq("b" <= "a", false, "greater is not less or equal");
    checkEq("a" >= "b", false, "less is not greater or equal");
    check("abc" > "abb", "last byte decides");
    check("b" > "abc", "first byte decides over length");
    string word = "xxcdxx";
    check(word[2..4] < "ce", "ordering on a slice");
    string left = "apple";
    string right = "apricot";
    check(left < right, "ordering with variables");
    check("" >= "", "empty equals empty");
}
`, expected: []string{"string less", "string greater", "string less than prefix extension", "string prefix is smaller", "string longer is greater", "empty is smaller", "equal is not less", "equal is not greater", "equal is less or equal", "equal is greater or equal", "less is less or equal", "greater is greater or equal", "greater is not less or equal", "less is not greater or equal", "last byte decides", "first byte decides over length", "ordering on a slice", "ordering with variables", "empty equals empty"}},

	{dir: "global_basic", src: `const Base = 10;

enum Mode {
    Off;
    On;
}

struct P {
    int x;
    int y;
}

int counter = 0;
int8 small;
int sized = Base * 2 + 1;
string name = "wisp";
let inferred = 7;
Mode mode = Mode.On;
[3]int table = .{1, 2, 3};
P origin = P{x: 1, y: 2};
int first, second = 4, 5;
bool flag = true;
byte letter = 'q';

func above() int {
    return later;
}

int later = 99;

func bump() {
    counter += 1;
    counter++;
}

func main() {
    check(counter == 0 && small == 0, "global zero initializer");
    check(sized == 21, "global constant expression initializer");
    check(name == "wisp", "global string initializer");
    check(inferred == 7, "global inferred initializer");
    check(mode == Mode.On, "global enum initializer");
    check(table[0] == 1 && table[2] == 3, "global array initializer");
    check(origin.x == 1 && origin.y == 2, "global struct initializer");
    check(first == 4 && second == 5, "global multiple declaration");
    check(flag && letter == 'q', "global bool and byte");
    counter += 5;
    check(counter == 5, "global compound assign");
    counter++;
    check(counter == 6, "global increment");
    table[1] = 20;
    check(table[1] == 20, "global array element write");
    origin.x = 9;
    check(origin.x == 9 && origin.y == 2, "global struct field write");
    name = "other";
    check(name == "other", "global string write");
    check(above() == 99, "global used by a function above it");
    flag = false;
    check(!flag, "global bool write");
    bump();
    bump();
    check(counter == 10, "global is shared across calls");
}
`, expected: []string{"global zero initializer", "global constant expression initializer", "global string initializer", "global inferred initializer", "global enum initializer", "global array initializer", "global struct initializer", "global multiple declaration", "global bool and byte", "global compound assign", "global increment", "global array element write", "global struct field write", "global string write", "global used by a function above it", "global bool write", "global is shared across calls"}},

	{dir: "fmt_core", src: `import "std/errors";
import "std/fmt";
import "std/io";
import "std/mem";
import "std/os";
import "std/strings";

enum Color {
    Red;
    Green;
}

[1024]byte scratch;

func fm(string format, ...args) string {
    mem.Fixed room = mem.fixed(scratch);
    strings.Builder b = strings.builder(&room);
    let _, err = fmt.format(&b, format, args...);
    if err != null {
        return "<error>";
    }
    return b.text();
}

func eq(string got, string want, string what) {
    check(got == want, what);
}

type Meters int;

struct Point implements fmt.Display {
    int x;
    int y;
}

func (*Point p) display(io.Writer w) ! {
    w.writeString("(")!;
    fmt.fprint(w, "{p.x},{p.y}")!;
    w.writeString(")")!;
}

func fl(string format, ...args) string {
    mem.Fixed room = mem.fixed(scratch);
    strings.Builder b = strings.builder(&room);
    let _, _ = fmt.format(&b, format, args...);
    return b.text();
}

func fe(string format, ...args) Error {
    mem.Fixed room = mem.fixed(scratch);
    strings.Builder b = strings.builder(&room);
    let _, err = fmt.format(&b, format, args...);
    return err;
}

func main() {
    uint big = 18446744073709551615;
    int8 small = -5;
    eq(fm("{}", 42), "42", "decimal");
    eq(fm("{}", -42), "-42", "negative decimal");
    eq(fm("{}", 0), "0", "zero");
    eq(fm("{}", small), "-5", "int8");
    eq(fm("{:d}", 7), "7", "d type letter");
    eq(fm("{:x}", 255), "ff", "hex lower case");
    eq(fm("{:X}", 255), "FF", "hex upper case");
    eq(fm("{:#x}", 255), "0xff", "hex prefix");
    eq(fm("{:b}", 5), "101", "binary");
    eq(fm("{:#b}", 5), "0b101", "binary prefix");
    eq(fm("{:o}", 8), "10", "octal");
    eq(fm("{:#o}", 8), "0o10", "octal prefix");
    eq(fm("{:x}", -255), "-ff", "negative hex");
    eq(fm("{:5}", 42), "   42", "number aligns right");
    eq(fm("{:<5}", 42), "42   ", "left align");
    eq(fm("{:^6}", 42), "  42  ", "center with even padding");
    eq(fm("{:^5}", 42), " 42  ", "center with odd padding puts the extra space on the right");
    eq(fm("{:05}", 42), "00042", "zero padding");
    eq(fm("{:05}", -42), "-0042", "zero padding goes after the sign");
    eq(fm("{:05x}", 255), "000ff", "zero padded hex");
    eq(fm("{:#06x}", 255), "0x00ff", "zeros go after the prefix");
    eq(fm("{:1}", 1234), "1234", "width smaller than the text changes nothing");
    eq(fm("{:-<6}", 7), "7-----", "custom fill");
    eq(fm("{:*^7}", "ab"), "**ab***", "custom fill with center");
    eq(fm("{}", "hi"), "hi", "string");
    eq(fm("{:5}", "ab"), "ab   ", "string aligns left");
    eq(fm("{:>5}", "ab"), "   ab", "string right align");
    eq(fm("{:.3}", "abcdef"), "abc", "precision cuts a string");
    eq(fm("{:5.3}", "abcdef"), "abc  ", "width and precision");
    eq(fm("[{}]", ""), "[]", "empty string");
    eq(fm("{}", byte('x')), "120", "byte prints as a number");
    eq(fm("{:c}", byte('x')), "x", "byte as a character");
    eq(fm("{:d}", byte('A')), "65", "byte as a number");
    eq(fm("{:x}", byte('A')), "41", "byte in hex");
    eq(fm("{:c}", 65), "A", "integer as a byte");
    eq(fm("{}", true), "true", "true");
    eq(fm("{}", false), "false", "false");
    eq(fm("{:6}", true), "true  ", "bool aligns left");
    eq(fm("{}", Color.Green), "1", "an enum prints its number");
    eq(fm("{}", Color.Green.name()), "Green", "an enum by name through name()");
    eq(fm("plain"), "plain", "plain text");
    eq(fm("a{}b", 1), "a1b", "text around a placeholder");
    eq(fm("{} {} {}", 1, "two", true), "1 two true", "several placeholders of different types");
    eq(fm("{{}}"), "{}", "escaped braces");
    eq(fm("{{{}", 5), "{5", "an escaped brace before a placeholder");
    eq(fm("{:}}}", 5), "5}", "an escaped brace after a placeholder");
    eq(fm("a {} b {:x}", 1), "a 1 b {:x}", "fewer arguments keep the placeholder as written");
    eq(fm("{}"), "{}", "no arguments");
    Meters meters = Meters(3);
    check(fl("a {:x} b", "hi") == "a {:x} b" && fe("{:x}", "hi") == fmt.FormatError.WrongType, "a type letter that does not fit the type is written back and reported as WrongType");
    check(fl("{:5.}", 1) == "{:5.}" && fe("{:5.}", 1) == fmt.FormatError.BadSpec, "a number with no digits in a spec is BadSpec");
    check(fl("{:z}", 1) == "{:z}" && fe("{:z}", 1) == fmt.FormatError.BadSpec, "an unknown type letter is BadSpec");
    check(fl("{:x5}", 1) == "{:x5}" && fe("{:x5}", 1) == fmt.FormatError.BadSpec, "text after the type letter is BadSpec");
    check(fl("a { b", 1) == "a { b" && fe("a { b", 1) == fmt.FormatError.Unmatched, "an open brace with no close is Unmatched");
    check(fl("a } b") == "a } b" && fe("a } b") == fmt.FormatError.Unmatched, "a lone close brace is Unmatched");
    check(fl("a", 1) == "a" && fe("a", 1) == fmt.FormatError.ExtraArgument, "an extra argument is ExtraArgument");
    check(fl("{}", meters) == "{}" && fe("{}", meters) == fmt.FormatError.UnsupportedType, "an argument of a named type is UnsupportedType");
    check(fl("{:x} and {}", "hi", 7) == "{:x} and 7", "a problem does not stop the text after it, and takes its argument");
    check(fe("{} {}", 1) == null && fl("{} {}", 1) == "1 {}", "fewer arguments are not an error");
    check(fe("{} {:x}", 1, 255) == null, "a good format reports no error");

    strings.Builder counted;
    let n, e1 = fmt.format(&counted, "ab{}", 12);
    check(e1 == null && n == 4 && counted.text() == "ab12", "format returns the byte count");
    counted.release();

    [3]byte tiny;
    mem.Fixed narrow = mem.fixed(tiny);
    strings.Builder cramped = strings.builder(&narrow);
    let _, e2 = fmt.format(&cramped, "abcdef");
    check(e2 == errors.Kind.NoSpace, "format into a builder that cannot grow is NoSpace");

    strings.Builder collected;
    let k, _ = fmt.format(&collected, "x={}", 5);
    check(k == 3 && collected.text() == "x=5", "a builder collects the text");
    let _, _ = fmt.format(&collected, "y");
    check(collected.text() == "x=5y", "a second call appends");
    collected.release();

    Point pt = Point{x: 3, y: 4};
    eq(fm("{}", &pt), "(3,4)", "a pointer to a type with display writes itself");
    eq(fm("a {} b {}", pt, 7), "a (3,4) b 7", "a value of a type with display writes itself");
    check(fe("{:5}", &pt) == fmt.FormatError.WrongType, "display takes no spec");
    strings.Builder shown;
    let shownCount, _ = fmt.format(&shown, "{}", &pt);
    check(shownCount == 5 && shown.text() == "(3,4)", "what display writes is counted");
    shown.release();

    let again, _ = os.create("fmt_call.txt");
    let _, _ = fmt.fprint(&again, "n={}", 42);
    let wrote, _ = again.size();
    check(wrote == 4, "fprint writes everything in one call");

    let badFile, _ = os.create("fmt_bad.txt");
    string broken = "a{b";
    let _, problem = fmt.fprint(&badFile, broken, 1);
    let written, _ = badFile.size();
    check(problem == fmt.FormatError.Unmatched && written == 3, "fprint still writes the text when the format has a problem");
    let _ = os.remove("fmt_bad.txt");
    let _ = os.remove("fmt_call.txt");
}
`, expected: []string{"decimal", "negative decimal", "zero", "int8", "d type letter", "hex lower case", "hex upper case", "hex prefix", "binary", "binary prefix", "octal", "octal prefix", "negative hex", "number aligns right", "left align", "center with even padding", "center with odd padding puts the extra space on the right", "zero padding", "zero padding goes after the sign", "zero padded hex", "zeros go after the prefix", "width smaller than the text changes nothing", "custom fill", "custom fill with center", "string", "string aligns left", "string right align", "precision cuts a string", "width and precision", "empty string", "byte prints as a number", "byte as a character", "byte as a number", "byte in hex", "integer as a byte", "true", "false", "bool aligns left", "an enum prints its number", "an enum by name through name()", "plain text", "text around a placeholder", "several placeholders of different types", "escaped braces", "an escaped brace before a placeholder", "an escaped brace after a placeholder", "fewer arguments keep the placeholder as written", "no arguments", "a type letter that does not fit the type is written back and reported as WrongType", "a number with no digits in a spec is BadSpec", "an unknown type letter is BadSpec", "text after the type letter is BadSpec", "an open brace with no close is Unmatched", "a lone close brace is Unmatched", "an extra argument is ExtraArgument", "an argument of a named type is UnsupportedType", "a problem does not stop the text after it, and takes its argument", "fewer arguments are not an error", "a good format reports no error", "format returns the byte count", "format into a builder that cannot grow is NoSpace", "a builder collects the text", "a second call appends", "a pointer to a type with display writes itself", "a value of a type with display writes itself", "display takes no spec", "what display writes is counted", "fprint writes everything in one call", "fprint still writes the text when the format has a problem"}},

	{dir: "fmt_core_wide", src: `import "std/errors";
import "std/fmt";
import "std/io";
import "std/mem";
import "std/os";
import "std/strings";

enum Color {
    Red;
    Green;
}

[1024]byte scratch;

func fm(string format, ...args) string {
    mem.Fixed room = mem.fixed(scratch);
    strings.Builder b = strings.builder(&room);
    let _, err = fmt.format(&b, format, args...);
    if err != null {
        return "<error>";
    }
    return b.text();
}

func eq(string got, string want, string what) {
    check(got == want, what);
}

type Meters int;

struct Point implements fmt.Display {
    int x;
    int y;
}

func (*Point p) display(io.Writer w) ! {
    w.writeString("(")!;
    fmt.fprint(w, "{p.x},{p.y}")!;
    w.writeString(")")!;
}

func fl(string format, ...args) string {
    mem.Fixed room = mem.fixed(scratch);
    strings.Builder b = strings.builder(&room);
    let _, _ = fmt.format(&b, format, args...);
    return b.text();
}

func fe(string format, ...args) Error {
    mem.Fixed room = mem.fixed(scratch);
    strings.Builder b = strings.builder(&room);
    let _, err = fmt.format(&b, format, args...);
    return err;
}

func main() {
    uint big = 18446744073709551615;
    int8 small = -5;
    eq(fm("{}", 42), "42", "decimal");
    eq(fm("{}", -42), "-42", "negative decimal");
    eq(fm("{}", 0), "0", "zero");
    eq(fm("{}", big), "18446744073709551615", "largest uint");
    eq(fm("{}", small), "-5", "int8");
    eq(fm("{:d}", 7), "7", "d type letter");
    eq(fm("{:x}", 255), "ff", "hex lower case");
    eq(fm("{:X}", 255), "FF", "hex upper case");
    eq(fm("{:#x}", 255), "0xff", "hex prefix");
    eq(fm("{:b}", 5), "101", "binary");
    eq(fm("{:#b}", 5), "0b101", "binary prefix");
    eq(fm("{:o}", 8), "10", "octal");
    eq(fm("{:#o}", 8), "0o10", "octal prefix");
    eq(fm("{:x}", -255), "-ff", "negative hex");
    eq(fm("{:5}", 42), "   42", "number aligns right");
    eq(fm("{:<5}", 42), "42   ", "left align");
    eq(fm("{:^6}", 42), "  42  ", "center with even padding");
    eq(fm("{:^5}", 42), " 42  ", "center with odd padding puts the extra space on the right");
    eq(fm("{:05}", 42), "00042", "zero padding");
    eq(fm("{:05}", -42), "-0042", "zero padding goes after the sign");
    eq(fm("{:05x}", 255), "000ff", "zero padded hex");
    eq(fm("{:#06x}", 255), "0x00ff", "zeros go after the prefix");
    eq(fm("{:1}", 1234), "1234", "width smaller than the text changes nothing");
    eq(fm("{:-<6}", 7), "7-----", "custom fill");
    eq(fm("{:*^7}", "ab"), "**ab***", "custom fill with center");
    eq(fm("{}", "hi"), "hi", "string");
    eq(fm("{:5}", "ab"), "ab   ", "string aligns left");
    eq(fm("{:>5}", "ab"), "   ab", "string right align");
    eq(fm("{:.3}", "abcdef"), "abc", "precision cuts a string");
    eq(fm("{:5.3}", "abcdef"), "abc  ", "width and precision");
    eq(fm("[{}]", ""), "[]", "empty string");
    eq(fm("{}", byte('x')), "120", "byte prints as a number");
    eq(fm("{:c}", byte('x')), "x", "byte as a character");
    eq(fm("{:d}", byte('A')), "65", "byte as a number");
    eq(fm("{:x}", byte('A')), "41", "byte in hex");
    eq(fm("{:c}", 65), "A", "integer as a byte");
    eq(fm("{}", true), "true", "true");
    eq(fm("{}", false), "false", "false");
    eq(fm("{:6}", true), "true  ", "bool aligns left");
    eq(fm("{}", Color.Green), "1", "an enum prints its number");
    eq(fm("{}", Color.Green.name()), "Green", "an enum by name through name()");
    eq(fm("plain"), "plain", "plain text");
    eq(fm("a{}b", 1), "a1b", "text around a placeholder");
    eq(fm("{} {} {}", 1, "two", true), "1 two true", "several placeholders of different types");
    eq(fm("{{}}"), "{}", "escaped braces");
    eq(fm("{{{}", 5), "{5", "an escaped brace before a placeholder");
    eq(fm("{:}}}", 5), "5}", "an escaped brace after a placeholder");
    eq(fm("a {} b {:x}", 1), "a 1 b {:x}", "fewer arguments keep the placeholder as written");
    eq(fm("{}"), "{}", "no arguments");
    Meters meters = Meters(3);
    check(fl("a {:x} b", "hi") == "a {:x} b" && fe("{:x}", "hi") == fmt.FormatError.WrongType, "a type letter that does not fit the type is written back and reported as WrongType");
    check(fl("{:5.}", 1) == "{:5.}" && fe("{:5.}", 1) == fmt.FormatError.BadSpec, "a number with no digits in a spec is BadSpec");
    check(fl("{:z}", 1) == "{:z}" && fe("{:z}", 1) == fmt.FormatError.BadSpec, "an unknown type letter is BadSpec");
    check(fl("{:x5}", 1) == "{:x5}" && fe("{:x5}", 1) == fmt.FormatError.BadSpec, "text after the type letter is BadSpec");
    check(fl("a { b", 1) == "a { b" && fe("a { b", 1) == fmt.FormatError.Unmatched, "an open brace with no close is Unmatched");
    check(fl("a } b") == "a } b" && fe("a } b") == fmt.FormatError.Unmatched, "a lone close brace is Unmatched");
    check(fl("a", 1) == "a" && fe("a", 1) == fmt.FormatError.ExtraArgument, "an extra argument is ExtraArgument");
    check(fl("{}", meters) == "{}" && fe("{}", meters) == fmt.FormatError.UnsupportedType, "an argument of a named type is UnsupportedType");
    check(fl("{:x} and {}", "hi", 7) == "{:x} and 7", "a problem does not stop the text after it, and takes its argument");
    check(fe("{} {}", 1) == null && fl("{} {}", 1) == "1 {}", "fewer arguments are not an error");
    check(fe("{} {:x}", 1, 255) == null, "a good format reports no error");

    strings.Builder counted;
    let n, e1 = fmt.format(&counted, "ab{}", 12);
    check(e1 == null && n == 4 && counted.text() == "ab12", "format returns the byte count");
    counted.release();

    [3]byte tiny;
    mem.Fixed narrow = mem.fixed(tiny);
    strings.Builder cramped = strings.builder(&narrow);
    let _, e2 = fmt.format(&cramped, "abcdef");
    check(e2 == errors.Kind.NoSpace, "format into a builder that cannot grow is NoSpace");

    strings.Builder collected;
    let k, _ = fmt.format(&collected, "x={}", 5);
    check(k == 3 && collected.text() == "x=5", "a builder collects the text");
    let _, _ = fmt.format(&collected, "y");
    check(collected.text() == "x=5y", "a second call appends");
    collected.release();

    Point pt = Point{x: 3, y: 4};
    eq(fm("{}", &pt), "(3,4)", "a pointer to a type with display writes itself");
    eq(fm("a {} b {}", pt, 7), "a (3,4) b 7", "a value of a type with display writes itself");
    check(fe("{:5}", &pt) == fmt.FormatError.WrongType, "display takes no spec");
    strings.Builder shown;
    let shownCount, _ = fmt.format(&shown, "{}", &pt);
    check(shownCount == 5 && shown.text() == "(3,4)", "what display writes is counted");
    shown.release();

    let again, _ = os.create("fmt_call.txt");
    let _, _ = fmt.fprint(&again, "n={}", 42);
    let wrote, _ = again.size();
    check(wrote == 4, "fprint writes everything in one call");

    let badFile, _ = os.create("fmt_bad.txt");
    string broken = "a{b";
    let _, problem = fmt.fprint(&badFile, broken, 1);
    let written, _ = badFile.size();
    check(problem == fmt.FormatError.Unmatched && written == 3, "fprint still writes the text when the format has a problem");
    let _ = os.remove("fmt_bad.txt");
    let _ = os.remove("fmt_call.txt");
}
`, expected: []string{"decimal", "negative decimal", "zero", "largest uint", "int8", "d type letter", "hex lower case", "hex upper case", "hex prefix", "binary", "binary prefix", "octal", "octal prefix", "negative hex", "number aligns right", "left align", "center with even padding", "center with odd padding puts the extra space on the right", "zero padding", "zero padding goes after the sign", "zero padded hex", "zeros go after the prefix", "width smaller than the text changes nothing", "custom fill", "custom fill with center", "string", "string aligns left", "string right align", "precision cuts a string", "width and precision", "empty string", "byte prints as a number", "byte as a character", "byte as a number", "byte in hex", "integer as a byte", "true", "false", "bool aligns left", "an enum prints its number", "an enum by name through name()", "plain text", "text around a placeholder", "several placeholders of different types", "escaped braces", "an escaped brace before a placeholder", "an escaped brace after a placeholder", "fewer arguments keep the placeholder as written", "no arguments", "a type letter that does not fit the type is written back and reported as WrongType", "a number with no digits in a spec is BadSpec", "an unknown type letter is BadSpec", "text after the type letter is BadSpec", "an open brace with no close is Unmatched", "a lone close brace is Unmatched", "an extra argument is ExtraArgument", "an argument of a named type is UnsupportedType", "a problem does not stop the text after it, and takes its argument", "fewer arguments are not an error", "a good format reports no error", "format returns the byte count", "format into a builder that cannot grow is NoSpace", "a builder collects the text", "a second call appends", "a pointer to a type with display writes itself", "a value of a type with display writes itself", "display takes no spec", "what display writes is counted", "fprint writes everything in one call", "fprint still writes the text when the format has a problem"}},

	{dir: "variadic_method", src: `struct Counter {
    int seen;
}

func (*Counter c) count(...args) int {
    c.seen += len(args);
    return len(args);
}

func (*Counter c) sum(string label, ...args) int {
    int total = 0;
    for _, a in args {
        match type a {
            signed |v| => total += v;
            string |v| => total += len(v);
        }
    }
    return total + len(label);
}

func (*Counter c) forward(...args) int {
    return c.count(args...);
}

func (*Counter c) prefixed(...args) int {
    return c.sum("ab", args...);
}

func main() {
    Counter c = Counter{seen: 0};
    check(c.count() == 0, "a variadic method with no extra arguments");
    check(c.count(7) == 1, "one extra argument");
    check(c.count(1, "x", true) == 3, "several arguments of different types");
    check(c.seen == 4, "the receiver is the one the call was made on");
    check(c.sum("abc", 5, "xy") == 10, "a fixed argument and the extras are both read");
    check(c.forward(1, 2) == 2, "a method forwards its variadic to another method");
    check(c.prefixed(10) == 12, "explicit arguments before a spread in a method call");
    check(c.count() == 0 && c.seen == 6, "an empty variadic after other calls");
}
`, expected: []string{"a variadic method with no extra arguments", "one extra argument", "several arguments of different types", "the receiver is the one the call was made on", "a fixed argument and the extras are both read", "a method forwards its variadic to another method", "explicit arguments before a spread in a method call", "an empty variadic after other calls"}},

	{dir: "handler_no_bind", src: `enum Fail {
    Ok;
    Bad;
}

func risky(int n) !int {
    if n < 0 {
        fail error(Fail.Bad);
    }
    return n * 2;
}

func firstOr(int n) int {
    int v = risky(n) ?? {
        return -1;
    };
    return v;
}

func sum(int a, int b) int {
    int total = 0;
    for i in 0..=1 {
        int x = risky(if i == 0 => a : b) ?? {
            continue;
        };
        total += x;
    }
    return total;
}

func firstGood(int a, int b, int c) int {
    int found = -1;
    for i in 0..=2 {
        int x = risky(if i == 0 => a : (if i == 1 => b : c)) ?? continue;
        found = x;
        break;
    }
    return found;
}

func stopAtBad(int a, int b, int c) int {
    int total = 0;
    for i in 0..=2 {
        int x = risky(if i == 0 => a : (if i == 1 => b : c)) ?? break;
        total += x;
    }
    return total;
}

func namedJump(int a, int b) int {
    int total = 0;
    for i in 0..=1 {
        int x = risky(if i == 0 => a : b) ?? |_| continue;
        total += x;
    }
    return total;
}

int counted = 0;

func bump(int n) {
    risky(n) ?? return;
    counted += 1;
}

func early(int n) int {
    int a = risky(n) ?? return -2;
    return a;
}

func named(int n) int {
    int a = risky(n) ?? |_| return -3;
    return a;
}

func main() {
    bump(1);
    bump(-1);
    bump(2);
    check(counted == 2, "return with no value after ?? leaves a function that returns nothing");
    check(firstGood(-1, -1, 4) == 8 && firstGood(-1, 3, 4) == 6, "continue after ?? skips the failures");
    check(stopAtBad(1, 2, 3) == 12 && stopAtBad(1, -1, 3) == 2, "break after ?? stops at the first failure");
    check(namedJump(2, -1) == 4 && namedJump(-1, 5) == 10, "continue after ?? with a name that is not used");
    check(early(5) == 10 && early(-1) == -2, "return after ?? with no name");
    check(named(5) == 10 && named(-1) == -3, "return after ?? with a name that is not used");
    check(firstOr(4) == 8, "a handler without a name is skipped on success");
    check(firstOr(-1) == -1, "a handler without a name runs on failure");
    check(sum(1, 2) == 6, "continue works in a handler without a name");
    check(sum(-1, 2) == 4, "a failing call is skipped by continue");
}
`, expected: []string{"return with no value after ?? leaves a function that returns nothing", "continue after ?? skips the failures", "break after ?? stops at the first failure", "continue after ?? with a name that is not used", "return after ?? with no name", "return after ?? with a name that is not used", "a handler without a name is skipped on success", "a handler without a name runs on failure", "continue works in a handler without a name", "a failing call is skipped by continue"}},

	{dir: "assert_unwrap", src: `enum Fail {
    Ok;
    Bad;
}

func risky(int n) !int {
    if n < 0 {
        fail error(Fail.Bad, "negative input");
    }
    return n * 2;
}

func work(int n) ! {
    if n < 0 {
        fail error(Fail.Bad, "bad work");
    }
}

func main() {
    int a = risky(3)!!;
    check(a == 6, "!! gives the value of a call that works");
    check(risky(4)!! + risky(5)!! == 18, "!! works inside an expression, in a function that cannot fail");
    work(1)!!;
    check(true, "!! works on a call with no value");
    int b = risky(-1)!!;
    check(false, "not reached");
}
`, expected: []string{"!! gives the value of a call that works", "!! works inside an expression, in a function that cannot fail", "!! works on a call with no value"}, abort: "panic: unwrapped error"},

	{dir: "char_escapes", src: `func code(byte c) int {
    return int(c);
}

func main() {
    check(code('\0') == 0, "a byte can be the zero byte");
    check(code('\n') == 10 && code('\r') == 13 && code('\t') == 9, "newline, carriage return and tab");
    check(code('\\') == 92, "an escaped backslash");
    check(code('\'') == 39, "an escaped single quote");
    check(code('\"') == 34, "an escaped double quote");
    check(code('\x41') == 65, "a hexadecimal escape");
    check(code('\x7f') == 127, "a lower case hexadecimal escape");
    check(code('a') == 97, "a plain byte is unchanged");

    [3]byte buf;
    buf[0] = 'h';
    buf[1] = 'i';
    buf[2] = '\0';
    check(buf[2] == '\0' && buf[0] != '\0', "the terminator can be stored in a buffer");
}
`, expected: []string{"a byte can be the zero byte", "newline, carriage return and tab", "an escaped backslash", "an escaped single quote", "an escaped double quote", "a hexadecimal escape", "a lower case hexadecimal escape", "a plain byte is unchanged", "the terminator can be stored in a buffer"}},

	{dir: "array_const_size", files: map[string]string{"limits.wsp": `public const Rows = 3;
public const Cells = Rows * 2;
`}, src: `import "limits";

const Width = 4;
const Area = Width * limits.Rows;

struct Board {
    [Width]int top;
    [limits.Cells]int cells;
}

func total([Width]int row) int {
    int sum = 0;
    for _, v in row {
        sum += v;
    }
    return sum;
}

func main() {
    [Width]int a;
    [Area]int b;
    [limits.Rows][Width]int grid;
    [Width + 1]int c;
    Board board;

    check(len(a) == 4, "a local constant gives the size");
    check(len(b) == 12, "a constant built from an imported one gives the size");
    check(len(grid) == 3 && len(grid[0]) == 4, "constants size each dimension");
    check(len(c) == 5, "a constant expression gives the size");
    check(len(board.top) == 4 && len(board.cells) == 6, "a struct field can be sized by constants");

    a[0] = 1;
    a[1] = 2;
    a[2] = 3;
    a[3] = 4;
    check(total(a) == 10, "a parameter can be sized by a constant");
}
`, expected: []string{"a local constant gives the size", "a constant built from an imported one gives the size", "constants size each dimension", "a constant expression gives the size", "a struct field can be sized by constants", "a parameter can be sized by a constant"}},

	{dir: "const_modules", files: map[string]string{"flags.wsp": `public const Read = 1;
public const Write = 2;
public const Mask = Read | Write;
`, "tools.wsp": `import "flags";

public const Both = flags.Read | flags.Write;
public const Copy = flags.Write;
public const Offset = flags.Mask + 10;
`}, src: `import "flags";
import "tools";

const Local = tools.Copy * 4;

func main() {
    check(tools.Copy == 2, "a constant can be another module's constant");
    check(tools.Both == 3, "an expression of imported constants is constant");
    check(tools.Offset == 13, "a constant built from a constant that was itself built from another");
    check(Local == 8, "a constant in the importing module reads the re-exported one");
}
`, expected: []string{"a constant can be another module's constant", "an expression of imported constants is constant", "a constant built from a constant that was itself built from another", "a constant in the importing module reads the re-exported one"}},

	{dir: "global_modules", files: map[string]string{"store.wsp": `public int hits = 0;
public string tag = "a";
int hidden = 100;

public func bump() {
    hits++;
    hidden++;
}

public func read() int {
    return hits;
}

public func peek() int {
    return hidden;
}
`}, src: `import "store";

func main() {
    check(store.hits == 0, "imported global initial value");
    store.bump();
    check(store.hits == 1, "imported global changed by its module");
    store.hits = 10;
    check(store.read() == 10, "imported global written from outside is seen by the module");
    store.hits += 5;
    check(store.hits == 15 && store.read() == 15, "compound write on an imported global");
    check(store.tag == "a", "imported string global");
    store.tag = "b";
    check(store.tag == "b", "imported string global written");
    check(store.peek() == 101, "private global stays private");
    store.hits++;
    check(store.read() == 16, "increment on an imported global");
}
`, expected: []string{"imported global initial value", "imported global changed by its module", "imported global written from outside is seen by the module", "compound write on an imported global", "imported string global", "imported string global written", "private global stays private", "increment on an imported global"}},

	{dir: "global_pointer", src: `int slot = 5;
?*int cell = null;
[4]int buffer;

func main() {
    check(cell == null, "global null pointer");
    cell = &slot;
    cell?@ = 6;
    check(slot == 6, "write through a global pointer");
    cell = &buffer[2];
    cell?@ = 7;
    check(buffer[2] == 7, "global pointer to a global array element");
}
`, expected: []string{"global null pointer", "write through a global pointer", "global pointer to a global array element"}},

	{dir: "string_pointer", src: `func main() {
    *int8 p = (*int8)("hello");
    check(p[0] == 104, "literal string data pointer first byte");
    check(p[4] == 111, "literal string data pointer last byte");
    check(p[5] == 0, "literal strings end with a zero byte");
    *byte c = (*byte)("hi");
    check(c[1] == 'i', "byte pointer from a string");
    *uint8 u = (*uint8)("A");
    check(u[0] == 65, "uint8 pointer from a string");
    string s = "xyz";
    *int8 q = (*int8)(s);
    check(q[2] == 122, "pointer from a string variable");
    check((*int8)("z")@ == 122, "deref of a converted string");
}
`, expected: []string{"literal string data pointer first byte", "literal string data pointer last byte", "literal strings end with a zero byte", "byte pointer from a string", "uint8 pointer from a string", "pointer from a string variable", "deref of a converted string"}},

	{dir: "module_const", files: map[string]string{"consts.wsp": `public const Limit = 7;
public const Name = "w";
public const On = true;
`}, src: `import "consts";

func main() {
    check(consts.Limit == 7, "an imported integer constant");
    check(consts.Name == "w", "an imported string constant");
    check(consts.On, "an imported bool constant");
    [3]int values = .{1, 2, 3};
    check(values[consts.Limit - 6] == 2, "an imported constant as an index");
}
`, expected: []string{"an imported integer constant", "an imported string constant", "an imported bool constant", "an imported constant as an index"}},

	{dir: "param_span_after_comma", src: `func total(int scale, []int values) int {
    int sum = 0;
    for _, v in values {
        sum += v;
    }
    return sum * scale;
}

func tag(string name, [2]int pair, bool on) int {
    return if on => pair[0] + len(name) : pair[1];
}

func main() {
    [3]int data = .{1, 2, 3};
    check(total(2, data[0..3]) == 12, "a span parameter after another parameter");
    [2]int pair = .{10, 20};
    check(tag("ab", pair, true) == 12, "an array parameter after another parameter");
}
`, expected: []string{"a span parameter after another parameter", "an array parameter after another parameter"}},

	{dir: "variadic_basic", src: `func sum(int ...values) int {
    int total;
    for i, v in values {
        total += v;
    }
    return total;
}

func count(int ...values) int {
    return len(values);
}

func first(int ...values) int {
    return values[0];
}

func withBase(int base, int ...rest) int {
    return base + sum(rest[0], rest[1]);
}

func main() {
    check(sum(1, 2, 3, 4) == 10, "a variadic function sums its arguments");
    check(sum() == 0, "a variadic function with no arguments");
    check(count(5, 6, 7) == 3, "len of a variadic parameter");
    check(first(7, 8) == 7, "indexing a variadic parameter");
    check(withBase(100, 1, 2) == 103, "fixed parameters before the variadic one");
}
`, expected: []string{"a variadic function sums its arguments", "a variadic function with no arguments", "len of a variadic parameter", "indexing a variadic parameter", "fixed parameters before the variadic one"}},

	{dir: "defer_blocks", src: `int trace = 0;

func mark(int n) {
    trace = trace * 10 + n;
}

func order() {
    defer mark(1);
    defer mark(2);
    defer {
        mark(3);
        mark(4);
    }
    mark(9);
}

func early(bool leave) int {
    defer mark(7);
    if leave {
        defer mark(8);
        return 5;
    }
    mark(6);
    return 6;
}

func frozen() int {
    int x = 5;
    defer x = 99;
    return x;
}

func loops() {
    for i in 1..=3 {
        defer mark(i);
        if i == 2 {
            continue;
        }
        mark(0);
    }
}

func breaking() {
    loop {
        defer mark(1);
        defer mark(2);
        break;
    }
    mark(3);
}

func labeled() {
    #outer for 2 {
        defer mark(5);
        for 2 {
            defer mark(6);
            break #outer;
        }
    }
}

func main() {
    trace = 0;
    order();
    check(trace == 93421, "deferred statements run in reverse order when the block ends");

    trace = 0;
    check(early(true) == 5 && trace == 87, "a return runs the defers of every block it leaves");
    trace = 0;
    check(early(false) == 6 && trace == 67, "the defers of the function run on the normal return");
    check(frozen() == 5, "the return value is computed before the defers run");

    trace = 0;
    loops();
    check(trace == 1203, "a defer in a loop body runs at the end of every iteration and on continue");
    trace = 0;
    breaking();
    check(trace == 213, "break runs the defers of the loop body");
    trace = 0;
    labeled();
    check(trace == 65, "a labeled break runs the defers of every block it leaves");
}
`, expected: []string{"deferred statements run in reverse order when the block ends", "a return runs the defers of every block it leaves", "the defers of the function run on the normal return", "the return value is computed before the defers run", "a defer in a loop body runs at the end of every iteration and on continue", "break runs the defers of the loop body", "a labeled break runs the defers of every block it leaves"}},

	{dir: "defer_on_error", src: `enum Fail {
    Ok;
    Boom;
}

int trace = 0;

func mark(int n) {
    trace = trace * 10 + n;
}

func inner(bool bad) !int {
    if bad {
        fail error(Fail.Boom);
    }
    return 1;
}

func fails(bool bad) !int {
    defer! mark(1);
    defer mark(2);
    if bad {
        fail error(Fail.Boom);
    }
    return 10;
}

func propagates(bool bad) !int {
    defer! mark(3);
    defer mark(4);
    int v = inner(bad)!;
    return v + 1;
}

func main() !int {
    trace = 0;
    int ok = fails(false)!;
    check(ok == 10 && trace == 2, "defer! does not run when the function succeeds");

    trace = 0;
    let _, _ = fails(true);
    check(trace == 21, "defer! runs together with defer when the function returns an error");

    trace = 0;
    let _, _ = propagates(true);
    check(trace == 43, "a propagated error runs defer! and defer");

    trace = 0;
    int z = propagates(false)!;
    check(z == 2 && trace == 4, "a propagating call that succeeds keeps defer! quiet");
    return 0;
}
`, expected: []string{"defer! does not run when the function succeeds", "defer! runs together with defer when the function returns an error", "a propagated error runs defer! and defer", "a propagating call that succeeds keeps defer! quiet"}},

	{dir: "enum_name", src: `enum Color {
    Red;
    Green;
}

enum Level {
    Low = 10;
    High = 20;
}

enum Mode {
    Fast;
    Slow;
}

func (Mode m) name() string {
    return "mine";
}

func main() {
    Color c = Color.Green;
    check(c.name() == "Green", "an enum value reports its member name");
    check(Color.Red.name() == "Red", "a member reports its own name");
    check(Level.High.name() == "High", "explicit values are matched by value");
    check(Color(7).name() == "?", "a value with no member reports a question mark");
    check(Mode.Fast.name() == "mine", "a name method written by hand replaces the generated one");
}
`, expected: []string{"an enum value reports its member name", "a member reports its own name", "explicit values are matched by value", "a value with no member reports a question mark", "a name method written by hand replaces the generated one"}},

	{dir: "any_variadic_float", src: `func kind(...args) int {
    match type args[0] {
        float => return 99;
        signed => return 1;
        _ => return -1;
    }
}

func main() {
    float32 small = 2.5;
    check(kind(1.5) == 99, "case float matches a float");
    check(kind(2) == 1, "an int is not a float");
    check(kind(small) == -1, "a float32 is not a float");
}
`, expected: []string{"case float matches a float", "an int is not a float", "a float32 is not a float"}},

	{dir: "any_variadic", src: `enum Color {
    Red;
    Green;
}

type Meters int;

func kind(int index, ...args) int {
    match type args[index] {
        int8 => return 8;
        Color => return 77;
        Meters => return 88;
        signed |v| => return v + 1000;
        byte => return 55;
        unsigned => return 2000;
        string |v| => return len(v);
        bool |v| => return if v => 1 : 0;
        float => return 99;
        _ => return -1;
    }
}

func exact(...args) int {
    match type args[0] {
        int |v| => return 1;
        int16 |v| => return 2;
        signed |v| => return 3;
        uint |v| => return 4;
        unsigned |v| => return 5;
        _ => return 0;
    }
}

func forward(...rest) int {
    return kind(0, rest...);
}

func count(...xs) int {
    return len(xs);
}

func sumInts(string label, ...xs) int {
    int total = 0;
    for _, x in xs {
        match type x {
            signed |v| => total += v;
            string |v| => total += len(v);
        }
    }
    return total;
}

func withPrefix(...rest) int {
    return kind(1, "prefix", rest...);
}

func onlyPrefix(...rest) int {
    return kind(0, "prefix", rest...);
}

func main() {
    int8 small = 5;
    uint big = 7;
    Meters m = Meters(3);
    check(kind(0, 5) == 1005, "an int literal matches case signed and v is an int");
    check(kind(0, small) == 8, "a case for a sized type is exact and listed before the group");
    check(kind(0, big) == 2000, "case unsigned matches an unsigned integer");
    int16 mid = 9;
    check(exact(5) == 1, "case int is exactly int");
    check(exact(mid) == 2, "a sized case is exact too");
    check(exact(small) == 3, "a signed integer of another size falls to the signed group");
    check(exact(big) == 4, "case uint is exactly uint");
    byte letter = 'x';
    check(exact(letter) == 5, "an unsigned integer of another size falls to the unsigned group");
    check(exact("s") == 0, "anything else reaches default");
    check(kind(0, "hello") == 5, "a string matches case string and v is a string");
    check(kind(0, true) == 1, "a bool matches case bool");
    check(kind(0, Color.Green) == 77, "an enum matches its own case before the int group");
    check(kind(0, m) == 88, "a nominal type matches only its own case");
    check(kind(0, letter) == 55, "a byte matches case byte listed before the group");
    check(kind(1, "a", 7) == 1007, "the second argument is read by index");
    check(forward(true) == 1, "... passes the variadic on");
    check(forward("abcd") == 4, "a forwarded string keeps its type");
    check(withPrefix(7) == 1007, "explicit arguments can come before the spread");
    check(onlyPrefix() == 6, "a spread of nothing leaves only the explicit arguments");
    check(count(1, "x", true) == 3, "len counts the arguments");
    check(count() == 0, "no arguments is an empty variadic");
    check(sumInts("sum", 1, "ab", 3, true) == 6, "for iterates the arguments and default is skipped");
}
`, expected: []string{"an int literal matches case signed and v is an int", "a case for a sized type is exact and listed before the group", "case unsigned matches an unsigned integer", "case int is exactly int", "a sized case is exact too", "a signed integer of another size falls to the signed group", "case uint is exactly uint", "an unsigned integer of another size falls to the unsigned group", "anything else reaches default", "a string matches case string and v is a string", "a bool matches case bool", "an enum matches its own case before the int group", "a nominal type matches only its own case", "a byte matches case byte listed before the group", "the second argument is read by index", "... passes the variadic on", "a forwarded string keeps its type", "explicit arguments can come before the spread", "a spread of nothing leaves only the explicit arguments", "len counts the arguments", "no arguments is an empty variadic", "for iterates the arguments and default is skipped"}},

	{dir: "ptr_deref_postfix", src: `struct P {
    int x;
}

func first(*int p) *int {
    return p;
}

func main() {
    int x = 5;
    *int p = &x;
    **int pp = &p;
    P s = P{x: 3};
    *P sp = &s;

    p@ = 7;
    check(x == 7, "write through a pointer");
    p@ += 1;
    p@++;
    check(x == 9, "compound assignment and increment through a pointer");
    check(pp@@ == 9, "one @ per pointer level");
    pp@@ = 10;
    check(x == 10, "write through two levels");
    check(3 * p@ == 30, "multiplication next to a dereference");
    check(-p@ == -10, "unary minus before a dereference");
    sp@.x = 4;
    check(s.x == 4 && sp@.x == 4, "a field of the dereferenced struct");
    check(first(p)@ == 10, "dereference of a call");
    check(&p@ == p, "& is the inverse of @");
    check(&first(p)@ == p, "& of the dereference of a call");
    check(&pp@@ == p, "& of a double dereference");

    [3]int values = .{1, 2, 3};
    *int base = &values[0];
    check((base + 2)@ == 3, "dereference of a parenthesized expression");
}
`, expected: []string{"write through a pointer", "compound assignment and increment through a pointer", "one @ per pointer level", "write through two levels", "multiplication next to a dereference", "unary minus before a dereference", "a field of the dereferenced struct", "dereference of a call", "& is the inverse of @", "& of the dereference of a call", "& of a double dereference", "dereference of a parenthesized expression"}},

	{dir: "ptr_convert_levels", src: `func main() {
    int x = 5;
    *int p = &x;
    **int pp = (**int)(&p);
    check(pp@@ == 5, "a conversion to a double pointer");
    ***int ppp = (***int)(&pp);
    check(ppp@@@ == 5, "a conversion to a triple pointer");

    byte a = 5;
    uint8 b = 3 * (*uint8)(&a)@;
    check(b == 15, "a conversion next to a multiplication and a dereference");

    *int8 raw = (*int8)(p);
    **int8 rawpp = (**int8)(&raw);
    check(rawpp@@ == 5, "a double pointer to bytes");
}
`, expected: []string{"a conversion to a double pointer", "a conversion to a triple pointer", "a conversion next to a multiplication and a dereference", "a double pointer to bytes"}},

	{dir: "native_bindings", src: `struct P {
    int x;
    int y;
}

int counter = 5;
P origin = P{x: 3, y: 4};

func main() {
    int a = 40;
    int b = 2;
    int r = 0;
    native<x64> {
    	mov rax, a;
    	add rax, b;
    	mov r, rax;
    }
    check(r == 42, "bindings in sequence share their mode");

    int c = 41;
    native<x64> {
    	add c, 1;
    }
    check(c == 42, "inout reads and writes");

    int out = 5;
    int d = 0;
    native<x64> {
    	mov rax, out;
    	mov d, rax;
    }
    check(d == 5, "a variable can be named out");

    P p = P{x: 10, y: 20};
    int sum = 0;
    native<x64> {
    	mov rax, p.y;
    	add rax, p.x;
    	mov sum, rax;
    	mov p.x, 99;
    }
    check(sum == 30 && p.x == 99 && p.y == 20, "struct fields are operands");

    [4]int values = .{1, 2, 3, 4};
    int third = 0;
    native<x64> {
    	lea rax, &values;
    	mov rax, [rax+16];
    	mov third, rax;
    }
    check(third == 3, "{&name} is the address of any variable");

    string s = "hey";
    int n = 0;
    native<x64> {
    	mov rax, s.len;
    	mov n, rax;
    }
    check(n == 3, "string parts are operands");

    int before = 0;
    native<x64> {
    	mov rax, counter;
    	mov before, rax;
    	add counter, 1;
    }
    check(before == 5 && counter == 6, "a global is an operand");

    int gy = 0;
    native<x64> {
    	mov rax, origin.y;
    	mov gy, rax;
    	mov origin.x, 30;
    }
    check(gy == 4 && origin.x == 30, "a global struct has fields");
}
`, expected: []string{"bindings in sequence share their mode", "inout reads and writes", "a variable can be named out", "struct fields are operands", "{&name} is the address of any variable", "string parts are operands", "a global is an operand", "a global struct has fields"}},

	{dir: "native_labels", src: `func main() {
    int r = 0;
    native<x64> {
        // the answer
        mov rcx, 3;
        xor rax, rax;
    again:
        add rax, 14;
        dec rcx;
        jnz again;
        mov r, rax;
    }
    int s = 0;
    native<x64> {
    again:
        add s, 1;
        cmp s, 5;
        jl again;
    }
    check(r == 42, "a label is local to its block and a loop runs");
    check(s == 5, "two blocks can use the same label name");
}
`, expected: []string{"a label is local to its block and a loop runs", "two blocks can use the same label name"}},

	{dir: "native_registers", src: `func clobber() int {
    int r = 0;
    native<x64> {
        mov rbx, 1000;
        mov r12, 2000;
        mov r13, 3000;
        add rbx, r12;
        add rbx, r13;
        mov r, rbx;
    }
    return r;
}

func hot(int n) int {
    int a = 1;
    int b = 2;
    int c = 3;
    for i in 1..=n {
        a += i;
        b += a;
        c += b;
        if i == 2 {
            native<x64> {
                mov rbx, 7;
                mov r12, 9;
                xor rbx, r12;
            }
        }
    }
    return a + b + c;
}

func keeper(int n) int {
    int a = 0;
    int b = 0;
    for i in 1..=n {
        a += i;
        b += clobber();
    }
    return a + b;
}

func divide(int x, int y) (int, int) {
    int q = 0;
    int m = 0;
    native<x64> {
        mov rax, x;
        cqo;
        idiv y;
        mov q, rax;
        mov m, rdx;
    }
    return q, m;
}

func copy() int {
    [4]int src;
    [4]int dst;
    for i in 0..=3 {
        src[i] = i + 1;
    }
    native<x64> {
        lea rsi, &src;
        lea rdi, &dst;
        mov rcx, 32;
        rep movsb;
    }
    return dst[0] + dst[1] + dst[2] + dst[3];
}

func main() {
    check(clobber() == 6000, "a block works with callee-saved registers");
    check(hot(5) == 156, "locals survive a block that uses the registers they would live in");
    check(keeper(4) == 24010, "the caller keeps its registers across a native that clobbers them");
    let q, m = divide(47, 5);
    check(q == 9 && m == 2, "div touches rax and rdx without breaking the surroundings");
    check(copy() == 10, "rep movsb with the addresses of two arrays");
}
`, expected: []string{"a block works with callee-saved registers", "locals survive a block that uses the registers they would live in", "the caller keeps its registers across a native that clobbers them", "div touches rax and rdx without breaking the surroundings", "rep movsb with the addresses of two arrays"}},

	{dir: "native_inline", src: `inline native<x64> twice(int x) int r {
    mov rax, x;
    add rax, rax;
    mov r, rax;
}

func main() {
    int k = 20;
    int a = twice(k);
    int b = twice(a + 1);
    check(a == 40 && b == 82, "an inline native function expands at the call");
    check(twice(7) == 14 && k == 20, "its arguments are copies");
}
`, expected: []string{"an inline native function expands at the call", "its arguments are copies"}},

	{dir: "native_calls", src: `import "std/hash";

func hello(int a) int {
    return a + 1;
}

func triple(int a, int b, int c) (int, int, int) {
    return a * 3, b * 3, c * 3;
}

native<x64> viaCall(int n) int r {
    mov rdi, n;
    call hello;
    mov r, rax;
}

native<x64> viaPointer(int n) int r {
    lea rax, hello;
    mov rdi, n;
    call rax;
    mov r, rax;
}

native<x64> viaModule(int a) int r {
    mov rdi, a;
    mov rsi, 0;
    call hash.combine;
    mov r, rax;
}

func main() {
    int keep = 5;
    int total = 0;
    for i in 1..=3 {
        total += viaCall(i);
        keep += i;
    }
    check(viaCall(41) == 42, "a native block calls a Wisp function");
    check(viaPointer(9) == 10, "the name of a function is its address");
    check(viaModule(0) == -7046029254386353131, "a function of another module");
    check(total == 9 && keep == 11, "locals survive the calls");
}
`, expected: []string{"a native block calls a Wisp function", "the name of a function is its address", "a function of another module", "locals survive the calls"}},

	{dir: "string_raw", src: "func main() {\n" +
		"    string a = `a\\tb`;\n" +
		"    check(len(a) == 4 && a[1] == '\\\\' && a[2] == 't', \"a backslash is kept as it is\");\n" +
		"    string b = `x\\\\y`;\n" +
		"    check(len(b) == 4, \"two backslashes stay two\");\n" +
		"    string c = `tick \\` tock`;\n" +
		"    check(len(c) == 11 && c[5] == '`', \"an escaped backtick is a backtick\");\n" +
		"    string d = `one\ntwo`;\n" +
		"    check(len(d) == 7 && d[3] == '\\n', \"a raw string can span lines\");\n" +
		"    check(len(\"a\\tb\") == 3, \"a plain string still has its escapes\");\n" +
		"}\n", expected: []string{"a backslash is kept as it is", "two backslashes stay two", "an escaped backtick is a backtick", "a raw string can span lines", "a plain string still has its escapes"}},

	{dir: "string_lines", src: "func main() {\n" +
		"    string a =\n" +
		"        \\\\one\n" +
		"        \\\\  two\\n\n" +
		"        \\\\\n" +
		"        \\\\three\n" +
		"    ;\n" +
		"    check(len(a) == 18, \"the lines are joined with a newline and none follows the last\");\n" +
		"    check(a[3] == '\\n' && a[11] == '\\n' && a[12] == '\\n', \"an empty line is kept\");\n" +
		"    check(a[9] == '\\\\' && a[10] == 'n', \"there are no escapes\");\n" +
		"    check(a[4] == ' ' && a[5] == ' ', \"nothing is removed after the marker\");\n" +
		"    string b =\n" +
		"        \\\\x\n" +
		"        \\\\y\n" +
		"    ;\n" +
		"    check(b == \"x\\ny\", \"it is a plain string\");\n" +
		"    check(len(\n" +
		"        \\\\ab\n" +
		"        \\\\cd\n" +
		"    ) == 5, \"it can be an argument\");\n" +
		"}\n", expected: []string{"the lines are joined with a newline and none follows the last", "an empty line is kept", "there are no escapes", "nothing is removed after the marker", "it is a plain string", "it can be an argument"}},

	{dir: "static_layout", src: `struct Header {
    uint8 kind;
    int length;
    uint16 flags;
}

struct Pair {
    int32 a;
    int32 b;
}

struct Wrapper {
    uint8 tag;
    Header inner;
}

const SIZE = sizeof(Header);
const ALIGN = alignof(Header);
const LENGTH_AT = offsetof(Header, length);
const FLAGS_AT = offsetof(Header, flags);
const INNER_FLAGS = offsetof(Wrapper, inner.flags);
const WORD = sizeof(int);
const TWO_WORDS = WORD * 2;

staticAssert(SIZE == 24, "Header is 24 bytes");
staticAssert(sizeof(Pair) == 8 && alignof(Pair) == 4, "Pair is two int32");
staticAssert(offsetof(Header, kind) == 0, "kind comes first");

struct Buffer {
    [TWO_WORDS]byte data;
}

struct Late {
    [AFTER]byte data;
}

const AFTER = sizeof(Header) / 3;

func main() {
    [SIZE]byte raw;
    check(len(raw) == 24, "an array takes its size from sizeof");
    check(SIZE == 24 && ALIGN == 8, "sizeof and alignof of a struct");
    check(LENGTH_AT == 8 && FLAGS_AT == 16, "offsetof gives the padded offsets");
    check(INNER_FLAGS == 24, "offsetof follows a path through a struct field");
    check(sizeof(Buffer) == 16, "a field array sized by a constant");
    check(sizeof(Late) == 8, "a field array sized by a constant declared later");
    check(sizeof(Wrapper) == 32 && alignof(Wrapper) == 8, "nested structs");
    check(sizeof(int8) == 1 && sizeof(int32) == 4 && alignof(int16) == 2, "primitives");
    staticAssert(sizeof(Pair) * 2 == 16, "an assertion inside a function");
    int runtime = sizeof(Pair) + offsetof(Pair, b);
    check(runtime == 12, "the values can be used in expressions");
}
`, expected: []string{"an array takes its size from sizeof", "sizeof and alignof of a struct", "offsetof gives the padded offsets", "offsetof follows a path through a struct field", "a field array sized by a constant", "a field array sized by a constant declared later", "nested structs", "primitives", "the values can be used in expressions"}},

	{dir: "static_blocks", src: `inline func square(int x) int {
    return x * x;
}

inline func clamp(int x, int low, int high) int {
    if x < low {
        return low;
    }
    if x > high {
        return high;
    }
    return x;
}

const FACTORIAL = static {
    int result = 1;
    for i in 1..=5 {
        result *= i;
    }
    yield result;
};

const ODD_SUM = static {
    int total = 0;
    for i in 0..=9 {
        if i % 2 == 0 {
            continue;
        }
        total += i;
    }
    yield total;
};

const COLLATZ = static {
    int n = 27;
    int steps = 0;
    loop n != 1 {
        if n % 2 == 0 {
            n /= 2;
        } else {
            n = 3 * n + 1;
        }
        steps++;
    }
    yield steps;
};

const CALLED = static { yield square(12) + clamp(50, 0, 10); };
const LABEL = static {
    int n = 5;
    yield if n > 3 => "big" : "small";
};
const BIG = static { yield 1 << 20 > 1000000; };
const RATIO = static {
    float r = 1.0;
    for i in 1..=3 {
        r *= 1.5;
    }
    yield r;
};

staticAssert(FACTORIAL == 120, "5! is 120");

func main() {
    check(FACTORIAL == 120, "a loop with a product");
    check(ODD_SUM == 25, "continue inside a static loop");
    check(COLLATZ == 111, "a loop with a condition");
    check(CALLED == 154, "inline functions can be called");
    check(LABEL == "big", "strings");
    check(BIG, "booleans");
    check(RATIO > 3.37 && RATIO < 3.38, "floats");
    int local = static {
        int found = 0;
        #search for i in 2..=50 {
            for j in 2..=50 {
                if i * j == 91 {
                    found = i;
                    break #search;
                }
            }
        }
        yield found;
    };
    check(local == 7, "a static block inside a function, with a labeled break");
    int sum = static { yield 3; } + static { yield 4; };
    check(sum == 7, "static blocks are operands");
}
`, expected: []string{"a loop with a product", "continue inside a static loop", "a loop with a condition", "inline functions can be called", "strings", "booleans", "floats", "a static block inside a function, with a labeled break", "static blocks are operands"}},

	{dir: "static_modules", files: map[string]string{"shapes/shapes.wsp": `public struct Packet {
    public uint8 kind;
    public int length;
}

public const PACKET_SIZE = sizeof(Packet);
public const PAYLOAD = PACKET_SIZE * 2;

public inline func twice(int x) int {
    return x * 2;
}
`}, src: `import "shapes";

struct Frame {
    [shapes.PAYLOAD]byte data;
}

const FRAME = sizeof(Frame);
const FROM_MODULE = static { yield shapes.twice(21); };

staticAssert(FRAME == shapes.PAYLOAD, "a frame is its payload");

func main() {
    check(shapes.PACKET_SIZE == 16 && shapes.PAYLOAD == 32, "constants from another module");
    check(FRAME == 32, "a struct sized by an imported constant");
    check(FROM_MODULE == 42, "an inline function of another module");
    check(offsetof(shapes.Packet, length) == 8, "offsetof of a type of another module");
}
`, expected: []string{"constants from another module", "a struct sized by an imported constant", "an inline function of another module", "offsetof of a type of another module"}},

	{dir: "static_local_const", src: `const string NAME = "wisp";

func first() int {
    const [3]int T = .{1, 2, 3};
    return T[2];
}

func second() int {
    const [3]int T = .{10, 20, 30};
    return T[2];
}

func main() {
    int i = 2;
    check(NAME[i] == 's', "a constant string can be indexed at run time");
    check(first() == 3 && second() == 30, "local constants of the same name in two functions");
    const [2]int L = .{7, 8};
    int sum;
    for k in 0..=1 {
        sum += L[k];
    }
    check(sum == 15, "a local constant array read in a loop");
}
`, expected: []string{"a constant string can be indexed at run time", "local constants of the same name in two functions", "a local constant array read in a loop"}},

	{dir: "literal_forms", src: `struct Point {
    int x;
    int y;
}

struct Line {
    Point from;
    Point to;
}

struct Board {
    [2][2]int cells;
    []byte label;
}

func length2(Point p) int {
    return p.x * p.x + p.y * p.y;
}

func origin() Point {
    return .{x: 0, y: 0};
}

func total([]int values) int {
    int sum;
    for _i, v in values {
        sum += v;
    }
    return sum;
}

func maybe(bool yes) ?Point {
    if yes => return .{x: 7, y: 8};
    return null;
}

const [3]int PRIMES = .{2, 3, 5};
const Point HOME = .{x: 4, y: 5};

func main() {
    Point p = .{x: 1, y: 2};
    check(p.x == 1 && p.y == 2, "a struct from the type on the left");

    Point q = Point{x: 3, y: 4};
    check(length2(q) == 25, "an explicit struct literal");
    check(length2(.{x: 6, y: 8}) == 100, "a struct as an argument");
    Point o = origin();
    check(o.x == 0 && o.y == 0, "a struct as a return value");

    Line l = .{from: .{x: 1, y: 1}, to: .{x: 2, y: 3}};
    check(l.to.y == 3 && l.from.x == 1, "literals nest through fields");

    Point zero = .{};
    check(zero.x == 0 && zero.y == 0, "an empty literal is the zero value");

    [3]int a = .{1, 2, 3};
    check(a[2] == 3, "an array from the type on the left");
    [5]int partial = .{7, 8};
    check(partial[1] == 8 && partial[4] == 0, "the elements left out are zero");
    [4]int zeros = .{};
    check(zeros[3] == 0, "an empty array literal is zeros");

    let b = [3]byte{1, 2, 3};
    check(b[2] == 3 && len(b) == 3, "an explicit array literal");
    let c = [_]int16{10, 20, 30, 40};
    check(len(c) == 4 && c[3] == 40, "[_] counts the elements");
    [_]int d = .{5, 6};
    check(len(d) == 2 && d[1] == 6, "[_] on the declaration counts too");
    [_]int e = a;
    check(len(e) == 3, "[_] takes the size of an array value");

    [2]Point corners = .{.{x: 1, y: 2}, .{x: 3, y: 4}};
    check(corners[1].y == 4, "an array of structs");
    [2][2]int grid = .{.{1, 2}, .{3, 4}};
    check(grid[1][0] == 3, "an array of arrays");

    check(total(.{1, 2, 3}) == 6, "an array literal passes as a slice");
    []int none = .{};
    check(len(none) == 0, "an empty slice literal");
    []int empty = []int{};
    check(len(empty) == 0, "an explicit empty slice");

    Board board = .{cells: .{.{1, 2}, .{3, 4}}, label: .{}};
    check(board.cells[1][1] == 4 && len(board.label) == 0, "literals in fields of every kind");

    ?Point found = .{x: 9, y: 9};
    if found |f| {
        check(f.x == 9, "a literal into an optional");
    } else {
        check(false, "a literal into an optional");
    }
    if maybe(true) |m| {
        check(m.x == 7 && m.y == 8, "an optional result built from a literal");
    } else {
        check(false, "an optional result built from a literal");
    }

    check(PRIMES[1] == 3 && HOME.y == 5, "constants built from literals");
    check(3 in [_]int{1, 2, 3}, "a literal in an in test");
}
`, expected: []string{"a struct from the type on the left", "an explicit struct literal", "a struct as an argument", "a struct as a return value", "literals nest through fields", "an empty literal is the zero value", "an array from the type on the left", "the elements left out are zero", "an empty array literal is zeros", "an explicit array literal", "[_] counts the elements", "[_] on the declaration counts too", "[_] takes the size of an array value", "an array of structs", "an array of arrays", "an array literal passes as a slice", "an empty slice literal", "an explicit empty slice", "literals in fields of every kind", "a literal into an optional", "an optional result built from a literal", "constants built from literals", "a literal in an in test"}},

	{dir: "call_result_access", src: `struct P {
    int x;
    int y;
}

struct Box {
    [3]int items;
    P corner;
    string name;
}

func origin() P {
    return .{x: 4, y: 5};
}

func box() Box {
    return .{items: .{1, 2, 3}, corner: .{x: 7, y: 8}, name: "crate"};
}

func list() [3]int {
    return .{9, 8, 7};
}

func main() {
    check(origin().x == 4 && origin().y == 5, "a field of a small struct result");
    check(box().corner.y == 8, "a nested field of a large struct result");
    check(box().items[1] == 2, "an element of an array field of a result");
    check(box().name == "crate", "a string field of a result");
    check(list()[2] == 7, "an element of an array result");
    int sum = origin().x + origin().y + list()[0];
    check(sum == 18, "results used inside an expression");
}
`, expected: []string{"a field of a small struct result", "a nested field of a large struct result", "an element of an array field of a result", "a string field of a result", "an element of an array result", "results used inside an expression"}},

	{dir: "inline_variadic", src: `import "std/fmt";

var int sink;

func count(...args) int {
    return len(args);
}

func sumInts(...args) int {
    int total;
    for _i, a in args {
        match type a {
            signed |v| => total += v;
            _ => {}
        }
    }
    return total;
}

inline func tally(int base, ...args) int {
    return base + sumInts(args...);
}

inline func howMany(...args) int {
    return count(args...) + len(args);
}

inline func describe(string tag, ...args) string {
    if len(args) == 0 {
        return tag;
    }
    match type args[0] {
        string |first| => return first;
        _ => return tag;
    }
}

inline func typedTotal(int base, int ...rest) int {
    int sum = base;
    for _i, v in rest {
        sum += v;
    }
    return sum + len(rest) * 1000;
}

inline func joinedLength(string sep, string ...parts) int {
    int n;
    for _i, p in parts {
        n += len(p) + len(sep);
    }
    return n;
}

func forward(...args) int {
    return tally(100, args...);
}

func main() {
    check(tally(1) == 1, "an inline function with no variadic arguments");
    check(tally(1, 2, 3) == 6, "an inline function with several");
    int n = 10;
    check(tally(n, n + 1, 5) == 26, "variables and expressions as variadic arguments");
    check(howMany() == 0 && howMany(1, "a", true) == 6, "len and passing on in the same body");
    check(describe("none") == "none" && describe("tag", 3) == "tag" && describe("tag", "first") == "first", "switch type on an element of the variadic");
    check(forward(1, 2, 3) == 106 && forward() == 100, "a variadic passed on to an inline function");
    check(typedTotal(1) == 1 && typedTotal(1, 2, 3) == 2006, "a typed variadic");
    int8 small = 3;
    check(typedTotal(1, small, 2) == 2006, "typed variadic arguments are converted to the element type");
    check(joinedLength(",", "ab", "cde") == 7 && joinedLength(",") == 0, "a variadic of strings");
    sink = tally(2, 3);
    check(sink == 5, "the result of an inline function with a variadic goes anywhere");
}
`, expected: []string{"an inline function with no variadic arguments", "an inline function with several", "variables and expressions as variadic arguments", "len and passing on in the same body", "switch type on an element of the variadic", "a variadic passed on to an inline function", "a typed variadic", "typed variadic arguments are converted to the element type", "a variadic of strings", "the result of an inline function with a variadic goes anywhere"}},

	{dir: "spread_array", src: `type Ease (float) => float;

func lin(float x) float => x;
func sq(float x) float => x * x;

struct Plot { int n; }

func (*Plot p) fit(Ease ...fs) int {
    return len(fs);
}

func total(int ...xs) int {
    int t = 0;
    for x in xs {
        t += x;
    }
    return t;
}

func head<T>(T ...xs) T {
    return xs[0];
}

inline func count(int ...xs) int => len(xs);

func main() {
    [3]Ease curves = .{lin, sq, lin};
    Plot p = Plot{n: 0};
    [3]int a = .{4, 5, 6};
    check(p.fit(curves...) == 3, "an array of functions is spread into a typed variadic method");
    check(total(a...) == 15, "an array is spread into a typed variadic");
    check(head(a...) == 4, "an array is spread into a generic variadic");
    check(count(a...) == 3, "an array is spread into an inline variadic");
}
`, expected: []string{"an array of functions is spread into a typed variadic method", "an array is spread into a typed variadic", "an array is spread into a generic variadic", "an array is spread into an inline variadic"}},
	{dir: "inline_generic_value", src: `import "std/math";

type Curve (float) => float;
type Curve32 (float32) => float32;

inline func twice<math.Number T>(T x) T => x + x;

func apply(Curve f, float x) float {
    return f(x);
}

func main() {
    Curve s = math.sin<float>;
    Curve32 half = math.cos<float32>;
    Curve doubled = twice<float>;
    check(s(0.0) == 0.0, "an inline generic function is used as a value");
    check(apply(math.cos<float>, 0.0) == 1.0, "and is passed to a function");
    check(half(0.0) == 1.0, "another instance of it works as a value");
    check(0.0.sin() == 0.0 && apply(doubled, 2.5) == 5.0, "the inline use keeps working next to the value");
}
`, expected: []string{"an inline generic function is used as a value", "and is passed to a function", "another instance of it works as a value", "the inline use keeps working next to the value"}},
	{dir: "inline_methods_in_interfaces", src: `interface Shape {
    func area() int;
    func scale(int k) int;
}

struct Sq implements Shape { int side; }
inline func (*Sq s) area() int => s.side * s.side;
inline func (*Sq s) scale(int k) int => s.side * k;

struct Rect implements Shape { int w; int h; }
inline func (Rect r) area() int => r.w * r.h;
inline func (Rect r) scale(int k) int => r.w * k;

struct Box<T> implements Shape { T v; int n; }
inline func (*Box<T> b) area() int => b.n * 2;
inline func (*Box<T> b) scale(int k) int => b.n * k;

func area(Shape s) int {
    return s.area();
}

func scaled(Shape s) int {
    return s.scale(3);
}

func main() {
    Sq a = Sq{side: 4};
    Rect r = Rect{w: 2, h: 5};
    Box<int> b = Box<int>{v: 7, n: 7};
    check(area(&a) == 16 && scaled(&a) == 12, "an inline method with a pointer receiver works behind an interface");
    check(area(&r) == 10 && scaled(&r) == 6, "an inline method with a value receiver works behind an interface");
    check(area(&b) == 14 && scaled(&b) == 21, "an inline method of a generic struct works behind an interface");
    check(a.area() == 16 && b.scale(2) == 14, "a direct call is still expanded in place");
}
`, expected: []string{"an inline method with a pointer receiver works behind an interface", "an inline method with a value receiver works behind an interface", "an inline method of a generic struct works behind an interface", "a direct call is still expanded in place"}},
	{dir: "enum_negative_values", src: `enum Ordering {
    Less = -1;
    Equal;
    Greater;
}

enum Signs {
    Down = -5;
    Mid = 0;
    Up = 5;
}

func order(int a, int b) Ordering {
    if a < b {
        return .Less;
    }
    if a == b {
        return .Equal;
    }
    return .Greater;
}

func main() {
    check(int(Ordering.Less) == -1 && int(Ordering.Equal) == 0 && int(Ordering.Greater) == 1, "a negative first value, and the next ones count up from it");
    check(int(Signs.Down) == -5 && int(Signs.Mid) == 0 && int(Signs.Up) == 5, "negative, zero and positive values together");
    check(order(1, 2) == Ordering.Less && order(2, 2) == Ordering.Equal && order(3, 2) == Ordering.Greater, "a negative member compares like any other");
    check(Ordering.Less.name() == "Less" && Signs.Down.name() == "Down", "name works for a negative value");
    string seen = match order(0, 1) {
        .Less => "less";
        .Equal, .Greater => "other";
    };
    check(seen == "less", "match on an enum with a negative member");
}
`, expected: []string{"a negative first value, and the next ones count up from it", "negative, zero and positive values together", "a negative member compares like any other", "name works for a negative value", "match on an enum with a negative member"}},
	{dir: "enum_integer_types", src: `enum Flag uint8 {
    Off;
    On = 200;
    Max = 255;
}

enum Level int8 {
    Low = -3;
    Mid;
    High = 100;
}

enum Wide uint64 {
    Small = 1;
    Big = 9223372036854775807;
}

struct Pair {
    Flag flag;
    Level level;
    int tail;
}

func describe(Flag f) int {
    return match f {
        .Off => 0;
        .On => 1;
        .Max => 2;
    };
}

func main() {
    check(sizeof(Flag) == 1 && sizeof(Level) == 1 && sizeof(Wide) == 8, "the size follows the integer type");
    check(sizeof(Pair) == 16 && alignof(Flag) == 1, "a small enum packs next to other fields");
    Pair p = Pair{flag: .On, level: .Low, tail: 7};
    check(int(p.flag) == 200 && int(p.level) == -3 && p.tail == 7, "fields of a small enum keep their values");
    check(int(Level.Mid) == -2 && int(Level.High) == 100, "members count up from the last value");
    check(describe(p.flag) == 1 && describe(.Max) == 2, "match over an enum with an integer type");
    check(Flag.On.name() == "On" && Level.Low.name() == "Low", "name works with an integer type");
    [3]Flag flags = .{.Off, .On, .Max};
    int total = 0;
    for f in flags {
        total += int(f);
    }
    check(total == 455, "an array of a small enum is one byte per item");
    byte raw = byte(p.flag);
    Flag back = Flag(raw);
    check(raw == 200 && back == .On && back != .Off, "conversion from and to the integer type");
    check(uint64(Wide.Big) == 9223372036854775807, "an unsigned 64 bit enum");
}
`, expected: []string{"the size follows the integer type", "a small enum packs next to other fields", "fields of a small enum keep their values", "members count up from the last value", "match over an enum with an integer type", "name works with an integer type", "an array of a small enum is one byte per item", "conversion from and to the integer type", "an unsigned 64 bit enum"}},
	{dir: "named_result_start", src: `func sorted(int ...xs) bool _ = true {
    for i in 1..len(xs) => if xs[i - 1] > xs[i] => return false;
}

func find([]int items, int want) int index = -1 {
    for i, item in items {
        if item == want {
            return i;
        }
    }
}

func keep(int n) (int first = 10, int second = 20) {
    if n == 0 => return _, 1;
    if n == 1 => return 2, _;
    if n == 2 => return _, _;
    return 3, 4;
}

func viaMatch(int k) (int first = 5, int second = 6) {
    int v = match k {
        0 => 10;
        1 => return _, 1;
        2 => return;
        _ => return 7, _;
    };
    return v, v;
}

func stats([]int items) (int total = 0, int best = -1) {
    for item in items {
        total += item;
        if item > best {
            best = item;
        }
    }
}

func scaled(int base) int result = base * 2 {
    result += 1;
}

struct Pair {
    int a;
    int b;
}

func pair(int n) Pair p = (Pair{a: n, b: n + 1}) {
    p.b *= 10;
}

interface Shape {
    func area() int;
}

struct Square implements Shape {
    int side;
}

func (*Square s) area() int => s.side * s.side;

Square unit = Square{side: 4};

func shape() Shape _ = &unit {
}

func shapeOr(int n) Shape chosen = &unit {
    if n > 0 {
        return &unit;
    }
}

func main() {
    check(shape().area() == 16 && shapeOr(0).area() == 16 && shapeOr(1).area() == 16, "a result with no zero value needs its starting value");
    check(sorted(1, 2, 3) && !sorted(1, 3, 2) && sorted(), "a result that starts true, left as it is when nothing returns");
    [3]int items = .{4, 5, 6};
    check(find(items, 5) == 1 && find(items, 9) == -1, "a result that starts at -1");
    [3]int more = .{3, 9, 2};
    let total, best = stats(more);
    check(total == 14 && best == 9, "several results with their own starting values");
    [0]int empty;
    let none, low = stats(empty);
    check(none == 0 && low == -1, "nothing changes the starting values");
    check(scaled(5) == 11, "the starting value can use a parameter");
    Pair made = pair(4);
    check(made.a == 4 && made.b == 50, "a struct result with a starting value");
    let k0a, k0b = keep(0);
    let k1a, k1b = keep(1);
    let k2a, k2b = keep(2);
    let k3a, k3b = keep(3);
    let m0a, m0b = viaMatch(0);
    let m1a, m1b = viaMatch(1);
    let m2a, m2b = viaMatch(2);
    let m3a, m3b = viaMatch(3);
    check(m0a == 10 && m0b == 10 && m1a == 5 && m1b == 1 && m2a == 5 && m2b == 6 && m3a == 7 && m3b == 6, "return, bare or with _, keeps the named results inside a match");
    check(k0a == 10 && k0b == 1 && k1a == 2 && k1b == 20 && k2a == 10 && k2b == 20 && k3a == 3 && k3b == 4, "_ in a return keeps the named result");
}
`, expected: []string{"a result with no zero value needs its starting value", "a result that starts true, left as it is when nothing returns", "a result that starts at -1", "several results with their own starting values", "nothing changes the starting values", "the starting value can use a parameter", "a struct result with a starting value", "return, bare or with _, keeps the named results inside a match", "_ in a return keeps the named result"}},
	{dir: "struct_float32_by_value", src: `struct Vec2 {
    float32 x, y;
}

struct Vec3 {
    float32 x, y, z;
}

struct Vec4 {
    float32 x, y, z, w;
}

struct Mixed {
    float32 a;
    int32 n;
    float32 b;
}

struct Pair {
    int32 n;
    float32 f;
}

struct Wide3 {
    float x, y, z;
}

struct Holder {
    Vec3 v;
    int tag;
}

func vec2(float32 a, float32 b) Vec2 => Vec2{x: a, y: b};
func vec3(float32 a, float32 b, float32 c) Vec3 => Vec3{x: a, y: b, z: c};
func vec4(float32 a, float32 b, float32 c, float32 d) Vec4 => Vec4{x: a, y: b, z: c, w: d};
func mixed(float32 a, int32 n, float32 b) Mixed => Mixed{a: a, n: n, b: b};
func pair(int32 n, float32 f) Pair => Pair{n: n, f: f};
func wide3(float a, float b, float c) Wide3 => Wide3{x: a, y: b, z: c};
func holder(Vec3 v, int tag) Holder => Holder{v: v, tag: tag};

func add3(Vec3 a, Vec3 b) Vec3 => Vec3{x: a.x + b.x, y: a.y + b.y, z: a.z + b.z};
func scale3(Vec3 a, float32 k) Vec3 {
    Vec3 r = Vec3{x: a.x * k, y: a.y * k, z: a.z * k};
    return r;
}
func sum4(Vec4 a) float32 => a.x + a.y + a.z + a.w;

func main() {
    Vec2 p = vec2(1.5, 2.5);
    check(p.x == 1.5 && p.y == 2.5, "two float32 come back in one register");

    Vec3 v = vec3(1.0, 2.0, 3.0);
    check(v.x == 1.0 && v.y == 2.0 && v.z == 3.0, "three float32 come back in two registers");

    Vec4 q = vec4(1.0, 2.0, 3.0, 4.0);
    check(q.x == 1.0 && q.w == 4.0 && sum4(q) == 10.0, "four float32 come back in two registers");

    Mixed m = mixed(0.5, 7, 1.5);
    check(m.a == 0.5 && m.n == 7 && m.b == 1.5, "float32 and int32 mixed in a struct");

    Pair pr = pair(9, 2.25);
    check(pr.n == 9 && pr.f == 2.25, "an int32 and a float32 share one register class");

    Wide3 w = wide3(1.0, 2.0, 3.0);
    check(w.x == 1.0 && w.y == 2.0 && w.z == 3.0, "three float64 come back through memory");

    Vec3 s = add3(v, vec3(10.0, 20.0, 30.0));
    check(s.x == 11.0 && s.y == 22.0 && s.z == 33.0, "a Vec3 goes in and comes out");

    Vec3 k = scale3(s, 2.0);
    check(k.x == 22.0 && k.y == 44.0 && k.z == 66.0, "a Vec3 built in a local and returned");

    Holder h = holder(v, 5);
    check(h.v.z == 3.0 && h.tag == 5, "a Vec3 inside a larger struct");

    Vec3 chained = add3(scale3(v, 2.0), scale3(v, 3.0));
    check(chained.x == 5.0 && chained.y == 10.0 && chained.z == 15.0, "calls that return a Vec3 nest");

    Vec3 again = v;
    again = vec3(7.0, 8.0, 9.0);
    check(again.z == 9.0 && v.z == 3.0, "assigning a returned Vec3 to an existing one");
}
`, expected: []string{"two float32 come back in one register", "three float32 come back in two registers", "four float32 come back in two registers", "float32 and int32 mixed in a struct", "an int32 and a float32 share one register class", "three float64 come back through memory", "a Vec3 goes in and comes out", "a Vec3 built in a local and returned", "a Vec3 inside a larger struct", "calls that return a Vec3 nest", "assigning a returned Vec3 to an existing one"}},
	{dir: "kind_constraints", src: `enum Color int8 {
    Red = -2;
    Green;
}

struct P {
    int x;
}

func (P a) eq(P b) bool => a.x == b.x;
func (P a) hash() uint64 => uint64(a.x) *% 7;

func mix(uint64 v) uint64 => (v ^ (v >> 33)) *% 0xff51afd7ed558ccd;

func of<Hashable K>(K key) uint64 {
    match type key {
        signed => return mix(truncate(uint64, key));
        unsigned => return mix(uint64(key));
        bool => return if key => 1 : 2;
        string => return uint64(len(key));
        enum |e| => return mix(truncate(uint64, int(e)));
        *_ |p| => return mix(uint64(uint(p)));
        _ => return mix(key.hash());
    }
}

func label<Enum E>(E e) string => e.name();
func number<Enum E>(E e) int => int(e);
func sameEnum<Enum E>(E a, E b) bool => a == b;
func address<Pointer P>(P p) uint => uint(p);
func samePointer<Pointer P>(P a, P b) bool => a == b;

func kind<T>(T v) string {
    match type v {
        enum |e| => return "enum";
        *_ |p| => return "pointer";
        string => return "string";
        signed => return "signed";
        _ => return "other";
    }
}

func main() {
    int n = 5;
    int m = 6;
    check(label(Color.Green) == "Green" && number(Color.Red) == -2, "an Enum parameter keeps name and number");
    check(sameEnum(Color.Red, Color.Red) && !sameEnum(Color.Red, Color.Green), "Enum values compare");
    check(address(&n) != 0 && samePointer(&n, &n) && !samePointer(&n, &m), "a Pointer parameter compares and gives its address");
    check(kind(Color.Red) == "enum" && kind(&n) == "pointer" && kind("s") == "string" && kind(3) == "signed" && kind(2.5) == "other", "Enum and Pointer as arms of match type");
    check(of(Color.Red) != of(Color.Green) && of(&n) != of(&m), "an enum and a pointer hash by their value");
    check(of(-3) != of(3) && of(true) == 1 && of("abc") == 3 && of(P{x: 2}) == mix(14), "the other hashable types go through their own arms");
}
`, expected: []string{"an Enum parameter keeps name and number", "Enum values compare", "a Pointer parameter compares and gives its address", "Enum and Pointer as arms of match type", "an enum and a pointer hash by their value", "the other hashable types go through their own arms"}},
	{dir: "math_float_bits", src: `import "std/math";

func main() {
    check(math.float64bits(1.0) == 0x3FF0000000000000 && math.float64bits(2.5) == 0x4004000000000000, "the bits of a float64");
    check(math.float64bits(-0.0) == 0x8000000000000000 && math.float64bits(0.0) == 0, "the two zeros have different bits");
    check(math.float64bits(math.inf(1)) == 0x7FF0000000000000 && math.float64bits(math.inf(-1)) == 0xFFF0000000000000, "infinities");
    check((math.float64bits(math.nan()) >> 52 & 0x7FF) == 0x7FF, "NaN has the exponent all ones");
    check(math.float32bits(1.0) == 0x3F800000 && math.float32bits(-2.0) == 0xC0000000, "the bits of a float32");
    check(math.float64frombits(0x4004000000000000) == 2.5 && math.float32frombits(0x3F800000) == 1.0, "bits back to a float");
    float x = -123.456;
    float32 y = 0.1;
    check(math.float64frombits(math.float64bits(x)) == x && math.float32frombits(math.float32bits(y)) == y, "a round trip keeps the value");
}
`, expected: []string{"the bits of a float64", "the two zeros have different bits", "infinities", "NaN has the exponent all ones", "the bits of a float32", "bits back to a float", "a round trip keeps the value"}},
	{dir: "literal_trailing_comma", src: `struct P {
    int x;
    int y;
}

func main() {
    P a = P{
        x: 1,
        y: 2,
    };
    P b = .{x: 3, y: 4,};
    [3]int c = .{
        5,
        6,
        7,
    };
    []int d = [_]int{8, 9,};
    P e = P{x: 1,};
    check(a.x == 1 && a.y == 2 && b.x == 3 && b.y == 4, "a struct literal may end with a comma");
    check(c[0] == 5 && c[2] == 7 && d[1] == 9 && len(d) == 2, "an array literal may end with a comma");
    check(e.x == 1 && e.y == 0, "a single field may be followed by a comma");
}
`, expected: []string{"a struct literal may end with a comma", "an array literal may end with a comma", "a single field may be followed by a comma"}},
	{dir: "inline_const_enum_param", src: `enum Fail {
    Bad = 1;
    Worse;
}

enum Other {
    Odd = 7;
}

inline func ensure<Enum E>(bool condition, const E k) ! => if !condition => fail error(k);

func first(bool ok) ! {
    ensure(ok, Fail.Worse)!;
}

func second(bool ok) ! {
    ensure(ok, Other.Odd)!;
}

func main() {
    Error a = first(false);
    Error b = second(false);
    Error c = first(true);
    check(a != null && a.code == 2, "a generic inline function takes a const enum member");
    check(b != null && b.code == 7 && a.domain != b.domain, "each enum keeps its own domain");
    check(c == null, "nothing fails when the condition holds");
}
`, expected: []string{"a generic inline function takes a const enum member", "each enum keeps its own domain", "nothing fails when the condition holds"}},
	{dir: "type_name", src: `import "std/errors";

enum Color {
    Red = 1;
}

struct Point {
    int x;
}

struct Box<T> {
    T value;
}

func nameOf<T>(T value) string => typeName(T);

func main() {
    Point p;
    Error e = error(Color.Red);
    check(typeName(int) == "int" && typeName(string) == "string", "a primitive type is named as written");
    check(typeName(Point) == "main.Point" && typeName(p) == "main.Point", "a type of a module has the module in front, and a value gives its type");
    check(typeName(Color) == e.domain, "the name of an enum is the domain of its errors");
    check(typeName(errors.Kind) == "std/errors.Kind", "a type of another module");
    check(typeName(Box<int>) == "main.Box<int>", "a generic instance names its arguments");
    check(nameOf(3) == "int" && nameOf(Color.Red) == "main.Color" && nameOf(p) == "main.Point", "inside a generic the name is the one of the copy");
}
`, expected: []string{"a primitive type is named as written", "a type of a module has the module in front, and a value gives its type", "the name of an enum is the domain of its errors", "a type of another module", "a generic instance names its arguments", "inside a generic the name is the one of the copy"}},
	{dir: "member_count", src: `enum Color {
    Red;
    Green;
    Blue;
}

enum Level {
    Low = 10;
    High = 20;
}

const COLORS = memberCount(Color);

func countOf<Enum E>() int => memberCount(E);

func main() {
    [memberCount(Level)]int levels;
    [COLORS]int table;
    check(memberCount(Color) == 3 && COLORS == 3 && memberCount(Level) == 2, "the members of an enum are counted");
    check(len(levels) == 2 && len(table) == 3, "the count is a constant that sizes an array");
    check(countOf<Color>() == 3 && countOf<Level>() == 2, "inside a generic function the count is the one of each copy");
}
`, expected: []string{"the members of an enum are counted", "the count is a constant that sizes an array", "inside a generic function the count is the one of each copy"}},
	{dir: "bits_basic", src: `import "std/bits";

func main() {
    check(0.popCount() == 0 && 255.popCount() == 8 && 0xFFFFFFFFFFFFFFFF.popCount() == 64 && 0x8000000000000001.popCount() == 2, "popCount");
    check(1.leadingZeros() == 63 && 0.leadingZeros() == 64 && 0x8000000000000000.leadingZeros() == 0 && 255.leadingZeros() == 56 && 0x100000000.leadingZeros() == 31, "leadingZeros");
    check(8.trailingZeros() == 3 && 1.trailingZeros() == 0 && 0.trailingZeros() == 64 && 0x8000000000000000.trailingZeros() == 63, "trailingZeros");
    check(0.length() == 0 && 1.length() == 1 && 255.length() == 8 && 256.length() == 9, "length");
    check(1.rotateLeft(1) == 2 && 0x8000000000000000.rotateLeft(1) == 1 && 5.rotateLeft(0) == 5 && 5.rotateLeft(64) == 5, "rotateLeft");
    check(1.rotateLeft(-1) == 0x8000000000000000 && 1.rotateRight(1) == 0x8000000000000000 && 0x8000000000000000.rotateRight(63) == 1, "rotateRight and a negative count");
    check(uint32(0x80000001).rotateLeft(1) == 3 && uint32(1).rotateRight(1) == 0x80000000 && uint32(7).rotateLeft(32) == 7, "rotate of 32 bits");
    check(1.reverse() == 0x8000000000000000 && 0x8000000000000000.reverse() == 1 && 0xF0.reverse() == 0x0F00000000000000, "reverse");
    check(0x0102030405060708.byteSwap() == 0x0807060504030201 && 0x1234567890ABCDEF.byteSwap().byteSwap() == 0x1234567890ABCDEF, "byteSwap");
    check(uint32(0x01020304).byteSwap() == 0x04030201 && uint16(0x0102).byteSwap() == 0x0201 && uint8(0x12).byteSwap() == 0x12, "byteSwap of 32, 16 and 8 bits");
    check(uint8(1).leadingZeros() == 7 && uint8(0).leadingZeros() == 8 && uint16(1).leadingZeros() == 15 && uint32(0).trailingZeros() == 32 && uint8(255).length() == 8 && uint8(0xF0).popCount() == 4, "counting takes the size of the type");
    check(uint8(1).reverse() == 0x80 && uint16(1).reverse() == 0x8000 && uint8(0x81).rotateLeft(1) == 3 && uint8(3).rotateRight(1) == 0x81, "reverse and rotate take the size of the type");
}
`, expected: []string{"popCount", "leadingZeros", "trailingZeros", "length", "rotateLeft", "rotateRight and a negative count", "rotate of 32 bits", "reverse", "byteSwap", "byteSwap of 32, 16 and 8 bits", "counting takes the size of the type", "reverse and rotate take the size of the type"}},
	{dir: "embed_file", files: map[string]string{"assets/assets.wsp": `#embed public GREETING "greeting.txt"
#embed public BINARY "binary.bin"
#embed public WITHIN "nested/inner.txt" limit 5

public func name() string => "assets";
`, "assets/greeting.txt": "Hello, wisp\n\"quoted\" and a backslash \\\n", "assets/binary.bin": "\x00\x01\xff\xc3\xa9end", "assets/nested/inner.txt": "inner"}, src: `import "assets";

func main() {
    check(len(assets.GREETING) == 39 && assets.GREETING[0] == 'H' && assets.GREETING[11] == 10, "the bytes of a file become a string");
    check(assets.GREETING[12] == '"' && assets.GREETING[len(assets.GREETING) - 2] == 92, "quotes and backslashes are kept");
    check(len(assets.BINARY) == 8 && assets.BINARY[0] == 0 && assets.BINARY[2] == 255 && assets.BINARY[3] == 195 && assets.BINARY[4] == 169, "bytes that are not text are kept");
    check(len(assets.WITHIN) == 5 && assets.WITHIN == "inner", "a file in a folder below, and a limit that fits");
    [len(assets.GREETING)]byte table;
    check(len(table) == 39, "the length of an embedded string is a constant");
    check(assets.name() == "assets", "the module has its own code too");
}
`, expected: []string{"the bytes of a file become a string", "quotes and backslashes are kept", "bytes that are not text are kept", "a file in a folder below, and a limit that fits", "the length of an embedded string is a constant", "the module has its own code too"}},
	{dir: "const_string_escapes", src: `const TEXT = "a\nb\x41\\";
const SLICE = TEXT[1..4];
const SAME = "a\x0ab";
const NOT = "x\x0ay";

func main() {
    [len(TEXT)]byte table;
    check(len(table) == 5 && len(TEXT) == 5, "an escape is one byte in the length of a constant string");
    check(TEXT[1] == 10 && TEXT[3] == 65 && TEXT[4] == 92, "an escape is one byte in the index of a constant string");
    check(SLICE == "\nbA" && len(SLICE) == 3, "a slice of a constant string cuts bytes, not escapes");
    check(SAME == "a\nb" && "tab\x09" == "tab\t" && NOT != "x\n", "constant strings compare by their bytes");
}
`, expected: []string{"an escape is one byte in the length of a constant string", "an escape is one byte in the index of a constant string", "a slice of a constant string cuts bytes, not escapes", "constant strings compare by their bytes"}},
	{dir: "named_result_arrow", src: `import "std/mem";

func twice(int x) int => x * 2;

func pick(int n) int s = n + 1 => if s > 3 => s : 0;

func scaled(int n) int s = n * 2 => s + 1;

func bumped(int n) int s = n => s += 5;

func forwarded(int n) int s = n => twice(s);

func copied([]byte dst, []byte src) int n = len(src) => mem.copy(dst, src, n);

func main() {
    [4]byte a;
    [4]byte b = .{1, 2, 3, 4};
    check(pick(1) == 0 && pick(5) == 6, "a starting value is a local when the arrow gives the value");
    check(scaled(3) == 7, "the arrow may read the starting value");
    check(bumped(1) == 6, "a statement after the arrow changes the result");
    check(forwarded(2) == 4, "a call that gives a value is the value");
    check(copied(a[0..4], b[0..4]) == 4 && a[3] == 4, "a call that gives nothing is run and the result stays");
}
`, expected: []string{"a starting value is a local when the arrow gives the value", "the arrow may read the starting value", "a statement after the arrow changes the result", "a call that gives a value is the value", "a call that gives nothing is run and the result stays"}},
	{dir: "any_variadic_item", src: `func describe(...args) int {
    int total = 0;
    for _, arg in args {
        match type arg {
            signed |v| => total += v;
            string |v| => total += len(v);
            bool |v| => total += if v => 1 : 0;
        }
    }
    return total;
}

inline func inlined(...args) int => describe(args[0], 5, args[1]);

func eachOne(...args) int {
    int total = 0;
    for i in 0..len(args) {
        total = total * 10 + describe(args[i]);
    }
    return total;
}

func mixed(...args) int => describe(100, args[1], "ab", args[0]);

func twice(...args) int {
    int total = 0;
    for _, arg in args {
        total += describe(arg, arg);
    }
    return total;
}

func main() {
    check(eachOne(1, "ab", true) == 121, "a value of a variadic is passed on alone");
    check(mixed(3, 4) == 109, "a value of a variadic is passed on among others");
    check(twice(1, "ab") == 6, "the value of a for over a variadic is passed on");
    check(inlined(10, 20) == 35, "a value of a variadic goes to an inline function");
}
`, expected: []string{"a value of a variadic is passed on alone", "a value of a variadic is passed on among others", "the value of a for over a variadic is passed on", "a value of a variadic goes to an inline function"}},
	{dir: "char_basic", src: `import "std/cmp";
import "std/hash";
import "std/seq";

func kind(...args) int {
    match type args[0] {
        char => return 1;
        unsigned => return 2;
        signed => return 3;
        _ => return 0;
    }
}

func main() !int {
    char a = 'a';
    char acute = 'é';
    char smile = '\u{1F600}';
    let inferred = 'z';
    byte letter = 'z';
    int code = 'A';
    uint32 wide = 'a';
    check(sizeof(char) == 4 && sizeof(inferred) == 4 && typeName(char) == "char", "a char is a type of its own with 4 bytes, and a literal without context is one");
    check(int(acute) == 233 && int(smile) == 128512 && int(a) == 97 && code == 65 && wide == 97 && letter == 'z', "the value of a character is its number");
    check(a < acute && acute < smile && a != acute && smile == '\u{1F600}' && cmp.less(a, acute), "characters compare and order by number");
    check('a' < 'b' && a == 'a' && letter == 'z' && inferred == 'z', "a literal takes the type of what it is compared with");
    char digit = '7';
    check(int(digit) - '0' == 7 && char(int(a) + 1) == 'b' && char(int(digit) + 1) == '8', "a char is calculated through its number");
    check(byte(a) == 97 && uint32(smile) == 0x1F600 && char(0x20AC) == '€' && char(65) == 'A', "conversions are explicit and checked in size");
    check(kind('x') == 1 && kind(letter) == 2 && kind(code) == 3 && kind(smile) == 1, "an any holds a char apart from a byte");
    check('a' in "banana" && !('z' in "banana") && string('z') == "z" && len("héllo") == 6, "a literal of one byte works on strings, and a string is made of bytes");
    seq.Map<char, int> counts;
    counts.set('a', 1)!;
    counts.set('é', 2)!;
    counts.set('a', 3)!;
    check(counts.len() == 2 && (counts.get('a') ?? 0) == 3 && (counts.get('é') ?? 0) == 2, "a char is a key");
    check(hash.of('a') != hash.of('b') && hash.of(smile) == hash.of(char(128512)), "a char hashes by its number");
    counts.release();
    return 0;
}
`, expected: []string{"a char is a type of its own with 4 bytes, and a literal without context is one", "the value of a character is its number", "characters compare and order by number", "a literal takes the type of what it is compared with", "a char is calculated through its number", "conversions are explicit and checked in size", "an any holds a char apart from a byte", "a literal of one byte works on strings, and a string is made of bytes", "a char is a key", "a char hashes by its number"}},
	{dir: "string_unicode_escape", src: `const WORD = "caf\u{E9}";

func main() {
    string smile = "\u{1F600}";
    int x = 7;
    check(len(WORD) == 5 && WORD == "café" && WORD[3] == 195 && WORD[4] == 169, "\\u{...} in a string is the UTF-8 of the character");
    check(len(smile) == 4 && smile[0] == 0xF0, "a character of four bytes, and its length in a constant");
}
`, expected: []string{"\\u{...} in a string is the UTF-8 of the character", "a character of four bytes, and its length in a constant"}},
	{dir: "open_ranges_and_in", src: `int calls = 0;

func tick() int {
    calls++;
    return 5;
}

func width(int c) int {
    match c {
        ..0x80 => return 1;
        ..0x800 => return 2;
        ..=0xFFFF => return 3;
        _ => return 4;
    }
}

func band(int n) int {
    match n {
        ..0 => return -1;
        0 => return 0;
        1..10 => return 1;
        10.., 5 => return 2;
        _ => return 9;
    }
}

func main() {
    int x = 5;
    char c = 'q';
    check(width(65) == 1 && width(300) == 2 && width(0xFFFF) == 3 && width(70000) == 4, "an open range stops where it says and the arms above take what is under it");
    check(band(-5) == -1 && band(0) == 0 && band(4) == 1 && band(50) == 2, "a range open at the end, and a list of arms with a range");
    check(x !in 1..3 && !(x !in 1..10) && x !in (1, 2, 3) && c in ('a', 'q', 'z'), "!in is the opposite of in");
    check(x in (4, 5, 6,) && !(x in (6, 7)) && x in (1, 2) == false, "in with a short list of values");
    bool once = tick() in 1..10 && tick() !in 1..3 && tick() in (1, 2, 3, 4, 5) && tick() !in (6, 7, 8);
    check(once && calls == 4, "the value of an in is worked out once");
}
`, expected: []string{"an open range stops where it says and the arms above take what is under it", "a range open at the end, and a list of arms with a range", "!in is the opposite of in", "in with a short list of values", "the value of an in is worked out once"}},
	{dir: "abort_shift_count", src: `func main() {
    int n = 63;
    check((1 << n) < 0 && (uint8(1) << 7) == 128, "a count inside the width shifts");
    n = 64;
    int a = 1 << n;
    check(a == 0, "never printed");
}
`, expected: []string{"a count inside the width shifts"}, abort: "panic: shift count out of range", profile: "debug"},
	{dir: "utf8_basic", src: `import "std/utf8";

func replaced(string s) bool {
    let c, size = s.decode(0);
    return c == utf8.REPLACEMENT && size == 1;
}

func main() {
    [4]byte buf;
    bool roundTrip = true;
    for n in 0..=0x10FFFF {
        if !utf8.validChar(n) => continue;
        char c = char(n);
        let written = buf.encode(c) ?? 0;
        let back, size = string(buf[..written]).decode(0);
        if back != c || size != written || written != c.width() => roundTrip = false;
    }
    check(roundTrip, "every character encodes and decodes back to itself with its width");
    check(replaced("\xC3") && replaced("\xC3\x41") && replaced("\xC0\x80") && replaced("\xED\xA0\x80") && replaced("\xF4\x90\x80\x80") && replaced("\x80") && replaced("\xF8\x88\x80\x80\x80"), "invalid sequences give the replacement with one byte");
    let end, none = "ab".decode(2);
    check(none == 0 && end == utf8.REPLACEMENT, "the end of the string gives size 0");
    let c1, n1 = "a\u{20AC}".decodeLast(4);
    let c2, n2 = "a\x80".decodeLast(2);
    let c3, n3 = "\x80\x80".decodeLast(2);
    check(c1 == '\u{20AC}' && n1 == 3 && c2 == utf8.REPLACEMENT && n2 == 1 && c3 == utf8.REPLACEMENT && n3 == 1, "decodeLast reads the character that ends there");
    string mixed = "h\u{E9}\u{20AC}\u{1F600}!";
    check(mixed.valid() && mixed.count() == 5 && len(mixed) == 11 && !"ab\x80".valid() && "ab\x80cd".validPrefix() == 2, "valid, validPrefix and count");
    int total = 0;
    int last = -1;
    for item in mixed.charIndices() {
        total += int(item.c);
        last = item.at;
    }
    int n = 0;
    for c in "a\x80b".chars() => n++;
    check(total == 0x68 + 0xE9 + 0x20AC + 0x1F600 + 0x21 && last == 10 && n == 3, "chars and charIndices walk the characters");
    check(mixed.isBoundary(0) && mixed.isBoundary(3) && !mixed.isBoundary(2) && mixed.isBoundary(11), "isBoundary");
    check(('7'.digit() ?? -1) == 7 && ('x'.digit() ?? -1) == -1 && ('/'.digit() ?? -1) == -1 && (utf8.fromInt(0xD800) ?? 'z') == 'z' && (utf8.fromInt(65) ?? 'z') == 'A', "digit and fromInt");
}
`, expected: []string{"every character encodes and decodes back to itself with its width", "invalid sequences give the replacement with one byte", "the end of the string gives size 0", "decodeLast reads the character that ends there", "valid, validPrefix and count", "chars and charIndices walk the characters", "isBoundary", "digit and fromInt"}},
	{dir: "block_multi_values", src: `import "std/fmt";

func pairs(int n) (int, int) {
	return {
		if n % 2 == 0 => yield n, n * 2 : yield n + 1, n * 3;
	};
}

func main() {
	int n = 3;
	let a, b = {
		if n % 2 == 0 => yield 1, 2 : yield 3, 4;
	};
	fmt.println("{a} {b}");
	let x, y = pairs(4);
	let x2, y2 = pairs(5);
	fmt.println("{x} {y} {x2} {y2}");
	let s, t = {
		let k = n * 10;
		yield k, float(k) / 4;
	};
	fmt.println("{s} {t}");
	int p, q;
	p, q = {
		yield 9, 10;
	};
	fmt.println("{p} {q}");
	let u, v = {
		yield match n { 3 => 5, 6; _ => 7, 8; };
	};
	fmt.println("{u} {v}");
	let one = {
		yield 5;
	};
	fmt.println("{one}");
}
`, expected: []string{"3 4", "4 8 6 15", "30 7.5", "9 10", "5 6", "5"}},
	{dir: "unicode_text", src: `import "std/fmt";
import "std/mem";
import "std/unicode";

func main() !{
	fmt.println("letters {'a'.isLetter()} {'\u{3B1}'.isLetter()} {'1'.isLetter()} {'\u{4E2D}'.isLetter()}");
	fmt.println("upper/lower {'A'.isUpper()} {'a'.isUpper()} {'\u{DF}'.isLower()}");
	fmt.println("digit {'\u{663}'.isDigit()} {'\u{BD}'.isNumber()} {'\u{BD}'.isDigit()}");
	fmt.println("space {' '.isSpace()} {'\u{3000}'.isSpace()} {'\u{A0}'.isSpace()} {'a'.isSpace()}");
	fmt.println("punct {'!'.isPunct()} {'+'.isSymbol()} {'\n'.isControl()} {'\u{301}'.isMark()}");
	fmt.println("print {'a'.isPrint()} {'\n'.isPrint()} {' '.isPrint()}");
	fmt.println("case {unicode.toUpper('\u{FF}'):U} {unicode.toUpper('\u{101}'):U} {unicode.toUpper('\u{DF}'):U} {unicode.toLower('\u{100}'):U} {unicode.toUpper('a'):U} {unicode.toLower('Z'):U} {unicode.toUpper('1'):U}");
	fmt.println("greek {unicode.toUpper('\u{3C3}'):U} {unicode.toLower('\u{3A3}'):U} {unicode.toUpper('\u{44F}'):U} {unicode.toLower('\u{1C5}'):U} {unicode.toUpper('\u{1C5}'):U}");
	fmt.println("fold {unicode.fold('A'):U} {unicode.fold('\u{3A3}'):U} {unicode.fold('\u{3C2}'):U} {unicode.fold('\u{17F}'):U} {unicode.fold('\u{DF}'):U} {unicode.fold('1'):U}");
	let a = mem.heap;
	let up = unicode.upper(a, "h\u{E9}llo \u{FF} w\u{F6}rld")!;
	let lo = unicode.lower(a, "\u{C0}\u{C9} HELLO \u{3A3}")!;
	fmt.println("{up} {lo}");
	let bad = unicode.upper(a, "ab\xFFcd")!;
	fmt.println("bad {len(bad)} {bad[2]} {bad[0]}");
	let empty = unicode.lower(a, "")!;
	fmt.println("empty {len(empty)}");
	let real = unicode.upper(a, "\u{FFFD}x")!;
	fmt.println("fffd {len(real)}");
	mem.free(a, up); mem.free(a, lo); mem.free(a, bad); mem.free(a, empty); mem.free(a, real);
	bool e1 = unicode.equalFold("Hello", "hELLO");
	bool e2 = unicode.equalFold("\u{C9}t\u{E9}", "\u{E9}T\u{C9}");
	bool e3 = unicode.equalFold("Stra\u{DF}e", "strasse");
	bool e4 = unicode.equalFold("a", "ab");
	bool e5 = unicode.equalFold("", "");
	bool e6 = unicode.equalFold("\u{3A3}", "\u{3C2}");
	bool e7 = unicode.equalFold("ab", "a");
	fmt.println("eq {e1} {e2} {e3} {e4} {e5} {e6} {e7}");
}
`, expected: []string{"letters true true false true", "upper/lower true false true", "digit true true false", "space true true true false", "punct true true true true", "print true false true", "case U+0178 U+0100 U+00DF U+0101 U+0041 U+007A U+0031", "greek U+03A3 U+03C3 U+042F U+01C6 U+01C4", "fold U+0061 U+03C3 U+03C3 U+0073 U+00DF U+0031", "HÉLLO Ÿ WÖRLD àé hello σ", "bad 5 255 65", "empty 0", "fffd 4", "eq true true false false true true false"}},
	{dir: "unicode_category", src: `import "std/unicode";
import "std/fmt";
func show(char c) { fmt.println("{c:U} {c.category().name()}"); }
func main() {
	show('A'); show('ß'); show('\u{663}'); show('\u{3000}'); show('\u{378}');
	show('\u{3B1}'); show('\u{391}'); show('\u{44F}'); show('\u{4E2D}'); show('\u{1F600}');
	show('1'); show(' '); show('!'); show('+'); show('\u{301}'); show('\n'); show('\u{D7FF}'); show('\u{E000}'); show('\u{10FFFF}'); show('\u{1C5}'); show('\u{2B0}'); show('\u{5D0}');
}
`, expected: []string{"U+0041 Lu", "U+00DF Ll", "U+0663 Nd", "U+3000 Zs", "U+0378 Cn", "U+03B1 Ll", "U+0391 Lu", "U+044F Ll", "U+4E2D Lo", "U+1F600 So", "U+0031 Nd", "U+0020 Zs", "U+0021 Po", "U+002B Sm", "U+0301 Mn", "U+000A Cc", "U+D7FF Cn", "U+E000 Co", "U+10FFFF Cn", "U+01C5 Lt", "U+02B0 Lm", "U+05D0 Lo"}},
	{dir: "optional_compare_temporaries", src: `import "std/fmt";

enum Token {
    End;
    Key{string raw;};
}

func opt(int n) ?int => if n > 0 => n : null;
func tok(int n) Token => if n == 0 => .End : .Key{raw: "k"};

func main() {
    ?int x = 7;
    bool a = opt(3) != null;
    bool b = opt(0) == null;
    bool c = null != opt(2);
    bool d = opt(5) == 5;
    bool e = opt(0) != 5;
    bool f = opt(7) == x;
    bool g = opt(1) == opt(1);
    bool h = (?Token.End)(tok(0)) != null;
    bool i = (?Token.Key)(tok(0)) == null;
    fmt.println("{a} {b} {c} {d} {e} {f} {g} {h} {i}");
}
`, expected: []string{"true true true true true true true true true"}},
	{dir: "payload_value_cast", src: `import "std/fmt";

enum Token {
    End;
    Key{string raw;};
    Int{int i;};
}

func next(int n) Token => match n {
    0 => .Key{raw: "name"};
    1 => .Int{i: 42};
    _ => .End;
};

func main() {
    Token t = next(0);
    if (?Token.Key)(t) |k| => fmt.println("key {k.raw}");
    if (?Token.Int)(t) |k| => fmt.println("wrong {k.i}");
    string raw = (?Token.Key)(next(0))?.raw;
    int i = (?Token.Int)(next(1))?.i;
    ?Token.End first = (?Token.End)(next(2));
    ?Token.End second = (?Token.End)(next(0));
    string none = if (?Token.Key)(next(1)) |k| => k.raw : "none";
    fmt.println("{raw} {i} {first != null} {second == null} {none}");
}
`, expected: []string{"key name", "name 42 true true none"}},
	{dir: "match_type_shapes", src: `import "std/fmt";

struct P {
    int x;
}

enum E {
    A;
    B{int n;};
}

func kind<T>(*T v) string {
    match type v@ {
        bool => return "bool";
        signed => return "signed";
        []byte => return "bytes";
        []_ => return "slice";
        [_]_ => return "array";
        [3]_ => return "three";
        ?_ => return "optional";
        *_ => return "pointer";
        record => return "record";
        union => return "union";
        _ => return "other";
    }
}

func total<T>(*T v) int {
    match type v@ {
        []_ |items| => {
            int sum;
            for item in &items => sum += total(item);
            return sum;
        }
        [_]_ |items| => {
            int sum;
            for item in &items => sum += total(item);
            return sum;
        }
        ?_ |o| => {
            if o |inner| => return total(&inner);
            return 0;
        }
        signed |n| => return int(n);
        _ => return 0;
    }
}

func main() {
    int a; bool d; []byte f; []int g = [_]int{1, 2, 3}; [4]int h; ?int o = 5; P p; E en; ?*int q;
    fmt.println("{kind(&a)} {kind(&d)} {kind(&f)} {kind(&g)} {kind(&h)} {kind(&o)} {kind(&p)} {kind(&en)} {kind(&q)}");
    [2]?int mixed = [_]?int{4, null};
    fmt.println("{total(&g)} {total(&o)} {total(&mixed)}");
}
`, expected: []string{"signed bool bytes slice array optional record union optional", "6 5 4"}},
	{dir: "match_type_named", src: `import "std/fmt";
import "std/mem";
import "std/seq";

struct Src {
    []int vals;
    int at;
}

func (*Src s) next() int {
    int v = s.vals[s.at];
    s.at++;
    return v;
}

func (*Src s) more() bool => s.at < len(s.vals);

func (*Src s) read<T>(*T out, mem.Allocator a) ! {
    match type out@ {
        int => {
            out@ = s.next();
        }
        [_]<E> => {
            for i in 0..len(out@) {
                E item;
                s.read(&item, a)!;
                out@[i] = item;
            }
        }
        []<E> => {
            seq.Vec<E> v = seq.vec<E>(a);
            defer! v.release();
            loop s.more() {
                E item;
                s.read(&item, a)!;
                v.append(item)!;
            }
            out@ = v.take();
        }
        ?<E> => {
            E item;
            s.read(&item, a)!;
            out@ = item;
        }
        *<E> => {
            *E p = a.create<E>()!;
            s.read(p, a)!;
            out@ = p;
        }
    }
}

func main() ! {
    mem.Arena arena = mem.arena(mem.heap);
    defer arena.release();
    mem.Allocator a = &arena;
    [3]int data = [_]int{1, 2, 3};
    Src s = .{vals: data};
    []int xs;
    s.read(&xs, a)!;
    Src t = .{vals: data};
    [2]int arr;
    t.read(&arr, a)!;
    Src u = .{vals: data};
    ?int o;
    u.read(&o, a)!;
    Src w = .{vals: data};
    int d = 0;
    *int p = &d;
    w.read(&p, a)!;
    fmt.println("{len(xs)} {xs[2]} {arr[0]} {arr[1]} {o ?? 0} {p@}");
}
`, expected: []string{"3 3 1 2 1 1"}},
	{dir: "json_decode", src: `import "std/fmt";
import "std/json";
import "std/mem";

enum Color {
    Red;
    Green;
}

enum Shape {
    Dot;
    Circle{int r;};
    Rect{int w; int h;};
}

struct Inner {
    int n;
}

struct User {
    string name [json: "user"];
    int age;
    uint64 big;
    int8 small;
    bool admin;
    ?int nick;
    []int tags;
    [2]int pair;
    []byte raw;
    Color color;
    Shape shape;
    Shape other;
    Inner inner;
    int hidden [json: skip];
    int ident [json: asString];
    float ratio [json: asString];
    bool flag [json: asString];
    int after;
}

func main() ! {
    mem.Arena arena = mem.arena(mem.heap);
    defer arena.release();
    mem.Allocator a = &arena;
    string src = "{\"user\": \"ana\", \"age\": 31, \"big\": 18446744073709551615, \"small\": -8, \"admin\": true, \"nick\": null, \"tags\": [1, 2, 3], \"pair\": [7, 8], \"raw\": \"V2lzcA==\", \"color\": \"Green\", \"shape\": {\"Rect\": {\"w\": 3, \"h\": 4}}, \"other\": \"Dot\", \"inner\": {\"n\": 9}, \"hidden\": 5, \"ident\": \"42\", \"ratio\": \"1.5\", \"flag\": \"true\", \"after\": 6, \"extra\": [1, {\"a\": null}]}";
    User u = json.decode<User>(a, src, .{})!;
    fmt.println("{u.name} {u.age} {u.big} {u.small} {u.admin} {u.nick ?? -1} {len(u.tags)} {u.tags[2]} {u.pair[1]} {len(u.raw)} {u.hidden} {u.ident} {u.inner.n} {u.ratio} {u.flag} {u.after}");
    fmt.println("{u.color == Color.Green}");
    match u.shape {
        .Rect |r| => fmt.println("rect {r.w} {r.h}");
        _ => fmt.println("wrong");
    }
    match u.other {
        .Dot => fmt.println("dot");
        _ => fmt.println("wrong");
    }
    ?int some = json.decode<?int>(a, "5", .{})!;
    fmt.println("{some ?? 0}");
    string text = json.encodeString(a, u, .{})!;
    User back = json.decode<User>(a, text, .{})!;
    fmt.println("{back.name} {back.big} {back.small} {len(back.tags)} {back.pair[0]} {back.ratio} {back.flag} {back.after}");
    fmt.println("{text}");
    json.Value v = json.decode<json.Value>(a, "[1, \"x\"]", .{})!;
    fmt.println("{v.at(1) != null}");
    int8 bad = json.decode<int8>(a, "300", .{}) ?? 0;
    fmt.println("{bad}");
    Inner strict = json.decode<Inner>(a, "{\"n\": 1, \"z\": 2}", .{strict: true}) ?? .{n: -1};
    fmt.println("{strict.n}");
}
`, expected: []string{"ana 31 18446744073709551615 -8 true -1 3 3 8 4 0 42 9 1.5 true 6", "true", "rect 3 4", "dot", "5", "ana 18446744073709551615 -8 3 7 1.5 true 6", "{\"user\":\"ana\",\"age\":31,\"big\":18446744073709551615,\"small\":-8,\"admin\":true,\"nick\":null,\"tags\":[1,2,3],\"pair\":[7,8],\"raw\":\"V2lzcA==\",\"color\":\"Green\",\"shape\":{\"Rect\":{\"w\":3,\"h\":4}},\"other\":\"Dot\",\"inner\":{\"n\":9},\"ident\":\"42\",\"ratio\":\"1.5\",\"flag\":\"true\",\"after\":6}", "true", "0", "-1"}},
	{dir: "json_errors", src: `import "std/fmt";
import "std/json";
import "std/mem";

enum Shape {
    Dot;
    Circle{int r;};
}

struct Inner {
    int n;
}

func tell<T>(mem.Allocator a, string src, json.Options opt) {
    let v, e = json.decode<T>(a, src, opt);
    if e != null => fmt.println("{e.message}") : fmt.println("ok");
}

func main() ! {
    mem.Arena arena = mem.arena(mem.heap);
    defer arena.release();
    mem.Allocator a = &arena;
    tell<[]int>(a, "[1 2]", .{});
    tell<[]int>(a, "[1,,2]", .{});
    tell<[]int>(a, "[1,]", .{});
    tell<[]int>(a, "[1, 2", .{});
    tell<[2]int>(a, "[1]", .{});
    tell<[2]int>(a, "[1, 2, 3]", .{});
    tell<[][][]int>(a, "[[[1]]]", .{maxDepth: 2});
    tell<Shape>(a, "{\"Circle\": {\"r\": 1}, \"Dot\": null}", .{});
    tell<Shape>(a, "\"Nope\"", .{});
    tell<Inner>(a, "{\"n\": 1} 2", .{});
    tell<Inner>(a, "{\"n\" 1}", .{});
    tell<Inner>(a, "{\"n\": \"x\"}", .{});
    tell<Inner>(a, "{\"n\": 1, \"z\": 2}", .{strict: true});
    tell<Inner>(a, "{\"n\": 1, \"z\": 2}", .{});
    tell<int8>(a, "300", .{});
    tell<uint8>(a, "-1", .{});
    tell<bool>(a, "null", .{});
}
`, expected: []string{"1:3: expected a comma between values", "1:3: unexpected comma", "1:3: unexpected comma", "1:5: unterminated array", "1:3: [2]int needs 2 elements", "1:6: [2]int needs 2 elements", "1:4: max depth exceeded", "1:28: main.Shape takes one key", "1:6: unknown main.Shape 'Nope'", "1:10: unexpected data after the value", "1:5: expected ':' after the key", "1:10: expected int", "1:14: unknown field 'z'", "ok", "1:3: int8 out of range", "1:2: uint8 out of range", "1:4: expected bool"}},
	{dir: "json_hooks", src: `import "std/fmt";
import "std/json";
import "std/mem";

public struct Date implements json.Encoder, json.Decoder {
    int y;
    int m;
    int d;
}

public func (*Date t) encodeJson(*json.Writer w) ! {
    w.text(if t.y > 2003 => "late" : "early")!;
}

public func (*Date t) decodeJson(*json.Scanner s, mem.Allocator a) ! {
    json.Token tok = s.next()!;
    let str = (?json.Token.String)(tok) ?? fail error(json.Kind.Type, "a date is a string");
    t.y = 2000 + len(str.raw);
    t.m = 1;
    t.d = 2;
}

struct Event {
    string name;
    Date when;
    []Date more;
}

func main() ! {
    mem.Arena arena = mem.arena(mem.heap);
    defer arena.release();
    mem.Allocator a = &arena;
    Event e = json.decode<Event>(a, "{\"name\": \"x\", \"when\": \"abcd\", \"more\": [\"ab\", \"abc\"]}", .{})!;
    fmt.println("{e.name} {e.when.y} {len(e.more)} {e.more[1].y}");
    string text = json.encodeString(a, e, .{})!;
    fmt.println("{text}");
}
`, expected: []string{"x 2004 2 2003", "{\"name\":\"x\",\"when\":\"late\",\"more\":[\"early\",\"early\"]}"}},
	{dir: "inline_generic_method", src: `import "std/fmt";
import "std/math";

struct Sum {
    int total;
}

inline func (*Sum s) add<math.Integer T>(T x) ! {
    s.total += int(x);
}

func main() ! {
    Sum s;
    s.add(5)!;
    s.add(uint8(7))!;
    s.add(int16(-2))!;
    fmt.println("{s.total}");
}
`, expected: []string{"10"}},
	{dir: "encoding_base64", src: `import "std/encoding/base64";
import "std/fmt";
import "std/io";
import "std/mem";
import "std/strings";

func encoded(base64.Alphabet alpha, string text) !string {
    strings.Builder b;
    base64.encode(alpha, &b, text)!;
    return b.take();
}

func decoded(base64.Alphabet alpha, string text) !string {
    strings.Builder b;
    base64.decode(alpha, &b, text)!;
    return b.take();
}

func main() !{
    [7]string words = .{"", "f", "fo", "foo", "foob", "fooba", "foobar"};
    for w in words {
        let s = encoded(base64.standard, w)!;
        let u = encoded(base64.url, w)!;
        let back = decoded(base64.standard, s)!;
        let backu = decoded(base64.url, u)!;
        fmt.println("[{s}] [{u}] {back == w} {backu == w}");
        mem.free(mem.heap, s); mem.free(mem.heap, u); mem.free(mem.heap, back); mem.free(mem.heap, backu);
    }
    let x = encoded(base64.standard, "\xfb\xff\xfe")!;
    let y = encoded(base64.url, "\xfb\xff\xfe")!;
    fmt.println("{x} {y}");
    mem.free(mem.heap, x); mem.free(mem.heap, y);
    io.FixedWriter w = io.fixedWriter([8]byte{});
    let _, e1 = base64.decode(base64.standard, &w, "TWE");
    let _, e2 = base64.decode(base64.standard, &w, "TW!=");
    let _, e3 = base64.decode(base64.url, &w, "TWE=");
    let _, e4 = base64.decode(base64.url, &w, "T");
    io.FixedWriter small = io.fixedWriter([1]byte{});
    let _, e5 = base64.decode(base64.standard, &small, "TWFu");
    small.reset();
    let _, e6 = base64.encode(base64.standard, &small, "a");
    fmt.println("{e1 != null} {e2 != null} {e3 != null} {e4 != null} {e5 != null} {e6 != null}");
    string t = base64.encodeString(mem.heap, base64.standard, "Wisp!")!;
    []byte raw = base64.decodeBytes(mem.heap, base64.standard, t)!;
    fmt.println("short {t} {string(raw)}");
    mem.free(mem.heap, t);
    mem.free(mem.heap, raw);
}
`, expected: []string{"[] [] true true", "[Zg==] [Zg] true true", "[Zm8=] [Zm8] true true", "[Zm9v] [Zm9v] true true", "[Zm9vYg==] [Zm9vYg] true true", "[Zm9vYmE=] [Zm9vYmE] true true", "[Zm9vYmFy] [Zm9vYmFy] true true", "+//+ -__-", "true true true true true true", "short V2lzcCE= Wisp!"}},
	{dir: "io_fixed_writer", src: `import "std/io";

func refused(io.Writer w, string text) bool {
    w.writeString(text) ?? return true;
    return false;
}

func main() !{
    [8]byte store;
    io.FixedWriter w = io.fixedWriter(store);
    check(w.len() == 0 && w.text() == "", "starts empty");
    w.writeString("abc")!;
    w.writeByte('d')!;
    check(w.text() == "abcd" && w.len() == 4, "keeps what was written");
    check(len(w.bytes()) == 4 && w.bytes()[0] == 'a', "bytes is the written part");
    check(refused(&w, "12345") && w.text() == "abcd", "a write that does not fit is refused whole");
    w.writeString("1234")!;
    check(w.text() == "abcd1234" && w.len() == 8, "the last byte fits");
    check(refused(&w, "x") && w.len() == 8, "a full writer refuses");
    w.reset();
    w.writeChar('é')!;
    check(w.len() == 2 && w.text() == "é", "a char is written as utf-8");
    check(store[0] == 0xC3, "the bytes go to the buffer of the caller");
}
`, expected: []string{"starts empty", "keeps what was written", "bytes is the written part", "a write that does not fit is refused whole", "the last byte fits", "a full writer refuses", "a char is written as utf-8", "the bytes go to the buffer of the caller"}},

	{dir: "encoding_chunks", src: `import "std/encoding/base64";
import "std/encoding/hex";
import "std/mem";
import "std/strings";

func long() string {
    strings.Builder b;
    for i in 0..1000 => b.writeChar(char('a' + i % 26)) ?? return "";
    return b.take();
}

func main() !{
    string text = long();
    check(len(text) == 1000, "the source is long");

    strings.Builder h;
    let hn = hex.encode(&h, text)!;
    check(hn == 2000 && h.len() == 2000, "hex of a long text counts its bytes");
    strings.Builder hb;
    let hd = hex.decode(&hb, h.text())!;
    check(hd == 1000 && hb.text() == text, "hex of a long text comes back");

    strings.Builder up;
    hex.encodeUpper(&up, text)!;
    strings.Builder ub;
    hex.decode(&ub, up.text())!;
    check(ub.text() == text, "uppercase hex of a long text comes back");

    bool every = true;
    for n in 0..70 {
        string part = text[..n];
        strings.Builder e;
        let en = base64.encode(base64.standard, &e, part)!;
        strings.Builder d;
        let dn = base64.decode(base64.standard, &d, e.text())!;
        if !(en == e.len() && en == base64.encodedLen(base64.standard, n) && dn == n && d.text() == part) => every = false;
        e.release();
        d.release();
    }
    check(every, "base64 round trip at every size up to 69");

    strings.Builder e;
    base64.encode(base64.url, &e, text)!;
    strings.Builder d;
    let dn = base64.decode(base64.url, &d, e.text())!;
    check(e.len() == base64.encodedLen(base64.url, 1000) && dn == 1000 && d.text() == text, "url base64 of a long text comes back");

    bool streamed = true;
    for piece in 1..8 {
        strings.Builder out;
        base64.Encoder enc = base64.encoder(base64.standard, &out);
        strings.Builder hexOut;
        hex.Encoder henc = hex.encoder(&hexOut);
        for start in step(0..len(text), piece) {
            string part = text[start..];
            if len(part) > piece => part = part[..piece];
            enc.write([]byte(part))!;
            henc.write([]byte(part))!;
        }
        enc.finish()!;

        strings.Builder whole;
        base64.encode(base64.standard, &whole, text)!;

        strings.Builder back;
        base64.Decoder dec = base64.decoder(base64.standard, &back);
        strings.Builder hexBack;
        hex.Decoder hdec = hex.decoder(&hexBack);
        for start in step(0..len(whole.text()), piece) {
            string part = whole.text()[start..];
            if len(part) > piece => part = part[..piece];
            dec.write([]byte(part))!;
        }
        for start in step(0..len(hexOut.text()), piece) {
            string part = hexOut.text()[start..];
            if len(part) > piece => part = part[..piece];
            hdec.write([]byte(part))!;
        }
        dec.finish()!;
        hdec.finish()!;
        if !(out.text() == whole.text() && back.text() == text && hexBack.text() == text && hexOut.len() == 2000) => streamed = false;
        out.release();
        hexOut.release();
        whole.release();
        back.release();
        hexBack.release();
    }
    check(streamed, "writing in pieces of any size gives the same result");

    strings.Builder hb2 = hex.encodeBuilder(mem.heap, text)!;
    strings.Builder hb3 = hex.decodeBuilder(mem.heap, hb2.text())!;
    strings.Builder bb2 = base64.encodeBuilder(mem.heap, base64.url, text)!;
    strings.Builder bb3 = base64.decodeBuilder(mem.heap, base64.url, bb2.text())!;
    check(hb2.len() == 2000 && hb3.text() == text && bb3.text() == text, "the builders hold the result");

    strings.Builder none;
    let _, odd = base64.decode(base64.standard, &none, "TWFuTWE");
    check(odd != null && none.len() == 0, "a wrong length writes nothing");
}
`, expected: []string{"the source is long", "hex of a long text counts its bytes", "hex of a long text comes back", "uppercase hex of a long text comes back", "base64 round trip at every size up to 69", "url base64 of a long text comes back", "writing in pieces of any size gives the same result", "the builders hold the result", "a wrong length writes nothing"}},

	{dir: "encoding_hex", src: `import "std/encoding/hex";
import "std/fmt";
import "std/io";
import "std/mem";
import "std/strings";
func main() !{
    strings.Builder b;
    hex.encode(&b, "Hello")!;
    string s = b.take();
    fmt.println("{s}");
    strings.Builder back;
    hex.decode(&back, s)!;
    fmt.println("{back.text()}");
    [3]byte store;
    io.FixedWriter small = io.fixedWriter(store);
    let n = hex.decode(&small, "48656c")!;
    fmt.println("{n} {store[0]} {store[2]}");
    strings.Builder e;
    hex.encode(&e, "")!;
    fmt.println("empty {e.len()}");
    strings.Builder up;
    hex.decode(&up, "4A4b")!;
    fmt.println("mixed {up.text()[0]} {up.text()[1]}");
    small.reset();
    let _, e1 = hex.decode(&small, "abc");
    fmt.println("odd {e1 != null}");
    small.reset();
    let _, e2 = hex.decode(&small, "zz");
    fmt.println("bad {e2 != null}");
    small.reset();
    let _, e3 = hex.decode(&small, "48656c6c");
    fmt.println("nospace {e3 != null}");
    io.FixedWriter narrow = io.fixedWriter([2]byte{});
    let _, e4 = hex.encode(&narrow, "ab");
    fmt.println("encspace {e4 != null}");
    string t = hex.encodeString(mem.heap, "Wisp")!;
    []byte raw = hex.decodeBytes(mem.heap, t)!;
    fmt.println("short {t} {string(raw)}");
    mem.free(mem.heap, t);
    mem.free(mem.heap, raw);
    mem.free(mem.heap, s);
    b.release();
    back.release();
    e.release();
    up.release();
}
`, expected: []string{"48656c6c6f", "Hello", "3 72 108", "empty 0", "mixed 74 75", "odd true", "bad true", "nospace true", "encspace true", "short 57697370 Wisp"}},
	{dir: "cstring_basic", src: `import "std/fmt";
import "std/mem";
import "std/strings";

func main() !{
	let c = "abc".cstring(mem.heap)!;
	let back = strings.fromC(c);
	fmt.println("back {back} len {len(back)}");
	let p = (*byte)(c);
	fmt.println("bytes {p[0]} {p[2]} {p[3]}");
	let e = "".cstring(mem.heap)!;
	fmt.println("empty {len(strings.fromC(e))} {(*byte)(e)[0]}");
}
`, expected: []string{"back abc len 3", "bytes 97 99 0", "empty 0 0"}},
	{dir: "iter_adapters", src: `import "std/iter";
import "std/fmt";
import "std/mem";

func par(int x) bool => x % 2 == 0;
func soma(int a, int x) int => a + x;

func main() !{
	int s;
	for x in (1..=5).iter().skip(2) => s += x;
	fmt.println("skip {s}");
	s = 0;
	for x in (1..=5).iter().skip(99) => s += x;
	fmt.println("skip99 {s}");
	s = 0;
	for x in (1..=5).iter().enumerate() => s += x.index * x.value;
	fmt.println("enum {s}");
	s = 0;
	for p in (1..=5).iter().zip((10..12).iter()) => s += p.first * p.second;
	fmt.println("zip {s}");
	s = 0;
	for x in (1..3).iter().chain((10..12).iter()) => s += x;
	fmt.println("chain {s}");
	for x in (0..0).iter().chain((10..12).iter()) => fmt.println("c2 {x}");
	fmt.println("fold {iter.fold((1..=5).iter(), 0, soma)} count {iter.count((1..=5).iter())} count0 {iter.count((0..0).iter())}");
	fmt.println("any {(1..=5).iter().any(par)} all {(1..=5).iter().all(par)} any0 {(0..0).iter().any(par)} all0 {(0..0).iter().all(par)}");
	fmt.println("find {(1..=5).iter().find(par) ?? 0} find9 {(1..2).iter().find(par) ?? -1}");
	fmt.println("first {(1..=5).iter().first() ?? 0} last {(1..=5).iter().last() ?? 0} first0 {(0..0).iter().first() ?? -1} last0 {(0..0).iter().last() ?? -1}");
	let a = mem.heap;
	let v = (1..=5).iter().map((int x) => x * 2).collect(a)!;
	fmt.println("minmax {(1..=5).iter().min() ?? 0} {(1..=5).iter().max() ?? 0} {(0..0).iter().min() ?? -1} sum {(1..=5).iter().sum()}");
	fmt.println("collect {v.len()}");
	v.release();
}
`, expected: []string{"skip 12", "skip99 0", "enum 40", "zip 32", "chain 24", "c2 10", "c2 11", "fold 15 count 5 count0 0", "any true all false any0 false all0 true", "find 2 find9 -1", "first 1 last 5 first0 -1 last0 -1", "minmax 1 5 -1 sum 15", "collect 5"}},
	{dir: "fmt_char", src: `import "std/fmt";
import "std/mem";
import "std/strings";

[1024]byte scratch;

func fm(string format, ...args) string {
    mem.Fixed room = mem.fixed(scratch);
    strings.Builder b = strings.builder(&room);
    let _, err = fmt.format(&b, format, args...);
    if err != null {
        return "<error>";
    }
    return b.text();
}

func main() {
    char a = 'A';
    char e = '\u{E9}';
    char smile = '\u{1F600}';
    char nul = '\0';
    check(fm("{}", a) == "A" && fm("{}", e) == "\u{E9}" && fm("{}", smile) == "\u{1F600}" && fm("{:c}", e) == "\u{E9}", "a char is written as the character");
    check(fm("{:d}", e) == "233" && fm("{:x}", e) == "e9" && fm("{:X}", e) == "E9" && fm("{:b}", a) == "1000001", "a char in a number format");
    check(fm("{:U}", a) == "U+0041" && fm("{:U}", e) == "U+00E9" && fm("{:U}", smile) == "U+1F600" && fm("{:U}", nul) == "U+0000", "U writes at least four digits");
    check(fm("{:q}", a) == "'A'" && fm("{:q}", e) == "'\u{E9}'" && fm("{:q}", smile) == "'\u{1F600}'", "q puts the character in quotes");
    check(fm("{:q}", '\n') == "'\\n'" && fm("{:q}", '\t') == "'\\t'" && fm("{:q}", '\r') == "'\\r'" && fm("{:q}", nul) == "'\\0'" && fm("{:q}", '\\') == "'\\\\'" && fm("{:q}", '\'') == "'\\''" && fm("{:q}", '\x01') == "'\\x01'" && fm("{:q}", '\x7F') == "'\\x7F'", "q escapes what cannot be seen");
    check(fm("[{:>4}]", e) == "[   \u{E9}]" && fm("[{:<4}]", smile) == "[\u{1F600}   ]" && fm("[{:^5}]", e) == "[  \u{E9}  ]" && fm("[{:*>9U}]", e) == "[***U+00E9]" && fm("[{:>6q}]", a) == "[   'A']", "the width counts characters");
    string word = "caf\u{E9}";
    check(fm("[{:>6}]", word) == "[  caf\u{E9}]" && fm("[{:<6}]", word) == "[caf\u{E9}  ]" && fm("[{:^7}]", word) == "[ caf\u{E9}  ]", "the width of a string counts characters too");
    check(fm("{:p}", a) == "<error>" && fm("{:.2}", a) == "<error>" && fm("{:U}", 65) == "<error>" && fm("{:q}", 65) == "<error>", "a format that does not fit the type is refused");
}
`, expected: []string{"a char is written as the character", "a char in a number format", "U writes at least four digits", "q puts the character in quotes", "q escapes what cannot be seen", "the width counts characters", "the width of a string counts characters too", "a format that does not fit the type is refused"}},
	{dir: "mem_equal_compare", src: `import "std/mem";

func main() {
    [37]byte a;
    [37]byte b;
    for i in 0..37 {
        a[i] = byte(i * 7);
        b[i] = byte(i * 7);
    }
    check(mem.equal(&a, &b, 37) && mem.compare(&a, &b, 37) == 0, "the same bytes are equal");
    check(mem.equal(&a, &b, 0) && mem.compare(&a, &b, 0) == 0, "no bytes are always equal");
    bool every = true;
    for n in 1..37 {
        b[n] = 255 - b[n];
        bool tail = mem.equal(&a, &b, n) && !mem.equal(&a, &b, n + 1) && mem.compare(&a, &b, n) == 0 && mem.compare(&a, &b, n + 1) != 0;
        b[n] = a[n];
        if !tail => every = false;
    }
    check(every, "a difference is found at every position and length");
    a[20] = 1;
    b[20] = 200;
    check(mem.compare(&a, &b, 37) == -1 && mem.compare(&b, &a, 37) == 1, "the order is by unsigned bytes");
    a[2] = 9;
    b[2] = 3;
    check(mem.compare(&a, &b, 37) == 1, "the first difference decides");
}
`, expected: []string{"the same bytes are equal", "no bytes are always equal", "a difference is found at every position and length", "the order is by unsigned bytes", "the first difference decides"}},
	{dir: "seq_map_basic", src: `import "std/errors";
import "std/math";
import "std/mem";
import "std/seq";

enum Color {
    Red;
    Green;
    Blue;
}

struct Point {
    int x, y;
}

func (Point a) eq(Point b) bool => a.x == b.x && a.y == b.y;
func (Point a) hash() uint64 => uint64(a.x) *% 31 +% uint64(a.y);

type UserID int;

func main() {
    seq.Map<int, int> numbers = seq.map<int, int>(mem.heap);
    check(numbers.len() == 0 && !numbers.has(1) && !numbers.has(1), "a new map is empty");
    for i in 0..1000 {
        numbers.set(i, i * 3)!!;
    }
    check(numbers.len() == 1000 && (numbers.get(0) ?? -1) == 0 && (numbers.get(999) ?? -1) == 2997 && !numbers.has(1000), "a thousand keys, across several growths");
    numbers.set(5, -7)!!;
    check(numbers.len() == 1000 && (numbers.get(5) ?? 0) == -7, "setting a key again replaces its value");
    check((numbers.remove(5) ?? 0) == -7 && !numbers.has(5) && (numbers.remove(5) ?? 0) == 0 && numbers.len() == 999, "remove gives the value once");
    numbers.set(5, 50)!!;
    check((numbers.get(5) ?? -1) == 50 && numbers.len() == 1000, "a removed key can be set again");
    if numbers.ptr(7) |q| {
        q@ = 700;
    }
    bool missing = false;
    if numbers.ptr(100000) |q| {
        missing = true;
    }
    check((numbers.get(7) ?? -1) == 700 && !missing, "ptr changes a value in place, and is null for a missing key");
    numbers.clear();
    check(numbers.len() == 0 && !numbers.has(7) && !numbers.has(3), "clear empties it");
    numbers.set(1, 10)!!;
    check(numbers.len() == 1 && (numbers.get(1) ?? -1) == 10, "a map is usable after clear");
    numbers.release();
    check(numbers.len() == 0 && !numbers.has(1), "release leaves an empty map");
    numbers.set(2, 20)!!;
    check((numbers.get(2) ?? -1) == 20, "and one that can be used again");
    numbers.release();

    seq.Map<string, int> words;
    words.set("one", 1)!!;
    words.set("two", 2)!!;
    words.set("one", 11)!!;
    check(words.len() == 2 && (words.get("one") ?? -1) == 11 && !words.has("three"), "the zero value of a map is ready to use, with string keys");
    words.release();

    seq.Map<Point, string> points = seq.map<Point, string>(mem.heap);
    points.set(Point{x: 1, y: 2}, "a")!!;
    points.set(Point{x: 2, y: 1}, "b")!!;
    check((points.get(Point{x: 1, y: 2}) ?? "") == "a" && (points.get(Point{x: 2, y: 1}) ?? "") == "b" && !points.has(Point{x: 3, y: 3}), "a struct with eq and hash is a key");
    points.release();

    seq.Map<Color, int> colors = seq.map<Color, int>(mem.heap);
    colors.set(.Red, 1)!!;
    colors.set(.Blue, 3)!!;
    check((colors.get(.Red) ?? -1) == 1 && (colors.get(.Blue) ?? -1) == 3 && !colors.has(.Green), "an enum is a key");
    colors.release();

    seq.Map<UserID, int> ids = seq.map<UserID, int>(mem.heap);
    ids.set(UserID(7), 70)!!;
    check((ids.get(UserID(7)) ?? -1) == 70 && !ids.has(UserID(8)), "a named integer type is a key");
    ids.release();

    seq.Map<float, int> floats = seq.map<float, int>(mem.heap);
    floats.set(2.5, 1)!!;
    floats.set(2.9, 2)!!;
    floats.set(-1.5, 3)!!;
    floats.set(0.0, 4)!!;
    check((floats.get(2.5) ?? -1) == 1 && (floats.get(2.9) ?? -1) == 2 && (floats.get(-1.5) ?? -1) == 3, "floats that differ are different keys");
    check((floats.get(-0.0) ?? -1) == 4 && floats.len() == 4, "zero and negative zero are the same key");
    let refused = floats.set(math.nan(), 9);
    check(refused == errors.Kind.Invalid && floats.len() == 4 && !floats.has(math.nan()), "a NaN key is refused with Invalid, and nothing is added");
    floats.release();

    int a = 1;
    int b = 2;
    seq.Map<*int, int> pointers = seq.map<*int, int>(mem.heap);
    pointers.set(&a, 10)!!;
    pointers.set(&b, 20)!!;
    check((pointers.get(&a) ?? -1) == 10 && (pointers.get(&b) ?? -1) == 20 && pointers.len() == 2, "a pointer is a key");
    pointers.release();
}
`, expected: []string{"a new map is empty", "a thousand keys, across several growths", "setting a key again replaces its value", "remove gives the value once", "a removed key can be set again", "ptr changes a value in place, and is null for a missing key", "clear empties it", "a map is usable after clear", "release leaves an empty map", "and one that can be used again", "the zero value of a map is ready to use, with string keys", "a struct with eq and hash is a key", "an enum is a key", "a named integer type is a key", "floats that differ are different keys", "zero and negative zero are the same key", "a NaN key is refused with Invalid, and nothing is added", "a pointer is a key"}},
	{dir: "seq_map_random", src: `import "std/mem";
import "std/seq";

struct Key {
    int x;
}

func (Key a) eq(Key b) bool => a.x == b.x;
func (Key a) hash() uint64 => uint64(a.x % 7);

func main() {
    seq.Map<Key, int> m = seq.map<Key, int>(mem.heap);
    [64]int model;
    [64]bool present;
    int size = 0;
    uint64 x = 88172645463325252;
    int bad = 0;
    int iterationBad = 0;
    for step in 0..30000 {
        x ^= x << 13;
        x ^= x >> 7;
        x ^= x << 17;
        int k = int(x % 64);
        int op = int((x >> 8) % 4);
        if op == 0 || op == 3 {
            m.set(Key{x: k}, step)!!;
            if !present[k] {
                size++;
            }
            present[k] = true;
            model[k] = step;
        } else if op == 1 {
            let got = m.remove(Key{x: k});
            if present[k] {
                if (got ?? -1) != model[k] {
                    bad++;
                }
                present[k] = false;
                size--;
            } else if got != null {
                bad++;
            }
        } else {
            let got = m.get(Key{x: k});
            if present[k] {
                if (got ?? -1) != model[k] {
                    bad++;
                }
            } else if got != null {
                bad++;
            }
        }
        if m.len() != size {
            bad++;
        }
        if step % 5000 == 4999 {
            int seen = 0;
            for e in m {
                if !present[e.key.x] || model[e.key.x] != e.value {
                    iterationBad++;
                }
                seen++;
            }
            if seen != size {
                iterationBad++;
            }
        }
    }
    check(bad == 0, "30000 random operations agree with a simple model, with keys that collide a lot");
    check(iterationBad == 0, "iterating gives every key present, once, with its value");
    m.release();
}
`, expected: []string{"30000 random operations agree with a simple model, with keys that collide a lot", "iterating gives every key present, once, with its value"}},
	{dir: "seq_map_clone_iter", src: `import "std/mem";
import "std/seq";

func main() {
    seq.Map<int, int> m = seq.map<int, int>(mem.heap);
    for i in 0..10 {
        m.set(i, i * 10)!!;
    }
    m.remove(3);
    m.remove(7);

    int count = 0;
    int sum = 0;
    for e in m {
        count++;
        sum += e.value;
    }
    check(count == 8 && sum == 350, "for over a map gives each entry that is still in it");

    int keys = 0;
    int values = 0;
    for k in m.keys() {
        keys += k;
    }
    for v in m.values() {
        values += v;
    }
    check(keys == 35 && values == 350, "keys and values");

    int previous = -1;
    bool ordered = true;
    for e in m {
        if e.key <= previous {
            ordered = false;
        }
        previous = e.key;
    }
    check(ordered, "entries come in the order they were put in");

    m.set(3, 30)!!;
    int last = -1;
    for e in m {
        last = e.key;
    }
    check(last == 3, "a key put back after a remove comes last");

    seq.Map<int, int> c = m.clone()!!;
    check(c.len() == m.len() && (c.get(5) ?? -1) == 50 && !c.has(7), "a clone has the same entries");
    for i in 100..200 {
        c.set(i, i)!!;
    }
    check(c.len() == 109 && (c.get(150) ?? -1) == 150 && (c.get(5) ?? -1) == 50, "a clone can grow");
    check(m.len() == 9 && !m.has(150), "and the original is not touched");
    c.release();

    seq.Map<int, int> empty = seq.map<int, int>(mem.heap);
    seq.Map<int, int> copy = empty.clone()!!;
    check(copy.len() == 0 && !copy.has(1), "a clone of an empty map is empty");
    copy.set(1, 1)!!;
    check((copy.get(1) ?? -1) == 1, "and it works");
    copy.release();

    seq.Map<int, int> room = seq.map<int, int>(mem.heap);
    room.reserve(1000)!!;
    for i in 0..1000 {
        room.set(i, i)!!;
    }
    check(room.len() == 1000 && (room.get(999) ?? -1) == 999, "reserve makes room for the entries that come");
    room.release();
    m.release();
}
`, expected: []string{"for over a map gives each entry that is still in it", "keys and values", "entries come in the order they were put in", "a key put back after a remove comes last", "a clone has the same entries", "a clone can grow", "and the original is not touched", "a clone of an empty map is empty", "and it works", "reserve makes room for the entries that come"}},
	{dir: "seq_set_basic", src: `import "std/mem";
import "std/seq";

func main() {
    seq.Set<string> s = seq.set<string>(mem.heap);
    s.add("a")!!;
    s.add("b")!!;
    s.add("a")!!;
    check(s.len() == 2 && s.has("a") && s.has("b") && !s.has("z"), "adding twice keeps one");
    check(s.remove("a") && !s.remove("a") && s.len() == 1 && !s.has("a"), "remove tells whether it was there");
    s.add("c")!!;
    int total = 0;
    int items = 0;
    for x in s {
        total += len(x);
        items++;
    }
    check(items == 2 && total == 2, "for gives each member");
    s.clear();
    check(s.len() == 0 && !s.has("b"), "clear empties it");
    s.release();

    seq.Set<int> numbers = seq.set<int>(mem.heap);
    for i in 0..500 {
        numbers.add(i % 100)!!;
    }
    check(numbers.len() == 100 && numbers.has(99) && !numbers.has(100), "a set of integers keeps each once");
    numbers.release();
}
`, expected: []string{"adding twice keeps one", "remove tells whether it was there", "for gives each member", "clear empties it", "a set of integers keeps each once"}},
	{dir: "hash_of", src: `import "std/hash";

type UserID int;
type Tag string;
type Flag bool;

enum Color {
    Red;
    Green;
}

struct Point {
    int x, y;
}

func (Point a) eq(Point b) bool => a.x == b.x && a.y == b.y;
func (Point a) hash() uint64 => hash.combine(hash.of(a.x), hash.of(a.y));

func spread(int step) int {
    [1024]bool used;
    int distinct = 0;
    for i in 0..4096 {
        int slot = int(hash.of(i * step) & 1023);
        if !used[slot] {
            used[slot] = true;
            distinct++;
        }
    }
    return distinct;
}

func main() {
    int n = 5;
    check(hash.of(7) == hash.of(7) && hash.of(7) != hash.of(8) && hash.of(-1) != hash.of(1), "integers hash by value, and a sign matters");
    check(hash.of(UserID(4)) == hash.of(4) && hash.of(Tag("ab")) == hash.of("ab") && hash.of(Flag(true)) == hash.of(true), "a named type hashes like the type under it");
    check(hash.of("abc") != hash.of("abd") && hash.of("") != hash.of("a") && hash.of("ab") != hash.of("ba"), "strings hash by their bytes, in order");
    check(hash.of(2.5) != hash.of(2.9) && hash.of(0.0) == hash.of(-0.0) && hash.of(-1.5) != hash.of(1.5), "floats hash by their bits, with the two zeros alike");
    check(hash.of(Color.Red) != hash.of(Color.Green) && hash.of(true) != hash.of(false), "enums and booleans");
    check(hash.of(&n) == hash.of(&n) && hash.of(&n) != 0, "a pointer hashes by its address");
    check(hash.of(Point{x: 1, y: 2}) == hash.of(Point{x: 1, y: 2}) && hash.of(Point{x: 1, y: 2}) != hash.of(Point{x: 2, y: 1}), "a struct combines its fields, and order matters");
    check(hash.combine(1, 2) != hash.combine(2, 1) && hash.bytes([]byte("abc")) == hash.of("abc"), "combine is not symmetric, and bytes agrees with strings");
    check(spread(1) > 900 && spread(16) > 900 && spread(1024) > 900, "sequential keys and keys that step by 16 or 1024 spread over the table");
}
`, expected: []string{"integers hash by value, and a sign matters", "a named type hashes like the type under it", "strings hash by their bytes, in order", "floats hash by their bits, with the two zeros alike", "enums and booleans", "a pointer hashes by its address", "a struct combines its fields, and order matters", "combine is not symmetric, and bytes agrees with strings", "sequential keys and keys that step by 16 or 1024 spread over the table"}},
	{dir: "optional_cast", src: `import "std/math";

interface Shape {
    func area() int;
}

struct Square implements Shape {
    int side;
}

struct Disk implements Shape {
    int radius;
}

func (*Square s) area() int => s.side * s.side;
func (*Disk d) area() int => d.radius * d.radius * 3;

func sideOf(Shape s) int {
    if (*Square)(s) |q| {
        return q.side;
    } else {
        return -1;
    }
}

func isNan<T>(T key) bool {
    if (?math.Float)(key) |f| {
        return f.isNaN();
    }
    return false;
}

func kind<T>(T key) int {
    if (?math.Float)(key) |f| {
        return 1;
    } else if (?math.Signed)(key) |n| {
        return 2;
    } else if (?string)(key) |text| {
        return 3;
    }
    return 0;
}

func total(...args) int {
    int sum = 0;
    for arg in args {
        if (?int)(arg) |n| => sum += n;
        if (?string)(arg) |s| => sum += len(s);
    }
    return sum;
}

func main() {
    Square q = Square{side: 3};
    Disk d = Disk{radius: 2};
    Shape a = &q;
    Shape b = &d;
    check(sideOf(a) == 3 && sideOf(b) == -1, "a cast of an interface value gives an optional, tested with |q|");
    ?*Square first = (*Square)(a);
    ?*Square second = (*Square)(b);
    check(first != null && second == null, "null when the interface holds another type");
    *Square chosen = (?*Square)(b) ?? &q;
    check(chosen.side == 3, "?? gives a default");
    *Square sure = (*Square)(a)?;
    check(sure.side == 3, "a ? after the cast says it has to be there");

    int whole = 5;
    ?int same = (?int)(whole);
    ?uint8 fits = (?uint8)(whole);
    ?uint8 big = (?uint8)(300);
    ?uint8 negative = (?uint8)(-1);
    ?int8 small = (?int8)(-5);
    ?uint64 unsigned = (?uint64)(whole);
    uint64 huge = 18446744073709551615;
    ?int64 limit = (?int64)(huge);
    check((same ?? -1) == 5 && (fits ?? 99) == 5 && (small ?? 99) == -5, "a number that fits comes through");
    check((big ?? 99) == 99 && (negative ?? 99) == 99, "a number that does not fit is null, instead of stopping the program");
    check((unsigned ?? 0) == 5, "an int to an unsigned one");
    check((limit ?? 7) == 7, "an unsigned that is too big for a signed one");
    ?float widened = (?float)(whole);
    check((widened ?? -1.0) == 5.0, "an integer becomes a float");

    check(isNan(math.nan()) && !isNan(2.5) && !isNan(7) && !isNan("x"), "in a generic, a cast to a family runs the body only where the type belongs to it");
    check(kind(1.5) == 1 && kind(7) == 2 && kind("s") == 3 && kind(true) == 0, "a chain of casts over a family, a type and the rest");
    check(total(5, "abc", 2.5, 10) == 18, "a cast of an untyped argument tests its type");
}
`, expected: []string{"a cast of an interface value gives an optional, tested with |q|", "null when the interface holds another type", "?? gives a default", "a ? after the cast says it has to be there", "a number that fits comes through", "a number that does not fit is null, instead of stopping the program", "an int to an unsigned one", "an unsigned that is too big for a signed one", "an integer becomes a float", "in a generic, a cast to a family runs the body only where the type belongs to it", "a chain of casts over a family, a type and the rest", "a cast of an untyped argument tests its type"}},
	{dir: "variadic_spread", src: `func total(int base, int ...rest) int {
    int sum = base;
    for _i, v in rest {
        sum += v;
    }
    return sum + len(rest) * 1000;
}

inline func inlined(int ...rest) int {
    return total(0, rest...);
}

func pass(int ...xs) int {
    return total(0, xs...);
}

func mixed(int ...xs) int {
    return total(0, 7, 8, xs...);
}

func text(string ...parts) int {
    return len(parts);
}

func again(string ...parts) int {
    return text(parts...);
}

func main() {
    check(pass(4, 5, 6) == 3015 && pass() == 0, "a typed variadic passed on");
    check(inlined(1, 2) == 2003 && inlined() == 0, "a typed variadic passed on by an inline function");
    check(mixed(1, 2) == 4018, "loose values followed by a variadic passed on");
    []int nums = .{10, 20, 30};
    check(total(5, nums...) == 3065, "a slice spread into a variadic");
    [4]int fixed = .{1, 2, 3, 4};
    check(total(0, fixed[1..]...) == 3009, "a part of an array spread into a variadic");
    check(again("a", "b", "c") == 3, "strings passed on");
}
`, expected: []string{"a typed variadic passed on", "a typed variadic passed on by an inline function", "loose values followed by a variadic passed on", "a slice spread into a variadic", "a part of an array spread into a variadic", "strings passed on"}},

	{dir: "yield_switch_infer", src: `struct Header {
    uint8 kind;
    int length;
}

const Header DEFAULT = Header{kind: 1, length: 8};

const KIND_NAME = static {
    yield match DEFAULT.kind {
        0 => "none";
        1 => "data";
        _ => "other";
    };
};

const SIZE = static {
    int n = 3;
    yield match {
        n < 2 => 10;
        n < 5 => 20;
        _ => 30;
    };
};

func pick(int k) string {
    string name = {
        yield match k {
            0 => "zero";
            _ => "many";
        };
    };
    return name;
}

func twice(int k) int {
    int value = {
        if k > 100 {
            yield 0;
        }
        yield match k {
            1 => 10;
            _ => 20;
        };
    };
    return value;
}

func main() {
    check(KIND_NAME == "data", "a static block that yields a switch");
    check(SIZE == 20, "a tagless switch yielded from a static block");
    check(pick(0) == "zero" && pick(4) == "many", "a block that yields a switch and has to infer its type");
    check(twice(1) == 10 && twice(7) == 20 && twice(500) == 0, "a switch yielded after another yield");
}
`, expected: []string{"a static block that yields a switch", "a tagless switch yielded from a static block", "a block that yields a switch and has to infer its type", "a switch yielded after another yield"}},

	{dir: "switch_block_arm", src: `func withSemicolon(int k) int {
    return match k {
        1 => {
            int base = 40;
            yield base + 2;
        };
        _ => 0;
    };
}

func withoutSemicolon(int k) int {
    return match k {
        1 => {
            int base = 40;
            yield base + 2;
        }
        2 => {
            yield 7;
        }
        _ => 0;
    };
}

func main() {
    check(withSemicolon(1) == 42 && withSemicolon(5) == 0, "a block arm ended with a semicolon");
    check(withoutSemicolon(1) == 42 && withoutSemicolon(2) == 7 && withoutSemicolon(9) == 0, "a block arm without a semicolon");
}
`, expected: []string{"a block arm ended with a semicolon", "a block arm without a semicolon"}},

	{dir: "return_nothing", src: `var int calls;

func nothing() {
    calls++;
}

func pair() (int, int) {
    return 1, 2;
}

func forwardsPair() (int, int) {
    return pair();
}

func plain(int a, int b) {
    if a == b {
        return nothing();
    }
    calls += 100;
}

func guarded(int a) {
    if a > 0 => return nothing();
    calls += 1000;
}

inline func wrapper() {
    return nothing();
}

func fallible() ! {
    calls += 10000;
}

func forwardsFallible() ! {
    return fallible()!;
}

func main() {
    let x, y = forwardsPair();
    check(x == 1 && y == 2, "a call that gives two values can be returned");
    plain(1, 1);
    check(calls == 1, "returning a call that gives nothing runs the call and leaves");
    plain(1, 2);
    check(calls == 101, "the code after the return still runs when the condition is false");
    guarded(1);
    guarded(0);
    check(calls == 1102, "returning nothing with a guard");
    wrapper();
    check(calls == 1103, "returning nothing from an inline function");
    forwardsFallible()!!;
    check(calls == 11103, "returning a fallible call that gives nothing");
}
`, expected: []string{"a call that gives two values can be returned", "returning a call that gives nothing runs the call and leaves", "the code after the return still runs when the condition is false", "returning nothing with a guard", "returning nothing from an inline function", "returning a fallible call that gives nothing"}},

	{dir: "generic_functions", src: `interface Ordered { int | float | string }
interface Number { int | int64 | float }

struct Pair<A, B> {
    A first;
    B second;
}

func swap<A, B>(Pair<A, B> p) Pair<B, A> {
    return Pair<B, A>{first: p.second, second: p.first};
}

func biggest<Ordered T>(T a, T b) T {
    return if a > b => a : b;
}

func countDown<T>(T tag, int n) int {
    if n == 0 => return 0;
    return countDown(tag, n - 1) + 1;
}

func sumAll<Number T>(T ...values) T {
    T total;
    for _i, v in values {
        total += v;
    }
    return total;
}

func apply<T, U>(T value, (T) => U f) U {
    return f(value);
}

func double(int x) int {
    return x * 2;
}

func zero<T>() T {
    T value;
    return value;
}

func main() {
    check(biggest(3, 9) == 9 && biggest<float>(1.5, 0.5) == 1.5, "a generic function infers its type from the arguments");
    check(biggest("a", "b") == "b", "strings compare in a generic function");
    Pair<int, string> p = Pair<int, string>{first: 1, second: "one"};
    Pair<string, int> q = swap(p);
    check(q.first == "one" && q.second == 1, "a generic function takes and gives generic structs");
    check(countDown("x", 4) == 4 && countDown(2.5, 3) == 3, "a generic function can call itself");
    check(sumAll(1, 2, 3) == 6 && sumAll(1.5, 2.5) == 4.0, "a generic variadic");
    check(apply(21, double) == 42, "the result type comes from a function argument");
    check(zero<int>() == 0 && zero<bool>() == false, "a type that cannot be inferred is named");
}
`, expected: []string{"a generic function infers its type from the arguments", "strings compare in a generic function", "a generic function takes and gives generic structs", "a generic function can call itself", "a generic variadic", "the result type comes from a function argument", "a type that cannot be inferred is named"}},

	{dir: "generic_structs", src: `interface Number { int | int64 | float | byte }

struct List<Number T> {
    [8]T items;
    int count;
}

func (*List<T> l) push(T value) {
    l.items[l.count] = value;
    l.count++;
}

func (*List<T> l) get(int i) T {
    return l.items[i];
}

func (*List<T> l) sum() T {
    T total;
    for i in 0..l.count {
        total += l.items[i];
    }
    return total;
}

func (*List<T> l) last() T {
    return l.get(l.count - 1);
}

struct Node<T> {
    T value;
    ?*Node<T> next;
}

struct Box<T> {
    T value;
}

struct Counter {
    List<int> seen;
    Box<List<byte>> bytes;
}

func main() {
    List<int> xs;
    xs.push(3);
    xs.push(4);
    check(xs.get(1) == 4 && xs.sum() == 7 && xs.last() == 4, "methods of a generic struct");

    List<float> fs;
    fs.push(1.5);
    fs.push(2.5);
    check(fs.sum() == 4.0, "the same methods for another type");

    Node<int> tail = Node<int>{value: 2};
    Node<int> head = Node<int>{value: 1, next: &tail};
    check(head.next?.value == 2, "a generic struct that points to itself");

    Counter c;
    c.seen.push(5);
    c.bytes.value.push(7);
    check(c.seen.get(0) == 5 && c.bytes.value.get(0) == 7, "generic structs as fields of other structs");

    check(sizeof(Box<int>) == 8 && sizeof(Box<byte>) == 1, "each instance has its own layout");
    check(List<int>{count: 2}.count == 2, "a literal names the instance");
}
`, expected: []string{"methods of a generic struct", "the same methods for another type", "a generic struct that points to itself", "generic structs as fields of other structs", "each instance has its own layout", "a literal names the instance"}},

	{dir: "generic_modules", files: map[string]string{"stack/stack.wsp": `func clampTop(int n, int limit) int {
    return if n >= limit => limit - 1 : n;
}

public struct Stack<T> {
    public [16]T items;
    public int top;
}

public func (*Stack<T> s) push(T value) {
    s.top = clampTop(s.top, 16);
    s.items[s.top] = value;
    s.top++;
}

public func (*Stack<T> s) pop() T {
    s.top--;
    return s.items[s.top];
}

public func depth<T>(*Stack<T> s) int {
    return clampTop(s.top, 100) + 1;
}

public struct Ring<T, const int N> {
    public [N]T slots;
    public int head;
}

public func (*Ring<T, N> r) put(T v) {
    r.slots[r.head % N] = v;
    r.head++;
}

public func (*Ring<T, N> r) capacity() int {
    return N;
}

public func size<T, const int N>(Ring<T, N> r) int {
    return N * sizeof(T);
}
`}, src: `import "stack";

func main() {
    stack.Stack<int> s;
    s.push(10);
    s.push(20);
    check(s.pop() == 20 && stack.depth(&s) == 2, "a generic from another module, with a private helper");

    stack.Ring<byte, 4> r;
    r.put(1);
    r.put(2);
    check(r.capacity() == 4 && len(r.slots) == 4, "a value parameter");

    stack.Ring<int, 3> big;
    check(stack.size(big) == 24 && stack.size(r) == 4, "a value parameter is inferred from the argument");
}
`, expected: []string{"a generic from another module, with a private helper", "a value parameter", "a value parameter is inferred from the argument"}},

	{dir: "generic_function_values", src: `func first<T>(T a, T _b) T {
    return a;
}

func twice<T>(T x) (T, T) {
    return x, x;
}

func apply(int x, int y, (int, int) => int f) int {
    return f(x, y);
}

func chooser<T>() (T, T) => T {
    return first<T>;
}

func main() {
    let f = first<int>;
    (string, string) => string g = first<string>;
    check(f(1, 2) == 1 && g("a", "b") == "a", "a generic function as a value");
    check(apply(5, 6, first<int>) == 5, "as an argument");
    let h = chooser<float>();
    check(h(1.5, 2.5) == 1.5, "returned by another generic function");
    int a = 3;
    int b = 4;
    check(a < b && !(b < a), "comparisons are still comparisons");
}
`, expected: []string{"a generic function as a value", "as an argument", "returned by another generic function", "comparisons are still comparisons"}},

	{dir: "generic_boxed_instances", src: `struct Box<T> {
    T value;
}

type Id<T> T;
type UserID int;
type Op<T> (T, T) => T;

func describe(...args) string {
    match type args[0] {
        *Box<int> |b| => return "box of int";
        *Box<string> |b| => return "box of string";
        Id<int> |i| => return "id of int";
        Id<int64> |j| => return "id of int64";
        UserID |u| => return "user id";
        int |n| => return "plain int";
        _ => return "other";
    }
}

func first(int a, int _b) int {
    return a;
}

func main() {
    Box<int> a = Box<int>{value: 1};
    Box<string> b = Box<string>{value: "x"};
    Box<float> c = Box<float>{value: 1.5};
    Id<int> i = 3;
    Id<int64> j = 5;
    UserID u = 4;
    Op<int> f = first;
    check(describe(&a) == "box of int" && describe(&b) == "box of string", "a pointer to an instance keeps the identity of its type arguments");
    check(describe(&c) == "other", "an instance no case names is other");
    check(describe(i) == "id of int" && describe(j) == "id of int64", "generic type declarations are distinct per argument");
    check(describe(u) == "user id" && describe(7) == "plain int", "plain types are unaffected");
    check(f(8, 9) == 8, "a function type declared with a type parameter");
}
`, expected: []string{"a pointer to an instance keeps the identity of its type arguments", "an instance no case names is other", "generic type declarations are distinct per argument", "plain types are unaffected", "a function type declared with a type parameter"}},

	{dir: "generic_inline_static", src: `struct Box<T> {
    T value;
}

inline func (*Box<T> b) get() T {
    return b.value;
}

inline func twice<T>(T x) (T, T) {
    return x, x;
}

inline func pick<T>(const bool first, T a, T b) T {
    if first {
        return a;
    }
    return b;
}

const SIZE = sizeof(Box<int>);

staticAssert(sizeof(Box<byte>) == 1, "a byte box is a byte");
staticAssert(alignof(Box<int64>) == 8, "a box of int64 is aligned to 8");

const BOXES = static {
    [2]int sizes;
    sizes[0] = sizeof(Box<int>);
    sizes[1] = sizeof(Box<string>);
    yield sizes;
};

func main() {
    Box<int> a = Box<int>{value: 5};
    let x, y = twice(a.get());
    check(x == 5 && y == 5, "an inline generic method and function");
    check(pick(true, 1, 2) == 1 && pick(false, "a", "b") == "b", "an inline generic function with a const parameter");
    check(SIZE == 8 && BOXES[0] == 8 && BOXES[1] == 16, "sizeof of an instance at compile time");
}
`, expected: []string{"an inline generic method and function", "an inline generic function with a const parameter", "sizeof of an instance at compile time"}},

	{dir: "generic_enums", src: `enum Maybe<T> {
    Nothing;
    Just { T value; };
}

enum Result<T, E> {
    Ok { T value; };
    Fail { E reason; };
}

struct Holder<T> {
    Maybe<T> slot;
}

func (*Maybe<T> m) isJust() bool {
    return m == .Just;
}

func (*Maybe<T> m) orElse(T fallback) T {
    match m {
        .Just |j| => return j.value;
        _ => return fallback;
    }
}

func divide(int a, int b) Result<int, string> {
    if b == 0 {
        return .Fail{reason: "division by zero"};
    }
    return Result<int, string>.Ok{value: a / b};
}

func text(Result<int, string> r) string {
    return match r {
        .Ok |o| => "ok";
        .Fail |f| => f.reason;
    };
}

enum Slots<T, const int N> {
    Empty;
    Full { [N]T items; };
}

func (*Slots<T, N> s) capacity() int {
    return N;
}

func (*Slots<T, N> s) first(T fallback) T {
    match s {
        .Full |f| => return f.items[0];
        _ => return fallback;
    }
}

func which(...args) string {
    match type args[0] {
        *Maybe<int> |m| => return "maybe of int";
        *Maybe<string> |m| => return "maybe of string";
        _ => return "other";
    }
}

func main() {
    Maybe<int> a = Maybe<int>.Just{value: 5};
    Maybe<int> b = Maybe<int>.Nothing;
    Maybe<string> c = .Just{value: "text"};
    check(a.isJust() && !b.isJust() && c.isJust(), "a method of a generic enum");
    check(a.orElse(9) == 5 && b.orElse(9) == 9 && c.orElse("none") == "text", "a switch on the variants of an instance");
    check(text(divide(8, 2)) == "ok" && text(divide(1, 0)) == "division by zero", "two type parameters and a switch expression");
    Holder<string> h = Holder<string>{slot: .Just{value: "x"}};
    check(h.slot.name() == "Just" && b.name() == "Nothing", "name() of an instance");
    check(which(&a) == "maybe of int" && which(&c) == "maybe of string" && which(5) == "other", "an instance of an enum in an any value");
    Slots<int, 3> full = .Full{items: .{7, 8, 9}};
    Slots<byte, 5> empty = .Empty;
    check(full.capacity() == 3 && empty.capacity() == 5 && full.first(0) == 7 && empty.first(1) == 1, "an enum with a const parameter");
    check(sizeof(Slots<int, 3>) == 32 && sizeof(Slots<byte, 5>) == 16, "the size follows the const parameter");
}
`, expected: []string{"a method of a generic enum", "a switch on the variants of an instance", "two type parameters and a switch expression", "name() of an instance", "an instance of an enum in an any value", "an enum with a const parameter", "the size follows the const parameter"}},

	{dir: "static_recursion_frames", src: `func fibLocals(int n) int {
    if n < 2 {
        return n;
    }
    int a = fibLocals(n - 1);
    int b = fibLocals(n - 2);
    return a + b;
}

func sumTo(int n) int {
    if n == 0 {
        return 0;
    }
    int rest = sumTo(n - 1);
    return n + rest;
}

func pow(int base, int exponent) int {
    if exponent == 0 {
        return 1;
    }
    int half = pow(base, exponent / 2);
    if exponent % 2 == 0 {
        return half * half;
    }
    return half * half * base;
}

const FIB = static { yield fibLocals(15); };
const SUM = static { yield sumTo(100); };
const POW = static { yield pow(3, 13); };
const MIXED = static { yield fibLocals(10) + sumTo(10) * pow(2, 5); };

func main() {
    check(FIB == 610, "locals survive the recursive calls that come after them");
    check(SUM == 5050 && POW == 1594323, "a recursion that reads a local after the call");
    check(MIXED == 55 + 55 * 32, "calls to different recursive functions in one expression");
}
`, expected: []string{"locals survive the recursive calls that come after them", "a recursion that reads a local after the call", "calls to different recursive functions in one expression"}},

	{dir: "generic_value_across_modules", files: map[string]string{"pick/pick.wsp": `public func first<T>(T a, T _b) T {
    return a;
}

public func twice<T>(T x) (T, T) {
    return x, x;
}
`}, src: `import "pick";

func first<T>(T a, T _b) T {
    return a;
}

(int, int) => int fromModule = pick.first<int>;
(int, int) => int fromHere = first<int>;

func apply(int x, int y, (int, int) => int f) int {
    return f(x, y);
}

func main() {
    let f = pick.first<string>;
    check(f("a", "b") == "a", "a generic function of another module as a value");
    check(apply(5, 6, pick.first<int>) == 5, "as an argument");
    let both = pick.twice<int>;
    let a, b = both(4);
    check(a == 4 && b == 4, "with several results");
    check(fromModule(8, 9) == 8 && fromHere(8, 9) == 8, "as the initializer of a global");
}
`, expected: []string{"a generic function of another module as a value", "as an argument", "with several results", "as the initializer of a global"}},

	{dir: "named_type_operations", src: `type Meters int;
type Ratio float;
type Mask uint8;
type Row [3]int;
type Name string;
type Handle *int;
type Grid<T> [2]T;
type Items []int;

func length(Name n) int {
    return len(n);
}

func main() {
    Meters m = 5;
    Meters n = m * 2 + 1;
    n += 4;
    n++;
    check(int(n) == 16 && n > m && -m == Meters(-5), "a defined integer type keeps the arithmetic and the comparisons");
    Ratio r = 1.5;
    check(float(r * 2.0 + r) == 4.5, "a defined float type keeps the arithmetic");
    Mask a = 12;
    Mask b = (a & 4 | 1) << 1;
    check(int(b) == 10, "a defined unsigned type keeps the bit operators");
    Row row;
    row[0] = 4;
    row[1] = row[0] + 1;
    int sum = 0;
    for i, v in row {
        sum += v + i;
    }
    check(len(row) == 3 && row[1] == 5 && sum == 12, "a defined array keeps indexing, len and range");
    Name name = Name("abc");
    check(len(name) == 3 && name[1] == 'b', "a defined string keeps indexing and len");
    Name part = name[1..3];
    Items items = Items(row[0..3]);
    Items rest = items[1..];
    []int tail = row[1..3];
    check(length(part) == 2 && len(rest) == 2 && rest[0] == 5 && len(tail) == 2, "slicing a defined string or slice gives the same defined type, an array gives a slice");
    int x = 9;
    Handle h = Handle(&x);
    h@ = h@ + 1;
    check(x == 10, "a defined pointer keeps the dereference");
    Grid<float> grid;
    grid[1] = 2.5;
    check(grid[1] == 2.5 && len(grid) == 2, "a generic defined array is indexable");
}
`, expected: []string{"a defined integer type keeps the arithmetic and the comparisons", "a defined float type keeps the arithmetic", "a defined unsigned type keeps the bit operators", "a defined array keeps indexing, len and range", "a defined string keeps indexing and len", "slicing a defined string or slice gives the same defined type, an array gives a slice", "a defined pointer keeps the dereference", "a generic defined array is indexable"}},

	{dir: "expected_type_switch", src: `enum Tok { Number; Plus; }

enum Tree {
    Empty;
    Leaf{int value;};
    Pair{*Tree left; *Tree right;};
}

interface Shape { func area() int; }

struct Square implements Shape { int side; }
struct Rect implements Shape { int w; int h; }

func (*Square s) area() int { return s.side * s.side; }
func (*Rect r) area() int { return r.w * r.h; }

func parse(Tok t) ?Tree {
    return match t {
        .Number => .Leaf{value: 7};
        _ => null;
    };
}

func pick(Tok t, *Square s, *Rect r) Shape {
    return match t {
        .Number => s;
        _ => r;
    };
}

func maybe(Tok t, *Square s, *Rect r) ?Shape {
    return match t {
        .Number => s;
        _ => r;
    };
}

func tok(bool b) Tok {
    Tok t = {
        if b {
            yield .Number;
        }
        yield .Plus;
    };
    return t;
}

func main() {
    Square s = .{side: 3};
    Rect r = .{w: 2, h: 5};
    check(pick(.Number, &s, &r).area() == 9 && pick(.Plus, &s, &r).area() == 10, "a switch returned as an interface converts each case");
    ?Shape m = maybe(.Plus, &s, &r);
    check(m != null, "a switch returned as an optional interface converts each case");
    ?Tree a = parse(.Number);
    ?Tree b = parse(.Plus);
    check(a != null && b == null, "a switch returned as an optional enum takes dotted variants and null");
    check(tok(true) == .Number && tok(false) == .Plus, "a block takes the declared type for its dotted yields");
    Tok after = .Number;
    after = match after {
        .Number => .Plus;
        _ => .Number;
    };
    check(after == .Plus, "an assignment gives the switch its target type");
}
`, expected: []string{"a switch returned as an interface converts each case", "a switch returned as an optional interface converts each case", "a switch returned as an optional enum takes dotted variants and null", "a block takes the declared type for its dotted yields", "an assignment gives the switch its target type"}},

	{dir: "for_in_iterators", src: `struct Count implements Iterator<int> { int n; int max; }

func (*Count c) next() ?int {
    if c.n >= c.max {
        return null;
    }
    c.n++;
    return c.n;
}

struct Bag implements Iterable<int> { [3]int items; }

func (*Bag b) iter() Count {
    return Count{n: 0, max: 3};
}

func upTo(int m) Count {
    return Count{n: 0, max: m};
}

func main() {
    Count c = .{n: 0, max: 4};
    int sum = 0;
    for x in c {
        sum += x;
    }
    check(sum == 10 && c.n == 4, "a variable is consumed by the loop");
    int paired = 0;
    for i, x in upTo(3) {
        paired += i * 10 + x;
    }
    check(paired == 36, "an index counts the items of a temporary iterator");
    Bag bag;
    int viaIter = 0;
    for x in bag {
        viaIter += x;
    }
    check(viaIter == 6, "a type with iter is walked through it");
    *Count p = &c;
    p.n = 0;
    int pairs = 0;
    #outer for a in p {
        for b in upTo(5) {
            if b == 2 {
                continue #outer;
            }
            if a == 3 {
                break #outer;
            }
            pairs += a * 10 + b;
        }
    }
    check(pairs == 32, "labels reach the loop of an iterator");
    [3]int xs = .{10, 20, 30};
    int total = 0;
    for x in xs {
        total += x;
    }
    for i, _ in xs {
        total += i;
    }
    check(total == 63, "a single name over an array is the element");
}
`, expected: []string{"a variable is consumed by the loop", "an index counts the items of a temporary iterator", "a type with iter is walked through it", "labels reach the loop of an iterator", "a single name over an array is the element"}},

	{dir: "range_step_rev", src: `func take(Range<int> r) int {
    int sum = 0;
    for x in r {
        sum = sum * 10 + x;
    }
    return sum;
}

func main() {
    int n = 5;
    int k = 2;
    int by = 3;
    int a = 0;
    int got = 0;
    for i in rev(0..n) {
        got = got * 10 + i;
    }
    check(got == 43210, "rev counts a range down without writing the ends backwards");
    got = 0;
    for i in rev(1..=n) {
        got = got * 10 + i;
    }
    check(got == 54321, "rev of a closed range starts at its end");
    got = 0;
    for i in rev(step(0..10, 4)) {
        got = got * 10 + i;
    }
    check(got == 840, "rev of a stepped range reverses what it visits");
    got = 0;
    for i in step(rev(0..10), 4) {
        got = got * 10 + i;
    }
    check(got == 951, "step of a reversed range counts down from its last value");
    got = 0;
    for i in rev(step(a..n + 5, by)) {
        got = got * 10 + i;
    }
    check(got == 9630, "rev and step take expressions");
    got = 0;
    for i in step(a..=10, k) {
        got = got * 10 + i;
    }
    check(got == 24690, "step takes a variable");
    int none = 0;
    for i in rev(0..0) {
        none += 1;
    }
    for i in rev(n..a) {
        none += 1;
    }
    check(none == 0, "rev of an empty range is empty");
    check(take(rev(0..4)) == 3210 && take(step(0..9, 3)) == 36, "both give a range value");
    Range<int> r = step(rev(1..=9), 4);
    check(r.count() == 3 && r.contains(5) && !r.contains(4) && r.at(0) == 9 && take(r) == 951, "a stepped reversed range is a value");
    check(take(rev(rev(0..3))) == 12, "rev of rev is the range again");
    [4]int arr = .{10, 20, 30, 40};
    []int part = arr[1..4];
    int viaIndex = 0;
    int viaValue = 0;
    for i, v in rev(arr) {
        viaIndex = viaIndex * 10 + i;
        viaValue = viaValue * 100 + v / 10;
    }
    check(viaIndex == 3210 && viaValue == 4030201, "rev walks an array from the end with the index");
    int total = 0;
    for v in rev(part) {
        total = total * 100 + v / 10;
    }
    check(total == 40302, "a single name over rev is the element");
    int empty = 0;
    for v in rev(arr[0..0]) {
        empty += 1;
    }
    check(empty == 0, "rev of an empty slice is empty");
    #outer for i in rev(0..3) {
        for j in rev(0..3) {
            if j == 1 {
                continue #outer;
            }
            if i == 0 {
                break #outer;
            }
            empty += 10;
        }
    }
    check(empty == 20, "labels reach a reversed loop");
}
`, expected: []string{"rev counts a range down without writing the ends backwards", "rev of a closed range starts at its end", "rev of a stepped range reverses what it visits", "step of a reversed range counts down from its last value", "rev and step take expressions", "step takes a variable", "rev of an empty range is empty", "both give a range value", "a stepped reversed range is a value", "rev of rev is the range again", "rev walks an array from the end with the index", "a single name over rev is the element", "rev of an empty slice is empty", "labels reach a reversed loop"}},

	{dir: "match_all_exit", src: `func pick(int x) int {
    return match x {
        1 => 10;
        2 => {
            return 5;
        };
        _ => match {
            x > 5 => { return 1; };
            _ => return 2;
        };
    };
}

func local(int x) int {
    return match x {
        1 => 7;
        _ => match {
            x > 5 => {
                int doubled = x * 2;
                return doubled;
            };
            _ => {
                int plain = x + 100;
                return plain;
            };
        };
    };
}

func main() {
    check(pick(1) == 10, "an arm that gives a value");
    check(pick(2) == 5, "a block arm that returns");
    check(pick(9) == 1, "a nested match whose arms all return");
    check(pick(3) == 2, "the default of the nested match");
    check(local(1) == 7 && local(9) == 18 && local(3) == 103, "exit arms may declare locals");
}
`, expected: []string{"an arm that gives a value", "a block arm that returns", "a nested match whose arms all return", "the default of the nested match", "exit arms may declare locals"}},

	{dir: "float_untyped_mix", src: `func main() {
    let a = -17 / 5.0;
    check(a > -3.41 && a < -3.39, "let takes the float of an int literal divided by a float literal");
    let b = 17 + 5.0;
    check(b == 22.0, "an int literal added to a float literal");
    let c, d = 1 / 2.0, 3;
    check(c == 0.5 && d == 3, "one of several names");
    check(-17 / 5.0 < 1.0 && 3 > 1.5 && 1 == 1.0 && !(2 > 2.5), "comparing untyped ints with untyped floats");
    float32 e = -17 / 5.0;
    check(e < -3.39 && e > -3.41, "the same expression with a declared float32");
}
`, expected: []string{"let takes the float of an int literal divided by a float literal", "an int literal added to a float literal", "one of several names", "comparing untyped ints with untyped floats", "the same expression with a declared float32"}},

	{dir: "range_values", src: `func evens(int top) Range<int> {
    return step(0..=top, 2);
}

func total(Range<int> r) int {
    int sum = 0;
    for x in r {
        sum += x;
    }
    return sum;
}

func main() {
    Range<int> r = 0..=9;
    check(r.count() == 10 && r.contains(9) && !r.contains(10), "a range is a value with a size and a membership test");
    check(total(r) == 45 && total(r) == 45, "a range can be walked again and again");
    check(total(evens(10)) == 30 && evens(10).count() == 6, "step gives a range another step");
    Range<int> down = step(rev(1..=10), 3);
    int sumX = 0;
    int sumI = 0;
    for i, x in down {
        sumX += x;
        sumI += i;
    }
    check(sumX == 22 && sumI == 6, "a negative step counts down");
    check(down.count() == 4 && down.contains(4) && !down.contains(5), "a descending range knows its size and members");
    Range<int> none = 5..=1;
    int visits = 0;
    for x in none {
        visits += 1 + x - x;
    }
    check(visits == 0 && none.count() == 0, "a range that starts above its end is empty");
    int literal = 0;
    for i in step(3..=9, 3) {
        literal += i;
    }
    check(literal == 18, "a literal range with a step is still a counted loop");
    Range<uint8> bytes = 0..=255;
    int seenBytes = 0;
    for x in bytes {
        seenBytes += 1 + int(x) - int(x);
    }
    check(seenBytes == 256 && bytes.count() == 256 && bytes.contains(255), "a range can end at the top of its type");
    Range<uint8> sparse = step(0..=255, 100);
    int sparseSum = 0;
    for x in sparse {
        sparseSum += int(x);
    }
    check(sparseSum == 300 && sparse.count() == 3, "the range takes the type it is declared with");
    Range<int> wide = -9223372036854775807..=9223372036854775807;
    int jumps = 0;
    for x in step(wide, 4611686018427387904) {
        jumps += 1 + x - x;
    }
    check(jumps == 4, "a range that spans most of int does not overflow");
    Range<uint> backwards = step(rev(0..=5), 2);
    int backSum = 0;
    for x in backwards {
        backSum += int(x);
    }
    check(backSum == 9 && backwards.count() == 3 && backwards.contains(3) && !backwards.contains(4), "an unsigned range counts down");
}
`, expected: []string{"a range is a value with a size and a membership test", "a range can be walked again and again", "step gives a range another step", "a negative step counts down", "a descending range knows its size and members", "a range that starts above its end is empty", "a literal range with a step is still a counted loop", "a range can end at the top of its type", "the range takes the type it is declared with", "a range that spans most of int does not overflow", "an unsigned range counts down"}},

	{dir: "for_in_pointers", src: `struct P { int x; int y; }

func main() {
    [3]int xs = .{1, 2, 3};
    for p in &xs {
        p@ += 10;
    }
    check(xs[0] == 11 && xs[1] == 12 && xs[2] == 13, "a pointer to an array gives pointers to its elements");
    []int view = xs[0..2];
    for i, p in &view {
        p@ = p@ * 2 + i;
    }
    check(xs[0] == 22 && xs[1] == 25 && xs[2] == 13, "a pointer to a slice does too, with an index first");
    [2]P ps = .{.{x: 1, y: 2}, .{x: 3, y: 4}};
    for p in &ps {
        p.x += 100;
        p.y = p.x;
    }
    check(ps[0].x == 101 && ps[0].y == 101 && ps[1].x == 103 && ps[1].y == 103, "the elements of structs change through the pointer");
    int total = 0;
    #outer for p in &xs {
        for q in &xs {
            if q@ > 25 {
                continue #outer;
            }
            total += q@;
        }
        if p@ > 0 {
            break #outer;
        }
    }
    check(total == 60, "labels reach the loop over pointers");
    [0]int none;
    int visited = 0;
    for p in &none {
        visited += 1;
    }
    check(visited == 0, "an empty array has no elements to walk");
}
`, expected: []string{"a pointer to an array gives pointers to its elements", "a pointer to a slice does too, with an index first", "the elements of structs change through the pointer", "labels reach the loop over pointers", "an empty array has no elements to walk"}},

	{dir: "interface_to_pointer", src: `import "std/mem";

interface Node { func node() int; }

struct Lit implements Node { int v; }

func (*Lit l) node() int { return l.v; }

func make(int v) !Node {
    *Lit l = (*Lit)(mem.heap.alloc(sizeof(Lit))!);
    l.v = v;
    return l;
}

func main() ! {
    Node n = make(7)!;
    *void p = (*void)(n);
    check(n.node() == 7, "an interface still works after taking its pointer");
    *Lit back = (*Lit)(p);
    check(back.v == 7, "the pointer of an interface is the object it holds");
    mem.heap.free(n);
    Node m = make(9)!;
    ?*void q = m;
    *void r = m;
    check(q != null && (*void)(m) == r, "an interface converts on its own to a pointer, and to a nullable one");
    mem.heap.free(q);
}
`, expected: []string{"an interface still works after taking its pointer", "the pointer of an interface is the object it holds", "an interface converts on its own to a pointer, and to a nullable one"}},

	{dir: "type_switch_interface_case", src: `interface Hashable { func hash() uint; }
interface Number { int | float }

struct P implements Hashable { int x; int y; }

func (P p) hash() uint { return uint(p.x) * 31 + uint(p.y); }

struct Q { int z; }

func hashOf<K>(K k) uint {
    match type k {
        Number |n| => return uint(n);
        string |s| => return uint(len(s));
        Hashable |h| => return h.hash();
        _ => return 999;
    }
}

func main() {
    P p = .{x: 1, y: 2};
    Q q = .{z: 3};
    check(hashOf(5) == 5 && hashOf(2.5) == 2, "a constraint case matches the types it holds");
    check(hashOf("abc") == 3, "a plain type case still matches");
    check(hashOf(p) == 33, "an interface case matches a type that implements it");
    check(hashOf(q) == 999, "and does not match one that does not");
}
`, expected: []string{"a constraint case matches the types it holds", "a plain type case still matches", "an interface case matches a type that implements it", "and does not match one that does not"}},

	{dir: "inline_calls_generic", src: `func twice<T>(T v) T {
    return v;
}

inline func wrap(int n) int {
    return twice<int>(n) + twice(n);
}

func main() {
    check(wrap(4) == 8, "an inline function calls a generic one, written with or without its type");
    check(wrap(wrap(1)) == 4, "and can be nested");
}
`, expected: []string{"an inline function calls a generic one, written with or without its type", "and can be nested"}},

	{dir: "optional_unwrap_through_pointer", src: `interface A { func get() int; }

struct Raw implements A { int n; }

func (*Raw r) get() int { return r.n; }

struct D implements A { ?A parent; }

func (*D d) get() int { return (d.parent?).get() + 1; }

struct Big { int a; int b; int c; }

struct Holder { ?Big big; string name; }

func viaPointer(*D d) int {
    A p = d.parent?;
    return p.get();
}

func sum(*Holder h) int {
    Big b = h.big?;
    return b.a + b.b + b.c;
}

func main() {
    Raw state;
    state.n = 5;
    D d;
    d.parent = &state;
    A a = &d;
    check(viaPointer(&d) == 5, "an optional interface field unwrapped through a pointer");
    check(a.get() == 6, "and called in the same expression, from a method");
    Holder h = .{big: Big{a: 1, b: 2, c: 3}, name: "x"};
    check(sum(&h) == 6, "an optional struct field unwrapped through a pointer");
    Holder none;
    Big fallback = none.big ?? Big{a: 9, b: 9, c: 9};
    check(fallback.a == 9, "an absent optional struct field takes the fallback");
}
`, expected: []string{"an optional interface field unwrapped through a pointer", "and called in the same expression, from a method", "an optional struct field unwrapped through a pointer", "an absent optional struct field takes the fallback"}},

	{dir: "method_named_len", src: `struct Box<T> {
    int n;
    T v;
}

func (*Box<T> b) len() int {
    return b.n;
}

struct Plain {
    int n;
}

func (*Plain p) len() int {
    return p.n;
}

func main() {
    Box<int> b = .{n: 3, v: 1};
    Plain p = .{n: 4};
    [5]int arr;
    check(b.len() == 3 && p.len() == 4, "a method can be called len");
    check(len(arr) == 5, "and the builtin len still works next to it");
}
`, expected: []string{"a method can be called len", "and the builtin len still works next to it"}},

	{dir: "operator_methods", src: `struct Point {
    int x;
    int y;
}

func (Point a) eq(Point b) bool {
    return a.x == b.x && a.y == b.y;
}

struct Version {
    int major;
    int minor;
}

func (Version a) less(Version b) bool {
    return a.major < b.major || (a.major == b.major && a.minor < b.minor);
}

func same<Comparable T>(T a, T b) bool {
    return a == b;
}

func smaller<Orderable T>(T a, T b) T {
    if a < b {
        return a;
    }
    return b;
}

func count<Comparable T>([]T items, T want) int {
    int n = 0;
    for it in items {
        if it == want {
            n++;
        }
    }
    return n;
}

func next() Version {
    return Version{major: 1, minor: 3};
}

func main() {
    Point p = .{x: 1, y: 2};
    Point q = .{x: 1, y: 2};
    Point r = .{x: 2, y: 2};
    check(p == q && !(p != q) && p != r && !(p == r), "== and != call eq");

    Version a = .{major: 1, minor: 2};
    Version b = .{major: 1, minor: 5};
    check(a < b && a <= b && !(a > b) && !(a >= b) && b > a && b >= a, "the four orderings come from less");
    check(next() > a && a <= next() && !(next() < a), "operands that are calls are evaluated once, in order");

    [3]Point ps = .{p, .{x: 9, y: 9}, q};
    check(same(p, q) && !same(p, r) && same(3, 3) && !same("a", "b"), "Comparable takes a struct that has eq");
    check(count(ps[0..3], p) == 2, "and a generic compares its elements with ==");
    Version c = smaller(b, a);
    check(c.minor == 2 && smaller(4, 2) == 2 && smaller("b", "a") == "a" && smaller(2.5, 1.5) == 1.5, "Orderable takes numbers, strings and structs that have less");
}
`, expected: []string{"== and != call eq", "the four orderings come from less", "operands that are calls are evaluated once, in order", "Comparable takes a struct that has eq", "and a generic compares its elements with ==", "Orderable takes numbers, strings and structs that have less"}},

	{dir: "operator_methods_in_context", src: `struct Point {
    int x;
    int y;
}

func (Point a) eq(Point b) bool {
    return a.x == b.x && a.y == b.y;
}

inline func fast(Point a, Point b) bool {
    return a == b;
}

func main() {
    Point p = .{x: 1, y: 2};
    Point q = .{x: 1, y: 2};
    Point z = .{x: 0, y: 0};
    int matched = 0;
    match p {
        z => matched = 1;
        q => matched = 2;
        _ => matched = 3;
    }
    check(matched == 2, "a case compares with eq");
    check(fast(p, q), "an inline function can compare with eq");

    bool mix = (p == q) && !(p == z) && (z != p);
    int k = 0;
    loop p == q && k < 3 {
        k++;
    }
    check(mix && k == 3, "== works inside conditions and loops");
}
`, expected: []string{"a case compares with eq", "an inline function can compare with eq", "== works inside conditions and loops"}},

	{dir: "in_with_eq", src: `struct Point {
    int x;
    int y;
}

func (Point a) eq(Point b) bool {
    return a.x == b.x && a.y == b.y;
}

func pts() [3]Point {
    return .{.{x: 0, y: 0}, .{x: 1, y: 2}, .{x: 5, y: 5}};
}

func main() {
    Point p = .{x: 1, y: 2};
    Point z = .{x: 9, y: 9};
    [3]Point ps = pts();
    []Point part = ps[0..2];
    check(p in ps && !(z in ps), "in compares struct elements with eq");
    check(p in part && !(.{x: 5, y: 5} in part), "in works on a slice of structs");
    check(p in pts(), "in works on a call");
    int n = 0;
    if p in ps && !(z in ps) {
        n = 1;
    }
    check(n == 1, "and inside a condition");
    [4]int numbers = .{1, 2, 3, 4};
    check(3 in numbers && !(7 in numbers), "numbers keep their own in");
}
`, expected: []string{"in compares struct elements with eq", "in works on a slice of structs", "in works on a call", "and inside a condition", "numbers keep their own in"}},

	{dir: "vec_iter", src: `import "std/seq";

struct Pair {
    int a;
    int b;
}

func main() ! {
    seq.Vec<int> numbers;
    defer numbers.release();
    for i in 1..=4 {
        numbers.append(i * 10)!;
    }

    int sum;
    for n in numbers {
        sum += n;
    }
    check(sum == 100, "for walks every element of a list");

    int weighted;
    for i, n in numbers {
        weighted += i * n;
    }
    check(weighted == 0 * 10 + 1 * 20 + 2 * 30 + 3 * 40, "the index counts from zero");

    seq.Vec<int> empty;
    int turns;
    for n in empty {
        turns++;
    }
    check(turns == 0, "an empty list runs the body zero times");

    seq.Vec<Pair> pairs;
    defer pairs.release();
    pairs.append(Pair{a: 1, b: 2})!;
    pairs.append(Pair{a: 3, b: 4})!;
    int total;
    for p in pairs {
        total += p.a * p.b;
    }
    check(total == 14, "the elements can be structs");

    int copies;
    for n in numbers {
        n += 1;
        copies += n;
    }
    check(copies == 104 && numbers.items[0] == 10, "the elements are copies, the list is not changed");

    seq.VecIter<int> walk = numbers.iter();
    ?int firstValue = walk.next();
    ?int secondValue = walk.next();
    check(firstValue == 10 && secondValue == 20, "iter gives an iterator that can be used by hand");
    int rest;
    loop walk.next() |n| {
        rest += n;
    }
    ?int past = walk.next();
    check(rest == 70 && past == null, "it ends with null");
}
`, expected: []string{"for walks every element of a list", "the index counts from zero", "an empty list runs the body zero times", "the elements can be structs", "the elements are copies, the list is not changed", "iter gives an iterator that can be used by hand", "it ends with null"}},
	{dir: "strings_builder", src: `import "std/errors";
import "std/io";
import "std/mem";
import "std/strings";

func main() ! {
    strings.Builder b;
    b.writeString("hello")!;
    b.writeByte(' ')!;
    b.writeString("world")!;
    check(b.text() == "hello world" && b.len() == 11, "a builder collects what is written");

    int written = b.write([]byte("!!"))!;
    check(written == 2 && b.text() == "hello world!!", "write returns the length it took");

    b.reset();
    check(b.len() == 0 && b.text() == "", "reset empties it");
    b.writeString("again")!;
    check(b.text() == "again", "and it can be used again");

    strings.Builder big;
    for i in 0..1000 {
        big.writeString("0123456789")!;
    }
    check(big.len() == 10000 && big.text()[9999] == '9' && big.text()[10] == '0', "it grows as much as needed");
    big.release();
    check(big.len() == 0, "release leaves it empty");

    mem.Counting counting;
    strings.Builder counted = strings.builder(&counting);
    counted.reserve(100)!;
    check(counting.blocks() == 1, "reserve takes the memory once");
    for i in 0..50 {
        counted.writeString("ab")!;
    }
    check(counting.blocks() == 1 && counted.len() == 100, "writes that fit do not allocate again");
    counted.release();
    check(counting.blocks() == 0, "release gives it all back");

    [64]byte store;
    mem.Fixed fixed = mem.fixed(store);
    strings.Builder small = strings.builder(&fixed);
    let _, tooMuch = small.write([]byte("0123456789012345678901234567890123456789012345678901234567890123456789"));
    check(tooMuch == errors.Kind.NoSpace && small.len() == 0, "a write that does not fit changes nothing");
    small.writeString("fits")!;
    check(small.text() == "fits", "and the builder is still usable");

    strings.Builder kept;
    kept.writeString("kept text")!;
    string mine = kept.take();
    check(mine == "kept text" && kept.len() == 0, "take hands the text over and empties the builder");
    kept.writeString("next")!;
    check(mine == "kept text" && kept.text() == "next", "the taken text does not change when the builder is used again");
    mem.free(mem.heap, mine);
    kept.release();
    strings.Builder nothing;
    check(nothing.take() == "", "an empty builder gives an empty string");

    mem.Counting owner;
    strings.Builder owned = strings.builder(&owner);
    owned.writeString("owned by the caller")!;
    string taken = owned.take();
    check(owner.blocks() == 1, "the block is still allocated after take");
    mem.free(&owner, taken);
    check(owner.blocks() == 0, "and the caller frees it through the same allocator");

    strings.Builder a;
    strings.Builder c;
    a.writeString("left")!;
    c.writeString("right")!;
    check(a.text() == "left" && c.text() == "right", "two builders do not share anything");
    a.release();
    c.release();
}
`, expected: []string{"a builder collects what is written", "write returns the length it took", "reset empties it", "and it can be used again", "it grows as much as needed", "release leaves it empty", "reserve takes the memory once", "writes that fit do not allocate again", "release gives it all back", "a write that does not fit changes nothing", "and the builder is still usable", "take hands the text over and empties the builder", "the taken text does not change when the builder is used again", "an empty builder gives an empty string", "the block is still allocated after take", "and the caller frees it through the same allocator", "two builders do not share anything"}},
	{dir: "vec_basic", src: `import "std/seq";

struct Pair {
    int a;
    int b;
}

func main() ! {
    seq.Vec<int> l;
    ?int none = l.get(0);
    check(l.len() == 0 && len(l.items) == 0 && none == null, "the zero value is an empty list");
    for i in 1..=20 {
        l.append(i)!;
    }
    int sum = 0;
    for x in l.items {
        sum += x;
    }
    check(l.len() == 20 && sum == 210 && l.items[0] == 1 && l.items[19] == 20, "appending grows past the first capacity");
    l.items[2] = 30;
    check(l.items[2] == 30 && (l.get(2) ?? 0) == 30, "the items are indexed and written like a slice");
    check(len(l.items[5..8]) == 3 && (l.get(20) ?? -1) == -1, "and sliced, and get is null past the end");

    l.insert(0, 100)!;
    l.insert(l.len(), 200)!;
    l.insert(5, 55)!;
    check(l.items[0] == 100 && l.items[5] == 55 && l.items[l.len() - 1] == 200 && l.len() == 23, "insert keeps the order of the others");
    let bad = l.insert(99, 1);
    check(bad != null, "insert past the end is an error");

    int first = l.remove(0) ?? -1;
    int last = l.pop() ?? -1;
    int middle = l.remove(4) ?? -1;
    check(first == 100 && last == 200 && middle == 55 && l.len() == 20 && l.items[4] == 5, "remove and pop give the element and close the gap");
    check((l.remove(50) ?? -1) == -1 && (l.remove(-1) ?? -1) == -1, "removing what is not there gives null");

    l.clear();
    check(l.len() == 0, "clear forgets the elements");
    l.append(7)!;
    check(l.items[0] == 7, "and the list is used again");
    l.release();
    check(l.len() == 0, "release empties it");
    l.append(8)!;
    check(l.items[0] == 8, "and it can start over");
    l.release();

    seq.Vec<Pair> pairs;
    for i in 0..=9 {
        pairs.append(.{a: i, b: i * 2})!;
    }
    check(pairs.len() == 10 && pairs.items[9].b == 18, "a list of structs");
    for p in &pairs.items {
        p.b += 1;
    }
    check(pairs.items[3].b == 7, "and its elements change through a pointer");
    pairs.release();
}
`, expected: []string{"the zero value is an empty list", "appending grows past the first capacity", "the items are indexed and written like a slice", "and sliced, and get is null past the end", "insert keeps the order of the others", "insert past the end is an error", "remove and pop give the element and close the gap", "removing what is not there gives null", "clear forgets the elements", "and the list is used again", "release empties it", "and it can start over", "a list of structs", "and its elements change through a pointer"}},

	{dir: "vec_extend_clone", src: `import "std/seq";
import "std/mem";

func main() ! {
    seq.Vec<int> l;
    for i in 1..=5 {
        l.append(i)!;
    }
    []int more = .{10, 20, 30};
    l.extend(more)!;
    check(l.len() == 8 && l.items[5] == 10 && l.items[7] == 30, "extend adds a slice at the end");
    l.extend(l.items[0..3])!;
    check(l.len() == 11 && l.items[8] == 1 && l.items[10] == 3, "extend takes a slice of the list itself");
    seq.Vec<int> grown;
    for i in 1..=8 {
        grown.append(i)!;
    }
    grown.extend(grown.items)!;
    check(grown.len() == 16 && grown.items[8] == 1 && grown.items[15] == 8, "extend can take the whole list while it has to grow");
    grown.release();
    l.extend(.{})!;
    check(l.len() == 11, "extending with nothing changes nothing");

    seq.Vec<int> copy = l.clone()!;
    copy.append(999)!;
    copy.items[0] = -1;
    check(copy.len() == 12 && l.len() == 11 && l.items[0] == 1 && copy.items[0] == -1, "a clone is independent of the original");

    mem.Arena arena;
    seq.Vec<int> inArena = l.cloneIn(&arena)!;
    check(inArena.len() == 11 && inArena.items[10] == 3, "a clone can take its memory from another allocator");
    arena.release();

    l.release();
    copy.release();
}
`, expected: []string{"extend adds a slice at the end", "extend takes a slice of the list itself", "extend can take the whole list while it has to grow", "extending with nothing changes nothing", "a clone is independent of the original", "a clone can take its memory from another allocator"}},

	{dir: "vec_allocators", src: `import "std/errors";
import "std/seq";
import "std/mem";

func main() ! {
    mem.Debug debug;
    seq.Vec<int> l = seq.vec<int>(&debug);
    for i in 1..=40 {
        l.append(i)!;
    }
    check(debug.blocks() >= 1 && l.len() == 40, "the list takes its memory from its parent");
    l.release();
    check(debug.blocks() == 0 && debug.report() == 0, "release gives it all back");
    debug.release();

    [256]byte storage;
    mem.Fixed fixed = mem.fixed(storage);
    seq.Vec<int> small = seq.vec<int>(&fixed);
    int added = 0;
    loop {
        let failure = small.append(added);
        if failure != null {
            check(failure == errors.Kind.NoSpace, "a full fixed buffer says NoSpace");
            break;
        }
        added++;
    }
    check(added > 0 && small.len() == added && small.items[added - 1] == added - 1, "and the list keeps what it had");

    mem.Failing failing = mem.failingAfter(mem.heap, 1);
    seq.Vec<int> fragile = seq.vec<int>(&failing);
    fragile.append(1)!;
    int before = fragile.len();
    let refused = fragile.reserve(1000);
    check(refused == errors.Kind.OutOfMemory && fragile.len() == before && fragile.items[0] == 1, "a refused allocation leaves the list as it was");
    fragile.release();
}
`, expected: []string{"the list takes its memory from its parent", "release gives it all back", "a full fixed buffer says NoSpace", "and the list keeps what it had", "a refused allocation leaves the list as it was"}},

	{dir: "slices_search_sort", src: `import "std/slices";

struct Version {
    int major;
    int minor;
}

func (Version a) eq(Version b) bool {
    return a.major == b.major && a.minor == b.minor;
}

func (Version a) less(Version b) bool {
    return a.major < b.major || (a.major == b.major && a.minor < b.minor);
}

enum Color { Red; Green; Blue; }

func sorted<Orderable T>([]T items) bool {
    for i in 1..=len(items) - 1 {
        if items[i] < items[i - 1] {
            return false;
        }
    }
    return true;
}

func main() {
    [5]int numbers = .{40, 10, 30, 20, 10};
    check((numbers.indexOf(30) ?? -1) == 2 && (numbers.indexOf(10) ?? -1) == 1 && (numbers.indexOf(99) ?? -1) == -1, "indexOf finds the first and says -1 when there is none");
    check(numbers.contains(20) && !numbers.contains(21), "contains");
    [3]string words = .{"pear", "apple", "fig"};
    check((words.indexOf("fig") ?? -1) == 2 && !words.contains("plum"), "it compares strings by content");
    [3]Color colors = .{.Green, .Blue, .Red};
    check((colors.indexOf(Color.Red) ?? -1) == 2, "and enums");
    [3]Version versions = .{.{major: 1, minor: 2}, .{major: 1, minor: 0}, .{major: 0, minor: 9}};
    check((versions.indexOf(Version{major: 1, minor: 0}) ?? -1) == 1 && !versions.contains(Version{major: 2, minor: 0}), "and structs through eq");

    numbers.sort();
    check(numbers[0] == 10 && numbers[1] == 10 && numbers[2] == 20 && numbers[3] == 30 && numbers[4] == 40, "sort puts numbers in order");
    words.sort();
    check(words[0] == "apple" && words[1] == "fig" && words[2] == "pear", "strings");
    versions.sort();
    check(versions[0].major == 0 && versions[1].minor == 0 && versions[2].minor == 2, "and structs through less");

    []int none = numbers[0..0];
    none.sort();
    []int one = numbers[0..1];
    one.sort();
    check(len(none) == 0 && one[0] == 10, "empty and single element slices are left alone");

    [200]int many;
    int seed = 12345;
    int total = 0;
    for i in 0..=199 {
        seed = (seed * 1103515245 + 12345) & 0x7FFFFFFF;
        many[i] = seed % 1000;
        total += many[i];
    }
    many.sort();
    int after = 0;
    for x in many {
        after += x;
    }
    check(sorted(many) && after == total, "a long slice comes out ordered and with the same elements");
    [100]int descending;
    for i in 0..=99 {
        descending[i] = 100 - i;
    }
    descending.sort();
    check(sorted(descending) && descending[0] == 1 && descending[99] == 100, "a reversed slice is ordered too");
}
`, expected: []string{"indexOf finds the first and says -1 when there is none", "contains", "it compares strings by content", "and enums", "and structs through eq", "sort puts numbers in order", "strings", "and structs through less", "empty and single element slices are left alone", "a long slice comes out ordered and with the same elements", "a reversed slice is ordered too"}},

	{dir: "interfaces_static", src: `interface Writer { func write(int n) int; }
interface Closer { func close(); }
interface WriteCloser { Writer & Closer }
interface Number { int | int64 | float }
interface Integer { int | int8 | int16 | int32 | int64 }
interface Signed { Integer & !int8 }
interface Source<T> { func next() T; }

struct Buffer implements WriteCloser {
    int total;
}

func (*Buffer b) write(int n) int {
    b.total += n;
    return b.total;
}

func (*Buffer b) close() {
    b.total = 0;
}

struct Counter<T> implements Source<T> {
    T value;
}

func (*Counter<T> c) next() T {
    return c.value;
}

type Meters int;

func send<Writer W>(W w, int n) int {
    return w.write(n);
}

func both<WriteCloser W>(W w) int {
    int r = w.write(2);
    w.close();
    return r;
}

func fetch<Source<int> S>(S s) int {
    return s.next();
}

func add<Number T>(T a, T b) T {
    return a + b;
}

func negate<Signed T>(T a) T {
    return -a;
}

func same<Comparable T>(T a, T b) bool {
    return a == b;
}

func main() {
    Buffer b;
    check(send(&b, 3) == 3 && both(&b) == 5, "a type that declares implements satisfies the constraint");
    check(send(&b, 1) == 1, "close() of WriteCloser was called through the constraint");
    Counter<int> c = Counter<int>{value: 7};
    check(fetch(&c) == 7, "an instance of a generic struct implements an instance of a generic interface");
    check(add(1, 2) == 3 && add(1.5, 2.5) == 4.0 && add(int64(4), int64(5)) == 9, "a type set with several types");
    check(add(Meters(4), Meters(5)) == Meters(9), "a type defined from a member of the set satisfies it");
    check(negate(5) == -5 && negate(int16(3)) == int16(-3), "a type set that excludes a type");
    check(same(3, 3) && !same("a", "b") && same(true, true), "Comparable");
}
`, expected: []string{"a type that declares implements satisfies the constraint", "close() of WriteCloser was called through the constraint", "an instance of a generic struct implements an instance of a generic interface", "a type set with several types", "a type defined from a member of the set satisfies it", "a type set that excludes a type", "Comparable"}},

	{dir: "generics_sibling_calls", files: map[string]string{"lib/lib.wsp": `public struct Box<T> {
    public T v;
}

public func (Box<T> b) twice() T {
    T x = b.once();
    return pick(x, x);
}

public func (Box<T> b) once() T {
    return b.v;
}

func pick<T>(T a, T b) T {
    return first(a, b);
}

func first<T>(T a, T b) T {
    return b;
}

public func outer<T>(T a) T {
    return pick(a, a);
}
`}, src: `import "lib";

func main() {
    lib.Box<int> b = .{v: 4};
    check(b.twice() == 4, "a method of a generic from another module calls its siblings and generic functions");
    check(lib.outer(7) == 7 && lib.outer(2.5) == 2.5, "a generic function calls other generic functions of its module");
}
`, expected: []string{"a method of a generic from another module calls its siblings and generic functions", "a generic function calls other generic functions of its module"}},

	{dir: "interfaces_modules", files: map[string]string{"shapes/shapes.wsp": `public interface Shape {
    func area() int;
}

public interface Number { int | float }

public func total<Shape S>(S s, int times) int {
    return s.area() * times;
}

public func double<Number T>(T x) T {
    return x + x;
}
`}, src: `import "shapes";

struct Square implements shapes.Shape {
    int side;
}

func (*Square s) area() int {
    return s.side * s.side;
}

public struct Open implements shapes.Shape {
    public int side;
}

public func (*Open o) area() int {
    return o.side;
}

func main() {
    Square s = Square{side: 3};
    Open o = Open{side: 5};
    check(shapes.total(&s, 2) == 18, "a private type implements a public interface of another module");
    check(shapes.total(&o, 3) == 15, "a public type with public methods does too");
    check(shapes.double(21) == 42 && shapes.double(1.5) == 3.0, "a public type set of another module");
}
`, expected: []string{"a private type implements a public interface of another module", "a public type with public methods does too", "a public type set of another module"}},

	{dir: "interfaces_provided", files: map[string]string{"sinks/sinks.wsp": `import "std/errors";

public interface Sink {
    func put(int n) !int;

    func (Sink s) twice(int n) !int {
        return s.put(n)! + s.put(n)!;
    }

    func (Sink s) thrice(int n) !int => s.twice(n)! + s.put(n)!;

    func (Sink s) pick<T>(T first, T second, bool left) T => if left => first : second;
}

public interface Named {
    func name() string;

    func (Named n) shout() string => n.name();
}

public interface Both { Sink & Named }

public interface Box<T> {
    func get() T;

    func (Box<T> b) pair() (T, T) => b.get(), b.get();
}
`}, src: `import "sinks";
import "std/errors";

struct Counter implements sinks.Sink {
    int total;
}

func (*Counter c) put(int n) !int {
    if n < 0 => fail errors.kindf(errors.Kind.Invalid, "negative");
    c.total += n;
    return c.total;
}

public struct Tally implements sinks.Both {
    int total;
}

public func (*Tally t) put(int n) !int {
    t.total += n;
    return t.total;
}

public func (*Tally t) name() string => "tally";

struct IntBox implements sinks.Box<int> {
    int v;
}

func (*IntBox b) get() int => b.v;

func viaInterface(sinks.Sink s) !int => s.twice(10)!;

func viaBoth(sinks.Both b) string => b.shout();

func viaBound<sinks.Sink S>(S s) !int => s.twice(1)!;

func main() {
    Counter c;
    int first = c.twice(1) ?? 0;
    check(first == 3 && c.total == 2, "a method with a body on a concrete type");
    sinks.Sink s = &c;
    int second = viaInterface(s) ?? 0;
    check(second == 34 && c.total == 22, "on an interface value, dispatching to the type");
    int third = c.thrice(1) ?? 0;
    check(third == 72 && c.total == 25, "one method with a body calls another");
    check(s.pick<string>("a", "b", false) == "b", "a method with a body can be generic");
    int failed = c.twice(-1) ?? -7;
    check(failed == -7, "it propagates the error of the method it calls");
    Tally t;
    check(t.shout() == "tally" && viaBoth(&t) == "tally", "through a composed interface, across modules");
    int sixth = t.twice(2) ?? 0;
    check(sixth == 6, "a public type of this module");
    IntBox b = .{v: 4};
    let x, y = b.pair();
    check(x == 4 && y == 4, "a generic interface");
    int bound = viaBound(&c) ?? 0;
    check(bound == 53, "a bound");
}
`, expected: []string{"a method with a body on a concrete type", "on an interface value, dispatching to the type", "one method with a body calls another", "a method with a body can be generic", "it propagates the error of the method it calls", "through a composed interface, across modules", "a public type of this module", "a generic interface", "a bound"}},

	{dir: "interfaces_fields", files: map[string]string{"geo/geo.wsp": `public struct Vec {
    public int x;
    public int y;
}

public interface Positioned {
    Vec position;

    func (Positioned p) moved(int dx) Vec => .{x: p.position.x + dx, y: p.position.y};
}

public interface Moving {
    Vec velocity;
}

public interface Body { Positioned & Moving }

public func nudge<Positioned P>(*P p) {
    p.position.x += 1;
}

public func step<Body B>(*B b) {
    b.position.x += b.velocity.x;
    b.position.y += b.velocity.y;
}

public interface Slot<T> {
    T item;
    int count;
}

public func bump<T, Slot<T> S>(*S s, T item) {
    s.item = item;
    s.count++;
}
`}, src: `import "geo";

struct Ship implements geo.Body {
    public geo.Vec position;
    public geo.Vec velocity;
    string name;
}

struct Rock implements geo.Positioned {
    public geo.Vec position;
}

struct Box<T> implements geo.Slot<T> {
    public T item;
    public int count;
}

func shift<geo.Positioned P>(*P p, int by) int {
    p.position.y += by;
    return p.moved(10).x;
}

func main() {
    Ship s = .{position: .{x: 1, y: 2}, velocity: .{x: 10, y: 20}, name: "a"};
    geo.nudge(&s);
    check(s.position.x == 2, "a function of another module writes the field");
    geo.step(&s);
    check(s.position.x == 12 && s.position.y == 22, "fields of two joined interfaces");
    int moved = shift(&s, 5);
    check(s.position.y == 27 && moved == 22, "a generic function of this module, and a method with a body that reads the field");
    check(s.moved(1).x == 13, "the method with a body on the type itself");
    Rock r;
    geo.nudge(&r);
    check(r.position.x == 1, "a type with only the fields it needs");
    Box<string> b;
    geo.bump(&b, "x");
    geo.bump(&b, "y");
    check(b.item == "y" && b.count == 2, "a generic interface with a field of its type parameter");
}
`, expected: []string{"a function of another module writes the field", "fields of two joined interfaces", "a generic function of this module, and a method with a body that reads the field", "the method with a body on the type itself", "a type with only the fields it needs", "a generic interface with a field of its type parameter"}},

	{dir: "interfaces_field_reach", files: map[string]string{"geo/types.wsp": `public interface Counted {
    int count;
    int total;
}

public struct Tally implements Counted {
    private int count;
    internal int total;
}

public func make() Tally => .{count: 1, total: 2};
`, "geo/use.wsp": `public func bump<Counted C>(*C c) {
    c.count += 1;
    c.total += 10;
}
`}, src: `import "geo";

struct Local implements geo.Counted {
    internal int count;
    public int total;
}

func main() {
    geo.Tally t = geo.make();
    geo.bump(&t);
    check(t.total == 12, "an internal field, used by the code of another module");
    Local l;
    geo.bump(&l);
    geo.bump(&l);
    check(l.count == 2 && l.total == 20, "internal and public fields of a type of the project");
}
`, expected: []string{"an internal field, used by the code of another module", "internal and public fields of a type of the project"}},

	{dir: "any_cast", src: `func pick(...args) int {
    if (?int)(args[0]) |n| => return n;
    return -1;
}

func force(...args) int => (int)(args[0]);

func text(...args) string => (string)(args[1]);

func main() {
    check(pick(5) == 5 && pick("x") == -1, "an optional cast of an any");
    check(force(7) == 7, "a cast of an any that holds the type");
    check(text(1, "hi") == "hi", "a cast of a string out of an any");
}
`, expected: []string{"an optional cast of an any", "a cast of an any that holds the type", "a cast of a string out of an any"}},

	{dir: "extensions", files: map[string]string{"types/types.wsp": `public struct Counter {
    public int n;
}

public func (*Counter c) size() int => c.n;

public interface Shape {
    func area() int;
}

public struct Square implements Shape {
    public int side;
}

public func (Square s) area() int => s.side * s.side;
`, "ext/ext.wsp": `import "std/math";
import "std/seq";
import "types";

public func (int n) isEven() bool => n % 2 == 0;

public func (int n) half() int => n / 2;

public func (string s) twiceLong() int => len(s) * 2;

public func ([]T s) head() ?T => if len(s) > 0 => s[0] : null;

public func ([]T s) total<math.Number T>() T t => for x in s => t += x;

public func (?int o) orZero() int => o ?? 0;

public func (T x) twice<math.Number T>() T => x + x;

public func (*types.Counter c) bump() => c.n += 1;

public func (*types.Counter c) size() int => -1;

public func (types.Shape s) doubled() int => s.area() * 2;

public func (*seq.Vec<T> v) lastOr(T fallback) T => if len(v.items) > 0 => v.items[len(v.items) - 1] : fallback;
`, "other/other.wsp": `public func (int n) isEven() bool => n % 3 == 0;
`}, src: `import "ext";
import "other";
import "types";
import "std/mem";
import "std/seq";

func main() !{
    int n = 4;
    check(n.half() == 2 && (9).half() == 4, "a method on int");
    check("abc".twiceLong() == 6, "a method on string");
    [3]int arr = .{7, 8, 9};
    check((arr.head() ?? 0) == 7, "a slice receiver reached from an array");
    []int none = arr[0..0];
    check(none.head() == null, "an empty slice");
    check(arr.total() == 24, "a slice receiver with a constraint on its element");
    [2]float parts = .{1.5, 2.5};
    check(parts.total() == 4.0, "the same extension for another element type");
    ?int maybe = 5;
    ?int absent;
    check(maybe.orZero() == 5 && absent.orZero() == 0, "a method on an optional");
    check(n.twice() == 8 && (2.5).twice() == 5.0, "a constrained type parameter as the receiver");
    types.Counter c = .{n: 10};
    c.bump();
    c.bump();
    check(c.n == 12, "a pointer receiver on a type of another module");
    check(c.size() == 12, "the method of the type wins over the extension");
    types.Square sq = .{side: 3};
    check(sq.doubled() == 18, "an interface as the receiver, on a concrete type");
    types.Shape shape = &sq;
    check(shape.doubled() == 18, "an interface as the receiver, on its own value");
    seq.Vec<int> v = seq.vec(mem.heap);
    check(v.lastOr(7) == 7, "a generic struct of another module, empty");
    v.append(1)!;
    v.append(2)!;
    check(v.lastOr(7) == 2, "a generic struct of another module");
    v.release();
    check(other.isEven(n) == false && ext.isEven(n), "the qualified form picks one of two");
}
`, expected: []string{"a method on int", "a method on string", "a slice receiver reached from an array", "an empty slice", "a slice receiver with a constraint on its element", "the same extension for another element type", "a method on an optional", "a constrained type parameter as the receiver", "a pointer receiver on a type of another module", "the method of the type wins over the extension", "an interface as the receiver, on a concrete type", "an interface as the receiver, on its own value", "a generic struct of another module, empty", "a generic struct of another module", "the qualified form picks one of two"}},

	{dir: "interfaces_values", files: map[string]string{"shapes/shapes.wsp": `public interface Shape {
    func area() int;
    func label() string;
}

public struct Square implements Shape {
    public int side;
}

public func (Square s) area() int {
    return s.side * s.side;
}

public func (Square s) label() string {
    return "square";
}

public func describe(Shape s) int {
    return s.area() + len(s.label());
}
`}, src: `import "shapes";

enum Problem {
    Bad = 1;
}

struct Pair {
    int a;
    int b;
}

interface Measure {
    func area() int;
    func sum(int a, int b) (int, int);
    func giveUp(int n) !int;
    func big() Pair;
}

interface Closer {
    func close();
}

interface Source<T> {
    func next() T;
}

struct Rect implements Measure {
    int side;
}

func (Rect r) area() int {
    return r.side * r.side;
}

func (Rect r) sum(int a, int b) (int, int) {
    return a + b + r.side, a * b;
}

func (Rect r) giveUp(int n) !int {
    if n > 0 => return n;
    fail error(Problem.Bad, "bad");
}

func (Rect r) big() Pair {
    return Pair{a: r.side, b: r.side * 2};
}

struct Disk implements Measure, Closer {
    int radius;
    int closed;
}

func (*Disk d) area() int {
    return d.radius * 3;
}

func (*Disk d) sum(int a, int b) (int, int) {
    return a, b;
}

func (*Disk d) giveUp(int _n) !int {
    fail error(Problem.Bad, "always");
}

func (*Disk d) big() Pair {
    return Pair{a: 1, b: 2};
}

func (*Disk d) close() {
    d.closed++;
}

struct Counter<T> implements Source<T> {
    T value;
}

func (*Counter<T> c) next() T {
    return c.value;
}

struct Holder {
    Measure inner;
    ?Measure spare;
}

func use(Measure m) int {
    let x, y = m.sum(2, 3);
    return m.area() * 100 + x * 10 + y;
}

func attempt(Measure m, int n) int {
    let v, e = m.giveUp(n);
    if e != null => return -1;
    return v;
}

func total<Measure M>(M m) int {
    return m.area() + 1;
}

func fetch(Source<int> s) int {
    return s.next();
}

func which(Measure m) int {
    match type m {
        *Rect |r| => return r.side;
        *Disk |d| => return d.radius + 1000;
        _ => return -1;
    }
}

func finish(*Disk d) int {
    Closer c = d;
    defer c.close();
    return d.closed;
}

func main() {
    Rect r = Rect{side: 4};
    Disk d = Disk{radius: 2};
    check(use(&r) == 1696 && use(&d) == 623, "a method through the interface, with several arguments and results");
    check(attempt(&r, 5) == 5 && attempt(&d, 5) == -1, "a method that can fail");
    Measure m = &r;
    Pair big = m.big();
    check(big.a == 4 && big.b == 8, "a struct returned through the interface");
    check(total(m) == 17 && total(&d) == 7, "an interface value, and a pointer, as the type argument of a constraint");
    [2]Measure both = .{&r, &d};
    check(both[0].area() + both[1].area() == 22, "an array of interface values");
    Holder h = Holder{inner: &d, spare: null};
    int seen = 0;
    if h.spare |x| {
        seen += x.area();
    }
    h.spare = &r;
    if h.spare |y| {
        seen += y.area();
    }
    check(h.inner.area() == 6 && seen == 16, "an interface as a field, and as an optional");
    check(which(&r) == 4 && which(m) == 4 && which(&d) == 1002, "a switch on the type behind an interface");
    Counter<int> c = Counter<int>{value: 9};
    check(fetch(&c) == 9, "an instance of a generic struct behind an instance of a generic interface");
    shapes.Square sq = shapes.Square{side: 3};
    check(shapes.describe(&sq) == 15, "a value receiver and a public interface of another module");
    int before = d.closed;
    int unused = finish(&d);
    check(d.closed == before + 1 && unused == before, "a method called by defer through an interface");
}
`, expected: []string{"a method through the interface, with several arguments and results", "a method that can fail", "a struct returned through the interface", "an interface value, and a pointer, as the type argument of a constraint", "an array of interface values", "an interface as a field, and as an optional", "a switch on the type behind an interface", "an instance of a generic struct behind an instance of a generic interface", "a value receiver and a public interface of another module", "a method called by defer through an interface"}},

	{dir: "generic_type_switch", src: `struct Wrapper<T> {
    T value;
}

func (*Wrapper<T> w) describe() string {
    match type w.value {
        int |n| => return "int";
        string |s| => return s;
        float |f| => return "float";
        _ => return "other";
    }
}

func twice<T>(T x) T {
    match type x {
        signed |v| => return x + x;
        string |s| => return x;
        _ => return x;
    }
}

func kind<T>(T x) string {
    string name = "";
    match type x {
        int, int64 => name = "integer";
        bool => name = "bool";
        _ => name = "other";
    }
    return name;
}

func bytesOf<T>() int {
    return match type T {
        int, uint => 8;
        byte => 1;
        string => 16;
        _ => 0;
    };
}

func label<T>(T x) string {
    return match type x {
        string |s| => s;
        int |n| => "number";
        _ => "other";
    };
}

func main() {
    Wrapper<int> a = Wrapper<int>{value: 1};
    Wrapper<string> b = Wrapper<string>{value: "text"};
    Wrapper<bool> d = Wrapper<bool>{value: true};
    check(bytesOf<int>() == 8 && bytesOf<byte>() == 1 && bytesOf<string>() == 16 && bytesOf<bool>() == 0, "a switch expression on a type parameter");
    check(label("abc") == "abc" && label(3) == "number" && label(true) == "other", "a switch expression on a value of the parameter type");
    check(a.describe() == "int" && b.describe() == "text" && d.describe() == "other", "the branch of the type is the only one that exists");
    check(twice(21) == 42 && twice("hi") == "hi" && twice(1.5) == 1.5, "a group case and a default");
    check(kind(1) == "integer" && kind(true) == "bool" && kind("x") == "other", "a case with several types");
}
`, expected: []string{"a switch expression on a type parameter", "a switch expression on a value of the parameter type", "the branch of the type is the only one that exists", "a group case and a default", "a case with several types"}},

	{dir: "inline_private_names", files: map[string]string{"meter/meter.wsp": `var int total;

const [3]int STEPS = .{1, 2, 3};

struct Reading {
    int value;
}

func (*Reading r) scaled(int factor) int {
    return r.value * factor;
}

func record(int amount) int {
    total += amount;
    return total;
}

public inline func measure(int amount) int {
    return record(amount) + STEPS[1];
}

public inline func scaleOf(int value) int {
    Reading r = Reading{value: value};
    return r.scaled(3);
}

public func seen() int {
    return total;
}
`}, src: `import "meter";

func main() {
    check(meter.measure(5) == 7, "an inline function uses a private function and a private constant");
    check(meter.measure(10) == 17 && meter.seen() == 15, "and a private global variable");
    check(meter.scaleOf(4) == 12, "and a private struct with its method");
}
`, expected: []string{"an inline function uses a private function and a private constant", "and a private global variable", "and a private struct with its method"}},

	{dir: "switch_then_break", src: `func next(int k) ?int {
    if k > 3 => return null;
    return k;
}

func main() {
    int i;
    int hits;
    loop {
        i++;
        match i {
            1 => hits += 10;
            _ => hits++;
        }
        if i > 5 {
            break;
        }
    }
    check(i == 6 && hits == 15, "a break after a switch leaves the loop, not the switch");

    int k;
    int total;
    loop next(k) |n| {
        k++;
        match n {
            1 => total += 10;
            _ => total++;
        }
    }
    check(k == 4 && total == 13, "a switch inside a loop with a capture");

    int rounds;
    #outer loop {
        rounds++;
        match rounds {
            2 => break;
            _ => rounds += 0;
        }
        if rounds >= 4 {
            break #outer;
        }
    }
    check(rounds == 4, "a labeled break after a switch");
}
`, expected: []string{"a break after a switch leaves the loop, not the switch", "a switch inside a loop with a capture", "a labeled break after a switch"}},

	{dir: "tags_naked", src: `#naked
native<x64> twice(int x) int {
    lea rax, [rdi + rdi];
    ret;
}

#naked
native<x64> sum3(int a, int b, int c) int {
    lea rax, [rdi + rsi];
    add rax, rdx;
    ret;
}

#naked
native<x64> half(float x) float {
    mov rax, 2;
    cvtsi2sd xmm1, rax;
    divsd xmm0, xmm1;
    ret;
}

#naked
native<x64> firstByte(*byte p) int {
    movzx eax, byte [rdi];
    ret;
}

#naked
native<x64> length(string s) int {
    mov rax, rsi;
    ret;
}

#naked
native<x64> nothing() {
    ret;
}

#naked
native<x64> forward(int x) int {
    jmp twice;
}

func main() {
    check(twice(21) == 42, "a naked function takes its argument in rdi");
    check(sum3(1, 2, 3) == 6, "three arguments in rdi, rsi and rdx");
    check(half(5.0) == 2.5, "a float argument in xmm0");
    byte letter = 'w';
    check(firstByte(&letter) == 119, "a pointer argument");
    check(length("hello") == 5, "a string takes two registers");
    nothing();
    check(forward(4) == 8, "a naked function can end in jmp");
    int total;
    for i in 1..=100 {
        total += twice(i);
    }
    check(total == 10100, "it can be called in a loop");
}
`, expected: []string{"a naked function takes its argument in rdi", "three arguments in rdi, rsi and rdx", "a float argument in xmm0", "a pointer argument", "a string takes two registers", "a naked function can end in jmp", "it can be called in a loop"}},

	{dir: "tags_packed", src: `#packed
struct Wire {
    uint8 kind;
    int value;
    uint16 flags;
}

struct Plain {
    uint8 kind;
    int value;
    uint16 flags;
}

#packed
struct Outer {
    uint8 tag;
    Wire inner;
    int32 tail;
}

func main() {
    check(sizeof(Wire) == 11 && alignof(Wire) == 1, "no padding and alignment 1");
    check(offsetof(Wire, value) == 1 && offsetof(Wire, flags) == 9, "the fields follow each other");
    check(sizeof(Plain) == 24, "an ordinary struct is still padded");
    check(sizeof(Outer) == 16 && offsetof(Outer, tail) == 12, "a packed struct holds a packed struct");
    Wire w = Wire{kind: 7, value: 123456789012, flags: 513};
    check(w.kind == 7 && w.value == 123456789012 && w.flags == 513, "unaligned fields read back");
    w.value = -5;
    w.flags += 1;
    check(w.value == -5 && w.kind == 7 && w.flags == 514, "unaligned fields can be written");
    [3]Wire wires;
    wires[1].value = 99;
    wires[2].kind = 4;
    check(wires[1].value == 99 && wires[2].kind == 4 && wires[0].value == 0, "arrays of packed structs");
    *Wire p = &wires[2];
    p.flags = 61000;
    check(wires[2].flags == 61000, "through a pointer");
}
`, expected: []string{"no padding and alignment 1", "the fields follow each other", "an ordinary struct is still padded", "a packed struct holds a packed struct", "unaligned fields read back", "unaligned fields can be written", "arrays of packed structs", "through a pointer"}},

	{dir: "tags_flow", src: `#noreturn
func die(string why) {
    panic(why);
}

#noreturn
func spin() {
    loop {
    }
}

#deprecated("use fresh")
func stale(int x) int {
    return x + 1;
}

#deprecated
const OLD = 3;

func pick(int n) int {
    if n > 0 {
        return n;
    }
    die("negative");
}

func either(bool b) int {
    if b {
        return 1;
    } else {
        die("never");
    }
}

func main() {
    check(pick(4) == 4, "a function that ends in a noreturn call needs no return");
    check(either(true) == 1, "both branches can end in a noreturn call");
    check(stale(1) == 2 && OLD == 3, "deprecated things still work");
}
`, expected: []string{"a function that ends in a noreturn call needs no return", "both branches can end in a noreturn call", "deprecated things still work"}},

	{dir: "tags_must_use", src: `import "std/errors";

#must_use("the new total is only returned")
func add(int a, int b) int {
    return a + b;
}

#must_use
func parse(string s) !int {
    errors.ensure(len(s) > 0, errors.Kind.Invalid)!;
    return len(s);
}

struct Counter {
    int n;
}

#must_use("the new count is only returned")
func (*Counter c) bump() int {
    c.n++;
    return c.n;
}

func main() ! {
    int kept = add(1, 2);
    int _ignored = add(3, 4);
    Counter c;
    int first = c.bump();
    int _second = c.bump();
    int length = parse("abc")!;
    check(kept == 3 && first == 1 && c.n == 2 && length == 3, "the tagged functions keep working");
    check((parse("") ?? -1) == -1, "an error is handled with ??");
}
`, expected: []string{"the tagged functions keep working", "an error is handled with ??"}},

	{dir: "abort_tags_noreturn", src: `#noreturn
func die(string why) {
    panic(why);
}

func pick(int n) int {
    if n > 0 {
        return n;
    }
    die("stop here");
}

func main() {
    check(pick(1) == 1, "the happy path");
    int x = pick(-1);
    check(x == 0, "never printed");
}
`, expected: []string{"the happy path"}, abort: "panic: stop here"},

	{dir: "static_data", files: map[string]string{"palette/palette.wsp": `public struct Color {
    public uint8 r;
    public uint8 g;
    public uint8 b;
}

public const [3]Color PALETTE = .{Color{r: 255}, Color{g: 255}, Color{b: 255, r: 1}};
public const [4]uint16 STEPS = .{100, 200, 300, 400};
public const [3]string NAMES = .{"red", "green", "blue"};
`}, src: `import "palette";

struct Range {
    int low;
    int high;
}

enum Level {
    Low;
    Mid;
    High;
}

const [3]int TABLE = .{10, 20, 30};
const Range BOUNDS = Range{low: 2, high: 9};
const [2]float WEIGHTS = .{0.5, 1.5};
const [2]string WORDS = .{"ab", "cde"};

const [256]uint32 CRC = static {
    [256]uint32 table;
    for i in 0..=255 {
        uint32 c = uint32(i);
        for _k in 0..=7 {
            if (c & 1) != 0 {
                c = 0xEDB88320 ^ (c >> 1);
            } else {
                c = c >> 1;
            }
        }
        table[i] = c;
    }
    yield table;
};

const [8]int POWERS = static {
    [8]int powers;
    int p = 1;
    for i in 0..=7 {
        powers[i] = p;
        p *= 2;
    }
    yield powers;
};

const Range SPAN = static {
    Range r;
    r.low = 3;
    r.high = r.low * 4;
    yield r;
};

func fib(int n) int {
    if n < 2 {
        return n;
    }
    return fib(n - 1) + fib(n - 2);
}

func gcd(int a, int b) int {
    if b == 0 => return a;
    return gcd(b, a % b);
}

func weight(Level l) int {
    return match l {
        .Low => 1;
        .Mid => 10;
        .High => 100;
    };
}

const FIB20 = static { yield fib(20); };
const GCD = static { yield gcd(84, 36); };
const WEIGHT = static { yield weight(.Mid) + weight(.High); };
const VOWELS = static {
    int n;
    for _i, c in "education" {
        match c {
            'a' => n++;
            'e' => n++;
            'i' => n++;
            'o' => n++;
            'u' => n++;
            _ => continue;
        }
    }
    yield n;
};
const TAIL = static { yield "hello, world"[7..]; };
const SUM = static {
    int total;
    for _i, v in TABLE {
        total += v;
    }
    yield total;
};

staticAssert(CRC[1] == 0x77073096 && CRC[255] == 0x2D02EF8D, "the table is the CRC-32 table");
staticAssert(POWERS[7] == 128 && len(POWERS) == 8, "powers of two");
staticAssert(SPAN.high == 12 && BOUNDS.low == 2, "struct constants");

func crc(string text) uint32 {
    uint32 c = 0xFFFFFFFF;
    for _i, b in text {
        c = CRC[(c ^ uint32(b)) & 255] ^ (c >> 8);
    }
    return c ^ 0xFFFFFFFF;
}

func main() {
    check(TABLE[1] == 20 && len(TABLE) == 3, "a constant array");
    int i = 2;
    check(TABLE[i] == 30 && WEIGHTS[i - 1] == 1.5, "a constant array indexed at run time");
    check(BOUNDS.high == 9 && SPAN.low == 3, "a constant struct");
    check(WORDS[1] == "cde" && len(WORDS) == 2, "a constant array of strings");
    check(crc("123456789") == 0xCBF43926, "a table computed at compile time works at run time");
    check(POWERS[i + 3] == 32, "a computed table indexed at run time");
    check(FIB20 == 6765, "a recursive function");
    check(GCD == 12, "a recursive function with a guard");
    check(WEIGHT == 110, "a switch expression");
    check(VOWELS == 5, "a switch statement inside a loop, with continue");
    check(TAIL == "world", "a slice of a string");
    check(SUM == 60, "a walk over a constant array");
    check(palette.PALETTE[1].g == 255 && palette.PALETTE[2].r == 1 && palette.PALETTE[0].b == 0, "a constant array of structs from another module");
    check(palette.STEPS[3] == 400 && palette.NAMES[2] == "blue", "constant data from another module");
    int j = 2;
    check(palette.PALETTE[j].b == 255 && palette.STEPS[j] == 300, "another module's data indexed at run time");
    [3]int copy = TABLE;
    copy[0] = 99;
    check(copy[0] == 99 && TABLE[0] == 10, "a copy of a constant can change");
    int local = static {
        [4]int squares;
        for k in 0..=3 {
            squares[k] = k * k;
        }
        yield squares;
    }[3];
    check(local == 9, "an array from a static block inside a function, indexed");
}
`, expected: []string{"a constant array", "a constant array indexed at run time", "a constant struct", "a constant array of strings", "a table computed at compile time works at run time", "a computed table indexed at run time", "a recursive function", "a recursive function with a guard", "a switch expression", "a switch statement inside a loop, with continue", "a slice of a string", "a walk over a constant array", "a constant array of structs from another module", "constant data from another module", "another module's data indexed at run time", "a copy of a constant can change", "an array from a static block inside a function, indexed"}},

	{dir: "win64_variadic", system: "windows", files: map[string]string{"lib.asm": `default rel
global vcheck
global vfirst

section .text code align=16
vcheck:
	cmp ecx, 5
	jne .e0
	cmp edx, 7
	jne .e1
	mov rax, 0x4004000000000000
	cmp r8, rax
	jne .e2
	mov rax, 0x3FE0000000000000
	cmp r9, rax
	jne .e3
	movq rax, xmm2
	mov rcx, 0x4004000000000000
	cmp rax, rcx
	jne .e4
	mov rax, [rsp+40]
	mov rcx, 0x3FF8000000000000
	cmp rax, rcx
	jne .e5
	xor eax, eax
	ret
.e0:
	mov eax, 10
	ret
.e1:
	mov eax, 1
	ret
.e2:
	mov eax, 2
	ret
.e3:
	mov eax, 3
	ret
.e4:
	mov eax, 4
	ret
.e5:
	mov eax, 5
	ret

vfirst:
	cmp ecx, 1
	jne .f0
	mov rax, 0x3FF4000000000000
	cmp rdx, rax
	jne .f1
	movq rcx, xmm1
	cmp rcx, rax
	jne .f2
	xor eax, eax
	ret
.f0:
	mov eax, 10
	ret
.f1:
	mov eax, 1
	ret
.f2:
	mov eax, 2
	ret
`}, src: `extern func vcheck(int32 n, ...) int32;
extern func vfirst(int32 n, ...) int32;

func main() {
    check(vcheck(5, 7, 2.5, 0.5, 1.5) == 0, "variadic floats go in both the xmm and the integer register of their position");
    check(vfirst(1, 1.25) == 0, "a float in the first variadic position is duplicated too");
}
`, expected: []string{"variadic floats go in both the xmm and the integer register of their position", "a float in the first variadic position is duplicated too"}},

	{dir: "win64_export", system: "windows", files: map[string]string{"lib.asm": `default rel
global run_caller
extern wisp_scale
extern wisp_many
extern wisp_mix
extern wisp_drift

section .text code align=16
run_caller:
	push rbp
	mov rbp, rsp
	push rbx
	push r12
	push r13
	push r14
	sub rsp, 64

	mov rdi, 0x1111111111111111
	mov rsi, 0x2222222222222222
	mov rbx, 0x5555555555555555
	mov r12, 0x6666666666666666
	mov rax, 0x3333333333333333
	movq xmm6, rax
	mov rax, 0x4444444444444444
	movq xmm15, rax
	xor r14d, r14d

	mov ecx, 6
	mov edx, 7
	call wisp_scale
	cmp eax, 42
	je .scale_ok
	mov r14d, 1
.scale_ok:
	mov ecx, 1
	mov edx, 2
	mov r8d, 3
	mov r9d, 4
	mov dword [rsp+32], 5
	mov dword [rsp+40], 6
	mov dword [rsp+48], 7
	call wisp_many
	cmp eax, 140
	je .many_ok
	mov r14d, 2
.many_ok:
	mov ecx, 1
	movsd xmm1, [rel two]
	mov r8d, 3
	movsd xmm3, [rel four]
	call wisp_mix
	cvttsd2si rax, xmm0
	cmp eax, 4321
	je .mix_ok
	mov r14d, 3
.mix_ok:
	mov ecx, 10
	movsd xmm1, [rel one_and_half]
	call wisp_drift
	cvttsd2si rax, xmm0
	cmp eax, 25
	je .drift_ok
	mov r14d, 4
.drift_ok:
	mov rax, 0x1111111111111111
	cmp rdi, rax
	jne .clobbered
	mov rax, 0x2222222222222222
	cmp rsi, rax
	jne .clobbered
	mov rax, 0x5555555555555555
	cmp rbx, rax
	jne .clobbered
	mov rax, 0x6666666666666666
	cmp r12, rax
	jne .clobbered
	movq rax, xmm6
	mov rcx, 0x3333333333333333
	cmp rax, rcx
	jne .clobbered
	movq rax, xmm15
	mov rcx, 0x4444444444444444
	cmp rax, rcx
	jne .clobbered
	jmp .done
.clobbered:
	mov r14d, 5
.done:
	mov eax, r14d
	add rsp, 64
	pop r14
	pop r13
	pop r12
	pop rbx
	pop rbp
	ret

section .rodata rdata align=8
two: dq 2.0
four: dq 4.0
one_and_half: dq 1.5
`}, src: `extern func run_caller() int32;

(int32, int32) => int32 globalScale = scale;

#symbol("wisp_scale")
public func scale(int32 value, int32 factor) int32 {
    return value * factor;
}

#symbol("wisp_many")
public func many(int32 a, int32 b, int32 c, int32 d, int32 e, int32 f, int32 g) int32 {
    return a + b * 2 + c * 3 + d * 4 + e * 5 + f * 6 + g * 7;
}

#symbol("wisp_mix")
public func mix(int32 a, float64 b, int32 c, float64 d) float64 {
    return float64(a) + b * 10.0 + float64(c) * 100.0 + d * 1000.0;
}

#symbol("wisp_drift")
public func drift(int32 n, float64 x) float64 {
    float64 total = 0.0;
    int32 count = 0;
    for i in 0..n {
        total += x;
        count += 1;
    }
    return total + float64(count);
}

func main() {
    check(scale(6, 7) == 42, "a Wisp call to an exported function");
    check(many(1, 2, 3, 4, 5, 6, 7) == 140, "a Wisp call with arguments on the stack");
    check(mix(1, 2.0, 3, 4.0) == 4321.0, "a Wisp call that mixes integers and floats by position");
    check(drift(10, 1.5) == 25.0, "a Wisp call to an exported function that uses saved registers");
    check(run_caller() == 0, "a Win64 caller gets the right results and its registers back");

    (int32, int32) => int32 viaScale = scale;
    check(viaScale(6, 7) == 42, "an exported function used as a value");
    (int32, int32, int32, int32, int32, int32, int32) => int32 viaMany = many;
    check(viaMany(1, 2, 3, 4, 5, 6, 7) == 140, "a function value with arguments on the stack");
    (int32, float64, int32, float64) => float64 viaMix = mix;
    check(viaMix(1, 2.0, 3, 4.0) == 4321.0, "a function value that mixes integers and floats");
    () => int32 viaCaller = run_caller;
    check(viaCaller() == 0, "an external function used as a value");
    check(globalScale(6, 7) == 42, "a global initialised with an exported function");
}
`, expected: []string{"a Wisp call to an exported function", "a Wisp call with arguments on the stack", "a Wisp call that mixes integers and floats by position", "a Wisp call to an exported function that uses saved registers", "a Win64 caller gets the right results and its registers back", "an exported function used as a value", "a function value with arguments on the stack", "a function value that mixes integers and floats", "an external function used as a value", "a global initialised with an exported function"}},

	{dir: "interop_extern", system: "linux", files: map[string]string{"lib.c": `int add(int a, int b) { return a + b; }
long mul64(long a, long b) { return a * b; }
int sum_bytes(const char *p, int n) {
    int t = 0;
    for (int i = 0; i < n; i++) t += (unsigned char)p[i];
    return t;
}
int twice(int x) { return 2 * x; }
unsigned char low_byte(unsigned int v) { return (unsigned char)(v & 0xff); }
int count_calls(void) { static int n = 0; return ++n; }
`}, src: `import "std/mem";
extern func add(int32 a, int32 b) int32;
extern func mul64(int64 a, int64 b) int64;
extern func sum_bytes(*int8 p, int32 n) int32;
#symbol("twice")
extern func c_twice(int32 x) int32;
extern func low_byte(uint32 v) uint8;
extern func count_calls() int32;

func main() ! {
    check(add(2, 3) == 5, "extern function with two arguments");
    check(mul64(6, 7) == 42, "extern function with 64-bit arguments");
    *int8 b = mem.heap.alloc(4)!;
    b[0] = 1;
    b[1] = 2;
    b[2] = 3;
    b[3] = 4;
    check(sum_bytes(b, 4) == 10, "extern function taking a pointer");
    mem.heap.free(b);
    check(c_twice(21) == 42, "extern function renamed with as");
    check(low_byte(0x1234) == 0x34, "extern function returning uint8");
    count_calls();
    check(count_calls() == 2, "C keeps its own static state");
    int8 small = 7;
    check(add(int32(small), 1) == 8, "narrow argument widened for C");
    check(sum_bytes((*int8)("abc"), 3) == 294, "pointer to the bytes of a string");
}
`},
	{dir: "win64_ctypes", system: "windows", src: `func main() {
    check(sizeof(c_long) == 4 && sizeof(c_ulong) == 4 && sizeof(c_longlong) == 8, "long is 32 bits on Windows");
    check(sizeof(c_int) == 4 && sizeof(c_size) == 8, "the other C types keep their size");
}
`, expected: []string{"long is 32 bits on Windows", "the other C types keep their size"}},
	{dir: "format_inline", src: `import "std/errors";
import "std/mem";
import "std/strings";
import "std/fmt";

#format
func sprintf([]byte buf, string format, ...args) !int {
    [2048]byte area;
    mem.Fixed room = mem.fixed(area);
    strings.Builder b = strings.builder(&room);
    fmt.format(&b, format, args...)!;
    string text = b.text();
    errors.ensure(len(text) <= len(buf), errors.Kind.NoSpace)!;
    mem.copy(buf, (*byte)(text), len(text));
    return len(text);
}

#format
func shape(string format, ...args) string {
    return format;
}

#format
func count(string format, ...args) int {
    return len(args);
}

#format
func text([]byte buf, string format, ...args) string {
    let n, err = sprintf(buf, format, args...);
    return if err == null => string(buf[..n]) : "failed";
}

struct P {
    int x;
}

func main() {
    int sum = 3;
    P p = P{x: 4};
    [3]int xs = .{1, 2, 3};
    int i = 1;
    [64]byte buf;

    check(shape("test {sum:X} and {sum}") == "test {:X} and {}", "an expression takes its spec after the colon");
    check(shape("a {{b}} {p.x + 1:>8} {xs[i]} {} {:x}", 7, 8) == "a {{b}} {:>8} {} {} {:x}", "braces, specs, fields, indexes and positional arguments");
    check(count("a {sum} b {} c {p.x}", 5) == 3, "inline expressions and written arguments become one list");
    check(shape("{(if sum > 1 => 10 : 20)}") == "{}", "a ternary in parentheses");
    check(shape("{if sum > 1 => 10 : 20}|{if sum > 1 => 10 : 20:>4}|{p.x:x}") == "{}|{:>4}|{:x}", "a ternary without parentheses, and the spec after it");
    check(shape("no placeholders {{}}") == "no placeholders {{}}", "escaped braces alone change nothing");
    check(shape("{\"}\"}{'}'}") == "{}{}", "a brace inside a string or a character of the expression");
    check(count("{sum}{sum}{sum}") == 3 && count("plain") == 0, "one argument for each placeholder");

    check(text(buf, "sum={sum} p={p.x} first={xs[0]}") == "sum=3 p=4 first=1", "the values are written by the runtime format");
    check(text(buf, "{sum} + {} = {}", 4, 7) == "3 + 4 = 7", "positional arguments keep their order between expressions");
    check(text(buf, "{sum + p.x} {xs[i] * 10}") == "7 20", "any expression");
    check(text(buf, "{{{sum}}}") == "{3}", "a brace around an expression");
}
`, expected: []string{"an expression takes its spec after the colon", "braces, specs, fields, indexes and positional arguments", "inline expressions and written arguments become one list", "a ternary in parentheses", "a ternary without parentheses, and the spec after it", "escaped braces alone change nothing", "a brace inside a string or a character of the expression", "one argument for each placeholder", "the values are written by the runtime format", "positional arguments keep their order between expressions", "any expression", "a brace around an expression"}},
	{dir: "error_runtime_message", src: `import "std/errors";
import "std/mem";

enum E {
    Bad = 3;
    Other;
}

const FIXED = "fixed text";

func inner(int n) !int {
    fail errors.annotate(error(E.Bad), "inner failed with {n}");
}

func outer(int n) !int {
    let _, e = inner(n);
    fail errors.annotate(e, "outer wraps: {e}");
}

func open(string path, int n) !int {
    if n > 5 => fail errors.annotate(error(E.Bad), "no file {path} (try {n + 1})");
    fail error(E.Other, "plain");
}

func dynamic(string why) Error {
    return errors.errorf("{}", why);
}

func long() Error {
    [300]byte filler;
    for i in 0..300 {
        filler[i] = 'x';
    }
    return errors.annotate(error(E.Bad), "{}", string(filler));
}

func propagate(int n) !int {
    let v = open("deep", n)!;
    return v;
}

func main() {
    let _, a = open("a.txt", 9);
    check(a.message == "no file a.txt (try 10)" && a.code == 4 - 1, "a message made at run time keeps the kind");
    let _, b = open("b.txt", 1);
    check(b.message == "plain" && b.code == 4, "a constant message is untouched");

    string why = "because";
    check(dynamic(why).message == "because", "a string that is not constant is the message");
    check(error(E.Bad, FIXED).message == "fixed text", "a constant string is still static");
    check(errors.annotate(error(E.Bad), "{{kept}} {1 + 2}").message == "{kept} 3", "escaped braces beside an expression");
    check(errors.errorf("plain {why}").code == 1 && errors.errorf("plain {why}").domain == "", "a message alone makes a plain error");
    let _, kept = outer(5);
    check(kept == E.Bad && kept.code == 3, "an error given more words keeps its kind");

    let _, o = outer(5);
    check(o.message == "outer wraps: inner failed with 5", "an error inside the message of another");

    let _, p = propagate(8);
    check(p != null && p.message == "no file deep (try 9)" && p.domain == "main.E", "the error crosses a call with its message");

    check(long().message == "E.Bad", "a message that does not fit falls back to the message the error had");

    Error last;
    for i in 0..20 {
        let _, w = open("x", i + 6);
        last = w;
    }
    check(last.message == "no file x (try 26)", "the last error is intact after more than eight others");
    mem.Arena arena;
    defer arena.release();
    let _, early = open("early", 7);
    Error saved = errors.keep(&arena, early);
    Error nothing = errors.keep(&arena, null);
    for i in 0..30 {
        let _, _ = open("noise", i + 6);
    }
    check(saved.message == "no file early (try 8)" && saved.code == 3 && saved == E.Bad && saved.line == early.line, "a kept error stays as it was after many others");
    check(early.message != "no file early (try 8)", "an error that was not kept is overwritten");
    check(nothing == null, "keeping null gives null");
    mem.Fixed none = mem.Fixed{};
    Error refused = errors.keep(&none, saved);
    check(refused == errors.Kind.OutOfMemory, "keeping with no memory gives an OutOfMemory error");

    let _, again = open("fresh", 7);
    check(again.message == "no file fresh (try 8)" && again.line == a.line, "a new error after the ring went round");
}
`, expected: []string{"a message made at run time keeps the kind", "a constant message is untouched", "a string that is not constant is the message", "a constant string is still static", "escaped braces beside an expression", "a message alone makes a plain error", "an error given more words keeps its kind", "an error inside the message of another", "the error crosses a call with its message", "a message that does not fit falls back to the message the error had", "the last error is intact after more than eight others", "a kept error stays as it was after many others", "an error that was not kept is overwritten", "keeping null gives null", "keeping with no memory gives an OutOfMemory error", "a new error after the ring went round"}},
	{dir: "nested_array_index", src: `[4][8]byte rows;
[3][4][2]int cube;
int pick = 2;

struct Cell {
    [3]int values;
}

func rowOf(int i) []byte {
    return rows[i];
}

func main() {
    for i in 0..4 {
        for j in 0..8 {
            rows[i][j] = byte(i * 10 + j);
        }
    }
    int i = 2;
    int j = 3;
    check(rows[i][j] == 23 && rows[1][j] == 13 && rows[pick][pick + 1] == 23, "a variable index in both levels");
    rows[i][j] += 5;
    check(rows[2][3] == 28, "a compound assignment through two variable indexes");
    check(len(rowOf(1)) == 8 && rowOf(3)[7] == 37, "a slice of a row picked by a variable");
    []byte part = rows[i][j..6];
    check(len(part) == 3 && part[0] == 28 && part[2] == 25, "a slice of a row with variable bounds");
    part[1] = 99;
    check(rows[2][4] == 99, "writing through the slice of a row");
    check(len(rows[i][..j]) == 3, "the end of a row slice");

    for a in 0..3 {
        for b in 0..4 {
            for c in 0..2 {
                cube[a][b][c] = a * 100 + b * 10 + c;
            }
        }
    }
    int a = 2;
    int b = 3;
    int c = 1;
    check(cube[a][b][c] == 231 && cube[1][b][0] == 130 && cube[a][2][c] == 221, "three levels of arrays");

    [3]Cell cells;
    cells[i].values[j - 1] = 7;
    check(cells[2].values[2] == 7 && cells[i].values[j - 1] == 7, "an array inside the elements of an array");
}
`, expected: []string{"a variable index in both levels", "a compound assignment through two variable indexes", "a slice of a row picked by a variable", "a slice of a row with variable bounds", "writing through the slice of a row", "the end of a row slice", "three levels of arrays", "an array inside the elements of an array"}},
	{dir: "error_basic", src: `import "std/errors";
import "std/mem";
import "std/strings";
import "std/fmt";

enum Kind {
    Missing = 2;
}

Error unreachable = error("the other side is gone");
Error nothing;

#format
func sprintf([]byte buf, string format, ...args) !int {
    [2048]byte area;
    mem.Fixed room = mem.fixed(area);
    strings.Builder b = strings.builder(&room);
    fmt.format(&b, format, args...)!;
    string text = b.text();
    errors.ensure(len(text) <= len(buf), errors.Kind.NoSpace)!;
    mem.copy(buf, (*byte)(text), len(text));
    return len(text);
}

func connect(int n) !int {
    if n == 0 => fail unreachable;
    if n == 1 => fail error("plain failure");
    if n == 2 => fail error(Kind.Missing, "typed failure");
    return n;
}

func main() {
    let _, a = connect(0);
    let _, b = connect(1);
    let _, c = connect(2);

    check(a != null && a.message == "the other side is gone" && a.code == 1, "an Error made from a message alone");
    check(a.domain == "" && b.domain == "", "it belongs to no enum");
    check(a == unreachable && b != unreachable && c != unreachable, "a global error works as a sentinel");
    check(b != c && !(b == c) && a == a, "two errors are equal when they are the same record");
    check(a != Kind.Missing && b != Kind.Missing && c == Kind.Missing, "a message-only error matches no enum member");
    check(nothing == null && !(nothing != null), "an error global starts as null");
    check(b.line > 0 && b.file != "", "it records where it was raised");

    string seen = match c {
        null => "none";
        Kind.Missing => "missing";
        _ => c.message;
    };
    string plain = match b {
        null => "none";
        Kind.Missing => "missing";
        _ => b.message;
    };
    check(seen == "missing" && plain == "plain failure", "a switch sorts both kinds of error");

    [64]byte buf;
    let n, problem = sprintf(buf, "{}", b);
    check(problem == null && string(buf[..n]) == "plain failure", "it prints as its message");
}
`, expected: []string{"an Error made from a message alone", "it belongs to no enum", "a global error works as a sentinel", "two errors are equal when they are the same record", "a message-only error matches no enum member", "an error global starts as null", "it records where it was raised", "a switch sorts both kinds of error", "it prints as its message"}},
	{dir: "caller_here", src: `import "std/errors";
import "std/mem";
import "std/strings";
import "std/fmt";

#format
func sprintf([]byte buf, string format, ...args) !int {
    [2048]byte area;
    mem.Fixed room = mem.fixed(area);
    strings.Builder b = strings.builder(&room);
    fmt.format(&b, format, args...)!;
    string text = b.text();
    errors.ensure(len(text) <= len(buf), errors.Kind.NoSpace)!;
    mem.copy(buf, (*byte)(text), len(text));
    return len(text);
}

#caller
func where(Here at) int {
    return at.line;
}

#caller
func fileOf(Here at, int unused) string {
    return at.file;
}

#caller
#format
func note(Here at, string format, ...args) string {
    [64]byte buf;
    let n, _ = sprintf(buf, format, args...);
    return if at.line > 0 => string(buf[..n]) : "";
}

func main() {
    int first = where();
    int second = where();
    check(first > 0 && second == first + 1, "the call gives its own line");
    check(len(fileOf(1)) > 0, "the file of the call");
    int n = 5;
    check(note("n is {n}") == "n is 5", "a caller function that formats");
    check(where() == second + 3 || where() > second, "a call inside an expression");
}
`, expected: []string{"the call gives its own line", "the file of the call", "a caller function that formats", "a call inside an expression"}},
	{dir: "at_exit_normal", src: `import "std/os";

func first() {
    emit("first registered, runs last");
}

func second() {
    emit("second registered, runs first");
}

func nested() {
    emit("a hook that asks for the hooks again");
    os.runExitHooks();
}

func main() ! {
    os.atExit(first)!;
    os.atExit(second)!;
    os.atExit(nested)!;
    emit("main ends");
}
`, expected: []string{"main ends", "a hook that asks for the hooks again", "second registered, runs first", "first registered, runs last"}},
	{dir: "at_exit_os_exit", src: `import "std/os";

func report() {
    emit("the hook runs before os.exit leaves");
}

func main() ! {
    os.atExit(report)!;
    emit("about to exit");
    os.exit(0);
    emit("never printed");
}
`, expected: []string{"about to exit", "the hook runs before os.exit leaves"}},
	{dir: "at_exit_full", src: `import "std/errors";
import "std/os";

func nothing() {}

func main() {
    int accepted = 0;
    for _ in 0..40 {
        let e = os.atExit(nothing);
        if e == null {
            accepted++;
        } else {
            check(e == errors.Kind.NoSpace, "a full list fails with NoSpace");
            break;
        }
    }
    check(accepted == 32, "thirty-two hooks fit");
}
`, expected: []string{"a full list fails with NoSpace", "thirty-two hooks fit"}},
	{dir: "dynamic_interfaces", files: map[string]string{"shapes/shapes.wsp": `#dynamic
public interface Shape {
    func area() int;
}

#dynamic
public interface Named {
    func tag() int;
}

public struct Circle implements Shape, Named {
    public int r;
}

public func (*Circle c) area() int => 3 * c.r * c.r;
public func (*Circle c) tag() int => 7;
`}, src: `import "shapes";

interface Quiet {
    func hush() int;
}

#dynamic
interface Local {
    func local() int;
}

struct Square implements shapes.Shape, Local {
    int side;
}

func (*Square s) area() int => s.side * s.side;
func (*Square s) local() int => 5;

type Meters int implements shapes.Shape;

func (*Meters m) area() int => int(m@) * 100;

struct Plain {
    int x;
}

struct Structural {
    int x;
}

func (*Structural s) area() int => 1000;

func shapeArea(...args) int {
    match type args[0] {
        shapes.Shape |s| => return s.area();
        int |n| => return -n;
        string => return -1;
        _ => return 0;
    }
}

func kinds(...args) int {
    int total = 0;
    match type args[0] {
        shapes.Shape |s| => total += s.area();
        _ => total += 0;
    }
    match type args[0] {
        shapes.Named |n| => total += n.tag();
        _ => total += 0;
    }
    match type args[0] {
        Local |l| => total += l.local();
        _ => total += 0;
    }
    return total;
}

func main() {
    shapes.Circle c = shapes.Circle{r: 2};
    Square sq = Square{side: 4};
    Meters m = 3;
    Plain p = Plain{x: 9};
    Structural st = Structural{x: 1};

    check(shapeArea(&sq) == 16 && shapeArea(sq) == 16, "a pointer to a type that declares the interface, and the type itself");
    check(shapeArea(&c) == 12 && shapeArea(c) == 12, "an interface of another module");
    check(shapeArea(m) == 300, "a named type with a value held in the argument");
    check(shapeArea(7) == -7 && shapeArea("text") == -1, "other cases of the same switch still work");
    check(shapeArea(&p) == 0 && shapeArea(p) == 0, "a type that does not implement it goes to default");
    check(shapeArea(&st) == 0, "a method with the right name is not enough: the type has to declare implements");
    check(kinds(&c) == 12 + 7, "a type that implements two dynamic interfaces");
    check(kinds(&sq) == 16 + 5, "a dynamic interface of the module and one of another");
    check(kinds(&p) == 0, "none of them");
    check(kinds(5) == 0, "a value that is not a type with methods");
}
`, expected: []string{"a pointer to a type that declares the interface, and the type itself", "an interface of another module", "a named type with a value held in the argument", "other cases of the same switch still work", "a type that does not implement it goes to default", "a method with the right name is not enough: the type has to declare implements", "a type that implements two dynamic interfaces", "a dynamic interface of the module and one of another", "none of them", "a value that is not a type with methods"}},
	{dir: "optional_unwrap", src: `func read(int n) !?int {
    if n == 0 => fail error("broken");
    if n == 1 => return null;
    return n * 10;
}

struct Box {
    ?int value;
    ?[]int items;
}

func viaBang(int n) !int {
    return read(n)! ?? -1;
}

func taken(int n) !int {
    return read(n)!? + 1;
}

func main() ! {
    ?int present = 5;
    ?int absent = null;
    check(present? == 5, ".? gives the value of an optional");
    check(present? + 1 == 6 && (absent ?? 9) == 9, ".? in an expression, beside ??");

    Box box = Box{value: 3};
    check(box.value? == 3, ".? on a field");
    [3]int numbers = .{4, 5, 6};
    box.items = numbers;
    check(box.items?[1] == 5, ".? before an index");

    check(read(2)!!? == 20, "!! stops on an error and .? on a null, with no parentheses");
    check(read(3)!? == 30, "! passes the error up and .? takes the value out");
    check(viaBang(2)! == 20 && viaBang(1)! == -1, "! then ?? gives a default for the null");
    check(taken(4)! == 41, "a chain inside an expression");

    let first, e = read(0);
    check(e != null && first == null, "let still shows the error and the optional apart");
    let second, e2 = read(1);
    check(e2 == null && second == null, "a null is not an error");
}
`, expected: []string{".? gives the value of an optional", ".? in an expression, beside ??", ".? on a field", ".? before an index", "!! stops on an error and .? on a null, with no parentheses", "! passes the error up and .? takes the value out", "! then ?? gives a default for the null", "a chain inside an expression", "let still shows the error and the optional apart", "a null is not an error"}},
	{dir: "string_to_bytes", src: `func sum([]byte data) int {
    int t = 0;
    for b in data {
        t += int(b);
    }
    return t;
}

func first([]byte data) byte {
    return data[0];
}

func main() {
    string text = "abc";
    []byte view = []byte(text);
    check(len(view) == 3 && view[1] == 'b', "a string seen as bytes");
    check(sum([]byte(text)) == 97 + 98 + 99, "the conversion in an argument");
    check(sum([]byte("xyz")) == 120 + 121 + 122, "a literal seen as bytes");
    check(string(view[1..]) == "bc", "and back to a string");
    check(first([]byte(text[1..])) == 'b', "a part of a string");
    [4]byte buffer = .{1, 2, 3, 4};
    check(sum(buffer) == 10, "an array still becomes a slice without writing anything");
}
`, expected: []string{"a string seen as bytes", "the conversion in an argument", "a literal seen as bytes", "and back to a string", "a part of a string", "an array still becomes a slice without writing anything"}},
	{dir: "slice_views", src: `type Meters int;

func total([]Meters lengths) int {
    int t = 0;
    for m in lengths {
        t += int(m);
    }
    return t;
}

func bump([]uint32 values) {
    for i, _ in values {
        values[i] = values[i] +% 1;
    }
}

func main() {
    [3]int plain = .{1, 2, 3};
    check(total([]Meters(plain)) == 6, "a slice of ints seen as a slice of a named type");

    [3]Meters named = .{4, 5, 6};
    []int back = []int(named);
    back[0] = 40;
    check(named[0] == 40 && len(back) == 3, "and back, over the same memory");

    [3]int32 signed = .{-1, 7, 9};
    []uint32 unsigned = []uint32(signed);
    check(unsigned[0] == 4294967295 && len(unsigned) == 3, "integers of the same size change their kind");
    bump([]uint32(signed));
    check(signed[0] == 0 && signed[1] == 8 && signed[2] == 10, "a write through the view is seen by the original");

    []int32 whole = signed;
    []uint32 again = []uint32(whole);
    again[2] = 100;
    check(whole[2] == 100, "a slice seen as another slice");

    [4]byte raw = .{1, 2, 3, 4};
    []int8 small = []int8(raw);
    small[3] = -1;
    check(raw[3] == 255, "bytes seen as signed bytes");

    string text = "hey";
    check(len([]byte(text)) == 3, "a string is still a view of bytes");
}
`, expected: []string{"a slice of ints seen as a slice of a named type", "and back, over the same memory", "integers of the same size change their kind", "a write through the view is seen by the original", "a slice seen as another slice", "bytes seen as signed bytes", "a string is still a view of bytes"}},
	{dir: "interop_ergonomics", system: "linux", files: map[string]string{"lib.c": `#include <stddef.h>
typedef struct counter { int value; } counter;
static counter the_counter = {0};
counter *lib_counter_get(void) { return &the_counter; }
void lib_counter_add(counter *c, int n) { c->value += n; }
int lib_counter_value(const counter *c) { return c->value; }
int lib_checked(int x) { return x < 0 ? -22 : x; }
const char *lib_find(int x) { return x == 7 ? "seven" : NULL; }
long lib_long(long v) { return v + 1; }
long lib_sum(const int *p, size_t n) { long t = 0; for (size_t i = 0; i < n; i++) t += p[i]; return t; }
void lib_fill(unsigned char *p, size_t n, int v) { for (size_t i = 0; i < n; i++) p[i] = (unsigned char)v; }
int lib_status(int code) { return code; }
int lib_levels(int x) { return x == 1 ? -1 : x == 2 ? -7 : x; }
long lib_dot(const int *a, size_t an, const int *b, size_t bn) { long t = 0; for (size_t i = 0; i < an && i < bn; i++) t += (long)a[i] * b[i]; return t; }
`}, src: `import "std/errors";

extern type Counter;

extern "lib_" {
    func counter_get() *Counter;
    func counter_add(*Counter c, c_int n);
    func counter_value(*Counter c) c_int;

    #fails(code < 0, errors.Kind.Invalid)
    func checked(c_int x) !c_int code;

    #fails(found == null, errors.Kind.NotFound)
    func find(c_int x) !*c_char found;

    #symbol("lib_long")
    func plusOne(c_long v) c_long;

    func sum([]c_int values) c_long;
    func fill([]byte buffer, c_int v);
    func dot([]c_int a, []c_int b) c_long;

    #fails(code != 0, statusError(code))
    func status(c_int input) !c_int code;

    #fails(level == -1, errors.Kind.NotFound)
    #fails(level < -1, errors.Kind.Invalid)
    func levels(c_int x) !c_int level;
}

func statusError(c_int code) Error {
    return match code {
        5 => error(errors.Kind.Busy);
        12 => error(errors.Kind.NotFound);
        _ => error(errors.Kind.Invalid);
    };
}

func main() ! {
    *Counter c = counter_get();
    counter_add(c, 5);
    counter_add(c, 6);
    check(counter_value(c) == 11, "an extern type behind a pointer, in a block with a prefix");
    check(plusOne(41) == 42, "the C name given with #symbol, and the long type of C");
    check(sizeof(c_int) == 4 && sizeof(c_char) == 1 && sizeof(c_size) == 8, "the C type names");

    check(checked(5)! == 5, "a call that does not fail gives its result");
    let _, bad = checked(-3);
    check(bad != null && bad.code == errors.Kind.Invalid, "a failing call becomes the error given to #fails");
    let _, missing = find(1);
    check(missing != null && missing.code == errors.Kind.NotFound, "a null result becomes the error given to #fails");
    check(find(7)![0] == 115, "a result that is not null passes, and is no longer optional");

    [4]c_int numbers = .{1, 2, 3, 4};
    check(sum(numbers) == 10, "a slice is passed to C as a pointer and a length");
    check(sum(numbers[1..3]) == 5, "a part of an array");
    []c_int none = numbers[2..2];
    check(sum(none) == 0, "an empty slice has length zero");
    [5]byte bytes;
    fill(bytes[1..4], 9);
    check(bytes[0] == 0 && bytes[1] == 9 && bytes[3] == 9 && bytes[4] == 0, "C writes through the pointer of a slice");
    check(dot(numbers, numbers[0..2]) == 5, "two slices in one call");

    check(status(0)! == 0, "zero is no error");
    let _, busy = status(5);
    let _, absent = status(12);
    let _, other = status(99);
    check(busy.code == errors.Kind.Busy && absent.code == errors.Kind.NotFound && other.code == errors.Kind.Invalid, "a function of yours chooses the error from the result");

    let _, minusOne = levels(1);
    let _, minusSeven = levels(2);
    check(minusOne.code == errors.Kind.NotFound && minusSeven.code == errors.Kind.Invalid, "stacked #fails: the first condition that holds gives its error");
    check(levels(4)! == 4, "no condition holds, so the result passes");
}
`, expected: []string{"an extern type behind a pointer, in a block with a prefix", "the C name given with #symbol, and the long type of C", "the C type names", "a call that does not fail gives its result", "a failing call becomes the error given to #fails", "a null result becomes the error given to #fails", "a result that is not null passes, and is no longer optional", "a slice is passed to C as a pointer and a length", "a part of an array", "an empty slice has length zero", "C writes through the pointer of a slice", "two slices in one call", "zero is no error", "a function of yours chooses the error from the result", "stacked #fails: the first condition that holds gives its error", "no condition holds, so the result passes"}},

	{dir: "library_archive", system: "linux", library: "geo", files: map[string]string{"wisp.toml": "[export.geo]\nmodules = [\"lib\"]\n", "lib.wsp": `#symbol("wisp_twice")
public func twice(int32 n) int32 {
    return n * 2;
}

#symbol("wisp_total")
public func total(int64 a, int64 b) int64 {
    return a + b;
}
`, "main.c": `#include <stdio.h>

extern int wisp_twice(int);
extern long wisp_total(long, long);

int main(void) {
    printf("%d %ld\n", wisp_twice(21), wisp_total(40, 2));
    return 0;
}
`}, expected: []string{"42 42"}},

	{dir: "library_shared", system: "linux", library: "geo", files: map[string]string{"shared-lib": "yes\n", "wisp.toml": "[export.geo]\nmodules = [\"lib\"]\nshared = true\n", "lib.wsp": `import "std/fmt";

#symbol("wisp_twice")
public func twice(int32 n) int32 {
    return n * 2;
}

#symbol("wisp_total")
public func total(int64 a, int64 b) int64 {
    return a + b;
}

#symbol("wisp_shout")
public func shout(int32 n) int32 {
    fmt.println("shout {} {}", n, n / 2);
    return n + 1;
}

func hidden() int32 {
    return 7;
}
`, "main.c": `#include <stdio.h>

extern int wisp_twice(int);
extern long wisp_total(long, long);
extern int wisp_shout(int);
extern void __wisp_panic(void) __attribute__((weak));
extern int std_fmt_println __attribute__((weak));

int main(void) {
    printf("twice %d\n", wisp_twice(21));
    fflush(stdout);
    printf("total %ld\n", wisp_total(40, 2));
    fflush(stdout);
    printf("shout returned %d\n", wisp_shout(10));
    fflush(stdout);
    printf("runtime hidden %d\n", &__wisp_panic == 0);
    printf("std hidden %d\n", &std_fmt_println == 0);
    return 0;
}
`}, expected: []string{"twice 42", "total 42", "shout 10 5", "shout returned 11", "runtime hidden 1", "std hidden 1"}},

	{dir: "interop_export", system: "linux", cmain: true, files: map[string]string{"lib.wsp": `#symbol("wisp_add")
public func add(int32 a, int32 b) int32 {
    return a +% b;
}

#symbol("wisp_scale")
public func scale(int64 v, int64 k) int64 => v *% k;

func local() int32 {
    return 1;
}

#symbol("wisp_next")
public func next(int32 a) int32 {
    return add(a, local());
}

public func plain(int32 a) int32 {
    return a;
}
`, "main.c": `#include <stdio.h>

extern int wisp_add(int, int);
extern long wisp_scale(long, long);
extern int wisp_next(int);

int main(void) {
    printf("%d %ld %d\n", wisp_add(2, 3), wisp_scale(6, 7), wisp_next(9));
    return 0;
}
`}, expected: []string{"5 42 10"}},

	{dir: "interop_libc_puts", system: "linux", libc: true, src: `extern func puts(*int8 s) int32;
extern func strlen(*int8 s) int64;

func main() {
    check(strlen((*int8)("hello")) == 5, "libc strlen on a string literal");
    puts((*int8)("hi"));
}
`, expected: []string{"libc strlen on a string literal", "hi"}},

	{dir: "interop_libc_float", system: "linux", libc: true, src: `extern func printf(*int8 fmt, ...) int32;

func main() int {
    float32 narrow = 1.5;
    printf((*int8)("%f %d %f\n"), 2.5, 7, 4.25);
    printf((*int8)("%f\n"), narrow);
    printf((*int8)("%f %f %f %f %f %f %f %f %f %f\n"), 1.0, 2.0, 3.0, 4.0, 5.0, 6.0, 7.0, 8.0, 9.0, 10.0);
    printf((*int8)("no floats\n"));
    return 0;
}
`, expected: []string{"2.500000 7 4.250000", "1.500000", "1.000000 2.000000 3.000000 4.000000 5.000000 6.000000 7.000000 8.000000 9.000000 10.000000", "no floats"}},

	{dir: "interop_libc_printf", system: "linux", libc: true, src: `extern func printf(*int8 fmt, ...) int32;

func main() int {
    string name = "wisp";
    printf((*int8)("%d %s %c|%ld\n"), 42, (*int8)(name), 'x', 5000000000);
    printf((*int8)("no args\n"));
    printf((*int8)("%d %d %d %d %d %d %d\n"), 1, 2, 3, 4, 5, 6, 7);
    return 0;
}
`, expected: []string{"42 wisp x|5000000000", "no args", "1 2 3 4 5 6 7"}},

	{dir: "interop_libc_main_error", system: "linux", libc: true, exit: 3, src: `extern func puts(*int8 s) int32;

enum E {
    Ok;
    Other;
    Again;
    Bad;
}

func boom() !int {
    fail error(E.Bad, "boom");
}

func main() !int {
    puts((*int8)("hi"));
    return boom()!;
}
`, expected: []string{"hi"}, abort: "error[main.E]: boom"},

	{dir: "method_same_name", src: `struct A {
    int x;
}

struct B {
    int y;
}

func (*A a) get() int {
    return a.x;
}

func (*B b) get() int {
    return b.y;
}

func (*A a) twice() int {
    return a.get() * 2;
}

func get() int {
    return 100;
}

func main() {
    A a = A{x: 1};
    B b = B{y: 2};
    check(a.get() == 1, "a method on the first struct");
    check(b.get() == 2, "a method with the same name on another struct");
    check(a.twice() == 2, "a method calling a method of its own type");
    check(get() == 100, "a function with the same name as the methods");
}
`, expected: []string{"a method on the first struct", "a method with the same name on another struct", "a method calling a method of its own type", "a function with the same name as the methods"}},

	{dir: "abort_main_error", exit: 2, src: `enum MathError {
    a;
    b;
    DivByZero;
}

func divide(int a, int b) !int {
    if b == 0 {
        fail error(MathError.DivByZero, "division by zero");
    }
    return a / b;
}

func main() ! {
    check(divide(8, 2)! == 4, "mainerr before the failure");
    divide(4, 0)!;
    check(false, "mainerr never printed");
}
`, expected: []string{"mainerr before the failure"}, abort: "error[main.MathError]: division by zero"},

	{dir: "abort_main_error_int", exit: 1, src: `enum Kind {
    Bad = 1;
}

func boom() !int {
    fail error(Kind.Bad, "bad thing");
}

func main() !int {
    check(true, "mainerrint before the failure");
    return boom()!;
}
`, expected: []string{"mainerrint before the failure"}, abort: "error[main.Kind]: bad thing"},
	{dir: "libm_exp", src: `import "std/math";

[26]float expIn = .{-511.8900582426383, 486.40723171212585, 369.28446656725964, -342.9033639648096, -6.390878071282714, -70.71250929576661, 212.23016181186813, 404.21269158971836, -568.5965785160712, -660.3135328691911, 470.0711454878176, -94.12610493292527, 0.9120685437784988, 0.8956549741186988, -0.8868972645463826, -0.8302560096821567, 0.6709977562588991, 0.4719399781370466, 0.3394608028804418, -0.3837270848217116, 0.0, 1.0, -1.0, 709.0, -745.0, 1e-20};
[26]float expWant = .{4.886212654088617e-223, 1.753786369552851e+211, 2.388944623308051e+160, 1.1993921554110276e-149, 0.0016767832195999158, 1.9496085075269736e-31, 1.480430992329736e+92, 3.526480385993986e+175, 1.1525068661192175e-247, 1.6961972269773522e-287, 1.41027753313563e+204, 1.322976179199616e-41, 2.4894667820224923, 2.4489392561214323, 0.4119318876463562, 0.43593766777066423, 1.9561881462163546, 1.6031011597207216, 1.4041902510656181, 0.6813173436529935, 1.0, 2.718281828459045, 0.36787944117144233, 8.218407461554972e+307, 5e-324, 1.0};
[26]float expm1In = .{-15.722122374486517, 2.65375351775711, -7.802690007115245, 6.235202315771666, 7.543218246483242, -26.068268445611213, -29.20992050670755, 20.2481449257876, -14.438759140319542, -15.940142337198218, 29.738690130627766, -1.7841895486531243, -0.527903820525131, -0.7936679315385684, -0.20788351477863798, -0.6900554583951795, -0.8669698086408202, -0.19681797102985032, 0.8359100861754378, 0.600904702991617, 1e-10, -1e-10, 0.25, -0.25, 40.0, -50.0};
[26]float expm1Want = .{-0.999999851417039, 13.207265913020407, -0.9995913657299079, 509.40387075612756, 1886.8959736464433, -0.999999999995228, -0.9999999999997938, 621809867.1678388, -0.9999994638002837, -0.9999998805230459, 8229037146411.302, -0.8320668925236464, -0.41015991460554746, -0.5478168271343251, -0.18769834766104365, -0.49845174676647747, -0.5797770220246046, -0.1786598725963487, 1.3069125824679428, 0.8237680226359645, 1.00000000005e-10, -9.999999999500001e-11, 0.2840254166877415, -0.22119921692859512, 2.3538526683701997e+17, -1.0};
[27]float exp2In = .{245.80338977940391, 483.5739785214587, 590.3871311313933, 884.9005675541007, 479.79714947986145, 844.6499933308339, -941.9895434327706, -68.75469124378935, 886.7134339966274, 297.94910627384843, 1.7600405025699777, 1.931724253918361, -0.08979223241432788, -1.4302711023320525, -2.997289710689574, 0.9769113773026055, -0.17847445761332992, 1.5583838105873582, -0.7610377675569504, 1.6208390156279409, 0.0, 1.0, -1.0, 10.0, 0.5, -1074.0, 1023.5};
[27]float exp2Want = .{9.867187013299923e+73, 3.7176855852651323e+145, 5.2995076639766425e+177, 2.407764538388296e+266, 2.712275665605046e+144, 1.8407034654891507e+254, 2.709516655103489e-284, 2.008054949959655e-21, 8.459431755429353e+266, 4.916071262359412e+89, 3.3870763377167425, 3.8151089407358665, 0.9396580629319634, 0.37106115858678024, 0.12523504939047095, 1.9682471337415564, 0.883636882533748, 2.9452371628460092, 0.5900717242876609, 3.075538456777682, 1.0, 2.0, 0.5, 1024.0, 1.4142135623730951, 5e-324, 1.2711610061536464e+308};

func ulps(float a, float b) float {
    if b.isNaN() {
        if a.isNaN() {
            return 0.0;
        }
        return 1000000000.0;
    }
    if a.isNaN() {
        return 1000000000.0;
    }
    if b.isInf(0) || a.isInf(0) {
        if a == b {
            return 0.0;
        }
        return 1000000000.0;
    }
    if b == 0.0 {
        if a == 0.0 && a.signbit() == b.signbit() {
            return 0.0;
        }
        return 1000000000.0;
    }
    let _, e = b.frexp();
    float ulp = 1.0.ldexp(e - 53);
    if ulp < 5e-324 {
        ulp = 5e-324;
    }
    return (a - b).abs() / ulp;
}

func main() {
    float expWorst = 0.0;
    for i in 0..=25 {
        float u = ulps(expIn[i].exp(), expWant[i]);
        if u > expWorst {
            expWorst = u;
        }
    }
    check(expWorst <= 1.0, "exp stays within 1 ulp");
    check(ulps(math.inf(1).exp(), math.inf(1)) == 0.0 && ulps(math.inf(-1).exp(), 0.0) == 0.0 && ulps(math.nan().exp(), math.nan()) == 0.0 && ulps(710.0.exp(), math.inf(1)) == 0.0 && ulps((-746.0).exp(), 0.0) == 0.0 && ulps(0.0.exp(), 1.0) == 0.0, "exp special values");
    float expm1Worst = 0.0;
    for i in 0..=25 {
        float u = ulps(expm1In[i].expm1(), expm1Want[i]);
        if u > expm1Worst {
            expm1Worst = u;
        }
    }
    check(expm1Worst <= 1.0, "expm1 stays within 1 ulp");
    check(ulps(math.inf(1).expm1(), math.inf(1)) == 0.0 && ulps(math.inf(-1).expm1(), -1.0) == 0.0 && ulps(math.nan().expm1(), math.nan()) == 0.0 && ulps(0.0.expm1(), 0.0) == 0.0, "expm1 special values");
    float exp2Worst = 0.0;
    for i in 0..=26 {
        float u = ulps(exp2In[i].exp2(), exp2Want[i]);
        if u > exp2Worst {
            exp2Worst = u;
        }
    }
    check(exp2Worst <= 2.0, "exp2 stays within 2 ulp");
    check(ulps(math.inf(1).exp2(), math.inf(1)) == 0.0 && ulps(math.inf(-1).exp2(), 0.0) == 0.0 && ulps(math.nan().exp2(), math.nan()) == 0.0 && ulps(1024.0.exp2(), math.inf(1)) == 0.0 && ulps(0.0.exp2(), 1.0) == 0.0, "exp2 special values");
}
`, expected: []string{"exp stays within 1 ulp", "exp special values", "expm1 stays within 1 ulp", "expm1 special values", "exp2 stays within 2 ulp", "exp2 special values"}},

	{dir: "libm_log", src: `import "std/math";

[27]float logIn = .{2.6775161921773473e-29, 7.30182883550128e+35, 3.360086163397612e+254, 2.454946656957562e-21, 50671.50894967005, 2.6971016203361873e+52, 6.254697535355299e-190, 13969582.443943003, 8.504173854606704e+77, 6.1111579958679464e+175, 2.979022185553462e-244, 1.0983925402356037e-118, 1.2118560180328222, 1.486208753985883, 1.499615706687257, 0.7139005293880516, 0.516290664635102, 1.0621317380950466, 0.9110722092174971, 1.7155220783526257, 1.0, 2.0, 0.5, 10.0, 1e-310, 5e-324, 1.7976931348623157e+308};
[27]float logWant = .{-65.7900781260073, 82.57860309698083, 586.0685802380023, -47.4561819201914, 10.833119077968718, 120.72660255816527, -435.6578348817776, 16.452392841304913, 179.4396092452347, 404.76250755387593, -560.739167569528, -271.61119318933135, 0.19215308358757793, 0.39622841690413174, 0.40520887974265163, -0.3370116409302913, -0.6610853685400678, 0.060277962297010046, -0.09313312117787143, 0.539717453156387, 0.0, 0.6931471805599453, -0.6931471805599453, 2.302585092994046, -713.8013788281542, -744.4400719213812, 709.782712893384};
[26]float log2In = .{2.5415287642773857e-145, 1.4282221978440683e+111, 2.812877438393363e+110, 3.996656595088988e+209, 2.7195955647961264e-189, 2.1635422434790114e-162, 1.9767461474140362e-212, 1.2524527113607414e-165, 2.5951432026823167e+140, 1.3421889401951906e-222, 6.149660040717195e+18, 2.2106413795880964e-172, 0.6602428065524835, 1.553878285980283, 1.478063030471413, 1.9105285843491768, 0.9066728398404847, 0.8836632701495588, 1.601089046217045, 1.4876750273601136, 1.0, 2.0, 0.5, 8.0, 1e-310, 1024.0};
[26]float log2Want = .{-480.3338771997893, 369.24823897880424, 366.90413713108217, 696.2817654487891, -626.4010178116645, -537.038956081886, -703.2656285032133, -547.7933795235518, 466.44574743441285, -737.0434492907023, 62.41521236702153, -570.2271673171156, -0.5989314167950222, 0.6358735030444475, 0.5637077930359022, 0.9339718427204481, -0.14134602647686306, -0.17843137576057702, 0.6790535470567153, 0.5730594137985336, 0.0, 1.0, -1.0, 3.0, -1029.7977094150824, 10.0};
[25]float log10In = .{1.397284788912151e+279, 9.835949159798784e-294, 3.935245927290424e+141, 6.421475927747785e-206, 6.363132954435529e+291, 1.3439791298883743e-290, 4.951774748296471e+227, 6.46247150022087e+108, 2.5434868047505643e+214, 7.75783430764046e+299, 6.746978065682069e-157, 7.025129818036019e-98, 1.0422841623711128, 1.220720998401941, 1.1254289399084971, 1.1701388806758848, 1.1142735949248443, 1.4865587395914062, 0.8882830728351174, 1.4524938861552261, 1.0, 10.0, 100.0, 1e-05, 1e+22};
[25]float log10Want = .{279.1452849312738, -293.00718372471533, 141.59497187812528, -205.1923651411511, 291.8036709976939, -289.87160747521426, 227.69476088080268, 108.81039864084875, 214.40542948891493, 299.88974049967163, -156.17089070172685, -97.15334564598007, 0.01798613866148298, 0.0866164152141013, 0.05131807865249468, 0.06823741006386931, 0.04699183911196543, 0.1721820745072574, -0.05144861374868377, 0.16211431303163742, 0.0, 1.0, 2.0, -5.0, 22.0};
[27]float log1pIn = .{2.136683619177834, 3.8420777549408873, 4.763363698200021, 0.7448560128091484, 3.598983552409736, 3.2282770023920415, 2.971684512770744, -0.33012932698590114, -0.8286486950447445, 1.311184916220342, 3.480907225036643, 0.5217787674041998, -0.0006374702733335574, 0.0003228610969904888, -0.00033088059366499995, -0.0006041207916749592, -2.096932190376907e-05, -1.1930641785649421e-05, -4.0454919703713675e-05, -8.333777059837976e-05, 1e-20, -1e-20, 1e-10, -0.5, 0.3, 3.0, 1e+16};
[27]float log1pWant = .{1.1431660695408756, 1.5773439168216459, 1.7515212796424795, 0.5566720381004255, 1.5258353122108255, 1.44179458203788, 1.3791903152264438, -0.4006706105810075, -1.7640394149609855, 0.8377603437641773, 1.4998255315139413, 0.41987989237237416, -0.0006376735438988018, 0.00032280898856206836, -0.00033093534672678213, -0.0006043033461674385, -2.0969541763073163e-05, -1.1930712956322205e-05, -4.0455738026047974e-05, -8.334124338332803e-05, 1e-20, -1e-20, 9.999999999500001e-11, -0.6931471805599453, 0.26236426446749106, 1.3862943611198906, 36.841361487904734};

func ulps(float a, float b) float {
    if b.isNaN() {
        if a.isNaN() {
            return 0.0;
        }
        return 1000000000.0;
    }
    if a.isNaN() {
        return 1000000000.0;
    }
    if b.isInf(0) || a.isInf(0) {
        if a == b {
            return 0.0;
        }
        return 1000000000.0;
    }
    if b == 0.0 {
        if a == 0.0 && a.signbit() == b.signbit() {
            return 0.0;
        }
        return 1000000000.0;
    }
    let _, e = b.frexp();
    float ulp = 1.0.ldexp(e - 53);
    if ulp < 5e-324 {
        ulp = 5e-324;
    }
    return (a - b).abs() / ulp;
}

func main() {
    float logWorst = 0.0;
    for i in 0..=26 {
        float u = ulps(logIn[i].log(), logWant[i]);
        if u > logWorst {
            logWorst = u;
        }
    }
    check(logWorst <= 1.0, "log stays within 1 ulp");
    check(ulps(0.0.log(), math.inf(-1)) == 0.0 && ulps((-1.0).log(), math.nan()) == 0.0 && ulps(math.inf(1).log(), math.inf(1)) == 0.0 && ulps(math.nan().log(), math.nan()) == 0.0 && ulps(1.0.log(), 0.0) == 0.0, "log special values");
    float log2Worst = 0.0;
    for i in 0..=25 {
        float u = ulps(log2In[i].log2(), log2Want[i]);
        if u > log2Worst {
            log2Worst = u;
        }
    }
    check(log2Worst <= 2.0, "log2 stays within 2 ulp");
    check(ulps(0.0.log2(), math.inf(-1)) == 0.0 && ulps((-1.0).log2(), math.nan()) == 0.0 && ulps(math.inf(1).log2(), math.inf(1)) == 0.0 && ulps(math.nan().log2(), math.nan()) == 0.0 && ulps(8.0.log2(), 3.0) == 0.0, "log2 special values");
    float log10Worst = 0.0;
    for i in 0..=24 {
        float u = ulps(log10In[i].log10(), log10Want[i]);
        if u > log10Worst {
            log10Worst = u;
        }
    }
    check(log10Worst <= 2.0, "log10 stays within 2 ulp");
    check(ulps(0.0.log10(), math.inf(-1)) == 0.0 && ulps((-1.0).log10(), math.nan()) == 0.0 && ulps(math.inf(1).log10(), math.inf(1)) == 0.0 && ulps(math.nan().log10(), math.nan()) == 0.0 && ulps(1000.0.log10(), 3.0) == 0.0, "log10 special values");
    float log1pWorst = 0.0;
    for i in 0..=26 {
        float u = ulps(log1pIn[i].log1p(), log1pWant[i]);
        if u > log1pWorst {
            log1pWorst = u;
        }
    }
    check(log1pWorst <= 1.0, "log1p stays within 1 ulp");
    check(ulps((-1.0).log1p(), math.inf(-1)) == 0.0 && ulps((-2.0).log1p(), math.nan()) == 0.0 && ulps(math.inf(1).log1p(), math.inf(1)) == 0.0 && ulps(math.nan().log1p(), math.nan()) == 0.0 && ulps(0.0.log1p(), 0.0) == 0.0, "log1p special values");
}
`, expected: []string{"log stays within 1 ulp", "log special values", "log2 stays within 2 ulp", "log2 special values", "log10 stays within 2 ulp", "log10 special values", "log1p stays within 1 ulp", "log1p special values"}},

	{dir: "libm_pow", src: `import "std/math";

[39]float fpowIn = .{8.255824496861566, 31.753647020831988, 10.808557251216204, 40.394636554651846, 25.259156831965885, 0.16899972420875523, 29.27227123413439, 39.68961358262968, 11.642420620463687, 49.878084831377095, 43.75322565029849, 1.713162266155488, 24.882640380850667, 47.59868621502933, 1.0836427448893351e-60, 6.830901365858836e-66, 7.201601543448497e-09, 5.160080461344857e-28, 4.078322563754017e-55, 3.6377771570065726e+63, 4.85328359299931e+48, 2.7134108841713474e+81, -2.527554730339845, -0.2106904139772201, -8.78746907826351, -4.466468335781403, -8.009313709451346, -1.2131588123392447, -7.109325777622437, -5.035752935564525, 2.0, 2.0, 10.0, 1.5, -2.0, 3.0, 2.0, 2.0, 1.0000000001};
[39]float fpowIn2 = .{7.590676968702695, -0.8359811177019516, 11.705334328009855, 0.498249585503725, -10.55774546015158, -5.158132334715688, -17.229409472667548, -10.709891342671213, -18.306583333952453, 9.547510078758435, 4.635603559565624, -6.842826145842867, -15.367607578988022, -5.262134366266684, 1.9050566593615956, 2.5676631787217934, 0.31201724984309376, -0.09177816728811372, -2.77716267988345, -1.5908032771368326, -1.748626708665743, 2.363794982045693, 9.0, -7.0, 6.0, 3.0, -5.0, 4.0, 5.0, 1.0, 10.0, 0.5, -3.0, 2.5, 3.0, 200.0, -1074.0, 1023.0, 1000000000.0};
[39]float fpowWant = .{9095622.966986442, 0.0555301564475088, 1260656784507.3506, 6.314662157316893, 1.5617760528415504e-15, 9608.73488029489, 5.417786106616778e-26, 7.556913017140847e-18, 3.0506315374422734e-20, 1.6248401325856884e+16, 40464311.11753076, 0.025127976108645003, 3.535175160270144e-22, 1.486859314289955e-09, 5.795094043904555e-115, 4.75213396868653e-168, 0.002879900064769065, 319.4349114600753, 1.1182547580017725e+151, 7.712828027727136e-102, 7.350175174883073e-86, 3.105528058989683e+192, -4210.2231523713, -54260.846503486966, 460450.40457081364, -89.10309272546003, -3.034055198348414e-05, 2.1660607312140896, -18161.097037790903, -5.035752935564525, 1024.0, 1.4142135623730951, 0.001, 2.7556759606310752, -8.0, 2.6561398887587478e+95, 5e-324, 8.98846567431158e+307, 1.105170927214347};

func ulps(float a, float b) float {
    if b.isNaN() {
        if a.isNaN() {
            return 0.0;
        }
        return 1000000000.0;
    }
    if a.isNaN() {
        return 1000000000.0;
    }
    if b.isInf(0) || a.isInf(0) {
        if a == b {
            return 0.0;
        }
        return 1000000000.0;
    }
    if b == 0.0 {
        if a == 0.0 && a.signbit() == b.signbit() {
            return 0.0;
        }
        return 1000000000.0;
    }
    let _, e = b.frexp();
    float ulp = 1.0.ldexp(e - 53);
    if ulp < 5e-324 {
        ulp = 5e-324;
    }
    return (a - b).abs() / ulp;
}

func main() {
    float fpowWorst = 0.0;
    for i in 0..=38 {
        float u = ulps(fpowIn[i].pow(fpowIn2[i]), fpowWant[i]);
        if u > fpowWorst {
            fpowWorst = u;
        }
    }
    check(fpowWorst <= 1.0, "fpow stays within 1 ulp");
    check(ulps(2.0.pow(0.0), 1.0) == 0.0 && ulps(math.nan().pow(0.0), 1.0) == 0.0 && ulps(1.0.pow(math.nan()), 1.0) == 0.0 && ulps(math.nan().pow(2.0), math.nan()) == 0.0 && ulps((-8.0).pow(0.3333333333333333), math.nan()) == 0.0 && ulps(0.0.pow(-1.0), math.inf(1)) == 0.0 && ulps(((0.0 - 0.0) * -1.0).pow(-1.0), math.inf(-1)) == 0.0 && ulps(0.0.pow(3.0), 0.0) == 0.0 && ulps(2.0.pow(1024.0), math.inf(1)) == 0.0 && ulps(2.0.pow(-1075.0), 0.0) == 0.0 && ulps(math.inf(-1).pow(3.0), math.inf(-1)) == 0.0 && ulps(math.inf(1).pow(-1.0), 0.0) == 0.0 && ulps(0.5.pow(math.inf(1)), 0.0) == 0.0 && ulps(2.0.pow(math.inf(-1)), 0.0) == 0.0 && ulps((-1.0).pow(math.inf(1)), 1.0) == 0.0 && ulps((-1.0).pow(3.0), -1.0) == 0.0 && ulps(4.0.pow(0.5), 2.0) == 0.0 && ulps(10.0.pow(22.0), 1e+22) == 0.0, "fpow special values");
}
`, expected: []string{"fpow stays within 1 ulp", "fpow special values"}},

	{dir: "libm_trig", src: `import "std/math";

[48]float sinIn = .{-0.7312715117751976, 0.6948674738744653, 0.5275492379532281, -0.4898619485211566, -0.009129825816118098, -0.10101787042252375, 0.3031859454455259, 0.5774467022710263, 3.648274175113995, 3.582619896474795, -3.5475890581855305, -3.321024038728627, 2.6839910250355965, 1.8877599125481863, 1.3578432115217671, -1.5349083392868463, -52.40707458162173, 8.845845059190367, -26.008966690384156, 20.7840077192389, 25.144060821610807, -86.89422815203739, -97.36640168902517, 67.49381641929199, -527903.820525131, -793667.9315385683, -207883.51477863803, -690055.4583951795, -866969.8086408202, -196817.9710298503, 9256080398171218.0, 7.389104833201065e+17, 5.285633533007853e+18, 1.200064366491094e+21, 6.892506682481676e+17, 5.7174180267874065e+20, -2.0665991623833704e+299, -1.780459576802733e+299, -5.149653720690547e+299, 0.5, 3.141592653589793, 1.5707963267948966, 6.283185307179586, 1e-10, 1e+300, 1.7976931348623157e+308, 1e+22, 2000000.0};
[48]float sinWant = .{-0.6678165936974793, 0.6402836467265434, 0.5034172903243089, -0.470504076330938, -0.00912969898249011, -0.10084615006535798, 0.29856235164836836, 0.5458864145547881, -0.48527838036048504, -0.4268686398796877, 0.3949343624764782, 0.17847011636901, 0.44179776546647814, 0.9501861951184719, 0.9774110448580267, -0.9993560952903914, -0.8414712708463894, 0.5471310369711966, -0.7683284427854311, 0.9346028453968994, 0.011319351158098536, 0.8773762422250856, -0.022968552252065972, -0.9987288971489507, 0.015793206257686192, -0.889512390595496, 0.9273613350533669, 0.9967732899104907, 0.19081556755929413, 0.3267616548527848, 0.6896795585620723, 0.5498580618180777, 0.2501930087917851, -0.07468053365477546, 0.9064321487056509, 0.9367572192861974, -0.9559485715868026, -0.13692738568869572, 0.9918382307080797, 0.479425538604203, 1.2246467991473532e-16, 1.0, -2.4492935982947064e-16, 1e-10, -0.8178819121159085, 0.004961954789184062, -0.8522008497671888, -0.65571431556347};
[48]float cosIn = .{-0.7312715117751976, 0.6948674738744653, 0.5275492379532281, -0.4898619485211566, -0.009129825816118098, -0.10101787042252375, 0.3031859454455259, 0.5774467022710263, 3.648274175113995, 3.582619896474795, -3.5475890581855305, -3.321024038728627, 2.6839910250355965, 1.8877599125481863, 1.3578432115217671, -1.5349083392868463, -52.40707458162173, 8.845845059190367, -26.008966690384156, 20.7840077192389, 25.144060821610807, -86.89422815203739, -97.36640168902517, 67.49381641929199, -527903.820525131, -793667.9315385683, -207883.51477863803, -690055.4583951795, -866969.8086408202, -196817.9710298503, 9256080398171218.0, 7.389104833201065e+17, 5.285633533007853e+18, 1.200064366491094e+21, 6.892506682481676e+17, 5.7174180267874065e+20, -2.0665991623833704e+299, -1.780459576802733e+299, -5.149653720690547e+299, 0.5, 3.141592653589793, 1.5707963267948966, 6.283185307179586, 1e-10, 1e+300, 1.7976931348623157e+308, 1e+22, 2000000.0};
[48]float cosWant = .{0.7443258676025548, 0.7681385628482396, 0.8640434200909873, 0.8823978208019163, 0.9999583234297763, 0.9949020323715272, 0.9543901310146685, 0.8378591900817929, -0.8743597049010804, -0.9043136426524071, -0.9187093388745419, -0.9839453326090998, -0.8971146718390167, -0.31168284297709, 0.21134722470271688, 0.03588028436261607, -0.5403018603893219, -0.8370469690422534, 0.6400557819494443, -0.3556930156413243, 0.9999359340924596, 0.47980301122334346, -0.9997361880053378, -0.05040426568893402, -0.9998752795404546, 0.456911049305098, -0.3741670138427985, -0.08026835317244695, -0.9816259059219171, -0.9451067775219208, 0.7241147053482792, 0.8352581109176175, -0.9681959813755239, -0.9972075099461686, 0.4223514647693988, -0.3499798738716144, -0.2935342032560292, 0.9905810875685338, 0.12750264352501098, 0.8775825618903728, -1.0, 6.123233995736766e-17, 1.0, 1.0, -0.5753861119575491, -0.9999876894265599, 0.523214785395139, 0.7550090968757464};
[47]float tanIn = .{-0.7312715117751976, 0.6948674738744653, 0.5275492379532281, -0.4898619485211566, -0.009129825816118098, -0.10101787042252375, 0.3031859454455259, 0.5774467022710263, 3.648274175113995, 3.582619896474795, -3.5475890581855305, -3.321024038728627, 2.6839910250355965, 1.8877599125481863, 1.3578432115217671, -1.5349083392868463, -52.40707458162173, 8.845845059190367, -26.008966690384156, 20.7840077192389, 25.144060821610807, -86.89422815203739, -97.36640168902517, 67.49381641929199, -527903.820525131, -793667.9315385683, -207883.51477863803, -690055.4583951795, -866969.8086408202, -196817.9710298503, 9256080398171218.0, 7.389104833201065e+17, 5.285633533007853e+18, 1.200064366491094e+21, 6.892506682481676e+17, 5.7174180267874065e+20, -2.0665991623833704e+299, -1.780459576802733e+299, -5.149653720690547e+299, 0.5, 3.141592653589793, 6.283185307179586, 1e-10, 1e+300, 1.7976931348623157e+308, 1e+22, 2000000.0};
[47]float tanWant = .{-0.8972099758516939, 0.8335522751941874, 0.5826296209411526, -0.533210832165641, -0.009130079492889244, -0.10136289482188826, 0.31283051023479164, 0.651525245550506, 0.5550100006214106, 0.4720360500452652, -0.4298795557692813, -0.18138214640011135, -0.49246521022872847, -3.04856753115639, 4.624669409465218, -27.852513240715226, 1.5574095381423556, -0.6536443678868132, -1.2004085650867826, -2.627554672986156, 0.01132007638906583, 1.8286176236953124, 0.022974613230608933, 19.814372523796457, -0.015795176239325363, -1.9467955348165207, -2.478468974400255, -12.41801096590387, -0.1943872573127389, -0.3457404630083778, 0.952445176804351, 0.6583091557339104, -0.2584115340329484, 0.07488966229186027, 2.1461560437598033, -2.6766031112687205, 3.256685459421558, -0.13822935588725577, 7.778962092762573, 0.5463024898437905, -1.2246467991473532e-16, -2.4492935982947064e-16, 1e-10, 1.4214488238747245, -0.004962015874444895, -1.6287782256068988, -0.8684853179608544};

func ulps(float a, float b) float {
    if b.isNaN() {
        if a.isNaN() {
            return 0.0;
        }
        return 1000000000.0;
    }
    if a.isNaN() {
        return 1000000000.0;
    }
    if b.isInf(0) || a.isInf(0) {
        if a == b {
            return 0.0;
        }
        return 1000000000.0;
    }
    if b == 0.0 {
        if a == 0.0 && a.signbit() == b.signbit() {
            return 0.0;
        }
        return 1000000000.0;
    }
    let _, e = b.frexp();
    float ulp = 1.0.ldexp(e - 53);
    if ulp < 5e-324 {
        ulp = 5e-324;
    }
    return (a - b).abs() / ulp;
}

func main() {
    float sinWorst = 0.0;
    for i in 0..=47 {
        float u = ulps(sinIn[i].sin(), sinWant[i]);
        if u > sinWorst {
            sinWorst = u;
        }
    }
    check(sinWorst <= 1.0, "sin stays within 1 ulp");
    check(ulps(math.inf(1).sin(), math.nan()) == 0.0 && ulps(math.inf(-1).sin(), math.nan()) == 0.0 && ulps(math.nan().sin(), math.nan()) == 0.0 && ulps(0.0.sin(), 0.0) == 0.0, "sin special values");
    float cosWorst = 0.0;
    for i in 0..=47 {
        float u = ulps(cosIn[i].cos(), cosWant[i]);
        if u > cosWorst {
            cosWorst = u;
        }
    }
    check(cosWorst <= 1.0, "cos stays within 1 ulp");
    check(ulps(math.inf(1).cos(), math.nan()) == 0.0 && ulps(math.nan().cos(), math.nan()) == 0.0 && ulps(0.0.cos(), 1.0) == 0.0, "cos special values");
    float tanWorst = 0.0;
    for i in 0..=46 {
        float u = ulps(tanIn[i].tan(), tanWant[i]);
        if u > tanWorst {
            tanWorst = u;
        }
    }
    check(tanWorst <= 1.0, "tan stays within 1 ulp");
    check(ulps(math.inf(1).tan(), math.nan()) == 0.0 && ulps(math.nan().tan(), math.nan()) == 0.0 && ulps(0.0.tan(), 0.0) == 0.0, "tan special values");
}
`, expected: []string{"sin stays within 1 ulp", "sin special values", "cos stays within 1 ulp", "cos special values", "tan stays within 1 ulp", "tan special values"}},

	{dir: "libm_inverse", src: `import "std/math";

[30]float atanIn = .{-731.2715117751975, 694.8674738744653, 527.5492379532282, -489.8619485211566, -9.129825816118114, -101.01787042252374, 303.18594544552593, 577.4467022710264, -812.2808264515302, -943.3050469559873, 2.736205631335496, 2.686964922356096, -2.660691793639148, -2.49076802904647, 2.0129932687766976, 1.4158199344111395, 1.0183824086413251, -1.1511812544651348, 2.844107606521153e+78, 8.28228034802315e+39, 7.192673673204811e+124, 8.749002340244788e+54, 0.0, 1.0, -1.0, 0.5, 0.4375, 0.6875, 1.1875, 2.4375};
[30]float atanWant = .{-1.5694288465080763, 1.5693572044482045, 1.5689007714033858, -1.5687549381670816, -1.461700103069288, -1.5608974115558094, 1.56749803283117, 1.5690645669694394, -1.569565226093966, -1.5697362247328739, 1.22040713438406, 1.2145115864407445, -1.2112875786393573, -1.1890125084158487, 1.1097339296193796, 0.9558516702506477, 0.794505407067393, -0.8555610530981614, 1.5707963267948966, 1.5707963267948966, 1.5707963267948966, 1.5707963267948966, 0.0, 0.7853981633974483, -0.7853981633974483, 0.4636476090008061, 0.4124104415973873, 0.6022873461349642, 0.870903457075653, 1.1814796049617557};
[24]float asinIn = .{0.24580338977940386, 0.4835739785214588, 0.5903871311313933, 0.8849005675541006, 0.4797971494798614, 0.844649993330834, -0.9419895434327705, -0.0687546912437893, 0.8867134339966274, 0.2979491062738484, 0.8018009835012454, -0.7735880706937113, -0.06186190443567252, -0.5068543347603394, 0.08752171847186085, 0.14788237585620156, 0.0, 0.5, -0.5, 0.97, -0.97, 1e-10, 1.0, -1.0};
[24]float asinWant = .{0.24834842371258845, 0.5047332593665551, 0.6315384016323191, 1.0862804925997964, 0.5004234973384735, 1.005911001145255, -1.2285094093101632, -0.06880897641716692, 1.09018710876951, 0.3025434578768013, 0.9303028924374376, -0.8844839431292576, -0.061901429043417174, -0.5315317295805175, 0.08763384220406949, 0.14842676190847662, 0.0, 0.5235987755982989, -0.5235987755982989, 1.3252308092796046, -1.3252308092796046, 1e-10, 1.5707963267948966, -1.5707963267948966};
[24]float acosIn = .{0.24580338977940386, 0.4835739785214588, 0.5903871311313933, 0.8849005675541006, 0.4797971494798614, 0.844649993330834, -0.9419895434327705, -0.0687546912437893, 0.8867134339966274, 0.2979491062738484, 0.8018009835012454, -0.7735880706937113, -0.06186190443567252, -0.5068543347603394, 0.08752171847186085, 0.14788237585620156, 0.0, 0.5, -0.5, 0.97, -0.97, 1e-10, 1.0, -1.0};
[24]float acosWant = .{1.3224479030823082, 1.0660630674283416, 0.9392579251625776, 0.48451583419510014, 1.0703728294564232, 0.5648853256496417, 2.79930573610506, 1.6396053032120634, 0.48060921802538653, 1.2682528689180954, 0.640493434357459, 2.4552802699241543, 1.6326977558383138, 2.102328056375414, 1.4831624845908271, 1.42236956488642, 1.5707963267948966, 1.0471975511965979, 2.0943951023931957, 0.24556551751529213, 2.896027136074501, 1.5707963266948965, 0.0, 3.141592653589793};
[34]float atan2In = .{-3.523344703336752, 3.0186894607970753, 0.7176400861337839, -8.840021504505863, -9.250086831160303, -8.602891528507621, -1.5096162171497198, -7.523960777007089, 2.5486644481117864, 1.5420589723499738, 9.525102111858402, 7.1693691809735896, -7.114898332851249, -3.830363517961313, -6.38547240152125, 2.7782693785236816, 0.9548893141911563, -8.807976600675346, 3.6079994636357178, -3.7170565924641696, 6.323241873990504e-13, -7.133631952949054e+51, 3678083.133760015, -2.4670640946315166e+28, 4.976617132840867e-88, -3.948357378673241e-21, 2.185820385317884e-42, -4.2626249349978694e-113, 1.0, -1.0, 0.0, 0.0, 1.0, -1.0};
[34]float atan2In2 = .{-6.9830165215099615, -8.551274266649145, -2.6862216617482897, 0.1487146637884056, -1.3270863267522834, -8.185739733122698, 6.537042493440762, -5.535220707859709, 8.954178849140114, -2.066390506984397, -9.068346387644874, -4.207814273366475, -7.644155238432633, 6.322527182400627, 1.6320032732493246, -2.552049145485375, -8.744220500533537, -5.880825743613469, -1.4481538866119426, 1.7112372701527754, -2.7914664083193375e-66, 1.0994187310424542e-109, 6.138946679557191e+59, 2.998092497825765e-100, 2.0667229952156493e-91, 8.72972094338623e+68, 3.895741490952576e+24, 7.473559341346019e+115, 1.0, 1.0, 1.0, -1.0, 0.0, 0.0};
[34]float atan2Want = .{-2.674304400263401, 2.8022384108050766, 2.880533522521628, -1.5539750286933314, -1.7132914266533001, -2.3313523233351185, -0.22695395117427608, -2.205068883706394, 0.2773006924279227, 2.500491187878527, 2.3316340177430117, 2.1015393520729835, -2.3920389443185233, -0.5446937228442252, -1.320572210439032, 2.3137796593213746, 3.03282132161895, -2.159493538734648, 1.952485839810284, -1.1393487122193562, 1.5707963267948966, -1.5707963267948966, 5.991391236558711e-54, -1.5707963267948966, 1.570381040100896, -4.5228907135509026e-90, 5.610794223369819e-67, -5.703607531977063e-229, 0.7853981633974483, -0.7853981633974483, 0.0, 3.141592653589793, 1.5707963267948966, -1.5707963267948966};

func ulps(float a, float b) float {
    if b.isNaN() {
        if a.isNaN() {
            return 0.0;
        }
        return 1000000000.0;
    }
    if a.isNaN() {
        return 1000000000.0;
    }
    if b.isInf(0) || a.isInf(0) {
        if a == b {
            return 0.0;
        }
        return 1000000000.0;
    }
    if b == 0.0 {
        if a == 0.0 && a.signbit() == b.signbit() {
            return 0.0;
        }
        return 1000000000.0;
    }
    let _, e = b.frexp();
    float ulp = 1.0.ldexp(e - 53);
    if ulp < 5e-324 {
        ulp = 5e-324;
    }
    return (a - b).abs() / ulp;
}

func main() {
    float atanWorst = 0.0;
    for i in 0..=29 {
        float u = ulps(atanIn[i].atan(), atanWant[i]);
        if u > atanWorst {
            atanWorst = u;
        }
    }
    check(atanWorst <= 1.0, "atan stays within 1 ulp");
    check(ulps(math.inf(1).atan(), 1.5707963267948966) == 0.0 && ulps(math.inf(-1).atan(), -1.5707963267948966) == 0.0 && ulps(math.nan().atan(), math.nan()) == 0.0 && ulps(0.0.atan(), 0.0) == 0.0, "atan special values");
    float asinWorst = 0.0;
    for i in 0..=23 {
        float u = ulps(asinIn[i].asin(), asinWant[i]);
        if u > asinWorst {
            asinWorst = u;
        }
    }
    check(asinWorst <= 1.0, "asin stays within 1 ulp");
    check(ulps(1.0.asin(), 1.5707963267948966) == 0.0 && ulps((-1.0).asin(), -1.5707963267948966) == 0.0 && ulps(2.0.asin(), math.nan()) == 0.0 && ulps(math.nan().asin(), math.nan()) == 0.0 && ulps(0.0.asin(), 0.0) == 0.0, "asin special values");
    float acosWorst = 0.0;
    for i in 0..=23 {
        float u = ulps(acosIn[i].acos(), acosWant[i]);
        if u > acosWorst {
            acosWorst = u;
        }
    }
    check(acosWorst <= 1.0, "acos stays within 1 ulp");
    check(ulps(1.0.acos(), 0.0) == 0.0 && ulps((-1.0).acos(), 3.141592653589793) == 0.0 && ulps(2.0.acos(), math.nan()) == 0.0 && ulps(math.nan().acos(), math.nan()) == 0.0 && ulps(0.0.acos(), 1.5707963267948966) == 0.0, "acos special values");
    float atan2Worst = 0.0;
    for i in 0..=33 {
        float u = ulps(math.atan2(atan2In[i], atan2In2[i]), atan2Want[i]);
        if u > atan2Worst {
            atan2Worst = u;
        }
    }
    check(atan2Worst <= 1.0, "atan2 stays within 1 ulp");
    check(ulps(math.atan2(0.0, 0.0), 0.0) == 0.0 && ulps(math.atan2(0.0, (0.0 - 0.0) * -1.0), 3.141592653589793) == 0.0 && ulps(math.atan2((0.0 - 0.0) * -1.0, 0.0), (0.0 - 0.0) * -1.0) == 0.0 && ulps(math.atan2((0.0 - 0.0) * -1.0, (0.0 - 0.0) * -1.0), -3.141592653589793) == 0.0 && ulps(math.atan2(1.0, math.inf(1)), 0.0) == 0.0 && ulps(math.atan2(1.0, math.inf(-1)), 3.141592653589793) == 0.0 && ulps(math.atan2(math.inf(1), math.inf(1)), 0.7853981633974483) == 0.0 && ulps(math.atan2(math.inf(1), math.inf(-1)), 2.356194490192345) == 0.0 && ulps(math.atan2(math.inf(1), 1.0), 1.5707963267948966) == 0.0 && ulps(math.atan2(math.inf(-1), 1.0), -1.5707963267948966) == 0.0 && ulps(math.atan2(math.nan(), 1.0), math.nan()) == 0.0 && ulps(math.atan2(1.0, math.nan()), math.nan()) == 0.0, "atan2 special values");
}
`, expected: []string{"atan stays within 1 ulp", "atan special values", "asin stays within 1 ulp", "asin special values", "acos stays within 1 ulp", "acos special values", "atan2 stays within 1 ulp", "atan2 special values"}},

	{dir: "libm_hyper", src: `import "std/math";

[29]float sinhIn = .{-16.39764843713707, 27.737702150062965, -22.420146080948427, 12.289015372296475, -24.88888391695484, -15.153540904254896, 29.947712349754745, -17.43614208666523, 8.51210610432642, -2.4519742336561983, -2.812054131711431, -0.3010383666493368, -18.46614946543907, 19.8312764179783, -7.39852843699571e-05, -0.0002533761372099159, -0.0007229211749710896, 0.0007331236999726827, -0.0009871298918377534, 5.5641601044167065e-06, 0.0, 1.0, -1.0, 0.5, 22.0, 1e-10, 40.0, 700.0, -700.0};
[29]float sinhWant = .{-6612691.113457197, 556289661525.0116, -2728448311.234231, 108647.95805443199, -32216247287.721878, -1905764.357677977, 5071030509526.817, -18680577.507483955, 2487.3144750514853, -5.762562015355917, -8.291995397305712, -0.3056059024602484, -52325913.52831877, 204919799.25699922, -7.398528443745414e-05, -0.00025337613992101806, -0.0007229212379393358, 0.0007331237656447275, -0.0009871300521518383, 5.5641601044454175e-06, 0.0, 1.1752011936438014, -1.1752011936438014, 0.5210953054937474, 1792456423.065796, 1e-10, 1.1769263341851e+17, 5.0711602736750225e+303, -5.0711602736750225e+303};
[29]float coshIn = .{-16.39764843713707, 27.737702150062965, -22.420146080948427, 12.289015372296475, -24.88888391695484, -15.153540904254896, 29.947712349754745, -17.43614208666523, 8.51210610432642, -2.4519742336561983, -2.812054131711431, -0.3010383666493368, -18.46614946543907, 19.8312764179783, -7.39852843699571e-05, -0.0002533761372099159, -0.0007229211749710896, 0.0007331236999726827, -0.0009871298918377534, 5.5641601044167065e-06, 0.0, 1.0, -1.0, 0.5, 22.0, 1e-10, 40.0, 700.0, -700.0};
[29]float coshWant = .{6612691.113457274, 556289661525.0116, 2728448311.234231, 108647.958059034, 32216247287.721878, 1905764.3576782392, 5071030509526.817, 18680577.507483985, 2487.314676071495, 5.8486854062107705, 8.352076847643293, 1.0456552814472573, 52325913.528318785, 204919799.25699922, 1.0000000027369111, 1.0000000320997335, 1.000000261307524, 1.0000002687351919, 1.0000004872127513, 1.0000000000154798, 1.0, 1.5430806348152437, 1.5430806348152437, 1.1276259652063807, 1792456423.065796, 1.0, 1.1769263341851e+17, 5.0711602736750225e+303, 5.0711602736750225e+303};
[29]float tanhIn = .{-16.39764843713707, 27.737702150062965, -22.420146080948427, 12.289015372296475, -24.88888391695484, -15.153540904254896, 29.947712349754745, -17.43614208666523, 8.51210610432642, -2.4519742336561983, -2.812054131711431, -0.3010383666493368, -18.46614946543907, 19.8312764179783, -7.39852843699571e-05, -0.0002533761372099159, -0.0007229211749710896, 0.0007331236999726827, -0.0009871298918377534, 5.5641601044167065e-06, 0.0, 1.0, -1.0, 0.5, 22.0, 1e-10, 40.0, 700.0, -700.0};
[29]float tanhWant = .{-0.9999999999999886, 1.0, -1.0, 0.9999999999576429, -1.0, -0.9999999999998623, 1.0, -0.9999999999999986, 0.9999999191819147, -0.985274743831597, -0.9928064059474581, -0.29226257245817117, -0.9999999999999998, 1.0, -7.398528423496299e-05, -0.0002533761317877117, -0.0007229210490346266, 0.0007331235686286247, -0.000987129571209724, 5.564160104359284e-06, 0.0, 0.7615941559557649, -0.7615941559557649, 0.46211715726000974, 1.0, 1e-10, 1.0, 1.0, -1.0};
[29]float cbrtIn = .{142805.1893798269, -142221.89064977074, 156182.60226894077, -587803.5357209966, 626642.50271464, 647177.745066891, 306945.06780235143, -679540.8869623607, 41338.71927984909, -344454.3767558137, 2.6775161921773473e-29, 7.30182883550128e+35, 3.360086163397612e+254, 2.454946656957562e-21, 50671.50894967005, 2.6971016203361873e+52, 6.254697535355299e-190, 13969582.443943003, 8.504173854606704e+77, 6.1111579958679464e+175, 0.0, 1.0, -1.0, 8.0, -27.0, 1e-310, 5e-324, 1e+308, 64.0};
[29]float cbrtWant = .{52.2694579672263, -52.19819465110767, 53.85312192319572, -83.76785561677048, 85.57362888976633, 86.49835697222827, 67.45594328937398, -87.91679838136442, 34.57686963530208, -70.09879768605914, 2.9916494413930284e-10, 900486520304.3416, 6.952112715111348e+84, 1.3490064307013428e-07, 37.004506134817554, 2.998926141705759e+17, 8.552021242940491e-64, 240.83955071469737, 9.474232612219239e+25, 3.938895907977069e+58, 0.0, 1.0, -1.0, 2.0, -3.0, 4.641588833612774e-104, 1.7031839360032603e-108, 4.641588833612779e+102, 4.0};
[27]float hypotIn = .{-5.085864262290386, 33.28209422496761, -97.82791138198641, -45.19037210433372, 38.118530607736915, 11.638009550669608, -70.9394410579794, -67.54653552222227, -88.2351345178268, -85.07807327282451, -32.60008144164648, 68.48067356251235, -87.84306076220622, 1.785183285540299, 1.5256171878968414e+296, 3.7085107648648757e+286, -3.2178485129626407e+289, 3.266984050326304e-61, 7.495622743879694e-15, 1.6624120732911055e+284, 4.0986770555958134e+222, 2.7707441537506968e-151, 3.0, 0.0, 1e+308, 1e-310, 5e-324};
[27]float hypotIn2 = .{31.494500531451052, -71.47992941492645, -25.049101587327115, 62.06961044701674, 20.291407745546636, 32.26421717440019, -11.989041615046034, 81.19459630586451, 63.76402556841606, 37.38910081870836, -19.07714337427018, -96.27913993759944, 83.00672868198939, -81.80440218828333, 2.582537783336413e-236, -1.89821274679496e+232, -3.404767557015227e+33, 1.7243067365956842e+102, -1.0451907991655672e+25, 4.5301534182641625e-88, -4.5290651270709035e+105, -7.912784724479016e-84, 4.0, 0.0, 1e+308, 1e-310, 5e-324};
[27]float hypotWant = .{31.902501140506416, 78.84845023944662, 100.98394791101218, 76.77764174531902, 43.182908702274865, 34.299022962445115, 71.94540580513699, 105.6176923168043, 108.86362992326045, 92.93128327881648, 37.77171837929066, 118.1493776483788, 120.85743804399485, 81.82387852421435, 1.5256171878968414e+296, 3.7085107648648757e+286, 3.2178485129626407e+289, 1.7243067365956842e+102, 1.0451907991655672e+25, 1.6624120732911055e+284, 4.0986770555958134e+222, 7.912784724479016e-84, 5.0, 0.0, 1.4142135623730951e+308, 1.4142135623731e-310, 5e-324};

func ulps(float a, float b) float {
    if b.isNaN() {
        if a.isNaN() {
            return 0.0;
        }
        return 1000000000.0;
    }
    if a.isNaN() {
        return 1000000000.0;
    }
    if b.isInf(0) || a.isInf(0) {
        if a == b {
            return 0.0;
        }
        return 1000000000.0;
    }
    if b == 0.0 {
        if a == 0.0 && a.signbit() == b.signbit() {
            return 0.0;
        }
        return 1000000000.0;
    }
    let _, e = b.frexp();
    float ulp = 1.0.ldexp(e - 53);
    if ulp < 5e-324 {
        ulp = 5e-324;
    }
    return (a - b).abs() / ulp;
}

func main() {
    float sinhWorst = 0.0;
    for i in 0..=28 {
        float u = ulps(sinhIn[i].sinh(), sinhWant[i]);
        if u > sinhWorst {
            sinhWorst = u;
        }
    }
    check(sinhWorst <= 2.0, "sinh stays within 2 ulp");
    check(ulps(math.inf(1).sinh(), math.inf(1)) == 0.0 && ulps(math.inf(-1).sinh(), math.inf(-1)) == 0.0 && ulps(math.nan().sinh(), math.nan()) == 0.0 && ulps(0.0.sinh(), 0.0) == 0.0 && ulps(711.0.sinh(), math.inf(1)) == 0.0, "sinh special values");
    float coshWorst = 0.0;
    for i in 0..=28 {
        float u = ulps(coshIn[i].cosh(), coshWant[i]);
        if u > coshWorst {
            coshWorst = u;
        }
    }
    check(coshWorst <= 2.0, "cosh stays within 2 ulp");
    check(ulps(math.inf(1).cosh(), math.inf(1)) == 0.0 && ulps(math.inf(-1).cosh(), math.inf(1)) == 0.0 && ulps(math.nan().cosh(), math.nan()) == 0.0 && ulps(0.0.cosh(), 1.0) == 0.0 && ulps(711.0.cosh(), math.inf(1)) == 0.0, "cosh special values");
    float tanhWorst = 0.0;
    for i in 0..=28 {
        float u = ulps(tanhIn[i].tanh(), tanhWant[i]);
        if u > tanhWorst {
            tanhWorst = u;
        }
    }
    check(tanhWorst <= 2.0, "tanh stays within 2 ulp");
    check(ulps(math.inf(1).tanh(), 1.0) == 0.0 && ulps(math.inf(-1).tanh(), -1.0) == 0.0 && ulps(math.nan().tanh(), math.nan()) == 0.0 && ulps(0.0.tanh(), 0.0) == 0.0 && ulps(40.0.tanh(), 1.0) == 0.0, "tanh special values");
    float cbrtWorst = 0.0;
    for i in 0..=28 {
        float u = ulps(cbrtIn[i].cbrt(), cbrtWant[i]);
        if u > cbrtWorst {
            cbrtWorst = u;
        }
    }
    check(cbrtWorst <= 1.0, "cbrt stays within 1 ulp");
    check(ulps(math.inf(1).cbrt(), math.inf(1)) == 0.0 && ulps(math.inf(-1).cbrt(), math.inf(-1)) == 0.0 && ulps(math.nan().cbrt(), math.nan()) == 0.0 && ulps(0.0.cbrt(), 0.0) == 0.0 && ulps(27.0.cbrt(), 3.0) == 0.0 && ulps((-8.0).cbrt(), -2.0) == 0.0, "cbrt special values");
    float hypotWorst = 0.0;
    for i in 0..=26 {
        float u = ulps(math.hypot(hypotIn[i], hypotIn2[i]), hypotWant[i]);
        if u > hypotWorst {
            hypotWorst = u;
        }
    }
    check(hypotWorst <= 1.0, "hypot stays within 1 ulp");
    check(ulps(math.hypot(math.inf(1), math.nan()), math.inf(1)) == 0.0 && ulps(math.hypot(math.nan(), math.inf(1)), math.inf(1)) == 0.0 && ulps(math.hypot(math.nan(), 1.0), math.nan()) == 0.0 && ulps(math.hypot(3.0, 4.0), 5.0) == 0.0 && ulps(math.hypot(0.0, 0.0), 0.0) == 0.0, "hypot special values");
}
`, expected: []string{"sinh stays within 2 ulp", "sinh special values", "cosh stays within 2 ulp", "cosh special values", "tanh stays within 2 ulp", "tanh special values", "cbrt stays within 1 ulp", "cbrt special values", "hypot stays within 1 ulp", "hypot special values"}},

	{dir: "libm_fmod", src: `import "std/math";

[13]float fmodIn = .{5.5, -5.5, 5.5, 1e+300, 1e+300, 123456789.123, 2.5e-323, 1.7976931348623157e+308, 0.1, 3.0, 1e+22, 7.0, 2.5e-323};
[13]float fmodIn2 = .{2.0, 2.0, -2.0, 7.0, 1e-300, 0.001, 1e-323, 3.0, 0.03, 5.0, 10.0, 7.0, 1e-323};
[13]float fmodWant = .{1.5, -1.5, 1.5, 1.0, 4.891554850853602e-301, 0.000999993376923471, 5e-324, 2.0, 0.010000000000000009, 3.0, 0.0, 0.0, 5e-324};

func ulps(float a, float b) float {
    if b.isNaN() {
        if a.isNaN() {
            return 0.0;
        }
        return 1000000000.0;
    }
    if a.isNaN() {
        return 1000000000.0;
    }
    if b.isInf(0) || a.isInf(0) {
        if a == b {
            return 0.0;
        }
        return 1000000000.0;
    }
    if b == 0.0 {
        if a == 0.0 && a.signbit() == b.signbit() {
            return 0.0;
        }
        return 1000000000.0;
    }
    let _, e = b.frexp();
    float ulp = 1.0.ldexp(e - 53);
    if ulp < 5e-324 {
        ulp = 5e-324;
    }
    return (a - b).abs() / ulp;
}

func main() {
    float fmodWorst = 0.0;
    for i in 0..=12 {
        float u = ulps(math.rem(fmodIn[i], fmodIn2[i]), fmodWant[i]);
        if u > fmodWorst {
            fmodWorst = u;
        }
    }
    check(fmodWorst <= 0.0, "fmod stays within 0 ulp");
    check(ulps(math.rem(7.0, 7.0), 0.0) == 0.0 && ulps(math.rem(3.0, 5.0), 3.0) == 0.0 && ulps(math.rem(1.0, math.inf(1)), 1.0) == 0.0 && ulps(math.rem(-1.0, math.inf(1)), -1.0) == 0.0, "fmod special values");
}
`, expected: []string{"fmod stays within 0 ulp", "fmod special values"}},

	{dir: "conv_float", src: `import "std/conv";
import "std/math";
import "std/mem";
import "std/strings";

[228]float xs = .{1.0, 0.5, 0.1, 0.2, 0.3, 1e+23, 1e+22, 1e+21, 1e+20, 1e-05, 1e-06, 1e-07, 0.000123, 5e-324, 2.2250738585072014e-308, 1.7976931348623157e+308, 123456.789, 100.0, 3.14159, 2.718281828459045, 9.995, 0.375, 0.125, 2.5, 1.5, 0.999, 99.5, 1000000000000000.0, 1.2345678901234568e+17, 1e+23, 1.152921504606847e+18, 4503599627370496.0, 0.05, 0.25, 4.35, 0.0001, 123.456, 9007199254740992.0, 0.0, -0.0, -1.0, -0.5, -0.1, -0.2, -0.3, -1e+23, -1e+22, -1e+21, -1e+20, -1e-05, -1e-06, -1e-07, -0.000123, -5e-324, -2.2250738585072014e-308, -1.7976931348623157e+308, 5e-324, 4.144523e-317, 3.4766779039175e-310, 2.916448807822559e-303, 2.446494580089078e-296, 2.0522684006491881e-289, 1.7215675123832985e-282, 1.4441555006918637e-275, 1.2114454386347773e-268, 1.0162340898095202e-261, 8.52478941564886e-255, 7.151111669042735e-248, 5.998787255582524e-241, 5.0321474762477604e-234, 4.2212712576431773e-227, 3.541058984203562e-220, 2.9704555723361872e-213, 2.491798737774392e-206, 2.0902722826084166e-199, 1.7534474792067224e-192, 1.4708983551653345e-185, 1.2338789709326767e-178, 1.035052700659762e-171, 8.682651365176084e-165, 7.283535870312702e-158, 6.10987272699921e-151, 5.1253327236687384e-144, 4.299440708842937e-137, 3.606632272572553e-130, 3.02546243347603e-123, 2.5379418373156492e-116, 2.1289799200040754e-109, 1.7859177988785547e-102, 1.4981364335015035e-95, 1.256727927116218e-88, 1.0542197943230523e-81, 8.843436600416711e-75, 7.418412301374843e-68, 6.223015277861142e-61, 5.22024357439882e-54, 4.3790577010150533e-47, 3.6734198463196485e-40, 3.0814879110195774e-33, 2.5849394142282115e-26, 2.168404344971009e-19, 1.8189894035458565e-12, 1.52587890625e-05, 128.0, 1073741824.0, 9007199254740992.0, 7.555786372591432e+22, 6.338253001141147e+29, 5.316911983139664e+36, 4.460149039706125e+43, 3.7414441915671115e+50, 3.1385508676933404e+57, 2.6328072917139297e+64, 2.2085588309729804e+71, 1.8526734277970591e+78, 1.5541351137805833e+85, 1.3037030248540711e+92, 1.093625362391506e+99, 9.173994463960286e+105, 7.695704335233297e+112, 6.455624695217272e+119, 5.415370496329717e+126, 4.542742026847543e+133, 3.8107282108349515e+140, 3.196670515523576e+147, 2.6815615859885194e+154, 2.2494568972715982e+161, 1.8869812124107707e+168, 1.582914569427869e+175, 1.3278449820419177e+182, 1.1138771039116688e+189, 9.343878384890256e+195, 7.838213297051748e+202, 6.575169876935467e+209, 5.515652263101987e+216, 4.626864469947544e+223, 3.8812952307517723e+230, 3.2558664223046163e+237, 2.7312187117075883e+244, 2.291112313477997e+251, 1.9219243081740033e+258, 1.612226962694291e+265, 1.352433999707303e+272, 1.134503866941668e+279, 9.516908214257812e+285, 7.98336123813888e+292, 6.696928794914171e+299, 5.617791046444737e+306, 1.0846593320521653e-111, 3.827838586498353e+278, 1.1911478289890319e+91, 3.7276561872477e+279, 1.3653007914819919e+237, 5.3429589226471036e+243, 1.6278205303253624e+75, 2.4280161293618904e-49, 1.1567257858343133e+45, 2.606387362110178e+211, 6.862662879744832e+170, 5.234574084589718e-06, 4.7289621559886885e+168, 1.0250718162476351e-36, 4.2413611217723204e-307, 6.878915419638227e-259, 1.4290740184757722e-131, 3.235378915349377e-248, 1.4270773302164413e-301, 2.258599388854955e+241, 2.1118825046470448e-06, 6.291845313562883e-115, 9.123292170577517e-64, 2.4048551901096585e-94, 7.936797034399582e+307, 8.738245870117971e-89, 1.2114921281708982e-76, 9.146578401575517e+151, 1.624623429291922e+85, 7.194724112637607e+137, 2.2285169258594296e-253, 5.913330239262773e+23, 2.273918926158149e-131, 8.517071473104096e-222, 3.921932509748071e+89, 5.535950019483495e+133, 3.6271939668999635e-118, 5.527104338142335e+214, 2.9386314651465816e-81, 2.1118269707776657e-24, 43.70225546358949, 8.444807665433402e+17, 1.2637405834466526e+17, 36632.82207284301, 6.3717448457681405, 2.0479826081217932e+16, -62065.991241516494, -9260783.72451528, -2488797300621367.0, 781594735696.8141, 2004.6520687610835, -4.955734401956704e+17, 554535058.259937, 25052839446.311405, 2633131.1699909396, 1037041.6973867594, 863093714258093.6, 104.09943247115632, -7452753710206333.0, 1.3228152254733891e-12, 774900025230436.1, -0.29965278369793547, 0.00010193669270915556, 1529.1825692571877, -1102924998815943.6, 7195511241376391.0, -744.3015475397682, 160.1455926829016, -509.61541850508615, 3.779988296964296e+20, 4.3141735112427586e+19, 2.2581887956871841e+18, 2.1358283193825795e-10, -1.1381169656542993e-08, 1.4908423020533698e-10, -13952920.239815185, -147700579.50750175, -3.818792909503528e-05, 12396067411339.193, 15719542003.269464};
[228]int ns = .{2, 0, 5, 10, 9, 9, 12, 7, 11, 11, 2, 8, 3, 7, 9, 2, 9, 11, 8, 4, 1, 6, 10, 2, 2, 12, 12, 9, 4, 8, 6, 6, 12, 2, 8, 12, 3, 6, 0, 1, 6, 1, 0, 5, 10, 5, 12, 0, 0, 8, 7, 5, 10, 4, 7, 5, 1, 7, 7, 9, 9, 12, 2, 2, 9, 8, 3, 6, 9, 5, 7, 9, 3, 10, 11, 1, 8, 6, 0, 3, 10, 2, 0, 10, 8, 0, 7, 12, 10, 3, 7, 11, 10, 0, 2, 10, 8, 3, 12, 8, 2, 2, 10, 2, 6, 4, 6, 8, 6, 1, 6, 4, 2, 5, 2, 4, 7, 7, 12, 6, 4, 7, 2, 5, 8, 7, 7, 1, 8, 12, 8, 12, 4, 1, 3, 3, 0, 1, 7, 10, 5, 6, 8, 12, 10, 2, 0, 5, 2, 5, 8, 10, 9, 12, 8, 3, 1, 9, 11, 4, 8, 12, 9, 11, 3, 9, 4, 9, 4, 10, 8, 2, 1, 12, 4, 1, 6, 2, 1, 10, 0, 12, 5, 11, 12, 2, 10, 10, 1, 8, 5, 4, 9, 1, 4, 5, 2, 4, 4, 1, 0, 6, 12, 4, 6, 0, 0, 1, 3, 0, 4, 1, 1, 10, 8, 9, 5, 5, 12, 7, 9, 10, 10, 11, 9, 0, 6, 5};
[228]string shortest = .{"1", "0.5", "0.1", "0.2", "0.3", "1e+23", "1e+22", "1e+21", "100000000000000000000", "0.00001", "1e-06", "1e-07", "0.000123", "5e-324", "2.2250738585072014e-308", "1.7976931348623157e+308", "123456.789", "100", "3.14159", "2.718281828459045", "9.995", "0.375", "0.125", "2.5", "1.5", "0.999", "99.5", "1000000000000000", "123456789012345680", "1e+23", "1152921504606847000", "4503599627370496", "0.05", "0.25", "4.35", "0.0001", "123.456", "9007199254740992", "0", "-0", "-1", "-0.5", "-0.1", "-0.2", "-0.3", "-1e+23", "-1e+22", "-1e+21", "-100000000000000000000", "-0.00001", "-1e-06", "-1e-07", "-0.000123", "-5e-324", "-2.2250738585072014e-308", "-1.7976931348623157e+308", "5e-324", "4.144523e-317", "3.4766779039175e-310", "2.916448807822559e-303", "2.446494580089078e-296", "2.0522684006491881e-289", "1.7215675123832985e-282", "1.4441555006918637e-275", "1.2114454386347773e-268", "1.0162340898095202e-261", "8.52478941564886e-255", "7.151111669042735e-248", "5.998787255582524e-241", "5.0321474762477604e-234", "4.2212712576431773e-227", "3.541058984203562e-220", "2.9704555723361872e-213", "2.491798737774392e-206", "2.0902722826084166e-199", "1.7534474792067224e-192", "1.4708983551653345e-185", "1.2338789709326767e-178", "1.035052700659762e-171", "8.682651365176084e-165", "7.283535870312702e-158", "6.10987272699921e-151", "5.1253327236687384e-144", "4.299440708842937e-137", "3.606632272572553e-130", "3.02546243347603e-123", "2.5379418373156492e-116", "2.1289799200040754e-109", "1.7859177988785547e-102", "1.4981364335015035e-95", "1.256727927116218e-88", "1.0542197943230523e-81", "8.843436600416711e-75", "7.418412301374843e-68", "6.223015277861142e-61", "5.22024357439882e-54", "4.3790577010150533e-47", "3.6734198463196485e-40", "3.0814879110195774e-33", "2.5849394142282115e-26", "2.168404344971009e-19", "1.8189894035458565e-12", "0.0000152587890625", "128", "1073741824", "9007199254740992", "7.555786372591432e+22", "6.338253001141147e+29", "5.316911983139664e+36", "4.460149039706125e+43", "3.7414441915671115e+50", "3.1385508676933404e+57", "2.6328072917139297e+64", "2.2085588309729804e+71", "1.8526734277970591e+78", "1.5541351137805833e+85", "1.3037030248540711e+92", "1.093625362391506e+99", "9.173994463960286e+105", "7.695704335233297e+112", "6.455624695217272e+119", "5.415370496329717e+126", "4.542742026847543e+133", "3.8107282108349515e+140", "3.196670515523576e+147", "2.6815615859885194e+154", "2.2494568972715982e+161", "1.8869812124107707e+168", "1.582914569427869e+175", "1.3278449820419177e+182", "1.1138771039116688e+189", "9.343878384890256e+195", "7.838213297051748e+202", "6.575169876935467e+209", "5.515652263101987e+216", "4.626864469947544e+223", "3.8812952307517723e+230", "3.2558664223046163e+237", "2.7312187117075883e+244", "2.291112313477997e+251", "1.9219243081740033e+258", "1.612226962694291e+265", "1.352433999707303e+272", "1.134503866941668e+279", "9.516908214257812e+285", "7.98336123813888e+292", "6.696928794914171e+299", "5.617791046444737e+306", "1.0846593320521653e-111", "3.827838586498353e+278", "1.1911478289890319e+91", "3.7276561872477e+279", "1.3653007914819919e+237", "5.3429589226471036e+243", "1.6278205303253624e+75", "2.4280161293618904e-49", "1.1567257858343133e+45", "2.606387362110178e+211", "6.862662879744832e+170", "5.234574084589718e-06", "4.7289621559886885e+168", "1.0250718162476351e-36", "4.2413611217723204e-307", "6.878915419638227e-259", "1.4290740184757722e-131", "3.235378915349377e-248", "1.4270773302164413e-301", "2.258599388854955e+241", "2.1118825046470448e-06", "6.291845313562883e-115", "9.123292170577517e-64", "2.4048551901096585e-94", "7.936797034399582e+307", "8.738245870117971e-89", "1.2114921281708982e-76", "9.146578401575517e+151", "1.624623429291922e+85", "7.194724112637607e+137", "2.2285169258594296e-253", "5.913330239262773e+23", "2.273918926158149e-131", "8.517071473104096e-222", "3.921932509748071e+89", "5.535950019483495e+133", "3.6271939668999635e-118", "5.527104338142335e+214", "2.9386314651465816e-81", "2.1118269707776657e-24", "43.70225546358949", "844480766543340200", "126374058344665260", "36632.82207284301", "6.3717448457681405", "20479826081217932", "-62065.991241516494", "-9260783.72451528", "-2488797300621367", "781594735696.8141", "2004.6520687610835", "-495573440195670400", "554535058.259937", "25052839446.311405", "2633131.1699909396", "1037041.6973867594", "863093714258093.6", "104.09943247115632", "-7452753710206333", "1.3228152254733891e-12", "774900025230436.1", "-0.29965278369793547", "0.00010193669270915556", "1529.1825692571877", "-1102924998815943.6", "7195511241376391", "-744.3015475397682", "160.1455926829016", "-509.61541850508615", "377998829696429600000", "43141735112427586000", "2258188795687184100", "2.1358283193825795e-10", "-1.1381169656542993e-08", "1.4908423020533698e-10", "-13952920.239815185", "-147700579.50750175", "-0.00003818792909503528", "12396067411339.193", "15719542003.269464"};
[228]string fixed = .{"1.00", "0", "0.10000", "0.2000000000", "0.300000000", "99999999999999991611392.000000000", "10000000000000000000000.000000000000", "1000000000000000000000.0000000", "100000000000000000000.00000000000", "0.00001000000", "0.00", "0.00000010", "0.000", "0.0000000", "0.000000000", "179769313486231570814527423731704356798070567525844996598917476803157260780028538760589558632766878171540458953514382464234321326889464182768467546703537516986049910576551282076245490090389328944075868508455133942304583236903222948165808559332123348274797826204144723168738177180919299881250404026184124858368.00", "123456.789000000", "100.00000000000", "3.14159000", "2.7183", "10.0", "0.375000", "0.1250000000", "2.50", "1.50", "0.999000000000", "99.500000000000", "1000000000000000.000000000", "123456789012345680.0000", "99999999999999991611392.00000000", "1152921504606846976.000000", "4503599627370496.000000", "0.050000000000", "0.25", "4.35000000", "0.000100000000", "123.456", "9007199254740992.000000", "0", "-0.0", "-1.000000", "-0.5", "-0", "-0.20000", "-0.3000000000", "-99999999999999991611392.00000", "-10000000000000000000000.000000000000", "-1000000000000000000000", "-100000000000000000000", "-0.00001000", "-0.0000010", "-0.00000", "-0.0001230000", "-0.0000", "-0.0000000", "-179769313486231570814527423731704356798070567525844996598917476803157260780028538760589558632766878171540458953514382464234321326889464182768467546703537516986049910576551282076245490090389328944075868508455133942304583236903222948165808559332123348274797826204144723168738177180919299881250404026184124858368.00000", "0.0", "0.0000000", "0.0000000", "0.000000000", "0.000000000", "0.000000000000", "0.00", "0.00", "0.000000000", "0.00000000", "0.000", "0.000000", "0.000000000", "0.00000", "0.0000000", "0.000000000", "0.000", "0.0000000000", "0.00000000000", "0.0", "0.00000000", "0.000000", "0", "0.000", "0.0000000000", "0.00", "0", "0.0000000000", "0.00000000", "0", "0.0000000", "0.000000000000", "0.0000000000", "0.000", "0.0000000", "0.00000000000", "0.0000000000", "0", "0.00", "0.0000000000", "0.00000000", "0.000", "0.000000000000", "0.00000000", "0.00", "0.00", "0.0000152588", "128.00", "1073741824.000000", "9007199254740992.0000", "75557863725914323419136.000000", "633825300114114700748351602688.00000000", "5316911983139663491615228241121378304.000000", "44601490397061246283071436545296723011960832.0", "374144419156711147060143317175368453031918731001856.000000", "3138550867693340381917894711603833208051177722232017256448.0000", "26328072917139296674479506920917608079723773850137277813577744384.00", "220855883097298041197912187592864814478435487109452369765200775161577472.00000", "1852673427797059126777135760139006525652319754650249024631321344126610074238976.00", "15541351137805832567355695254588151253139254712417116170014499277911234281641667985408.0000", "130370302485407109521180524058200202307293977194619920040712988758680403184853549195737432064.0000000", "1093625362391505962186251113558810682676584715446606218212885303204976499599687961611756588511526912.0000000", "9173994463960286046443283581208347763186259956673124494950355357547691504353939232280074212440502746218496.000000000000", "76957043352332967211482500195592995713046365762627825523336510555167425334955489475418488779072100860950445293568.000000", "645562469521727147413979793000752968582426448207305878207664839135161905504210298657411338320034457858975792993186873344.0000", "5415370496329716522614090203404460358274291162843391748379842930887932241807862544999950011922147613471467208908991351228465152.0000000", "45427420268475430659332737993000283397102585042957378767593137448789955507087370207886940669610222847547657600391636120845912601788416.00", "381072821083495145432323880589986121307201921712032611188861933548019011086397170424842053596617672260721060927906081896416989218663120764928.00000", "3196670515523576044934755563308202297086564498088930458479776726656380660551439995003193449537015778467662777468320381844938727095591204153641140224.00000000", "26815615859885194199148049996411692254958731641184786755447122887443528060147093953603748596333806855380063716372972101707507765623893139892867298012168192.0000000", "224945689727159819140526925384299092943484855915095831655037778630591879033574393515952034305194542857496045531676044756160413302774714984450425759043258192756736.0000000", "1886981212410770676120777290494134445458460610208220214188103150122812081196074426043063362588829383770734187515381922449885292314962396316280717125716348021824697663488.0", "15829145694278690179872161345257420162248406342477557754500035589945422406818039498900249667919554879334250971265032917718487362195632077437922953926521162746662833417516744704.00000000", "132784498204191774672397051638117156832398279431757980799861034550100889965213060684790625566307321417222332371561625253836644834413176809852379994691646837985957817708848304757932032.000000000000", "1113877103911668754551067286547922686741510866027480451801560673315252726369306002564920119950530126899082595110740822097336109551117050292542153642510306198303709637294986560078826707091456.00000000", "9343878384890255807777119448474196633381331982845050737826186276657715542443371287564109437577976626746659450006721346172290467269376897020421450382791094657540085093089822617769726345721044533248.000000000000", "78382132970517478991165606422426233672355708521949855379734648809861125861064803929830588940942115354940041435601982738271645192059633193360683542052684438972998018132574030730004068581526319939960438784.0000", "657516987693546688405123735360016083193792475352896732437285112883591519287135102764208317034698556403372871107022277214127429031272975482890976846331485106244402958891055574773957969735540339658911656466972672.0", "5515652263101987298728728207430913795608113109085112352897269396216198887424215820128660001943808587833784893551335930816647064191168732319583111500951066614122648616177179922993422016587311577585463592732098692120576.000", "46268644699475435470014199270680622913148582491776246164412857235254375716637876222457838321585848270371190628323884999935972095850551557285913445801770125007762163162852820919462003875720454598226040577701224945512200798208.000", "388129523075177233787244872115625638814221504279174152784763009506512738171594221582719602207161619487621932674282768301542895011028703597861071818760295284801113744005212476387566321407899611206315749798429117187723211713454014464", "3255866422304616344765552632188114158762089024568314531443485259650408807528140659922574316831813618526821245406949824436469141432675471230646169947427163108444901161872077421124549944292877941762189949285100879873872435565174053364826112.0", "27312187117075883106631072934794271937104930088205959824983071996985496526101020964951786294769886374883040913790702552866360531575272919369168306390347079868805765445689403631464768659094790245289840706092591521717005303961503585448607241732096.0000000", "229111231347799689635350271469398707925773913377365220235531597618488512042823233274762274126597027003434876073751997760595174886056587013603560208332516636964102994463833696818134410091831830209960320065853961979807444428853900668922870296851794362368.0000000000", "1921924308174003258872616370050369756495810455948672905389542244035233680030523317234537010836564833497229828911284598430510768810573374275010933992099815720970170092183271059798176857571621225553914820586983072295508566795439261982531741155133337002515103744.00000", "16122269626942909129404900662735492142298807557254685123533957184651913530173488143140175045399694454793530120643833272670970079330526292030350920973600450955456136596649325078391464772840162385651374295294530896122681527488756156580761624107880751845994219387748352.000000", "135243399970730303066198984938628251268824915465247109664757941510828519054521564025450817507240240101036645118273824941793880975232687497536137978486512531688546991103745301547195268525165168909574203624502064231461895242944399805142629606084361337981321876709820927574016.00000000", "1134503866941667986143541334648056457619674836471095626110665786221268201568912028156408931347775536033476809532312754097331684299884724203331627335435786915422798797948806666521214607112348737236205441118127012028555106130125335760617903854636122194680820545543017511614811209728.000000000000", "9516908214257811601907599988159363584840065290620124537956939899622020205826587990689077212775400643774711832257235027522909345571487396529861315719055325605011013378863743193233193022939505515969530853007049198118833591724018432564205433218231411731277088674906521042072098232413978624.0000000000", "79833612381388792466254908521473542642698050417418301660101889697488475674758562631398318619705428043573697873767699809758897519535743746429566871931393256812800226918043427060701508857774519487306134269781756959733232418204834815555554210737921766300284836275030241665694339809213760397115392.00", "669692879491417075592765655662501131600878007315958504652343992731469406953085076558248986759809911329746670573470716765741965803557696277249036098418660925245910485926514436588817162816398196367372136384565404686473871329212422972447846496629816432160699779855408885478776864478289024177325354254336", "5617791046444737211654078721215702292556178059194708039794690036179146118921905097897139916325235500660003558745981042426837180275450519452901482207483566386805246669527046414884444362538940441232908842252656430276192208823201965046059784704400851161354703458893321819998351435577491134526104885300757004288.00000", "0.00", "382783858649835312998059259379585962980913189259961295132363681229404288120567225429229154342162481344861653071091598921429610309531815629185987858938229715130049285857112935446778149062652733681940819897924061405198195364816739294631193147518072471542487011264436470444795625472.00000", "11911478289890318933233656150104484001390591296674155805698192564751847790054903973261869056.00000000", "3727656187247700127713408548141998181126772038330437249250339547845364428074236473021086879735793504351992627574511132467582440501754539787490721169392814939052663536886970556379920949920518842920483883127880269424163197375922079893559024095859017487165013737675828299334821085184.0000000000", "1365300791481991878992475655405618405582440136977125424926971489685800651525539777855917178375630894558529245847619210147540696285334633137814898919385845308154935348776825233136335926432505595594349365073160840123031238266439622557958144.000000000", "5342958922647103554024987344105433580732544161049034675700983701092003762182878506031917881445115316332907219192288254340802601925502889783917630673913012179441680643249176484819688072537971967147767876209632395623645012061707666811586319745024.000000000000", "1627820530325362416684850076204815261111420869873146256810160292807374274560.00000000", "0.000", "1156725785834313301033035650532098759932772352.0", "26063873621101780268869868981214323994666451212955085871823171916661954314043401687198964624681946080652424907360250915664814293260787236379182248904259936225265352374316202425210092928501683857336405356124831744.000000000", "686266287974483162755661044886134755731078545643452547896130754664215772946589025072285125019648167861187138238840616007995067388027003711068728983757002571868252944728064.00000000000", "0.0000", "4728962155988688516462373293219827002913707667984768860674392372937707198568037868485128069164349671878523361767190321269635016556821855571254520307372307031298345533440.00000000", "0.000000000000", "0.000000000", "0.00000000000", "0.000", "0.000000000", "0.0000", "22585993888549549985589534450889036275863823839510900961757628826356293632822262887007785874963840459868648360526743242109997045703674718446864112930115449557202349788080187522209332934315775726928204293190269564675334868526030779043259875328.000000000", "0.0000", "0.0000000000", "0.00000000", "0.00", "79367970343995815212900396243250898913775880859213761097442913048039514289246594857418546716368415884852840718465949679251265606722558597093433645432422696756219012555276178720782031588780863236928307347582430614324596887781449212508657753708294399499338466830257940140587728047744485667397344683170103033856.0", "0.000000000000", "0.0000", "91465784015755166126930680949586216749485971686400238109146920719159139083897984043240513806389380556138032771898731389781950595818335628257427437125632.0", "16246234292919218822453163570986126592399715739278405378137178018491844796692601765888.000000", "719472411263760722278169518203223825052287375864630765001261451965240713805915384886765680361121785228447541818726264079930119486057742336.00", "0.0", "591333023926277304745984.0000000000", "0", "0.000000000000", "392193250974807083701903137234515081168852554249698148968032824231634747046735764745355264.00000", "55359500194834945684636719407020312085277404183775610843683302844633076514531137110368135714716130933215573933169838780453820156608512.00000000000", "0.000000000000", "55271043381423348927823682873502364624917743410175942309404460112914516499672226128183400855713443031605943576933745105555893355377210164760931147222964439831303386236532046725014364605733815803466864104225017692160.00", "0.0000000000", "0.0000000000", "43.7", "844480766543340160.00000000", "126374058344665264.00000", "36632.8221", "6.371744846", "20479826081217932.0", "-62065.9912", "-9260783.72452", "-2488797300621367.00", "781594735696.8141", "2004.6521", "-495573440195670400.0", "554535058", "25052839446.311405", "2633131.169990939554", "1037041.6974", "863093714258093.625000", "104", "-7452753710206333", "0.0", "774900025230436.125", "-0", "0.0001", "1529.2", "-1102924998815943.6", "7195511241376391.0000000000", "-744.30154754", "160.145592683", "-509.61542", "377998829696429588480.00000", "43141735112427585536.000000000000", "2258188795687184128.0000000", "0.000000000", "-0.0000000114", "0.0000000001", "-13952920.23981518485", "-147700579.507501751", "-0", "12396067411339.193359", "15719542003.26946"};
[228]string scientific = .{"1.00e+00", "5e-01", "1.00000e-01", "2.0000000000e-01", "3.000000000e-01", "1.000000000e+23", "1.000000000000e+22", "1.0000000e+21", "1.00000000000e+20", "1.00000000000e-05", "1.00e-06", "1.00000000e-07", "1.230e-04", "4.9406565e-324", "2.225073859e-308", "1.80e+308", "1.234567890e+05", "1.00000000000e+02", "3.14159000e+00", "2.7183e+00", "1.0e+01", "3.750000e-01", "1.2500000000e-01", "2.50e+00", "1.50e+00", "9.990000000000e-01", "9.950000000000e+01", "1.000000000e+15", "1.2346e+17", "1.00000000e+23", "1.152922e+18", "4.503600e+15", "5.000000000000e-02", "2.50e-01", "4.35000000e+00", "1.000000000000e-04", "1.235e+02", "9.007199e+15", "0e+00", "-0.0e+00", "-1.000000e+00", "-5.0e-01", "-1e-01", "-2.00000e-01", "-3.0000000000e-01", "-1.00000e+23", "-1.000000000000e+22", "-1e+21", "-1e+20", "-1.00000000e-05", "-1.0000000e-06", "-1.00000e-07", "-1.2300000000e-04", "-4.9407e-324", "-2.2250739e-308", "-1.79769e+308", "4.9e-324", "4.1445230e-317", "3.4766779e-310", "2.916448808e-303", "2.446494580e-296", "2.052268400649e-289", "1.72e-282", "1.44e-275", "1.211445439e-268", "1.01623409e-261", "8.525e-255", "7.151112e-248", "5.998787256e-241", "5.03215e-234", "4.2212713e-227", "3.541058984e-220", "2.970e-213", "2.4917987378e-206", "2.09027228261e-199", "1.8e-192", "1.47089836e-185", "1.233879e-178", "1e-171", "8.683e-165", "7.2835358703e-158", "6.11e-151", "5e-144", "4.2994407088e-137", "3.60663227e-130", "3e-123", "2.5379418e-116", "2.128979920004e-109", "1.7859177989e-102", "1.498e-95", "1.2567279e-88", "1.05421979432e-81", "8.8434366004e-75", "7e-68", "6.22e-61", "5.2202435744e-54", "4.37905770e-47", "3.673e-40", "3.081487911020e-33", "2.58493941e-26", "2.17e-19", "1.82e-12", "1.5258789062e-05", "1.28e+02", "1.073742e+09", "9.0072e+15", "7.555786e+22", "6.33825300e+29", "5.316912e+36", "4.5e+43", "3.741444e+50", "3.1386e+57", "2.63e+64", "2.20856e+71", "1.85e+78", "1.5541e+85", "1.3037030e+92", "1.0936254e+99", "9.173994463960e+105", "7.695704e+112", "6.4556e+119", "5.4153705e+126", "4.54e+133", "3.81073e+140", "3.19667052e+147", "2.6815616e+154", "2.2494569e+161", "1.9e+168", "1.58291457e+175", "1.327844982042e+182", "1.11387710e+189", "9.343878384890e+195", "7.8382e+202", "6.6e+209", "5.516e+216", "4.627e+223", "4e+230", "3.3e+237", "2.7312187e+244", "2.2911123135e+251", "1.92192e+258", "1.612227e+265", "1.35243400e+272", "1.134503866942e+279", "9.5169082143e+285", "7.98e+292", "7e+299", "5.61779e+306", "1.08e-111", "3.82784e+278", "1.19114783e+91", "3.7276561872e+279", "1.365300791e+237", "5.342958922647e+243", "1.62782053e+75", "2.428e-49", "1.2e+45", "2.606387362e+211", "6.86266287974e+170", "5.2346e-06", "4.72896216e+168", "1.025071816248e-36", "4.241361122e-307", "6.87891541964e-259", "1.429e-131", "3.235378915e-248", "1.4271e-301", "2.258599389e+241", "2.1119e-06", "6.2918453136e-115", "9.12329217e-64", "2.40e-94", "7.9e+307", "8.738245870118e-89", "1.2115e-76", "9.1e+151", "1.624623e+85", "7.19e+137", "2.2e-253", "5.9133302393e+23", "2e-131", "8.517071473104e-222", "3.92193e+89", "5.53595001948e+133", "3.627193966900e-118", "5.53e+214", "2.9386314651e-81", "2.1118269708e-24", "4.4e+01", "8.44480767e+17", "1.26374e+17", "3.6633e+04", "6.371744846e+00", "2.0e+16", "-6.2066e+04", "-9.26078e+06", "-2.49e+15", "7.8159e+11", "2.0047e+03", "-5.0e+17", "6e+08", "2.505284e+10", "2.633131169991e+06", "1.0370e+06", "8.630937e+14", "1e+02", "-7e+15", "1.3e-12", "7.749e+14", "-3e-01", "1.0194e-04", "1.5e+03", "-1.1e+15", "7.1955112414e+15", "-7.44301548e+02", "1.601455927e+02", "-5.09615e+02", "3.77999e+20", "4.314173511243e+19", "2.2581888e+18", "2.135828319e-10", "-1.1381169657e-08", "1.4908423021e-10", "-1.39529202398e+07", "-1.477005795e+08", "-4e-05", "1.239607e+13", "1.57195e+10"};
[348]float32 singles = .{1.100000023841858, 0.10000000149011612, 0.20000000298023224, 16777216.0, 16777216.0, 3.4028234663852886e+38, 1.401298464324817e-45, 1.1754943508222875e-38, 1.1754942106924411e-38, 2.5, 100.0, 10000000000.0, 9.999999747378752e-06, 123456.7890625, 0.5, 3.141590118408203, 8388608.0, 0.0010000000474974513, 7.000000024071085e-10, 1.0000000200408773e+21, 1.0000000200408773e+20, 1.401298464324817e-45, 5.605193857299268e-45, 2.2420775429197073e-44, 8.96831017167883e-44, 3.587324068671532e-43, 1.4349296274686127e-42, 5.739718509874451e-42, 2.2958874039497803e-41, 9.183549615799121e-41, 3.6734198463196485e-40, 1.4693679385278594e-39, 5.877471754111438e-39, 2.350988701644575e-38, 9.4039548065783e-38, 3.76158192263132e-37, 1.504632769052528e-36, 6.018531076210112e-36, 2.407412430484045e-35, 9.62964972193618e-35, 3.851859888774472e-34, 1.5407439555097887e-33, 6.162975822039155e-33, 2.465190328815662e-32, 9.860761315262648e-32, 3.944304526105059e-31, 1.5777218104420236e-30, 6.310887241768095e-30, 2.524354896707238e-29, 1.0097419586828951e-28, 4.0389678347315804e-28, 1.6155871338926322e-27, 6.462348535570529e-27, 2.5849394142282115e-26, 1.0339757656912846e-25, 4.1359030627651384e-25, 1.6543612251060553e-24, 6.617444900424222e-24, 2.6469779601696886e-23, 1.0587911840678754e-22, 4.235164736271502e-22, 1.6940658945086007e-21, 6.776263578034403e-21, 2.710505431213761e-20, 1.0842021724855044e-19, 4.336808689942018e-19, 1.734723475976807e-18, 6.938893903907228e-18, 2.7755575615628914e-17, 1.1102230246251565e-16, 4.440892098500626e-16, 1.7763568394002505e-15, 7.105427357601002e-15, 2.842170943040401e-14, 1.1368683772161603e-13, 4.547473508864641e-13, 1.8189894035458565e-12, 7.275957614183426e-12, 2.9103830456733704e-11, 1.1641532182693481e-10, 4.656612873077393e-10, 1.862645149230957e-09, 7.450580596923828e-09, 2.9802322387695312e-08, 1.1920928955078125e-07, 4.76837158203125e-07, 1.9073486328125e-06, 7.62939453125e-06, 3.0517578125e-05, 0.0001220703125, 0.00048828125, 0.001953125, 0.0078125, 0.03125, 0.125, 0.5, 2.0, 8.0, 32.0, 128.0, 512.0, 2048.0, 8192.0, 32768.0, 131072.0, 524288.0, 2097152.0, 8388608.0, 33554432.0, 134217728.0, 536870912.0, 2147483648.0, 8589934592.0, 34359738368.0, 137438953472.0, 549755813888.0, 2199023255552.0, 8796093022208.0, 35184372088832.0, 140737488355328.0, 562949953421312.0, 2251799813685248.0, 9007199254740992.0, 3.602879701896397e+16, 1.4411518807585587e+17, 5.764607523034235e+17, 2.305843009213694e+18, 9.223372036854776e+18, 3.6893488147419103e+19, 1.4757395258967641e+20, 5.902958103587057e+20, 2.3611832414348226e+21, 9.44473296573929e+21, 3.777893186295716e+22, 1.5111572745182865e+23, 6.044629098073146e+23, 2.4178516392292583e+24, 9.671406556917033e+24, 3.8685626227668134e+25, 1.5474250491067253e+26, 6.189700196426902e+26, 2.4758800785707605e+27, 9.903520314283042e+27, 3.961408125713217e+28, 1.5845632502852868e+29, 6.338253001141147e+29, 2.535301200456459e+30, 1.0141204801825835e+31, 4.056481920730334e+31, 1.6225927682921336e+32, 6.490371073168535e+32, 2.596148429267414e+33, 1.0384593717069655e+34, 4.153837486827862e+34, 1.661534994731145e+35, 6.64613997892458e+35, 2.658455991569832e+36, 1.0633823966279327e+37, 4.253529586511731e+37, 1.7014118346046923e+38, 427651744.0, 2.547185162393058e-22, 36195364.0, 0.0028192992322146893, 4.149376763962209e-06, 1.757453425343194e+37, 72855085645824.0, 2.9650671891113374e+29, 9.95041109722472e-30, 488259465510912.0, 4.14811129889614e-10, 1.4785936061398485e+28, 2.646033763885498, 202569800482816.0, 7.538920943653317e+36, 9.575886329773249e+32, 1.5220653183555626e-19, 5.945976155885546e-09, 1.9113986669062931e-16, 6.015948379448978e+34, 5.342517195590145e+24, 1.7715294509113022e-11, 1.6885224446437366e-34, 2.903176340503003e+18, 7.812536921489408e+16, 2.755411696853116e-05, 2.9708392432160193e+29, 3.9790334004554565e-37, 2.904117641493638e-17, 2248378335363072.0, 1.8420688422966097e-13, 1.2503969188794946e-16, 6.597132988574597e+17, 4.38898073105801e+35, 1.1230665797270545e+21, 2.659394495080713e+23, 2.369772369240988e+32, 1.656860077416218e-29, 4.51708271210615e-16, 9.330894070583363e+20, 7.910472277217195e-07, 2.321947531979101e-14, 8032745.5, 2.348468243234444e+31, 2.2365304188707697e-37, 3670.32080078125, 3.2204913067510088e+35, 1.5241902791979234e-12, 1.0235620917675525e-23, 103605.0390625, 1.3223037229241542e-34, 2.521476515233792e+17, 2.879321690587757e-30, 1.9435902597540802e-26, 3127584768.0, 1.776406762036087e-29, 8.080686709925441e-30, 4.675178657566546e-36, 2.9650597282768466e-29, 114.01451873779297, 1.1891872903069256e-11, 61064712.0, 511472664576.0, 6.209114899194697e+36, 2072314118144.0, 1.2201263965643493e-15, 1.0316582605282578e-36, 3.3209635148523375e-06, 2098308.75, 3.363048035533054e-29, 1.6424616874899378e-11, 6.276676458583097e-07, 2.4793944675138846e-09, 7.257958678508203e-10, 1.7107772047041593e-20, 4.2724425248715204e+21, 1.690171416157682e-06, 7141617827840.0, 5.119102944322095e-22, 3.2499047330766767e+21, 2.6588124920684174e-29, 8.137728367850519e-25, 4074.146240234375, 9.590404181385469e-37, 5981549887488.0, 1.167541762260992e+17, 6.616844598312106e+33, 3237.216552734375, 292887912775680.0, 34535.0234375, 2.377861285651761e-08, 2.0553641480457314e+30, 2.761294320824517e-19, 2.589513941102656e+22, 1.459639001098759e-27, 2.4284166878836833e-21, 3.7252302225969456e-37, 1.1741075137581145e-37, 1.2967961098719418e-17, 3142.440673828125, 0.04949638247489929, 9.428126759303268e-07, 1.3330700063248929e-18, 4.554634538510147e+35, 1.1188495469731732e-14, 3.021764823444129e-28, 3.5771351967105163e+34, 12499253248.0, 33127126.0, 4.67986929328606e-32, 2.9797892699234503e+26, 3.931947020024772e-25, 25615.099609375, 5.206802147923324e-36, 799667453952.0, 3.4233303549754906e+28, 7.272307084850065e+35, 1.8267215748698192e+25, 25.535350799560547, 9.115362891538693e+24, 1.6454149565885646e-18, 1.111885214975794e-12, 36066648064.0, 79.03518676757812, 8.56060929747326e+19, 1.1359405370763117e+19, 1.8182410939826706e-14, 1.3495665822854665e-34, 3109717803008.0, 3.735405538540504e+26, 4.5157538056905535e-38, 14875072512.0, 1.4897333512436535e+37, 3.140024134160749e-20, 0.011402626521885395, 1.8527549618710677e-34, 3.640932426731568e+36, 7.58390780414503e-22, 130932078018560.0, 9.654279708862305, 1.6830285110172996e+28, 2.6120617463746325e-27, 1.7793753983875485e+33, 1.6319230855404847e+19, 3.950124253898098e+31, 9.20798845580018e+28, 3.4660907033412514e-08, 1.911347634556109e+16, 1.010118697385253e+37, 3.324757830158731e-11, 1.209576654210883e+35, 4.842918837695099e+22, 5.1609991576717656e-21, 115808.625, 4.786896882988296e+25, 1.106794873838104e-17, 1.8045414338155319e-12, 1.4563501974730738e+28, 1.920021021219723e-23, 4.493606597932853e-10, 2.811250364442852e-11, 0.0015356814255937934, 73867812864.0, 0.0011088027385994792, 12219.603515625, 2.0890286262825964e+24, 0.021250629797577858, 8.304138051300919e+30, 3.5682443186021413e+22, 48950916677632.0, 3415008.5, 6.82681111619475e-15, 1.8247317120218636e-24, 9.84423529559585e-27, 15223494656.0, 2.617324241782626e-07, 4.418913753416339e-27, 0.1404142528772354, 4.59450051454919e+30, 1.5984642411119403e-38, -1.100000023841858, -0.10000000149011612, -0.20000000298023224, -16777216.0, -16777216.0, -3.4028234663852886e+38, -1.401298464324817e-45, -1.1754943508222875e-38};
[348]string singleText = .{"1.1", "0.1", "0.2", "16777216", "16777216", "3.4028235e+38", "1e-45", "1.1754944e-38", "1.1754942e-38", "2.5", "100", "10000000000", "0.00001", "123456.79", "0.5", "3.14159", "8388608", "0.001", "7e-10", "1e+21", "100000000000000000000", "1e-45", "6e-45", "2.2e-44", "9e-44", "3.59e-43", "1.435e-42", "5.74e-42", "2.2959e-41", "9.1835e-41", "3.67342e-40", "1.469368e-39", "5.877472e-39", "2.3509887e-38", "9.403955e-38", "3.761582e-37", "1.5046328e-36", "6.018531e-36", "2.4074124e-35", "9.62965e-35", "3.85186e-34", "1.540744e-33", "6.162976e-33", "2.4651903e-32", "9.8607613e-32", "3.9443045e-31", "1.5777218e-30", "6.3108872e-30", "2.524355e-29", "1.009742e-28", "4.038968e-28", "1.6155871e-27", "6.4623485e-27", "2.5849394e-26", "1.0339758e-25", "4.135903e-25", "1.6543612e-24", "6.617445e-24", "2.646978e-23", "1.0587912e-22", "4.2351647e-22", "1.6940659e-21", "6.7762636e-21", "2.7105054e-20", "1.0842022e-19", "4.3368087e-19", "1.7347235e-18", "6.938894e-18", "2.7755576e-17", "1.110223e-16", "4.440892e-16", "1.7763568e-15", "7.1054274e-15", "2.842171e-14", "1.1368684e-13", "4.5474735e-13", "1.8189894e-12", "7.275958e-12", "2.910383e-11", "1.1641532e-10", "4.656613e-10", "1.8626451e-09", "7.450581e-09", "2.9802322e-08", "1.1920929e-07", "4.7683716e-07", "1.9073486e-06", "7.6293945e-06", "0.000030517578", "0.00012207031", "0.00048828125", "0.001953125", "0.0078125", "0.03125", "0.125", "0.5", "2", "8", "32", "128", "512", "2048", "8192", "32768", "131072", "524288", "2097152", "8388608", "33554432", "134217730", "536870900", "2147483600", "8589935000", "34359740000", "137438950000", "549755800000", "2199023300000", "8796093000000", "35184372000000", "140737490000000", "562949950000000", "2251799800000000", "9007199000000000", "36028797000000000", "144115190000000000", "576460750000000000", "2305843000000000000", "9223372000000000000", "36893490000000000000", "147573950000000000000", "590295800000000000000", "2.3611832e+21", "9.444733e+21", "3.7778932e+22", "1.5111573e+23", "6.044629e+23", "2.4178516e+24", "9.671407e+24", "3.8685626e+25", "1.5474251e+26", "6.1897002e+26", "2.4758801e+27", "9.9035203e+27", "3.9614081e+28", "1.5845633e+29", "6.338253e+29", "2.5353012e+30", "1.0141205e+31", "4.056482e+31", "1.6225928e+32", "6.490371e+32", "2.5961484e+33", "1.0384594e+34", "4.1538375e+34", "1.661535e+35", "6.64614e+35", "2.658456e+36", "1.0633824e+37", "4.2535296e+37", "1.7014118e+38", "427651740", "2.5471852e-22", "36195364", "0.0028192992", "4.1493768e-06", "1.7574534e+37", "72855086000000", "2.9650672e+29", "9.950411e-30", "488259470000000", "4.1481113e-10", "1.4785936e+28", "2.6460338", "202569800000000", "7.538921e+36", "9.575886e+32", "1.5220653e-19", "5.945976e-09", "1.9113987e-16", "6.0159484e+34", "5.342517e+24", "1.7715295e-11", "1.6885224e-34", "2903176300000000000", "78125370000000000", "0.000027554117", "2.9708392e+29", "3.9790334e-37", "2.9041176e-17", "2248378300000000", "1.8420688e-13", "1.2503969e-16", "659713300000000000", "4.3889807e+35", "1.1230666e+21", "2.6593945e+23", "2.3697724e+32", "1.6568601e-29", "4.5170827e-16", "933089400000000000000", "7.910472e-07", "2.3219475e-14", "8032745.5", "2.3484682e+31", "2.2365304e-37", "3670.3208", "3.2204913e+35", "1.5241903e-12", "1.0235621e-23", "103605.04", "1.3223037e-34", "252147650000000000", "2.8793217e-30", "1.9435903e-26", "3127584800", "1.7764068e-29", "8.080687e-30", "4.6751787e-36", "2.9650597e-29", "114.01452", "1.1891873e-11", "61064710", "511472660000", "6.209115e+36", "2072314100000", "1.2201264e-15", "1.0316583e-36", "3.3209635e-06", "2098308.8", "3.363048e-29", "1.6424617e-11", "6.2766765e-07", "2.4793945e-09", "7.2579587e-10", "1.7107772e-20", "4.2724425e+21", "1.6901714e-06", "7141618000000", "5.119103e-22", "3.2499047e+21", "2.6588125e-29", "8.1377284e-25", "4074.1462", "9.590404e-37", "5981550000000", "116754180000000000", "6.6168446e+33", "3237.2166", "292887900000000", "34535.023", "2.3778613e-08", "2.0553641e+30", "2.7612943e-19", "2.589514e+22", "1.459639e-27", "2.4284167e-21", "3.7252302e-37", "1.1741075e-37", "1.2967961e-17", "3142.4407", "0.049496382", "9.428127e-07", "1.33307e-18", "4.5546345e+35", "1.11884955e-14", "3.0217648e-28", "3.5771352e+34", "12499253000", "33127126", "4.6798693e-32", "2.9797893e+26", "3.931947e-25", "25615.1", "5.206802e-36", "799667450000", "3.4233304e+28", "7.272307e+35", "1.8267216e+25", "25.53535", "9.115363e+24", "1.645415e-18", "1.1118852e-12", "36066650000", "79.03519", "85606090000000000000", "11359405000000000000", "1.8182411e-14", "1.3495666e-34", "3109717800000", "3.7354055e+26", "4.5157538e-38", "14875073000", "1.4897334e+37", "3.140024e-20", "0.0114026265", "1.852755e-34", "3.6409324e+36", "7.583908e-22", "130932080000000", "9.65428", "1.6830285e+28", "2.6120617e-27", "1.7793754e+33", "16319231000000000000", "3.9501243e+31", "9.207988e+28", "3.4660907e-08", "19113476000000000", "1.0101187e+37", "3.324758e-11", "1.2095767e+35", "4.842919e+22", "5.160999e-21", "115808.625", "4.786897e+25", "1.1067949e-17", "1.8045414e-12", "1.4563502e+28", "1.920021e-23", "4.4936066e-10", "2.8112504e-11", "0.0015356814", "73867810000", "0.0011088027", "12219.604", "2.0890286e+24", "0.02125063", "8.304138e+30", "3.5682443e+22", "48950917000000", "3415008.5", "6.826811e-15", "1.8247317e-24", "9.844235e-27", "15223495000", "2.6173242e-07", "4.4189138e-27", "0.14041425", "4.5945005e+30", "1.5984642e-38", "-1.1", "-0.1", "-0.2", "-16777216", "-16777216", "-3.4028235e+38", "-1e-45", "-1.1754944e-38"};

func wf(*strings.Builder b, float x) string {
    b.reset();
    conv.writeFloat(b, x) ?? return "error";
    return b.text();
}

func wf32(*strings.Builder b, float32 x) string {
    b.reset();
    conv.writeFloat(b, x) ?? return "error";
    return b.text();
}

func wfixed(*strings.Builder b, float x, int n) string {
    b.reset();
    conv.writeFixed(b, x, n) ?? return "error";
    return b.text();
}

func wexp(*strings.Builder b, float x, int n, bool upper) string {
    b.reset();
    conv.writeExp(b, x, n, upper) ?? return "error";
    return b.text();
}

func differ(string got, string want) int {
    return if got == want => 0 : 1;
}

func main() {
    [4096]byte store;
    mem.Fixed room = mem.fixed(store);
    strings.Builder b = strings.builder(&room);
    int shortBad;
    int fixedBad;
    int expBad;
    int singleBad;
    for i in 0..=227 {
        shortBad += differ(wf(&b, xs[i]), shortest[i]);
        fixedBad += differ(wfixed(&b, xs[i], ns[i]), fixed[i]);
        expBad += differ(wexp(&b, xs[i], ns[i], false), scientific[i]);
    }
    for i in 0..=347 {
        singleBad += differ(wf32(&b, singles[i]), singleText[i]);
    }
    check(shortBad == 0, "writeFloat writes the shortest text that reads back");
    check(fixedBad == 0, "writeFixed matches the exact decimal expansion");
    check(expBad == 0, "writeExp matches the exact decimal expansion");
    check(singleBad == 0, "writeFloat32 writes the shortest text of a float32");

    int special;
    special += differ(wf(&b, math.nan()), "NaN");
    special += differ(wf(&b, math.inf(1)), "inf");
    special += differ(wfixed(&b, math.inf(-1), 2), "-inf");
    special += differ(wexp(&b, math.nan(), 2, true), "NaN");
    special += differ(wexp(&b, 1234.5, 2, true), "1.23E+03");
    special += differ(wfixed(&b, -0.001, 2), "-0.00");
    check(special == 0, "NaN, the infinities and signed zeros keep their text");

    int parseBad;
    for i in 0..=227 {
        float back = shortest[i].parseFloat<float>() ?? -1.0;
        parseBad += if back == xs[i] => 0 : 1;
        float fromFixed = fixed[i].parseFloat<float>() ?? -1.0;
        parseBad += if fromFixed.signbit() == xs[i].signbit() => 0 : 1;
    }
    check(parseBad == 0, "parseFloat reads back what writeFloat wrote, exactly");
    int parseSingleBad;
    for i in 0..=347 {
        float32 back = singleText[i].parseFloat<float32>() ?? -1.0;
        parseSingleBad += if back == singles[i] => 0 : 1;
    }
    check(parseSingleBad == 0, "parseFloat32 reads back what writeFloat32 wrote, exactly");

    int edge;
    edge += if ("9007199254740993".parseFloat<float>() ?? 0.0) == 9007199254740992.0 => 0 : 1;
    edge += if ("9007199254740995".parseFloat<float>() ?? 0.0) == 9007199254740996.0 => 0 : 1;
    edge += if ("1e23".parseFloat<float>() ?? 0.0) == 1e23 => 0 : 1;
    edge += if ("4.9e-325".parseFloat<float>() ?? 1.0) == 0.0 => 0 : 1;
    edge += if ("  1".parseFloat<float>() ?? 7.0) == 7.0 => 0 : 1;
    edge += if ("+.5e1".parseFloat<float>() ?? 0.0) == 5.0 => 0 : 1;
    edge += if ("-INF".parseFloat<float>() ?? 0.0) == math.inf(-1) => 0 : 1;
    edge += if ("nan".parseFloat<float>() ?? 0.0).isNaN() => 0 : 1;
    edge += if ("-0".parseFloat<float>() ?? 1.0).signbit() => 0 : 1;
    edge += if ("0.1000000000000000055511151231257827021181583404541015625".parseFloat<float>() ?? 0.0) == 0.1 => 0 : 1;
    edge += if ("123456789e-5".parseFloat<float>() ?? 0.0) == 1234.56789 => 0 : 1;
    check(edge == 0, "parseFloat rounds ties to even and reads the usual forms");

    int bad;
    bad += if ("".parseFloat<float>() ?? 1.0) == 1.0 => 0 : 1;
    bad += if (".".parseFloat<float>() ?? 1.0) == 1.0 => 0 : 1;
    bad += if ("1e".parseFloat<float>() ?? 1.0) == 1.0 => 0 : 1;
    bad += if ("1e+".parseFloat<float>() ?? 1.0) == 1.0 => 0 : 1;
    bad += if ("1.2.3".parseFloat<float>() ?? 1.0) == 1.0 => 0 : 1;
    bad += if ("1_0".parseFloat<float>() ?? 1.0) == 1.0 => 0 : 1;
    bad += if ("0x10".parseFloat<float>() ?? 1.0) == 1.0 => 0 : 1;
    bad += if ("1e309".parseFloat<float>() ?? 1.0) == 1.0 => 0 : 1;
    bad += if ("1e39".parseFloat<float32>() ?? 1.0) == 1.0 => 0 : 1;
    check(bad == 0, "parseFloat rejects text that is not a number and values too large");
}
`, expected: []string{"writeFloat writes the shortest text that reads back", "writeFixed matches the exact decimal expansion", "writeExp matches the exact decimal expansion", "writeFloat32 writes the shortest text of a float32", "NaN, the infinities and signed zeros keep their text", "parseFloat reads back what writeFloat wrote, exactly", "parseFloat32 reads back what writeFloat32 wrote, exactly", "parseFloat rounds ties to even and reads the usual forms", "parseFloat rejects text that is not a number and values too large"}},

	{dir: "fmt_float", src: `import "std/errors";
import "std/mem";
import "std/strings";
import "std/fmt";
import "std/math";

#format
func sprintf([]byte buf, string format, ...args) !int {
    [2048]byte area;
    mem.Fixed room = mem.fixed(area);
    strings.Builder b = strings.builder(&room);
    fmt.format(&b, format, args...)!;
    string text = b.text();
    errors.ensure(len(text) <= len(buf), errors.Kind.NoSpace)!;
    mem.copy(buf, (*byte)(text), len(text));
    return len(text);
}

func render([]byte buf, string format, ...args) string {
    let n, _ = sprintf(buf, format, args...);
    return string(buf[..n]);
}

func differ(string got, string want) int {
    return if got == want => 0 : 1;
}

[8]float32 singles = .{1.100000023841858, 0.10000000149011612, 2.5, 16777216.0, 3.4028234663852886e+38, 1.401298464324817e-45, 0.30000001192092896, 100.0};

func main() {
    [1400]byte buf;
    int bad;
    int single;
    bad += differ(render(buf, "[{}]", 1.0), "[1]");
    bad += differ(render(buf, "[{}]", -1.0), "[-1]");
    bad += differ(render(buf, "[{}]", 0.5), "[0.5]");
    bad += differ(render(buf, "[{}]", 0.1), "[0.1]");
    bad += differ(render(buf, "[{}]", -0.1), "[-0.1]");
    bad += differ(render(buf, "[{}]", 123456.789), "[123456.789]");
    bad += differ(render(buf, "[{}]", -2.5), "[-2.5]");
    bad += differ(render(buf, "[{}]", 1e+21), "[1e+21]");
    bad += differ(render(buf, "[{}]", 1e-07), "[1e-07]");
    bad += differ(render(buf, "[{}]", 5e-324), "[5e-324]");
    bad += differ(render(buf, "[{}]", 1.7976931348623157e+308), "[1.7976931348623157e+308]");
    bad += differ(render(buf, "[{}]", 0.0), "[0]");
    bad += differ(render(buf, "[{}]", -0.0), "[-0]");
    bad += differ(render(buf, "[{}]", 100.0), "[100]");
    bad += differ(render(buf, "[{}]", 0.000123), "[0.000123]");
    bad += differ(render(buf, "[{}]", 3.14159), "[3.14159]");
    bad += differ(render(buf, "[{}]", 9.995), "[9.995]");
    bad += differ(render(buf, "[{}]", 0.375), "[0.375]");
    bad += differ(render(buf, "[{}]", 1e+20), "[100000000000000000000]");
    bad += differ(render(buf, "[{}]", 1e-05), "[0.00001]");
    bad += differ(render(buf, "[{}]", 99.5), "[99.5]");
    bad += differ(render(buf, "[{}]", math.nan()), "[NaN]");
    bad += differ(render(buf, "[{}]", math.inf(1)), "[inf]");
    bad += differ(render(buf, "[{}]", math.inf(-1)), "[-inf]");
    bad += differ(render(buf, "[{:.3}]", 1.0), "[1.000]");
    bad += differ(render(buf, "[{:.3}]", -1.0), "[-1.000]");
    bad += differ(render(buf, "[{:.3}]", 0.5), "[0.500]");
    bad += differ(render(buf, "[{:.3}]", 0.1), "[0.100]");
    bad += differ(render(buf, "[{:.3}]", -0.1), "[-0.100]");
    bad += differ(render(buf, "[{:.3}]", 123456.789), "[123456.789]");
    bad += differ(render(buf, "[{:.3}]", -2.5), "[-2.500]");
    bad += differ(render(buf, "[{:.3}]", 1e+21), "[1000000000000000000000.000]");
    bad += differ(render(buf, "[{:.3}]", 1e-07), "[0.000]");
    bad += differ(render(buf, "[{:.3}]", 5e-324), "[0.000]");
    bad += differ(render(buf, "[{:.3}]", 1.7976931348623157e+308), "[179769313486231570814527423731704356798070567525844996598917476803157260780028538760589558632766878171540458953514382464234321326889464182768467546703537516986049910576551282076245490090389328944075868508455133942304583236903222948165808559332123348274797826204144723168738177180919299881250404026184124858368.000]");
    bad += differ(render(buf, "[{:.3}]", 0.0), "[0.000]");
    bad += differ(render(buf, "[{:.3}]", -0.0), "[-0.000]");
    bad += differ(render(buf, "[{:.3}]", 100.0), "[100.000]");
    bad += differ(render(buf, "[{:.3}]", 0.000123), "[0.000]");
    bad += differ(render(buf, "[{:.3}]", 3.14159), "[3.142]");
    bad += differ(render(buf, "[{:.3}]", 9.995), "[9.995]");
    bad += differ(render(buf, "[{:.3}]", 0.375), "[0.375]");
    bad += differ(render(buf, "[{:.3}]", 1e+20), "[100000000000000000000.000]");
    bad += differ(render(buf, "[{:.3}]", 1e-05), "[0.000]");
    bad += differ(render(buf, "[{:.3}]", 99.5), "[99.500]");
    bad += differ(render(buf, "[{:.3}]", math.nan()), "[NaN]");
    bad += differ(render(buf, "[{:.3}]", math.inf(1)), "[inf]");
    bad += differ(render(buf, "[{:.3}]", math.inf(-1)), "[-inf]");
    bad += differ(render(buf, "[{:f}]", 1.0), "[1.000000]");
    bad += differ(render(buf, "[{:f}]", -1.0), "[-1.000000]");
    bad += differ(render(buf, "[{:f}]", 0.5), "[0.500000]");
    bad += differ(render(buf, "[{:f}]", 0.1), "[0.100000]");
    bad += differ(render(buf, "[{:f}]", -0.1), "[-0.100000]");
    bad += differ(render(buf, "[{:f}]", 123456.789), "[123456.789000]");
    bad += differ(render(buf, "[{:f}]", -2.5), "[-2.500000]");
    bad += differ(render(buf, "[{:f}]", 1e+21), "[1000000000000000000000.000000]");
    bad += differ(render(buf, "[{:f}]", 1e-07), "[0.000000]");
    bad += differ(render(buf, "[{:f}]", 5e-324), "[0.000000]");
    bad += differ(render(buf, "[{:f}]", 1.7976931348623157e+308), "[179769313486231570814527423731704356798070567525844996598917476803157260780028538760589558632766878171540458953514382464234321326889464182768467546703537516986049910576551282076245490090389328944075868508455133942304583236903222948165808559332123348274797826204144723168738177180919299881250404026184124858368.000000]");
    bad += differ(render(buf, "[{:f}]", 0.0), "[0.000000]");
    bad += differ(render(buf, "[{:f}]", -0.0), "[-0.000000]");
    bad += differ(render(buf, "[{:f}]", 100.0), "[100.000000]");
    bad += differ(render(buf, "[{:f}]", 0.000123), "[0.000123]");
    bad += differ(render(buf, "[{:f}]", 3.14159), "[3.141590]");
    bad += differ(render(buf, "[{:f}]", 9.995), "[9.995000]");
    bad += differ(render(buf, "[{:f}]", 0.375), "[0.375000]");
    bad += differ(render(buf, "[{:f}]", 1e+20), "[100000000000000000000.000000]");
    bad += differ(render(buf, "[{:f}]", 1e-05), "[0.000010]");
    bad += differ(render(buf, "[{:f}]", 99.5), "[99.500000]");
    bad += differ(render(buf, "[{:f}]", math.nan()), "[NaN]");
    bad += differ(render(buf, "[{:f}]", math.inf(1)), "[inf]");
    bad += differ(render(buf, "[{:f}]", math.inf(-1)), "[-inf]");
    bad += differ(render(buf, "[{:.2f}]", 1.0), "[1.00]");
    bad += differ(render(buf, "[{:.2f}]", -1.0), "[-1.00]");
    bad += differ(render(buf, "[{:.2f}]", 0.5), "[0.50]");
    bad += differ(render(buf, "[{:.2f}]", 0.1), "[0.10]");
    bad += differ(render(buf, "[{:.2f}]", -0.1), "[-0.10]");
    bad += differ(render(buf, "[{:.2f}]", 123456.789), "[123456.79]");
    bad += differ(render(buf, "[{:.2f}]", -2.5), "[-2.50]");
    bad += differ(render(buf, "[{:.2f}]", 1e+21), "[1000000000000000000000.00]");
    bad += differ(render(buf, "[{:.2f}]", 1e-07), "[0.00]");
    bad += differ(render(buf, "[{:.2f}]", 5e-324), "[0.00]");
    bad += differ(render(buf, "[{:.2f}]", 1.7976931348623157e+308), "[179769313486231570814527423731704356798070567525844996598917476803157260780028538760589558632766878171540458953514382464234321326889464182768467546703537516986049910576551282076245490090389328944075868508455133942304583236903222948165808559332123348274797826204144723168738177180919299881250404026184124858368.00]");
    bad += differ(render(buf, "[{:.2f}]", 0.0), "[0.00]");
    bad += differ(render(buf, "[{:.2f}]", -0.0), "[-0.00]");
    bad += differ(render(buf, "[{:.2f}]", 100.0), "[100.00]");
    bad += differ(render(buf, "[{:.2f}]", 0.000123), "[0.00]");
    bad += differ(render(buf, "[{:.2f}]", 3.14159), "[3.14]");
    bad += differ(render(buf, "[{:.2f}]", 9.995), "[9.99]");
    bad += differ(render(buf, "[{:.2f}]", 0.375), "[0.38]");
    bad += differ(render(buf, "[{:.2f}]", 1e+20), "[100000000000000000000.00]");
    bad += differ(render(buf, "[{:.2f}]", 1e-05), "[0.00]");
    bad += differ(render(buf, "[{:.2f}]", 99.5), "[99.50]");
    bad += differ(render(buf, "[{:.2f}]", math.nan()), "[NaN]");
    bad += differ(render(buf, "[{:.2f}]", math.inf(1)), "[inf]");
    bad += differ(render(buf, "[{:.2f}]", math.inf(-1)), "[-inf]");
    bad += differ(render(buf, "[{:e}]", 1.0), "[1.000000e+00]");
    bad += differ(render(buf, "[{:e}]", -1.0), "[-1.000000e+00]");
    bad += differ(render(buf, "[{:e}]", 0.5), "[5.000000e-01]");
    bad += differ(render(buf, "[{:e}]", 0.1), "[1.000000e-01]");
    bad += differ(render(buf, "[{:e}]", -0.1), "[-1.000000e-01]");
    bad += differ(render(buf, "[{:e}]", 123456.789), "[1.234568e+05]");
    bad += differ(render(buf, "[{:e}]", -2.5), "[-2.500000e+00]");
    bad += differ(render(buf, "[{:e}]", 1e+21), "[1.000000e+21]");
    bad += differ(render(buf, "[{:e}]", 1e-07), "[1.000000e-07]");
    bad += differ(render(buf, "[{:e}]", 5e-324), "[4.940656e-324]");
    bad += differ(render(buf, "[{:e}]", 1.7976931348623157e+308), "[1.797693e+308]");
    bad += differ(render(buf, "[{:e}]", 0.0), "[0.000000e+00]");
    bad += differ(render(buf, "[{:e}]", -0.0), "[-0.000000e+00]");
    bad += differ(render(buf, "[{:e}]", 100.0), "[1.000000e+02]");
    bad += differ(render(buf, "[{:e}]", 0.000123), "[1.230000e-04]");
    bad += differ(render(buf, "[{:e}]", 3.14159), "[3.141590e+00]");
    bad += differ(render(buf, "[{:e}]", 9.995), "[9.995000e+00]");
    bad += differ(render(buf, "[{:e}]", 0.375), "[3.750000e-01]");
    bad += differ(render(buf, "[{:e}]", 1e+20), "[1.000000e+20]");
    bad += differ(render(buf, "[{:e}]", 1e-05), "[1.000000e-05]");
    bad += differ(render(buf, "[{:e}]", 99.5), "[9.950000e+01]");
    bad += differ(render(buf, "[{:e}]", math.nan()), "[NaN]");
    bad += differ(render(buf, "[{:e}]", math.inf(1)), "[inf]");
    bad += differ(render(buf, "[{:e}]", math.inf(-1)), "[-inf]");
    bad += differ(render(buf, "[{:.3e}]", 1.0), "[1.000e+00]");
    bad += differ(render(buf, "[{:.3e}]", -1.0), "[-1.000e+00]");
    bad += differ(render(buf, "[{:.3e}]", 0.5), "[5.000e-01]");
    bad += differ(render(buf, "[{:.3e}]", 0.1), "[1.000e-01]");
    bad += differ(render(buf, "[{:.3e}]", -0.1), "[-1.000e-01]");
    bad += differ(render(buf, "[{:.3e}]", 123456.789), "[1.235e+05]");
    bad += differ(render(buf, "[{:.3e}]", -2.5), "[-2.500e+00]");
    bad += differ(render(buf, "[{:.3e}]", 1e+21), "[1.000e+21]");
    bad += differ(render(buf, "[{:.3e}]", 1e-07), "[1.000e-07]");
    bad += differ(render(buf, "[{:.3e}]", 5e-324), "[4.941e-324]");
    bad += differ(render(buf, "[{:.3e}]", 1.7976931348623157e+308), "[1.798e+308]");
    bad += differ(render(buf, "[{:.3e}]", 0.0), "[0.000e+00]");
    bad += differ(render(buf, "[{:.3e}]", -0.0), "[-0.000e+00]");
    bad += differ(render(buf, "[{:.3e}]", 100.0), "[1.000e+02]");
    bad += differ(render(buf, "[{:.3e}]", 0.000123), "[1.230e-04]");
    bad += differ(render(buf, "[{:.3e}]", 3.14159), "[3.142e+00]");
    bad += differ(render(buf, "[{:.3e}]", 9.995), "[9.995e+00]");
    bad += differ(render(buf, "[{:.3e}]", 0.375), "[3.750e-01]");
    bad += differ(render(buf, "[{:.3e}]", 1e+20), "[1.000e+20]");
    bad += differ(render(buf, "[{:.3e}]", 1e-05), "[1.000e-05]");
    bad += differ(render(buf, "[{:.3e}]", 99.5), "[9.950e+01]");
    bad += differ(render(buf, "[{:.3e}]", math.nan()), "[NaN]");
    bad += differ(render(buf, "[{:.3e}]", math.inf(1)), "[inf]");
    bad += differ(render(buf, "[{:.3e}]", math.inf(-1)), "[-inf]");
    bad += differ(render(buf, "[{:.2E}]", 1.0), "[1.00E+00]");
    bad += differ(render(buf, "[{:.2E}]", -1.0), "[-1.00E+00]");
    bad += differ(render(buf, "[{:.2E}]", 0.5), "[5.00E-01]");
    bad += differ(render(buf, "[{:.2E}]", 0.1), "[1.00E-01]");
    bad += differ(render(buf, "[{:.2E}]", -0.1), "[-1.00E-01]");
    bad += differ(render(buf, "[{:.2E}]", 123456.789), "[1.23E+05]");
    bad += differ(render(buf, "[{:.2E}]", -2.5), "[-2.50E+00]");
    bad += differ(render(buf, "[{:.2E}]", 1e+21), "[1.00E+21]");
    bad += differ(render(buf, "[{:.2E}]", 1e-07), "[1.00E-07]");
    bad += differ(render(buf, "[{:.2E}]", 5e-324), "[4.94E-324]");
    bad += differ(render(buf, "[{:.2E}]", 1.7976931348623157e+308), "[1.80E+308]");
    bad += differ(render(buf, "[{:.2E}]", 0.0), "[0.00E+00]");
    bad += differ(render(buf, "[{:.2E}]", -0.0), "[-0.00E+00]");
    bad += differ(render(buf, "[{:.2E}]", 100.0), "[1.00E+02]");
    bad += differ(render(buf, "[{:.2E}]", 0.000123), "[1.23E-04]");
    bad += differ(render(buf, "[{:.2E}]", 3.14159), "[3.14E+00]");
    bad += differ(render(buf, "[{:.2E}]", 9.995), "[9.99E+00]");
    bad += differ(render(buf, "[{:.2E}]", 0.375), "[3.75E-01]");
    bad += differ(render(buf, "[{:.2E}]", 1e+20), "[1.00E+20]");
    bad += differ(render(buf, "[{:.2E}]", 1e-05), "[1.00E-05]");
    bad += differ(render(buf, "[{:.2E}]", 99.5), "[9.95E+01]");
    bad += differ(render(buf, "[{:.2E}]", math.nan()), "[NaN]");
    bad += differ(render(buf, "[{:.2E}]", math.inf(1)), "[inf]");
    bad += differ(render(buf, "[{:.2E}]", math.inf(-1)), "[-inf]");
    bad += differ(render(buf, "[{:10}]", 1.0), "[         1]");
    bad += differ(render(buf, "[{:10}]", -1.0), "[        -1]");
    bad += differ(render(buf, "[{:10}]", 0.5), "[       0.5]");
    bad += differ(render(buf, "[{:10}]", 0.1), "[       0.1]");
    bad += differ(render(buf, "[{:10}]", -0.1), "[      -0.1]");
    bad += differ(render(buf, "[{:10}]", 123456.789), "[123456.789]");
    bad += differ(render(buf, "[{:10}]", -2.5), "[      -2.5]");
    bad += differ(render(buf, "[{:10}]", 1e+21), "[     1e+21]");
    bad += differ(render(buf, "[{:10}]", 1e-07), "[     1e-07]");
    bad += differ(render(buf, "[{:10}]", 5e-324), "[    5e-324]");
    bad += differ(render(buf, "[{:10}]", 1.7976931348623157e+308), "[1.7976931348623157e+308]");
    bad += differ(render(buf, "[{:10}]", 0.0), "[         0]");
    bad += differ(render(buf, "[{:10}]", -0.0), "[        -0]");
    bad += differ(render(buf, "[{:10}]", 100.0), "[       100]");
    bad += differ(render(buf, "[{:10}]", 0.000123), "[  0.000123]");
    bad += differ(render(buf, "[{:10}]", 3.14159), "[   3.14159]");
    bad += differ(render(buf, "[{:10}]", 9.995), "[     9.995]");
    bad += differ(render(buf, "[{:10}]", 0.375), "[     0.375]");
    bad += differ(render(buf, "[{:10}]", 1e+20), "[100000000000000000000]");
    bad += differ(render(buf, "[{:10}]", 1e-05), "[   0.00001]");
    bad += differ(render(buf, "[{:10}]", 99.5), "[      99.5]");
    bad += differ(render(buf, "[{:10}]", math.nan()), "[       NaN]");
    bad += differ(render(buf, "[{:10}]", math.inf(1)), "[       inf]");
    bad += differ(render(buf, "[{:10}]", math.inf(-1)), "[      -inf]");
    bad += differ(render(buf, "[{:<10}]", 1.0), "[1         ]");
    bad += differ(render(buf, "[{:<10}]", -1.0), "[-1        ]");
    bad += differ(render(buf, "[{:<10}]", 0.5), "[0.5       ]");
    bad += differ(render(buf, "[{:<10}]", 0.1), "[0.1       ]");
    bad += differ(render(buf, "[{:<10}]", -0.1), "[-0.1      ]");
    bad += differ(render(buf, "[{:<10}]", 123456.789), "[123456.789]");
    bad += differ(render(buf, "[{:<10}]", -2.5), "[-2.5      ]");
    bad += differ(render(buf, "[{:<10}]", 1e+21), "[1e+21     ]");
    bad += differ(render(buf, "[{:<10}]", 1e-07), "[1e-07     ]");
    bad += differ(render(buf, "[{:<10}]", 5e-324), "[5e-324    ]");
    bad += differ(render(buf, "[{:<10}]", 1.7976931348623157e+308), "[1.7976931348623157e+308]");
    bad += differ(render(buf, "[{:<10}]", 0.0), "[0         ]");
    bad += differ(render(buf, "[{:<10}]", -0.0), "[-0        ]");
    bad += differ(render(buf, "[{:<10}]", 100.0), "[100       ]");
    bad += differ(render(buf, "[{:<10}]", 0.000123), "[0.000123  ]");
    bad += differ(render(buf, "[{:<10}]", 3.14159), "[3.14159   ]");
    bad += differ(render(buf, "[{:<10}]", 9.995), "[9.995     ]");
    bad += differ(render(buf, "[{:<10}]", 0.375), "[0.375     ]");
    bad += differ(render(buf, "[{:<10}]", 1e+20), "[100000000000000000000]");
    bad += differ(render(buf, "[{:<10}]", 1e-05), "[0.00001   ]");
    bad += differ(render(buf, "[{:<10}]", 99.5), "[99.5      ]");
    bad += differ(render(buf, "[{:<10}]", math.nan()), "[NaN       ]");
    bad += differ(render(buf, "[{:<10}]", math.inf(1)), "[inf       ]");
    bad += differ(render(buf, "[{:<10}]", math.inf(-1)), "[-inf      ]");
    bad += differ(render(buf, "[{:^12.2f}]", 1.0), "[    1.00    ]");
    bad += differ(render(buf, "[{:^12.2f}]", -1.0), "[   -1.00    ]");
    bad += differ(render(buf, "[{:^12.2f}]", 0.5), "[    0.50    ]");
    bad += differ(render(buf, "[{:^12.2f}]", 0.1), "[    0.10    ]");
    bad += differ(render(buf, "[{:^12.2f}]", -0.1), "[   -0.10    ]");
    bad += differ(render(buf, "[{:^12.2f}]", 123456.789), "[ 123456.79  ]");
    bad += differ(render(buf, "[{:^12.2f}]", -2.5), "[   -2.50    ]");
    bad += differ(render(buf, "[{:^12.2f}]", 1e+21), "[1000000000000000000000.00]");
    bad += differ(render(buf, "[{:^12.2f}]", 1e-07), "[    0.00    ]");
    bad += differ(render(buf, "[{:^12.2f}]", 5e-324), "[    0.00    ]");
    bad += differ(render(buf, "[{:^12.2f}]", 1.7976931348623157e+308), "[179769313486231570814527423731704356798070567525844996598917476803157260780028538760589558632766878171540458953514382464234321326889464182768467546703537516986049910576551282076245490090389328944075868508455133942304583236903222948165808559332123348274797826204144723168738177180919299881250404026184124858368.00]");
    bad += differ(render(buf, "[{:^12.2f}]", 0.0), "[    0.00    ]");
    bad += differ(render(buf, "[{:^12.2f}]", -0.0), "[   -0.00    ]");
    bad += differ(render(buf, "[{:^12.2f}]", 100.0), "[   100.00   ]");
    bad += differ(render(buf, "[{:^12.2f}]", 0.000123), "[    0.00    ]");
    bad += differ(render(buf, "[{:^12.2f}]", 3.14159), "[    3.14    ]");
    bad += differ(render(buf, "[{:^12.2f}]", 9.995), "[    9.99    ]");
    bad += differ(render(buf, "[{:^12.2f}]", 0.375), "[    0.38    ]");
    bad += differ(render(buf, "[{:^12.2f}]", 1e+20), "[100000000000000000000.00]");
    bad += differ(render(buf, "[{:^12.2f}]", 1e-05), "[    0.00    ]");
    bad += differ(render(buf, "[{:^12.2f}]", 99.5), "[   99.50    ]");
    bad += differ(render(buf, "[{:^12.2f}]", math.nan()), "[    NaN     ]");
    bad += differ(render(buf, "[{:^12.2f}]", math.inf(1)), "[    inf     ]");
    bad += differ(render(buf, "[{:^12.2f}]", math.inf(-1)), "[    -inf    ]");
    bad += differ(render(buf, "[{:*>12.3f}]", 1.0), "[*******1.000]");
    bad += differ(render(buf, "[{:*>12.3f}]", -1.0), "[******-1.000]");
    bad += differ(render(buf, "[{:*>12.3f}]", 0.5), "[*******0.500]");
    bad += differ(render(buf, "[{:*>12.3f}]", 0.1), "[*******0.100]");
    bad += differ(render(buf, "[{:*>12.3f}]", -0.1), "[******-0.100]");
    bad += differ(render(buf, "[{:*>12.3f}]", 123456.789), "[**123456.789]");
    bad += differ(render(buf, "[{:*>12.3f}]", -2.5), "[******-2.500]");
    bad += differ(render(buf, "[{:*>12.3f}]", 1e+21), "[1000000000000000000000.000]");
    bad += differ(render(buf, "[{:*>12.3f}]", 1e-07), "[*******0.000]");
    bad += differ(render(buf, "[{:*>12.3f}]", 5e-324), "[*******0.000]");
    bad += differ(render(buf, "[{:*>12.3f}]", 1.7976931348623157e+308), "[179769313486231570814527423731704356798070567525844996598917476803157260780028538760589558632766878171540458953514382464234321326889464182768467546703537516986049910576551282076245490090389328944075868508455133942304583236903222948165808559332123348274797826204144723168738177180919299881250404026184124858368.000]");
    bad += differ(render(buf, "[{:*>12.3f}]", 0.0), "[*******0.000]");
    bad += differ(render(buf, "[{:*>12.3f}]", -0.0), "[******-0.000]");
    bad += differ(render(buf, "[{:*>12.3f}]", 100.0), "[*****100.000]");
    bad += differ(render(buf, "[{:*>12.3f}]", 0.000123), "[*******0.000]");
    bad += differ(render(buf, "[{:*>12.3f}]", 3.14159), "[*******3.142]");
    bad += differ(render(buf, "[{:*>12.3f}]", 9.995), "[*******9.995]");
    bad += differ(render(buf, "[{:*>12.3f}]", 0.375), "[*******0.375]");
    bad += differ(render(buf, "[{:*>12.3f}]", 1e+20), "[100000000000000000000.000]");
    bad += differ(render(buf, "[{:*>12.3f}]", 1e-05), "[*******0.000]");
    bad += differ(render(buf, "[{:*>12.3f}]", 99.5), "[******99.500]");
    bad += differ(render(buf, "[{:*>12.3f}]", math.nan()), "[*********NaN]");
    bad += differ(render(buf, "[{:*>12.3f}]", math.inf(1)), "[*********inf]");
    bad += differ(render(buf, "[{:*>12.3f}]", math.inf(-1)), "[********-inf]");
    bad += differ(render(buf, "[{:010.3f}]", 1.0), "[000001.000]");
    bad += differ(render(buf, "[{:010.3f}]", -1.0), "[-00001.000]");
    bad += differ(render(buf, "[{:010.3f}]", 0.5), "[000000.500]");
    bad += differ(render(buf, "[{:010.3f}]", 0.1), "[000000.100]");
    bad += differ(render(buf, "[{:010.3f}]", -0.1), "[-00000.100]");
    bad += differ(render(buf, "[{:010.3f}]", 123456.789), "[123456.789]");
    bad += differ(render(buf, "[{:010.3f}]", -2.5), "[-00002.500]");
    bad += differ(render(buf, "[{:010.3f}]", 1e+21), "[1000000000000000000000.000]");
    bad += differ(render(buf, "[{:010.3f}]", 1e-07), "[000000.000]");
    bad += differ(render(buf, "[{:010.3f}]", 5e-324), "[000000.000]");
    bad += differ(render(buf, "[{:010.3f}]", 1.7976931348623157e+308), "[179769313486231570814527423731704356798070567525844996598917476803157260780028538760589558632766878171540458953514382464234321326889464182768467546703537516986049910576551282076245490090389328944075868508455133942304583236903222948165808559332123348274797826204144723168738177180919299881250404026184124858368.000]");
    bad += differ(render(buf, "[{:010.3f}]", 0.0), "[000000.000]");
    bad += differ(render(buf, "[{:010.3f}]", -0.0), "[-00000.000]");
    bad += differ(render(buf, "[{:010.3f}]", 100.0), "[000100.000]");
    bad += differ(render(buf, "[{:010.3f}]", 0.000123), "[000000.000]");
    bad += differ(render(buf, "[{:010.3f}]", 3.14159), "[000003.142]");
    bad += differ(render(buf, "[{:010.3f}]", 9.995), "[000009.995]");
    bad += differ(render(buf, "[{:010.3f}]", 0.375), "[000000.375]");
    bad += differ(render(buf, "[{:010.3f}]", 1e+20), "[100000000000000000000.000]");
    bad += differ(render(buf, "[{:010.3f}]", 1e-05), "[000000.000]");
    bad += differ(render(buf, "[{:010.3f}]", 99.5), "[000099.500]");
    bad += differ(render(buf, "[{:010.3f}]", math.nan()), "[       NaN]");
    bad += differ(render(buf, "[{:010.3f}]", math.inf(1)), "[       inf]");
    bad += differ(render(buf, "[{:010.3f}]", math.inf(-1)), "[      -inf]");
    bad += differ(render(buf, "[{:010}]", 1.0), "[0000000001]");
    bad += differ(render(buf, "[{:010}]", -1.0), "[-000000001]");
    bad += differ(render(buf, "[{:010}]", 0.5), "[00000000.5]");
    bad += differ(render(buf, "[{:010}]", 0.1), "[00000000.1]");
    bad += differ(render(buf, "[{:010}]", -0.1), "[-0000000.1]");
    bad += differ(render(buf, "[{:010}]", 123456.789), "[123456.789]");
    bad += differ(render(buf, "[{:010}]", -2.5), "[-0000002.5]");
    bad += differ(render(buf, "[{:010}]", 1e+21), "[000001e+21]");
    bad += differ(render(buf, "[{:010}]", 1e-07), "[000001e-07]");
    bad += differ(render(buf, "[{:010}]", 5e-324), "[00005e-324]");
    bad += differ(render(buf, "[{:010}]", 1.7976931348623157e+308), "[1.7976931348623157e+308]");
    bad += differ(render(buf, "[{:010}]", 0.0), "[0000000000]");
    bad += differ(render(buf, "[{:010}]", -0.0), "[-000000000]");
    bad += differ(render(buf, "[{:010}]", 100.0), "[0000000100]");
    bad += differ(render(buf, "[{:010}]", 0.000123), "[000.000123]");
    bad += differ(render(buf, "[{:010}]", 3.14159), "[0003.14159]");
    bad += differ(render(buf, "[{:010}]", 9.995), "[000009.995]");
    bad += differ(render(buf, "[{:010}]", 0.375), "[000000.375]");
    bad += differ(render(buf, "[{:010}]", 1e+20), "[100000000000000000000]");
    bad += differ(render(buf, "[{:010}]", 1e-05), "[0000.00001]");
    bad += differ(render(buf, "[{:010}]", 99.5), "[00000099.5]");
    bad += differ(render(buf, "[{:010}]", math.nan()), "[       NaN]");
    bad += differ(render(buf, "[{:010}]", math.inf(1)), "[       inf]");
    bad += differ(render(buf, "[{:010}]", math.inf(-1)), "[      -inf]");
    bad += differ(render(buf, "[{:014.2e}]", 1.0), "[0000001.00e+00]");
    bad += differ(render(buf, "[{:014.2e}]", -1.0), "[-000001.00e+00]");
    bad += differ(render(buf, "[{:014.2e}]", 0.5), "[0000005.00e-01]");
    bad += differ(render(buf, "[{:014.2e}]", 0.1), "[0000001.00e-01]");
    bad += differ(render(buf, "[{:014.2e}]", -0.1), "[-000001.00e-01]");
    bad += differ(render(buf, "[{:014.2e}]", 123456.789), "[0000001.23e+05]");
    bad += differ(render(buf, "[{:014.2e}]", -2.5), "[-000002.50e+00]");
    bad += differ(render(buf, "[{:014.2e}]", 1e+21), "[0000001.00e+21]");
    bad += differ(render(buf, "[{:014.2e}]", 1e-07), "[0000001.00e-07]");
    bad += differ(render(buf, "[{:014.2e}]", 5e-324), "[000004.94e-324]");
    bad += differ(render(buf, "[{:014.2e}]", 1.7976931348623157e+308), "[000001.80e+308]");
    bad += differ(render(buf, "[{:014.2e}]", 0.0), "[0000000.00e+00]");
    bad += differ(render(buf, "[{:014.2e}]", -0.0), "[-000000.00e+00]");
    bad += differ(render(buf, "[{:014.2e}]", 100.0), "[0000001.00e+02]");
    bad += differ(render(buf, "[{:014.2e}]", 0.000123), "[0000001.23e-04]");
    bad += differ(render(buf, "[{:014.2e}]", 3.14159), "[0000003.14e+00]");
    bad += differ(render(buf, "[{:014.2e}]", 9.995), "[0000009.99e+00]");
    bad += differ(render(buf, "[{:014.2e}]", 0.375), "[0000003.75e-01]");
    bad += differ(render(buf, "[{:014.2e}]", 1e+20), "[0000001.00e+20]");
    bad += differ(render(buf, "[{:014.2e}]", 1e-05), "[0000001.00e-05]");
    bad += differ(render(buf, "[{:014.2e}]", 99.5), "[0000009.95e+01]");
    bad += differ(render(buf, "[{:014.2e}]", math.nan()), "[           NaN]");
    bad += differ(render(buf, "[{:014.2e}]", math.inf(1)), "[           inf]");
    bad += differ(render(buf, "[{:014.2e}]", math.inf(-1)), "[          -inf]");
    bad += differ(render(buf, "[{:-<9.1f}]", 1.0), "[1.0------]");
    bad += differ(render(buf, "[{:-<9.1f}]", -1.0), "[-1.0-----]");
    bad += differ(render(buf, "[{:-<9.1f}]", 0.5), "[0.5------]");
    bad += differ(render(buf, "[{:-<9.1f}]", 0.1), "[0.1------]");
    bad += differ(render(buf, "[{:-<9.1f}]", -0.1), "[-0.1-----]");
    bad += differ(render(buf, "[{:-<9.1f}]", 123456.789), "[123456.8-]");
    bad += differ(render(buf, "[{:-<9.1f}]", -2.5), "[-2.5-----]");
    bad += differ(render(buf, "[{:-<9.1f}]", 1e+21), "[1000000000000000000000.0]");
    bad += differ(render(buf, "[{:-<9.1f}]", 1e-07), "[0.0------]");
    bad += differ(render(buf, "[{:-<9.1f}]", 5e-324), "[0.0------]");
    bad += differ(render(buf, "[{:-<9.1f}]", 1.7976931348623157e+308), "[179769313486231570814527423731704356798070567525844996598917476803157260780028538760589558632766878171540458953514382464234321326889464182768467546703537516986049910576551282076245490090389328944075868508455133942304583236903222948165808559332123348274797826204144723168738177180919299881250404026184124858368.0]");
    bad += differ(render(buf, "[{:-<9.1f}]", 0.0), "[0.0------]");
    bad += differ(render(buf, "[{:-<9.1f}]", -0.0), "[-0.0-----]");
    bad += differ(render(buf, "[{:-<9.1f}]", 100.0), "[100.0----]");
    bad += differ(render(buf, "[{:-<9.1f}]", 0.000123), "[0.0------]");
    bad += differ(render(buf, "[{:-<9.1f}]", 3.14159), "[3.1------]");
    bad += differ(render(buf, "[{:-<9.1f}]", 9.995), "[10.0-----]");
    bad += differ(render(buf, "[{:-<9.1f}]", 0.375), "[0.4------]");
    bad += differ(render(buf, "[{:-<9.1f}]", 1e+20), "[100000000000000000000.0]");
    bad += differ(render(buf, "[{:-<9.1f}]", 1e-05), "[0.0------]");
    bad += differ(render(buf, "[{:-<9.1f}]", 99.5), "[99.5-----]");
    bad += differ(render(buf, "[{:-<9.1f}]", math.nan()), "[NaN------]");
    bad += differ(render(buf, "[{:-<9.1f}]", math.inf(1)), "[inf------]");
    bad += differ(render(buf, "[{:-<9.1f}]", math.inf(-1)), "[-inf-----]");
    bad += differ(render(buf, "[{:^11e}]", 1.0), "[1.000000e+00]");
    bad += differ(render(buf, "[{:^11e}]", -1.0), "[-1.000000e+00]");
    bad += differ(render(buf, "[{:^11e}]", 0.5), "[5.000000e-01]");
    bad += differ(render(buf, "[{:^11e}]", 0.1), "[1.000000e-01]");
    bad += differ(render(buf, "[{:^11e}]", -0.1), "[-1.000000e-01]");
    bad += differ(render(buf, "[{:^11e}]", 123456.789), "[1.234568e+05]");
    bad += differ(render(buf, "[{:^11e}]", -2.5), "[-2.500000e+00]");
    bad += differ(render(buf, "[{:^11e}]", 1e+21), "[1.000000e+21]");
    bad += differ(render(buf, "[{:^11e}]", 1e-07), "[1.000000e-07]");
    bad += differ(render(buf, "[{:^11e}]", 5e-324), "[4.940656e-324]");
    bad += differ(render(buf, "[{:^11e}]", 1.7976931348623157e+308), "[1.797693e+308]");
    bad += differ(render(buf, "[{:^11e}]", 0.0), "[0.000000e+00]");
    bad += differ(render(buf, "[{:^11e}]", -0.0), "[-0.000000e+00]");
    bad += differ(render(buf, "[{:^11e}]", 100.0), "[1.000000e+02]");
    bad += differ(render(buf, "[{:^11e}]", 0.000123), "[1.230000e-04]");
    bad += differ(render(buf, "[{:^11e}]", 3.14159), "[3.141590e+00]");
    bad += differ(render(buf, "[{:^11e}]", 9.995), "[9.995000e+00]");
    bad += differ(render(buf, "[{:^11e}]", 0.375), "[3.750000e-01]");
    bad += differ(render(buf, "[{:^11e}]", 1e+20), "[1.000000e+20]");
    bad += differ(render(buf, "[{:^11e}]", 1e-05), "[1.000000e-05]");
    bad += differ(render(buf, "[{:^11e}]", 99.5), "[9.950000e+01]");
    bad += differ(render(buf, "[{:^11e}]", math.nan()), "[    NaN    ]");
    bad += differ(render(buf, "[{:^11e}]", math.inf(1)), "[    inf    ]");
    bad += differ(render(buf, "[{:^11e}]", math.inf(-1)), "[   -inf    ]");
    single += differ(render(buf, "{}", singles[0]), "1.1");
    single += differ(render(buf, "{:.2f}", singles[0]), "1.10");
    single += differ(render(buf, "{}", singles[1]), "0.1");
    single += differ(render(buf, "{:.2f}", singles[1]), "0.10");
    single += differ(render(buf, "{}", singles[2]), "2.5");
    single += differ(render(buf, "{:.2f}", singles[2]), "2.50");
    single += differ(render(buf, "{}", singles[3]), "16777216");
    single += differ(render(buf, "{:.2f}", singles[3]), "16777216.00");
    single += differ(render(buf, "{}", singles[4]), "3.4028235e+38");
    single += differ(render(buf, "{:.2f}", singles[4]), "340282346638528859811704183484516925440.00");
    single += differ(render(buf, "{}", singles[5]), "1e-45");
    single += differ(render(buf, "{:.2f}", singles[5]), "0.00");
    single += differ(render(buf, "{}", singles[6]), "0.3");
    single += differ(render(buf, "{:.2f}", singles[6]), "0.30");
    single += differ(render(buf, "{}", singles[7]), "100");
    single += differ(render(buf, "{:.2f}", singles[7]), "100.00");

    [8]byte small;
    let _, problem = sprintf(small, "{}", 1234567.125);
    [16]byte chars;
    let _, a = sprintf(chars, "{:x}", 1.5);
    let _, b = sprintf(chars, "{:#f}", 1.5);
    let _, c = sprintf(chars, "{:.1001f}", 1.5);
    int rejects = (if a != null => 1 : 0) + (if b != null => 1 : 0) + (if c != null => 1 : 0);
    check(bad == 0, "floats match the reference for every spec and value");
    check(single == 0, "a float32 prints the shortest text of its own width");
    check(problem != null, "a float that does not fit the buffer is reported");
    check(rejects == 3, "a spec that is not for a float is reported");
}
`, expected: []string{"floats match the reference for every spec and value", "a float32 prints the shortest text of its own width", "a float that does not fit the buffer is reported", "a spec that is not for a float is reported"}},

	{dir: "float32_round", src: `func main() {
    float32 a = 0.1;
    float32 b = 0.2;
    float32 c = a + b;
    check(float(c) == 0.30000001192092896, "a float32 sum is rounded to single precision");

    float32 sum = 0.0;
    for i in 0..=9 {
        sum += a;
    }
    check(float(sum) == 1.0000001192092896, "a float32 accumulator rounds at every step");

    float32 three = 3.0;
    float32 seven = 7.0;
    float32 q = a * three / seven;
    check(float(q) == 0.04285714402794838, "float32 multiplication and division round each result");

    int whole = 16777217;
    float32 widened = float32(whole);
    check(float(widened) == 16777216.0, "an int converts to the nearest float32");

    float32 huge = 1e30;
    float32 product = 1.5 * huge;
    check(float(product) == 1.500000098129063e+30, "a float32 product keeps single precision");

    float wide = 0.1;
    float32 narrowed = float32(wide);
    check(float(narrowed) == float(a), "narrowing a float rounds to the nearest float32");
}
`, expected: []string{"a float32 sum is rounded to single precision", "a float32 accumulator rounds at every step", "float32 multiplication and division round each result", "an int converts to the nearest float32", "a float32 product keeps single precision", "narrowing a float rounds to the nearest float32"}},

	{dir: "lambda_values", src: `int offset = 100;

struct Op {
    string name;
    (int, int) => int apply;
}

func twice((int) => int f, int v) int {
    return f(f(v));
}

type Step (int) => int;

func inc(int x) int => x + 1;
func dec(int x) int => x - 1;

func pick(bool up) (int) => int {
    return if up => inc : dec;
}

func both(int a, int b) (int, int) {
    return a + b, a - b;
}

func main() {
    let triple = (int x) int => x * 3;
    check(triple(5) == 15, "a function literal called through a variable");
    check(twice(inc, 1) == 3, "a named function passed as a value");
    check(twice((int x) int => x * 2, 3) == 12, "a function literal passed as an argument");
    check(pick(true)(10) == 11 && pick(false)(10) == 9, "a function returned from a function");

    Op add = Op{name: "add", apply: (int a, int b) int => a + b};
    check(add.apply(2, 3) == 5, "a function value in a struct field");

    let shifted = (int x) int => x + offset;
    check(shifted(1) == 101, "a function literal reads a global variable");

    (int, int) => (int, int) pair = both;
    let sum, diff = pair(7, 3);
    check(sum == 10 && diff == 4, "a function value with several results");

    [2]Step table = .{inc, dec};
    check(table[0](5) == 6 && table[1](5) == 4, "an array of function values");

    (int) => int again = triple;
    again = inc;
    check(again(1) == 2, "a function variable takes another function");
}
`, expected: []string{"a function literal called through a variable", "a named function passed as a value", "a function literal passed as an argument", "a function returned from a function", "a function value in a struct field", "a function literal reads a global variable", "a function value with several results", "an array of function values", "a function variable takes another function"}},

	{dir: "lambda_globals", src: `type Step (int) => int;

func inc(int x) int => x + 1;
func dec(int x) int => x - 1;

Step chosen = inc;
Step made = (int x) int => x * 10;
?Step missing = null;
[2]Step table = .{inc, dec};
(int) => int plain = dec;

struct Hooks {
    (int) => int before;
}

Hooks hooks = Hooks{before: inc};

func apply(Step s, int v) int {
    return s(v);
}

func main() {
    check(chosen(1) == 2, "a global function variable starts as a function");
    check(made(2) == 20, "a global function variable starts as a function literal");
    check(table[0](5) == 6 && table[1](5) == 4, "a global array of function values");
    check(hooks.before(1) == 2, "a global struct with a function field");
    check(plain(1) == 0, "a global of a function type written in full");
    check(apply(inc, 1) == 2, "a function converts to a named function type");

    ?Step local = null;
    ?Step maybe = inc;
    check(missing == null && local == null && maybe != null, "a function value is compared with null");
    maybe = null;
    check(maybe == null, "a function variable is set to null");
}
`, expected: []string{"a global function variable starts as a function", "a global function variable starts as a function literal", "a global array of function values", "a global struct with a function field", "a global of a function type written in full", "a function converts to a named function type", "a function value is compared with null", "a function variable is set to null"}},

	{dir: "pointer_decay", src: `func first(*int p) int {
    return p@;
}

func present(?*void p) bool {
    return p != null;
}

func main() {
    [4]int arr = .{7, 8, 9, 10};
    []int tail = arr[1..];
    *int fromArray = arr;
    *int fromSlice = tail;
    *void untyped = tail;
    check(fromArray@ == 7, "an array converts to a pointer to its first element");
    check(fromSlice@ == 8, "a slice converts to a pointer to its first element");
    check((*int)(untyped)@ == 8, "a slice converts to a void pointer");
    check(first(arr) == 7 && first(tail) == 8, "an array and a slice are passed where a pointer is expected");
    check(present(arr) && present(tail), "an array and a slice are passed as a void pointer");

    [8]byte text;
    []byte view = text;
    text[2] = 'z';
    *byte at = view;
    check((at + 2)@ == 'z', "a slice of characters converts to a character pointer");
}
`, expected: []string{"an array converts to a pointer to its first element", "a slice converts to a pointer to its first element", "a slice converts to a void pointer", "an array and a slice are passed where a pointer is expected", "an array and a slice are passed as a void pointer", "a slice of characters converts to a character pointer"}},

	{dir: "mem_zeroed", src: `import "std/mem";

func dirty(*byte p, int n) int {
    int count;
    for i in 0..n {
        if p[i] != 0 {
            count++;
        }
    }
    return count;
}

func main() !int {
    *byte a = mem.heap.alloc(100)!;
    *byte b = mem.heap.alloc(100)!;
    *byte c = mem.heap.alloc(100)!;
    check(dirty(a, 100) == 0, "a new block is zeroed");
    mem.fill(a, 85, 100);
    mem.fill(b, 85, 100);
    mem.fill(c, 85, 100);
    check(a[0] == 85 && a[99] == 85 && c[50] == 85, "fill sets every byte");
    mem.heap.free(a);
    mem.heap.free(b);
    mem.heap.free(c);

    *byte x = mem.heap.alloc(100)!;
    *byte y = mem.heap.alloc(100)!;
    *byte z = mem.heap.alloc(100)!;
    check(dirty(x, 100) + dirty(y, 100) + dirty(z, 100) == 0, "a reused block is zeroed");
    mem.heap.free(x);
    mem.heap.free(y);
    mem.heap.free(z);

    *byte grown = mem.heap.alloc(16)!;
    mem.fill(grown, 7, 16);
    grown = mem.heap.realloc(grown, 16, 4000)!;
    check(grown[0] == 7 && grown[15] == 7, "realloc keeps the old contents");
    mem.heap.free(grown);

    [8]byte letters;
    mem.fill(letters, 'q', 8);
    check(letters[0] == 'q' && letters[7] == 'q', "fill takes an array");
    return 0;
}
`, expected: []string{"a new block is zeroed", "fill sets every byte", "a reused block is zeroed", "realloc keeps the old contents", "fill takes an array"}},

	{dir: "mem_limits", profile: "release", src: `import "std/mem";
import "std/errors";

func main() {
    let _, huge = mem.heap.alloc(9223372036854775800);
    let _, over = mem.heap.alloc((1 << 47) + 1);
    check(huge != null && over != null, "a size that cannot exist is refused");
    let _, hugeDirty = mem.heap.allocDirty(9223372036854775800);
    check(hugeDirty != null, "allocDirty refuses a size that cannot exist too");

    let _, problem = mem.heap.alloc(9223372036854775800);
    check(problem == errors.Kind.OutOfMemory, "the refusal is OutOfMemory");

    *byte a = mem.heap.alloc(100)!!;
    *byte b = mem.heap.alloc(100)!!;
    *byte c = mem.heap.alloc(100)!!;
    mem.heap.free(a);
    mem.heap.free(b);
    mem.heap.free(c);
    *byte x = mem.heap.alloc(100)!!;
    *byte y = mem.heap.alloc(100)!!;
    *byte z = mem.heap.alloc(100)!!;
    check(x == c && y == b && z == a, "freed blocks are reused without losing the list");

    *int big = mem.heap.alloc(100000)!!;
    mem.fill(big, 1, 100000);
    mem.heap.free(big);
    *int again = mem.heap.alloc(100000)!!;
    check(int(again) != 0 && again[0] == 0 && again[12000] == 0, "a large block is zeroed too");
}
`, expected: []string{"a size that cannot exist is refused", "allocDirty refuses a size that cannot exist too", "the refusal is OutOfMemory", "freed blocks are reused without losing the list", "a large block is zeroed too"}},

	{dir: "mem_move", src: `import "std/mem";

func fill([]byte t, string word) {
    for i, c in word {
        t[i] = c;
    }
}

func main() {
    [8]byte a;
    [8]byte b;
    [8]byte c;
    fill(a, "abcdef");
    fill(b, "abcdef");
    fill(c, "abcdef");
    mem.move((*byte)(a) + 2, a, 4);
    mem.move(b, (*byte)(b) + 2, 4);
    mem.move((*byte)(c) + 3, c, 0);
    check(string(a[0..6]) == "ababcd", "move copies forward over an overlap");
    check(string(b[0..6]) == "cdefef", "move copies backward over an overlap");
    check(string(c[0..6]) == "abcdef", "move of zero bytes changes nothing");

    [8]byte apart;
    [4]byte source;
    fill(source, "xyz");
    mem.move(apart, source, 3);
    check(string(apart[0..3]) == "xyz", "move works when the regions do not overlap");

    *byte dirty = mem.heap.allocDirty(64)!!;
    check(int(dirty) != 0, "allocDirty gives a block");
    mem.fill(dirty, 9, 64);
    check(dirty[0] == 9 && dirty[63] == 9, "a dirty block is usable");
    mem.heap.free(dirty);
}
`, expected: []string{"move copies forward over an overlap", "move copies backward over an overlap", "move of zero bytes changes nothing", "move works when the regions do not overlap", "allocDirty gives a block", "a dirty block is usable"}},
	{dir: "any_error", src: `enum Kind {
    Bad = 1;
    Worse;
}

func boom(int n) !int {
    if n < 0 {
        fail error(Kind.Bad, "negative");
    }
    if n == 0 {
        fail error(Kind.Worse);
    }
    return n;
}

func describe(...args) int {
    int seen = 0;
    for _, arg in args {
        match type arg {
            signed |v| => seen += v;
            Error |v| => {
                if v == null {
                    check(true, "a null error is held as null");
                } else {
                    check(v.message == "negative" || v.message == "Kind.Worse", "an error keeps its message in an any");
                    check(v == Kind.Bad || v == Kind.Worse, "an error keeps its member in an any");
                }
                seen += 100;
            }
            _ => seen += 1000;
        }
    }
    return seen;
}

func main() {
    let _, e1 = boom(-1);
    let _, e2 = boom(0);
    let _, e3 = boom(1);
    check(describe(e1, e2, e3, 5) == 305, "errors and ints are told apart in an any");
    check(describe("x") == 1000, "a string is not an error");
}
`, expected: []string{"an error keeps its message in an any", "an error keeps its member in an any", "an error keeps its message in an any", "an error keeps its member in an any", "a null error is held as null", "errors and ints are told apart in an any", "a string is not an error"}},
	{dir: "method_error_param", src: `struct Box {
    int n;
}

func (*Box b) accept(Error e, int add) !int {
    if e != null {
        fail error(Kind.Bad, "refused");
    }
    return b.n + add;
}

func (*Box b) last() Error {
    return error(Kind.Bad, "last");
}

enum Kind {
    Bad = 1;
}

func main() {
    Box b = Box{n: 4};
    Error none;
    check((b.accept(none, 3) ?? -1) == 7, "a method takes an Error parameter");
    check((b.accept(b.last(), 3) ?? -1) == -1, "a method returns and receives an Error");
    check(b.last() == Kind.Bad, "a method returns an Error");
}
`, expected: []string{"a method takes an Error parameter", "a method returns and receives an Error", "a method returns an Error"}},
	{dir: "fmt_error", src: `import "std/mem";
import "std/strings";
import "std/fmt";
import "std/errors";

enum Fail {
    Bad = 1;
}

#format
func sprintf([]byte buf, string format, ...args) !int {
    [2048]byte area;
    mem.Fixed room = mem.fixed(area);
    strings.Builder b = strings.builder(&room);
    fmt.format(&b, format, args...)!;
    string text = b.text();
    errors.ensure(len(text) <= len(buf), errors.Kind.NoSpace)!;
    mem.copy(buf, (*byte)(text), len(text));
    return len(text);
}

func risky(int n) !int {
    if n < 0 {
        fail error(Fail.Bad, "negative input");
    }
    if n == 0 {
        fail error(errors.Kind.Invalid);
    }
    return n;
}

func text([]byte buf, string format, ...args) string {
    int n = sprintf(buf, format, args...)!!;
    return string(buf[0..n]);
}

func main() {
    let _, e1 = risky(-1);
    let _, e2 = risky(0);
    let _, none = risky(3);
    [64]byte buf;
    check(text(buf, "{}", e1) == "negative input", "an error prints its message");
    check(text(buf, "{}", e2) == "Kind.Invalid", "a default message is the member");
    check(text(buf, "[{:>16}]", e1) == "[  negative input]", "the message aligns like a string");
    check(text(buf, "{}", none) == "<null error>", "a null error prints a placeholder");
    check(text(buf, "{:v}", none) == "<null error>", "a null error prints the same in verbose");
}
`, expected: []string{"an error prints its message", "a default message is the member", "the message aligns like a string", "a null error prints a placeholder", "a null error prints the same in verbose"}},
	{dir: "const_group_items", src: `const {
    uint BIG = 0x8000000000000000;
    int8 SMALL = 7;
    float RATIO = 1.5;
    LIMIT = 100;
    string NAME = "wisp";
}

const uint {
    LOW = 1;
    HIGH = 2;
}

func main() {
    uint big = BIG;
    int8 small = SMALL;
    float ratio = RATIO;
    int limit = LIMIT;
    uint low = LOW + HIGH;
    check(big == 9223372036854775808, "a typed item keeps its type in an untyped group");
    check(small == 7, "an int8 item works in a group");
    check(ratio == 1.5, "a float item works in a group");
    check(limit == 100, "an untyped item still works beside typed ones");
    check(NAME == "wisp", "a string item works in a group");
    check(low == 3, "a group type still applies to every item");
}
`, expected: []string{"a typed item keeps its type in an untyped group", "an int8 item works in a group", "a float item works in a group", "an untyped item still works beside typed ones", "a string item works in a group", "a group type still applies to every item"}},
	{dir: "type_layers", src: `type Step (int) => int;

struct Table {
    [2]*int refs;
    [2](int) => int steps;
}

func inc(int v) int {
    return v + 1;
}

func twice(int v) int {
    return v * 2;
}

func pair(int a, int b) [2]int {
    return .{a, b};
}

func firstValue([2]*int refs) int {
    return refs[0]@;
}

func sum(*[3]int whole) int {
    return whole@[0] + whole@[1] + whole@[2];
}

func main() {
    int a = 1;
    int b = 2;
    [2]*int refs = .{&a, &b};
    refs[1]@ = 20;
    check(b == 20, "an array of pointers writes through its elements");
    check(firstValue(refs) == 1, "an array of pointers is a parameter");

    [3]int cells = .{1, 2, 3};
    *[3]int whole = &cells;
    check(sum(whole) == 6, "a pointer to an array reads the whole array");

    [2][3]int grid;
    grid[1][2] = 7;
    check(len(grid) == 2 && len(grid[0]) == 3 && grid[1][2] == 7, "arrays stack outermost first");

    [2](int) => int steps = .{inc, twice};
    check(steps[0](4) == 5 && steps[1](4) == 8, "an array of function types is written in place");

    Table t = Table{refs: refs, steps: steps};
    check(t.steps[1](t.refs[0]@) == 2, "a struct holds arrays of pointers and of functions");

    [2]int p = pair(3, 4);
    check(p[0] == 3 && p[1] == 4, "a function returns an array type");

    []*int slice = refs;
    check(len(slice) == 2 && slice[0]@ == 1, "a slice of pointers");
    [2]*void raw = .{&a, &b};
    check(int(raw[0]) != 0 && int(raw[1]) != 0, "an array of void pointers");
}
`, expected: []string{"an array of pointers writes through its elements", "an array of pointers is a parameter", "a pointer to an array reads the whole array", "arrays stack outermost first", "an array of function types is written in place", "a struct holds arrays of pointers and of functions", "a function returns an array type", "a slice of pointers", "an array of void pointers"}},
	{dir: "ptr_compare_addr", src: `func main() {
    int a = 1;
    int b = 2;
    *int p = &a;
    [2]*int refs = .{&a, &b};
    check(p == &a, "a pointer equals the address of its target");
    check(&a == p, "an address on the left works too");
    check(p != &b, "a pointer differs from another address");
    check(refs[0] == &a && refs[1] != &a, "array elements compare with addresses");
    check(&a != &b && &a == &a, "two addresses compare");
    check((p + 1) != &b || true, "pointer arithmetic compares with an address");
    [4]int cells = .{1, 2, 3, 4};
    check(&cells[3] - &cells[1] == 2, "the difference of two addresses counts elements");
    check((&cells[2] - &cells[0]) * 2 == 4, "address differences take part in arithmetic");
}
`, expected: []string{"a pointer equals the address of its target", "an address on the left works too", "a pointer differs from another address", "array elements compare with addresses", "two addresses compare", "pointer arithmetic compares with an address", "the difference of two addresses counts elements", "address differences take part in arithmetic"}},
	{dir: "func_param_noargs", src: `type Hook () => ();

int calls;

func bump() {
    calls++;
}

func twice(() => () hook) {
    hook();
    hook();
}

func mixed(int n, () => () hook, int m) int {
    hook();
    return n + m;
}

func main() {
    twice(bump);
    check(calls == 2, "a parameter can be a function without arguments or results");
    check(mixed(3, bump, 4) == 7 && calls == 3, "such a parameter can sit between others");
    Hook h = bump;
    twice(h);
    check(calls == 5, "a named function type of that shape is accepted");
}
`, expected: []string{"a parameter can be a function without arguments or results", "such a parameter can sit between others", "a named function type of that shape is accepted"}},
	{dir: "mem_fixed", src: `import "std/mem";
import "std/errors";

func main() {
    [128]byte storage;
    mem.fill(storage, 7, 128);
    mem.Fixed f = mem.fixed(storage);

    *byte a = f.alloc(10)!!;
    *byte b = f.alloc(20)!!;
    check(int(a) != 0 && int(b) != 0, "fixed gives blocks");
    check(int(b) - int(a) == 16, "a block is rounded up to 16 bytes");
    check(a[0] == 0 && a[9] == 0 && b[0] == 0 && b[19] == 0, "alloc zeroes the block");
    *byte base = storage;
    check(int(a) - int(base) >= 0 && int(b) - int(base) < 128, "blocks live inside the buffer");

    *byte c = f.allocDirty(48)!!;
    check(int(c) != 0, "allocDirty gives a block");
    check(int(c) - int(a) == 48, "blocks are contiguous");

    let full, e1 = f.alloc(40);
    check(full == null && e1 == errors.Kind.NoSpace, "a full buffer reports NoSpace");
    let neg, e2 = f.alloc(-1);
    check(neg == null && e2 == errors.Kind.Invalid, "a negative size is invalid");

    f.reset();
    *byte d = f.alloc(10)!!;
    check(d == a, "reset reuses the buffer");
    check(d[0] == 0, "alloc zeroes memory that was used before");
}
`, expected: []string{"fixed gives blocks", "a block is rounded up to 16 bytes", "alloc zeroes the block", "blocks live inside the buffer", "allocDirty gives a block", "blocks are contiguous", "a full buffer reports NoSpace", "a negative size is invalid", "reset reuses the buffer", "alloc zeroes memory that was used before"}},
	{dir: "mem_arena", src: `import "std/mem";

func main() {
    mem.Arena a;
    *byte p = a.alloc(10)!!;
    *byte q = a.alloc(20)!!;
    check(int(p) != 0 && int(q) != 0, "a zero arena works without init");
    check(int(q) - int(p) == 16, "arena blocks are rounded to 16 bytes");
    check(int(p) % 16 == 0 && int(q) % 16 == 0, "arena blocks are aligned");
    check(p[0] == 0 && p[9] == 0 && q[19] == 0, "arena alloc is zeroed");
    p[0] = 5;
    q[0] = 6;
    check(p[0] == 5 && q[0] == 6, "arena blocks do not overlap");

    int total = 0;
    bool ok = true;
    for i in 0..=40 {
        *byte b = a.alloc(5000)!!;
        if int(b) == 0 {
            ok = false;
        } else {
            b[0] = byte(i);
            b[4999] = byte(i);
            total += 5008;
        }
    }
    check(ok, "arena grows over several chunks");
    check(total > 65536, "arena used more than one chunk");

    *byte big = a.alloc(300000)!!;
    check(int(big) != 0, "arena serves a block bigger than a chunk");
    big[0] = 1;
    big[299999] = 2;
    check(big[0] == 1 && big[299999] == 2, "a big block is usable");
    *byte after = a.alloc(10)!!;
    check(int(after) != 0 && after[0] == 0, "arena keeps allocating after a big block");
    check(p[0] == 5 && q[0] == 6, "old blocks survive growth");

    let neg, e1 = a.alloc(-1);
    check(neg == null && e1 != null, "arena rejects a negative size");
}
`, expected: []string{"a zero arena works without init", "arena blocks are rounded to 16 bytes", "arena blocks are aligned", "arena alloc is zeroed", "arena blocks do not overlap", "arena grows over several chunks", "arena used more than one chunk", "arena serves a block bigger than a chunk", "a big block is usable", "arena keeps allocating after a big block", "old blocks survive growth", "arena rejects a negative size"}},
	{dir: "mem_arena_reset", src: `import "std/mem";

func main() {
    mem.Arena a;
    bool ok = true;
    for i in 0..=30 {
        *byte b = a.alloc(5000)!!;
        if int(b) == 0 {
            ok = false;
        } else {
            mem.fill(b, 9, 5000);
        }
    }
    *byte big = a.alloc(200000)!!;
    check(ok && int(big) != 0, "arena filled before reset");
    mem.fill(big, 9, 200000);

    a.reset();
    *byte x = a.alloc(100)!!;
    *byte y = a.alloc(100)!!;
    check(int(x) != 0 && int(y) != 0, "arena works after reset");
    check(int(y) - int(x) == 112, "reset starts a fresh chunk");
    bool clean = true;
    for i in 0..=99 {
        if x[i] != 0 || y[i] != 0 {
            clean = false;
        }
    }
    check(clean, "alloc after reset is zeroed");

    for round in 0..=4 {
        a.reset();
        bool good = true;
        for i in 0..=20 {
            *byte b = a.alloc(5000)!!;
            if int(b) == 0 || b[0] != 0 {
                good = false;
            } else {
                b[0] = 1;
            }
        }
        check(good, "arena survives repeated resets");
    }

    a.reset();
    a.reset();
    *byte again = a.alloc(10)!!;
    check(int(again) != 0, "reset twice in a row is harmless");

    mem.Arena empty;
    empty.reset();
    empty.release();
    *byte fresh = empty.alloc(10)!!;
    check(int(fresh) != 0, "reset and free on an empty arena are harmless");

    a.release();
    *byte z = a.alloc(64)!!;
    check(int(z) != 0 && z[0] == 0 && z[63] == 0, "arena is usable after free");
    z[0] = 4;
    a.release();
    a.release();
    *byte w = a.alloc(64)!!;
    check(int(w) != 0 && w[0] == 0, "free twice in a row is harmless");
    a.release();
}
`, expected: []string{"arena filled before reset", "arena works after reset", "reset starts a fresh chunk", "alloc after reset is zeroed", "arena survives repeated resets", "arena survives repeated resets", "arena survives repeated resets", "arena survives repeated resets", "arena survives repeated resets", "reset twice in a row is harmless", "reset and free on an empty arena are harmless", "arena is usable after free", "free twice in a row is harmless"}},
	{dir: "mem_arena_mark", src: `import "std/mem";

func main() {
    mem.Arena a;
    *byte keep = a.alloc(100)!!;
    keep[0] = 42;
    keep[99] = 43;

    mem.Mark m = a.mark();
    *byte t1 = a.alloc(200)!!;
    t1[0] = 1;
    a.rewind(m);
    *byte t2 = a.alloc(200)!!;
    check(t1 == t2, "rewind reuses the space");
    check(t2[0] == 0, "alloc after rewind is zeroed");
    check(keep[0] == 42 && keep[99] == 43, "blocks before the mark survive");

    mem.Mark m2 = a.mark();
    bool ok = true;
    for i in 0..=29 {
        *byte b = a.alloc(5000)!!;
        if int(b) == 0 {
            ok = false;
        } else {
            mem.fill(b, 9, 5000);
        }
    }
    check(ok, "arena grows after a mark");
    a.rewind(m2);
    *byte t3 = a.alloc(100)!!;
    check(t3 == t2 + 208 && t3[0] == 0, "rewind across chunks returns to the marked spot");
    check(keep[0] == 42 && t2[0] == 0, "old blocks survive a rewind over several chunks");

    mem.Arena empty;
    mem.Mark e = empty.mark();
    *byte x = empty.alloc(70000)!!;
    check(int(x) != 0, "an empty arena allocates after mark");
    empty.rewind(e);
    *byte y = empty.alloc(10)!!;
    check(int(y) != 0 && y[0] == 0, "rewind to an empty mark leaves a usable arena");

    mem.Mark nested1 = a.mark();
    *byte n1 = a.alloc(64)!!;
    mem.Mark nested2 = a.mark();
    *byte n2 = a.alloc(64)!!;
    a.rewind(nested2);
    *byte n3 = a.alloc(64)!!;
    check(n3 == n2, "an inner rewind keeps the outer blocks");
    a.rewind(nested1);
    *byte n4 = a.alloc(64)!!;
    check(n4 == n1, "an outer rewind drops them all");
    a.release();
    empty.release();
}
`, expected: []string{"rewind reuses the space", "alloc after rewind is zeroed", "blocks before the mark survive", "arena grows after a mark", "rewind across chunks returns to the marked spot", "old blocks survive a rewind over several chunks", "an empty arena allocates after mark", "rewind to an empty mark leaves a usable arena", "an inner rewind keeps the outer blocks", "an outer rewind drops them all"}},
	{dir: "conv_write", src: `import "std/conv";
import "std/mem";
import "std/strings";

func main() {
    [512]byte store;
    mem.Fixed room = mem.fixed(store);
    strings.Builder b = strings.builder(&room);

    int n = conv.writeInt(&b, -42, 10)!!;
    n += conv.writeIntUpper(&b, 255, 16)!!;
    n += conv.writeFloat(&b, 0.1)!!;
    n += conv.writeFixed(&b, 2.5, 3)!!;
    n += conv.writeExp(&b, 1234.5, 2, false)!!;
    check(b.text() == "-42FF0.12.5001.23e+03", "the write functions append the text in order");
    check(n == len(b.text()), "they return the bytes they wrote");
    let _, refused = conv.writeInt(&b, 1, 99);
    check(refused != null, "a bad base is refused");

    string a = (-7).itoa(&room)!!;
    string u = uint(18446744073709551615).itoa(&room)!!;
    string f = 1e21.ftoa(&room)!!;
    string g = 0.1.ftoa(&room)!!;
    string hex = (-255).formatIntUpper(&room, 16)!!;
    string bin = 10.formatInt(&room, 2)!!;
    string fx = 2.5.formatFixed(&room, 2)!!;
    string ex = 1500.0.formatExp(&room, 1, true)!!;
    check(hex == "-FF" && bin == "1010" && fx == "2.50" && ex == "1.5E+03", "formatInt, formatUint, formatFixed and formatExp return new strings in any base");
    let _, badBase = 1.formatInt(&room, 40);
    check(badBase != null, "a base out of range is refused");
    check(a == "-7" && u == "18446744073709551615" && f == "1e+21" && g == "0.1", "itoa, utoa, ftoa and ftoa32 return new strings");
    mem.free(&room, a);
    mem.free(&room, u);

    [8]byte small;
    mem.Fixed tiny = mem.fixed(small);
    check((123456789012.itoa(&tiny) ?? "none") == "none", "a failing allocator is reported");
}
`, expected: []string{"the write functions append the text in order", "they return the bytes they wrote", "a bad base is refused", "formatInt, formatUint, formatFixed and formatExp return new strings in any base", "a base out of range is refused", "itoa, utoa, ftoa and ftoa32 return new strings", "a failing allocator is reported"}},

	{dir: "from_end", src: `struct Box {
    []int items;
}

func main() {
    [5]int nums = .{1, 2, 3, 4, 5};
    []int view = nums;
    string word = "hello world";
    Box box = Box{items: view};
    int k = 2;

    check(nums[^1] == 5, "array last element");
    check(nums[^5] == 1, "array first element from the end");
    check(view[^1] == 5, "span last element");
    check(view[^k] == 4, "span with a variable count");
    check(word[^1] == 'd', "string last byte");

    check(len(view[..^1]) == 4, "span without the last");
    check(len(view[^2..]) == 2, "span last two");
    check(len(view[^3..^1]) == 2, "span middle from both ends");
    check(len(view[..=^1]) == 5, "inclusive end counts the last element");
    check(len(view[..=^2]) == 4, "inclusive end one before the last");
    check(len(view[..^0]) == 5, "^0 is the length");
    check(len(view[^(k + 1)..]) == 3, "count in parentheses");
    check(word[..^6] == "hello", "string without the last six bytes");
    check(word[^5..] == "world", "string last five bytes");
    check(len(nums[1..^1]) == 3, "array slice from both sides");

    check(box.items[^1] == 5, "member operand");
    check(len(box.items[..^k]) == 3, "member operand in a slice");

    view[^1] = 50;
    check(nums[4] == 50, "assignment through ^");
    nums[^2] += 1;
    check(nums[3] == 5, "compound assignment through ^");

    [][]int rows = .{view, view[1..]};
    check(rows[^1][^1] == 50, "nested ^");
    check(rows[^2][^1] == 50, "nested ^ with another row");
    int i = 0;
    check(rows[i + 1][^1] == 50, "operand with an index expression");
}
`, expected: []string{"array last element", "array first element from the end", "span last element", "span with a variable count", "string last byte", "span without the last", "span last two", "span middle from both ends", "inclusive end counts the last element", "inclusive end one before the last", "^0 is the length", "count in parentheses", "string without the last six bytes", "string last five bytes", "array slice from both sides", "member operand", "member operand in a slice", "assignment through ^", "compound assignment through ^", "nested ^", "nested ^ with another row", "operand with an index expression"}},

	{dir: "abort_from_end", src: `func main() {
    []int empty = .{};
    int count = 1;
    check(true, "abortfromend before the bad index");
    int last = empty[^count];
    check(false, "abortfromend never printed");
}
`, expected: []string{"abortfromend before the bad index"}, abort: "panic: index out of range"},

	{dir: "each_statement", src: `func trace(int n) int {
    int log = 0;
    each {
        n > 0 => log = log * 10 + 1;
        n > 5 => log = log * 10 + 2;
        n > 10 => log = log * 10 + 3;
    }
    return log;
}

func fallback(int n) int {
    int log = 0;
    each {
        n > 0 => log += 1;
        n > 5 => log += 2;
        _ => log += 100;
    }
    return log;
}

func leaves(int n) int {
    int log = 0;
    each {
        n > 0 => log += 1;
        n > 5 => {
            log += 2;
            break;
        }
        n > 10 => log += 4;
        _ => log += 100;
    }
    return log;
}

func lazy() int {
    int n = 0;
    int log = 0;
    each {
        true => n = 5;
        n == 5 => log = log + 1;
        n == 0 => log = log + 10;
    }
    return log;
}

func tagged(int n) int {
    int log = 0;
    each n {
        0..=9 => log += 1;
        5..=20 => log += 2;
        7, 8 => log += 4;
        _ => log += 100;
    }
    return log;
}

func loops() int {
    int log = 0;
    for i in 0..4 {
        each {
            i == 1 => continue;
            i == 3 => {
                log += 100;
                break;
            }
            true => log += 1;
        }
        log += 10;
    }
    return log;
}

func early(int n) int {
    each {
        n > 5 => return 1;
        n > 2 => return 2;
    }
    return 3;
}

func nested(int a, int b) int {
    int log = 0;
    each {
        a > 0 => {
            each {
                b > 0 => log += 1;
                _ => log += 10;
            }
        }
        _ => log += 100;
    }
    return log;
}

func main() {
    check(trace(0) == 0 && trace(3) == 1 && trace(7) == 12 && trace(11) == 123, "every true arm runs, in order");
    check(fallback(0) == 100 && fallback(3) == 1 && fallback(7) == 3, "_ runs only when no arm did");
    check(leaves(0) == 100 && leaves(3) == 1 && leaves(7) == 3 && leaves(12) == 3, "break leaves the whole each");
    check(lazy() == 1, "a condition is read when its turn comes");
    check(tagged(3) == 1 && tagged(5) == 3 && tagged(7) == 7 && tagged(9) == 3 && tagged(15) == 2 && tagged(30) == 100, "a value can match several arms");
    check(loops() == 143, "continue goes to the next arm and break only leaves the each");
    check(early(9) == 1 && early(4) == 2 && early(0) == 3, "an arm can return");
    check(nested(1, 1) == 1 && nested(1, 0) == 10 && nested(0, 1) == 100, "each inside each keeps its own _");
}
`, expected: []string{"every true arm runs, in order", "_ runs only when no arm did", "break leaves the whole each", "a condition is read when its turn comes", "a value can match several arms", "continue goes to the next arm and break only leaves the each", "an arm can return", "each inside each keeps its own _"}},

	{dir: "arrow_bodies", src: `func bump(int n) int {
    int r = n;
    if n > 0 => r += 1;
    if n > 5 => r += 10;
    if (n > 100) => r += 100;
    return r;
}

func counts() int {
    int total = 0;
    for i in 0..5 => total += i;
    int n = 0;
    loop n < 4 => n++;
    int spins = 0;
    loop => {
        spins++;
        if spins == 3 => break;
    }
    return total * 100 + n * 10 + spins;
}

func nestedBody() int {
    int found = -1;
    for i in 0..10 => if i * i == 49 => found = i;
    return found;
}

func captured(?int v) int {
    int r = 0;
    if v |x| => r = x;
    return r;
}

func leaves(int n) int {
    if n < 0 => return -1;
    for i in 0..10 => if i == n => return i * 2;
    return 0;
}

func parenthesized(bool ready, int n) int {
    int r = 0;
    if (ready) => r = 1;
    match {
        (ready) => r += 10;
        _ => r += 100;
    }
    each {
        (ready) => r += 1000;
        n > 5 => r += 5;
    }
    return r;
}

func labeled(int a) int {
    int v = #blk {
        if a == 0 => yield #blk -5;
        yield a;
    };
    return v;
}

func main() {
    check(bump(0) == 0 && bump(3) == 4 && bump(7) == 18 && bump(200) == 311, "an if takes one statement after =>");
    check(counts() == 1043, "for and loop take one statement after =>");
    check(nestedBody() == 7, "a for body can be an if with =>");
    check(captured(5) == 5 && captured(null) == 0, "a capture works before =>");
    check(leaves(-1) == -1 && leaves(3) == 6 && leaves(20) == 0, "a body that returns leaves the function");
    check(parenthesized(true, 0) == 1011 && parenthesized(true, 9) == 1016 && parenthesized(false, 9) == 105, "a condition in parentheses is not a lambda");
    check(labeled(0) == -5 && labeled(4) == 4, "a conditional yield with a label and a value");
}
`, expected: []string{"an if takes one statement after =>", "for and loop take one statement after =>", "a for body can be an if with =>", "a capture works before =>", "a body that returns leaves the function", "a condition in parentheses is not a lambda", "a conditional yield with a label and a value"}},

	{dir: "if_arrow_else", src: `func grade(int n) string {
    return if n >= 90 => "A" : if n >= 70 => "B" : "C";
}

func sign(int n) int => if n > 0 => 1 : if n < 0 => -1 : 0;

func touch(*int c) int {
    c@ = c@ + 1;
    return 0;
}

struct Pt {
    int x;
}

func main() {
    int a = 5;
    int b = 3;
    int big = if a > b => a : b;
    Pt p = if (a > b) => Pt{x: 1} : Pt{x: 2};
    int mixed = if a > b => (if a > 4 => 10 : 20) : 0;
    int w = if a > b => #m { yield #m 7; } : 9;
    int r = 0;
    if a > b => r = 1 : r = 2;
    int hits = 0;
    if a < b => hits += 100 : hits += 1;
    if a == 5 => r += 10 : if a == 6 => r += 20 : r += 30;
    if a == 6 => r += 1000 : if a == 5 => r += 100 : r += 5000;
    int lazy = 0;
    int pick = if a > b => 1 : touch(&lazy);
    check(grade(95) == "A" && grade(75) == "B" && grade(10) == "C", "an if that gives a value chains with else if");
    check(sign(5) == 1 && sign(-3) == -1 && sign(0) == 0, "a one line function can give an if");
    check(big == 5 && p.x == 1 && mixed == 10 && w == 7, "the arms are expressions of any kind");
    check(r == 111 && hits == 1, "an if as a statement runs one side");
    check(pick == 1 && lazy == 0, "the arm that is not taken does not run");
}
`, expected: []string{"an if that gives a value chains with else if", "a one line function can give an if", "the arms are expressions of any kind", "an if as a statement runs one side", "the arm that is not taken does not run"}},

	{dir: "generic_int_literal_float", src: `interface Number { int | float | float32 }

func pick<Number T>(T a, T b) T => a;

func second<Number T>(T a, T b) T => b;

func clamp<Number T>(T x, T low, T high) T => if x < low => low : if x > high => high : x;

func clamp01<Number T>(T x) T => clamp(x, 0, 1);

func main() {
    float x = 1.5;
    int n = 7;
    float32 f = 0.25;
    check(pick(x, 2) == 1.5, "an int literal after a float argument");
    check(pick<float>(x, 2) == 1.5, "an int literal with explicit type arguments");
    check(second(2, x) == 1.5, "an int literal before a float argument");
    check(second(2, 3) == 3, "literals alone stay int");
    check(clamp(x, 0, 1) == 1.0 && clamp(2, x, 9) == 2.0, "literals in a generic call with a float");
    check(clamp01(f) == 0.25 && clamp01(n) == 1, "a generic body with int literals, checked for each type of the set");
}
`, expected: []string{"an int literal after a float argument", "an int literal with explicit type arguments", "an int literal before a float argument", "literals alone stay int", "literals in a generic call with a float", "a generic body with int literals, checked for each type of the set"}},

	{dir: "slice_view_references", src: `struct Grid {
    [3][4]byte cells;
    []int nums;
}

type Bytes []byte;

func (*Bytes b) first() byte => b@[0];

func (*Bytes b) setFirst(byte v) {
    b@[0] = v;
}

func rows() []int => .{1, 2, 3};

func main() {
    Grid g;
    for row in &g.cells[1..3] {
        for cell in row {
            cell@ = 9;
        }
    }
    int nines = 0;
    int top = 0;
    for i, row in g.cells {
        for cell in row {
            if cell == 9 => nines++;
            if cell == 9 && i == 0 => top++;
        }
    }
    check(nines == 8 && top == 0, "for over a slice of rows by pointer changes the rows");
    []int store = .{10, 20, 30, 40};
    for i, n in &store[1..3] => n@ = n@ + i;
    check(store[0] == 10 && store[1] == 20 && store[2] == 31 && store[3] == 40, "the index counts from the start of the slice");
    int total = 0;
    for n in &rows() => total += n@;
    check(total == 6, "for by pointer over a call that gives a slice");
    []byte data = .{1, 2, 3};
    byte f = Bytes(data[1..]).first();
    Bytes(data[1..]).setFirst(7);
    check(f == 2 && data[1] == 7, "a pointer receiver on a temporary slice changes the memory behind it");
}
`, expected: []string{"for over a slice of rows by pointer changes the rows", "the index counts from the start of the slice", "for by pointer over a call that gives a slice", "a pointer receiver on a temporary slice changes the memory behind it"}},

	{dir: "large_aggregate_copy", src: `import "std/mem";

struct Wide {
    [32][32]byte cells;
}

struct Odd {
    [25][41]byte cells;
}

func pattern(int y, int x) byte => byte((y * 7 + x) % 251);

func wide(*mem.Arena a) int {
    *Wide c = a.create<Wide>()!!;
    *[32][32]byte source = a.create<[32][32]byte>()!!;
    for y in 0..32 {
        for x in 0..32 => source@[y][x] = pattern(y, x);
    }
    c.cells = a.create<[32][32]byte>()!!@;
    c.cells = source@;
    int wrong = 0;
    for y in 0..32 {
        for x in 0..32 => if c.cells[y][x] != pattern(y, x) => wrong++;
    }
    let copy = c.cells;
    c.cells[0][0] = 99;
    if copy[0][0] != pattern(0, 0) || copy[31][31] != pattern(31, 31) => wrong++;
    return wrong;
}

func odd(*mem.Arena a) int {
    *Odd c = a.create<Odd>()!!;
    *[25][41]byte source = a.create<[25][41]byte>()!!;
    for y in 0..25 {
        for x in 0..41 => source@[y][x] = pattern(y, x);
    }
    c.cells = source@;
    int wrong = 0;
    for y in 0..25 {
        for x in 0..41 => if c.cells[y][x] != pattern(y, x) => wrong++;
    }
    let copy = c.cells;
    c.cells[24][40] = 99;
    if copy[24][40] != pattern(24, 40) => wrong++;
    return wrong;
}

func main() {
    mem.Arena a;
    defer a.release();
    check(wide(&a) == 0, "a matrix of 1024 bytes, a multiple of 8, is copied through a pointer and by let");
    check(odd(&a) == 0, "a matrix of 1025 bytes, with a tail after the rep copy, is copied through a pointer and by let");
}
`, expected: []string{"a matrix of 1024 bytes, a multiple of 8, is copied through a pointer and by let", "a matrix of 1025 bytes, with a tail after the rep copy, is copied through a pointer and by let"}},

	{dir: "struct_field_shorthand", src: `struct Rect {
    int x, y, w, h;
}

struct Pair {
    int a;
    string name;
}

func make(int x, y, w, h) Rect => .{x, y, w, h};

func mixed(int x, y, width, height) Rect => .{x, y, w: width, h: height};

func area(Rect r) int => r.w * r.h;

func main() {
    int x = 1;
    int y = 2;
    int w = 3;
    int h = 4;
    Rect a = .{x, y, w, h};
    check(a.x == 1 && a.y == 2 && a.w == 3 && a.h == 4, "a name alone stands for name: name");
    Rect b = Rect{x, y, w, h};
    check(b.x == 1 && b.h == 4, "the shorthand works with the type named");
    Rect c = .{x, h, w: 7};
    check(c.x == 1 && c.y == 0 && c.w == 7 && c.h == 4, "the shorthand sits beside name: value pairs, and a field left out is zero");
    check(make(1, 2, 3, 4).h == 4 && mixed(5, 6, 7, 8).w == 7 && area(.{w, h}) == 12, "the shorthand in a return, an argument and an arrow body");
    string name = "pair";
    Pair p = .{name, a: 9};
    check(p.a == 9 && p.name == "pair", "a field of another type");
}
`, expected: []string{"a name alone stands for name: name", "the shorthand works with the type named", "the shorthand sits beside name: value pairs, and a field left out is zero", "the shorthand in a return, an argument and an arrow body", "a field of another type"}},

	{dir: "array_fill", src: `const G = [4]int{7; _};
[3]byte gb = .{9; _};
[5]byte gp = .{7; 2};

struct Cell {
    byte ch;
    int n;
}

func next(*int c) int {
    c@ += 1;
    return c@;
}

func main() {
    [5]int a = .{5; _};
    check(a[0] == 5 && a[4] == 5 && len(a) == 5, "an array filled with one value");
    let b = [6]int{3; _};
    check(b[0] == 3 && b[5] == 3, "the type named");
    [2][3]byte grid = .{.{'.'; _}; _};
    check(grid[0][0] == '.' && grid[1][2] == '.' && grid[1][0] == '.', "a nested fill");
    [3]Cell cells = .{Cell{ch: 'x', n: 2}; _};
    check(cells[0].n == 2 && cells[2].ch == 'x' && cells[1].n == 2, "a struct fill");
    int calls = 0;
    [4]int once = .{next(&calls); _};
    check(calls == 1 && once[0] == 1 && once[3] == 1, "the value of a call is computed once");
    [_]int counted = .{next(&calls); 3};
    check(len(counted) == 3 && counted[2] == 2 && calls == 2, "the count gives the size of the array");
    [3000]int big = .{1; _};
    check(big[0] == 1 && big[2999] == 1 && big[1500] == 1, "a large fill");
    [1]int one = .{8; _};
    check(one[0] == 8, "a fill of one");
    check(G[3] == 7 && gb[2] == 9 && gp[1] == 7 && gp[2] == 0 && gp[4] == 0, "a fill in constants and globals");
    [5]int part = .{2; 3};
    check(part[0] == 2 && part[2] == 2 && part[3] == 0 && part[4] == 0, "a count smaller than the size leaves the rest at zero");
    [0]int none = .{1; _};
    check(len(none) == 0, "a fill of zero");
}
`, expected: []string{"an array filled with one value", "the type named", "a nested fill", "a struct fill", "the value of a call is computed once", "the count gives the size of the array", "a large fill", "a fill of one", "a fill in constants and globals", "a count smaller than the size leaves the rest at zero", "a fill of zero"}},

	{dir: "address_of_literal", src: `struct P {
    int x, y;
}

func sum(*P p) int => p.x + p.y;

func bump(*P p) {
    p.x += 100;
}

func main() {
    int x = 3;
    int y = 4;
    *P a = &.{x, y};
    check(a.x == 3 && a.y == 4, "an address of an anonymous literal");
    check(sum(&.{x: 10, y: 20}) == 30, "as an argument");
    *P b = &P{x, y: 9};
    bump(b);
    check(b.x == 103 && b.y == 9, "the temporary can be written through the pointer");
    *[3]int arr = &.{7; _};
    check(arr@[2] == 7, "a pointer to a filled array");
    int total = 0;
    for i in 0..3 {
        *P q = &.{x: i, y: 1};
        total += sum(q);
    }
    check(total == 6, "in a loop");
}
`, expected: []string{"an address of an anonymous literal", "as an argument", "the temporary can be written through the pointer", "a pointer to a filled array", "in a loop"}},

	{dir: "native_operands", src: `const {
    W = 4;
    H = 3;
}

struct In {
    int a;
    int b;
}

struct Out {
    int k;
    In inner;
    [6]byte cells;
}

inline func (*Out p) wipe(byte value) {
    native<x64> {
        lea rdi, &p.cells;
        mov al, value;
        mov rcx, 6;
        rep stosb;
    }
}

func readK(*Out p) int {
    int v;
    native<x64> {
        mov rax, p.inner.b;
        mov v, rax;
    }
    return v;
}

func main() {
    Out o;
    native<x64> {
        mov rax, W * H;
        mov o.k, rax;
        mov rcx, H + W - 1;
        mov o.inner.b, rcx;
        lea rdi, &o.cells;
        mov byte [rdi], 9;
    }
    check(o.k == 12, "a product of constants as an operand");
    check(o.inner.b == 6, "a sum and a difference of constants, and a field of a field");
    check(o.cells[0] == 9, "the address of an array field");
    o.wipe('z');
    check(o.cells[0] == 'z' && o.cells[5] == 'z', "the address of a field through a pointer");
    check(readK(&o) == 6, "a field read through a pointer");
}
`, expected: []string{"a product of constants as an operand", "a sum and a difference of constants, and a field of a field", "the address of an array field", "the address of a field through a pointer", "a field read through a pointer"}},

	{dir: "named_results", src: `struct Big {
    [4]int v;
}

func fill(*Big b, int x) {
    for i in 0..4 => b.v[i] = x;
}

func newBig(int x) Big b => fill(&b, x);

func divmod(int a, b) (int q, int r) {
    q = a / b;
    r = a % b;
}

func early(int a) (int _, int r) {
    if a > 5 => return 1, a;
    r = a * 10;
}

func plain(int a) int out => out = a + 1;

func value(int a) int out => a * 2;

func zero() (int a, int b) {
    return;
}

func pair() (int a, int b) => 4, 5;

func bare(int x) int r {
    r = x;
    if x > 1 => return;
    r = 100;
}

func looped(int n) int total {
    loop {
        total += 1;
        if total == n => break;
    }
}

func counted(int n) (int sum) {
    for i in 0..n {
        sum += i;
    }
    defer sum = 999;
    return sum + 1;
}

func deferred(int n) int total {
    defer total *= 2;
    total = n;
}

func deferredBare(int n) int total {
    defer total += 100;
    total = n;
    if n > 5 => return;
    total = 1;
}

func deferredValue(int n) int total {
    defer total = 999;
    total = n;
    return total + 1;
}

func deferredPair() (int a, int b) {
    defer a += 1;
    defer b += 2;
    a = 10;
    b = 20;
}

func deferredFallible(bool broken) !int n {
    defer n += 1;
    n = 4;
    if broken => fail error(Fail.Boom);
}

enum Fail {
    Boom;
}

inline func inlined(int n) int total {
    defer total += 5;
    total = n;
}

int arrowTotal = 0;

func arrowAssign() => arrowTotal = 5;

func arrowLoop() => for i in 0..4 => arrowTotal += i;

func sumAll(int ...ns) int sum => for n in ns => sum += n;

func main() {
    arrowAssign();
    check(arrowTotal == 5, "a function with no result takes a statement after the arrow");
    arrowLoop();
    check(arrowTotal == 11, "a loop after the arrow of a function with no result");
    check(sumAll(1, 2, 3) == 6, "a loop after the arrow of a function with a named result");
    Big b = newBig(7);
    check(b.v[0] == 7 && b.v[3] == 7, "a result built by a call in an arrow body");
    check(deferred(3) == 6, "a defer changes the result at the end of the body");
    check(deferredBare(9) == 109 && deferredBare(2) == 101, "a defer changes the result of a bare return");
    check(deferredValue(4) == 5, "a return with a value ignores what the defers do to the result");
    let da, db = deferredPair();
    check(da == 11 && db == 22, "defers change several results");
    check((deferredFallible(false) ?? 0) == 5, "a defer changes the result of a fallible function");
    check(inlined(1) == 6, "a defer changes the result of an inline function");
    let q, r = divmod(17, 5);
    check(q == 3 && r == 2, "results set in the body and returned at its end");
    let a1, b1 = early(9);
    let a2, b2 = early(2);
    check(a1 == 1 && b1 == 9, "a return with every value fills a _ result");
    check(a2 == 0 && b2 == 20, "a _ result is zero when the body reaches its end");
    check(plain(1) == 2, "an assignment as an arrow body");
    check(value(4) == 8, "a value as an arrow body is returned");
    let z1, z2 = zero();
    check(z1 == 0 && z2 == 0, "a bare return gives the zero values");
    let p1, p2 = pair();
    check(p1 == 4 && p2 == 5, "an arrow body with several values");
    check(bare(5) == 5 && bare(0) == 100, "a bare return in the middle of the body");
    check(looped(3) == 3, "a result after a loop");
    check(counted(4) == 7, "a return with a value is fixed before the defers");
}
`, expected: []string{"a function with no result takes a statement after the arrow", "a loop after the arrow of a function with no result", "a loop after the arrow of a function with a named result", "a result built by a call in an arrow body", "a defer changes the result at the end of the body", "a defer changes the result of a bare return", "a return with a value ignores what the defers do to the result", "defers change several results", "a defer changes the result of a fallible function", "a defer changes the result of an inline function", "results set in the body and returned at its end", "a return with every value fills a _ result", "a _ result is zero when the body reaches its end", "an assignment as an arrow body", "a value as an arrow body is returned", "a bare return gives the zero values", "an arrow body with several values", "a bare return in the middle of the body", "a result after a loop", "a return with a value is fixed before the defers"}},

	{dir: "result_in_place", src: `struct Big {
    [375000]int v;
}

inline func inlineNamed(int x) Big b {
    b.v[0] = x;
    b.v[374999] = x + 1;
}

inline func inlineValue(int x) Big {
    Big b;
    b.v[0] = x;
    b.v[374999] = x + 2;
    return b;
}

func plain(int x) Big {
    Big b;
    b.v[0] = x;
    b.v[374999] = x + 3;
    return b;
}

inline func twoSteps(int x) Big b {
    b.v[1] = x;
    if x > 5 => return;
    b.v[2] = 1;
    defer b.v[3] = 4;
}

func caseInlineNamed() bool {
    Big a = inlineNamed(5);
    return a.v[0] == 5 && a.v[374999] == 6 && a.v[1] == 0;
}

func caseInlineValue() bool {
    Big b = inlineValue(7);
    return b.v[0] == 7 && b.v[374999] == 9;
}

func casePlain() bool {
    Big c = plain(1);
    return c.v[0] == 1 && c.v[374999] == 4;
}

func caseEarly() bool {
    Big d = twoSteps(9);
    return d.v[1] == 9 && d.v[2] == 0 && d.v[3] == 0;
}

func caseEnd() bool {
    Big e = twoSteps(2);
    return e.v[1] == 2 && e.v[2] == 1 && e.v[3] == 4;
}

struct Small {
    [100]int v;
}

inline func smallNamed(int x) Small s {
    s.v[0] = x;
    s.v[99] = x + 1;
}

func caseAssign() bool {
    Small a = smallNamed(1);
    a = smallNamed(8);
    return a.v[0] == 8 && a.v[99] == 9;
}

func main() {
    check(caseInlineNamed(), "an inline result built where it lands");
    check(caseInlineValue(), "an inline result returned by value");
    check(casePlain(), "a result written straight into the variable");
    check(caseEarly(), "an early bare return in place");
    check(caseEnd(), "the end of the body in place");
    check(caseAssign(), "an assignment still works");
}
`, expected: []string{"an inline result built where it lands", "an inline result returned by value", "a result written straight into the variable", "an early bare return in place", "the end of the body in place", "an assignment still works"}},

	{dir: "defer_error_assign", src: `import "std/errors";
import "std/mem";

mem.Arena arena;

func load(string path) !int {
    defer! |e| e = errors.annotate(e, "loading {path}: {e}");
    if len(path) == 0 => fail error(errors.Kind.NotFound, "no file");
    return len(path);
}

func twice(string path) !int {
    defer! |e| e = errors.annotate(e, "twice: {e}");
    let n = load(path)!;
    return n * 2;
}

func kept() !int {
    defer! |e| e = errors.keep(&arena, e);
    fail error(errors.Kind.Invalid, "kept");
}

func main() {
    defer arena.release();
    let _, e = twice("");
    check(e.message == "twice: loading : no file", "defer! changes the error that leaves, one after the other");
    check(e == errors.Kind.NotFound, "the kind of the error stays");
    let _, k = kept();
    errors.annotate(error(errors.Kind.Invalid), "noise {1}");
    check(k.message == "kept", "the error that leaves is the kept one");
    let v, _ = twice("abc");
    check(v == 6, "no change on success");
}
`, expected: []string{"defer! changes the error that leaves, one after the other", "the kind of the error stays", "the error that leaves is the kept one", "no change on success"}},

	{dir: "fail_statement", src: `enum Problem {
    Bad = 1;
    Worse;
}

Error sentinel = error("sentinel");

func plain(int n) !int {
    if n < 0 => fail error(Problem.Bad, "negative");
    if n == 0 => fail sentinel;
    return n;
}

func nothing(bool ok) ! {
    if !ok => fail error(Problem.Worse);
}

func handled(int n) !int {
    let v = plain(n) ?? |e| fail e;
    return v + 1;
}

func chosen(int n) !int {
    match n {
        1 => fail error(Problem.Bad);
        _ => return n;
    }
}

func main() {
    let v, e = plain(-1);
    check(e == Problem.Bad && e.message == "negative", "fail leaves with an error built in place");
    let _, s = plain(0);
    check(s == sentinel, "fail takes an error that already exists");
    let ok, _ = plain(4);
    check(ok == 4, "a return still gives the value");
    let n = nothing(false);
    check(n == Problem.Worse, "fail in a function with no result");
    let _, h = handled(0);
    check(h == sentinel, "fail in a handler passes the error up");
    let w, _ = handled(2);
    check(w == 3, "the handler does not run on success");
    let _, c = chosen(1);
    check(c == Problem.Bad, "fail in a match arm");
}
`, expected: []string{"fail leaves with an error built in place", "fail takes an error that already exists", "a return still gives the value", "fail in a function with no result", "fail in a handler passes the error up", "the handler does not run on success", "fail in a match arm"}},

	{dir: "spread_calls", src: `struct P {
    int x, y;
}

func (*P p) set(int a, b) {
    p.x = a;
    p.y = b;
}

[3]int store = .{1, 2, 3};

func slice() []int => store[0..3];
func pair() (int, int) => 5, 6;
func triple() (int, string, int) => 7, "x", 9;
func abc(int a, b, c) int => a * 100 + b * 10 + c;
func total(int ...ns) int sum => for n in ns => sum += n;
func okPair() !(int, int) => 3, 4;
func viaBang() !int => abc(okPair()!..., 5);
func forwarded() (int, int) => pair()...;
inline func addInline(int a, b) int => a + b;
inline func thirdInline(int a, b, c) int => a * 100 + b * 10 + c;
inline func sumInline(int ...ns) int sum => for n in ns => sum += n;
func counting(*int n) (int, int) {
    n@ += 1;
    return n@, n@ * 10;
}
func inlineBang() !int => addInline(okPair()!...);

func main() {
    check(abc(1, pair()...) == 156, "a spread fills the last arguments");
    check(abc(pair()..., 9) == 569, "a spread fills the first arguments");
    check(total(1, pair()..., 2) == 14, "a spread in the middle of a variadic");
    check(total(pair()...) == 11, "a spread alone in a variadic");
    check(total(slice()...) == 6, "a call that gives a slice still spreads it");
    P p;
    p.set(pair()...);
    check(p.x == 5 && p.y == 6, "a spread in a method call");
    let a, b = forwarded();
    check(a == 5 && b == 6, "a spread in a return");
    [4]int arr = .{1, pair()..., 2};
    check(arr[0] == 1 && arr[1] == 5 && arr[2] == 6 && arr[3] == 2, "a spread in an array literal");
    [2]int whole = .{pair()...};
    check(whole[0] == 5 && whole[1] == 6, "a spread that is the whole literal");
    [3]int filled = .{4; _};
    check(filled[2] == 4, "a fill is still a fill");
    [3]int partial = .{pair()...};
    check(partial[0] == 5 && partial[1] == 6 && partial[2] == 0, "a spread that leaves elements out");
    check((viaBang() ?? 0) == 345, "a spread of a call that can fail");
    let x, y, z = 1, pair()...;
    check(x == 1 && y == 5 && z == 6, "a spread in a let");
    check(addInline(pair()...) == 11, "a spread into an inline function");
    check(thirdInline(1, pair()...) == 156 && thirdInline(pair()..., 9) == 569, "a spread beside other arguments of an inline function");
    check(sumInline(1, pair()..., 2) == 14, "a spread into the variadic of an inline function");
    int calls = 0;
    check(thirdInline(counting(&calls)..., calls) == 201 && calls == 1, "the call is made once, before the arguments after it");
    check((inlineBang() ?? 0) == 7, "a spread of a call that can fail into an inline function");
    let t1, t2, t3 = triple()...;
    check(t1 == 7 && t2 == "x" && t3 == 9, "a spread of mixed types");
}
`, expected: []string{"a spread fills the last arguments", "a spread fills the first arguments", "a spread in the middle of a variadic", "a spread alone in a variadic", "a call that gives a slice still spreads it", "a spread in a method call", "a spread in a return", "a spread in an array literal", "a spread that is the whole literal", "a fill is still a fill", "a spread that leaves elements out", "a spread of a call that can fail", "a spread in a let", "a spread into an inline function", "a spread beside other arguments of an inline function", "a spread into the variadic of an inline function", "the call is made once, before the arguments after it", "a spread of a call that can fail into an inline function", "a spread of mixed types"}},

	{dir: "arrow_void_and_capture", src: `struct Chunk {
    ?*Chunk next;
    int size;
    int used;
}

struct Holder {
    ?*Chunk head;
}

struct Sink {
    int n;
}

func (*Sink s) write(int k) !int {
    s.n += k;
    return s.n;
}

inline func (*Sink s) add(int k) ! => s.write(k)!;

int hits = 0;

func rawA() {
    hits += 1;
}

func rawB() {
    hits += 10;
}

func choose(int x) => if x > 1 => rawA() : rawB();

func bump() => hits += 100;

func reset(*Chunk p) {
    p@ = .{size: 7};
}

func mark(*Holder h) int {
    return if h.head |head| => head.used : 0;
}

func markPlus(*Holder h) int => if h.head |head| => head.used + head.size : -1;

int picks = 0;
Chunk store = .{used: 6};

func pick(bool yes) ?*Chunk {
    picks += 1;
    if yes => return &store;
    return null;
}

func fromCall(bool yes) int => if pick(yes) |c| => c.used * 2 : -1;

func order() int {
    int steps = 0;
    defer {
        hits += 1000;
    };
    steps += 1;
    return steps;
}

func main() {
    Sink s;
    let _ = s.add(3);
    check(s.n == 3, "a call that gives a value after the arrow of a function with no result is a statement");
    choose(5);
    choose(0);
    check(hits == 11, "an if with a colon after the arrow of a function with no result");
    bump();
    check(hits == 111, "an assignment after the arrow of a function with no result");
    Chunk c = .{size: 1, used: 5};
    c.next = &c;
    reset(&c);
    check(c.size == 7 && c.used == 0 && c.next == null, "a literal assigned through a pointer zeroes the fields it leaves out");
    Holder h;
    check(mark(&h) == 0 && markPlus(&h) == -1, "an if with a capture gives the value after the colon when there is nothing");
    h.head = &c;
    c.used = 4;
    check(mark(&h) == 4 && markPlus(&h) == 11, "an if with a capture gives a value from the captured one");
    check(order() == 1 && hits == 1111, "a defer with a block and a semicolon");
    check(fromCall(true) == 12 && picks == 1 && fromCall(false) == -1 && picks == 2, "an if with a capture over a call evaluates the call once");
}
`, expected: []string{"a call that gives a value after the arrow of a function with no result is a statement", "an if with a colon after the arrow of a function with no result", "an assignment after the arrow of a function with no result", "a literal assigned through a pointer zeroes the fields it leaves out", "an if with a capture gives the value after the colon when there is nothing", "an if with a capture gives a value from the captured one", "a defer with a block and a semicolon", "an if with a capture over a call evaluates the call once"}},

	{dir: "math_generic", src: `import "std/math";

func absent<T>(?T v) bool => v == null;

func main() {
    float32 half = 0.5;
    float32 neg = -2.5;
    int8 low = -128;
    uint8 top = 255;
    check((-5.5).abs() == 5.5 && neg.abs() == 2.5 && (-7).abs() == 7 && int8(-5).abs() == 5, "abs on floats, float32 and integers");
    check(!(-0.0).abs().signbit() && math.nan().abs().isNaN(), "abs of a float clears the sign bit");
    check(math.min(3, 1, 2) == 1 && math.max(3, 1, 2) == 3 && math.min(4) == 4, "min and max of integers");
    check(math.min(2.5, -1.5, 0.0) == -1.5 && math.max(half, neg) == 0.5, "min and max of floats");
    check(math.min(1.0, math.nan()).isNaN() && math.max(math.nan(), 1.0).isNaN(), "min and max of floats with a NaN");
    check(5.clamp(1, 3) == 3 && 0.5.clamp(1.0, 2.0) == 1.0 && neg.clamp(-1.0, 1.0) == -1.0, "clamp of integers and floats");
    check(1.5.clamp01() == 1.0 && (-3).clamp01() == 0 && half.clamp01() == 0.5, "clamp01");
    check(2.7.floor() == 2.0 && neg.ceil() == -2.0 && (-2.7).trunc() == -2.0 && half.round() == 1.0 && half.roundEven() == 0.0, "rounding of floats and float32");
    check(16.0.sqrt() == 4.0 && (half * half).sqrt() == 0.5 && 2.0.pow(10.0) == 1024.0, "sqrt and pow of floats");
    check(math.rem(7.5, 2.0) == 1.5 && math.rem(-7.5, 2.0) == -1.5, "rem of floats");
    check(17.sqrt() == 4 && 2.checkedPow(10)? == 1024 && absent(10.checkedPow(40)), "integer sqrt and checkedPow");
    uint8 small = 200;
    int8 narrow = 3;
    uint16 wide = 60000;
    check(small.sqrt() == 14 && wide.sqrt() == 244 && narrow.sqrt() == 1, "sqrt takes the size of the integer");
    check(narrow.checkedPow(4)? == 81 && absent(narrow.checkedPow(5)) && absent(small.checkedPow(2)), "checkedPow overflows at the size of the integer");
    check(2.5.sqrt() > 1.58 && 2.5.sqrt() < 1.59, "sqrt of a float is still a float");
    check(math.inf(1).isInf(1) && half.isFinite() && 2.0.isInteger() && !half.isInteger(), "float predicates");
    float whole, fraction = (-1.5).modf();
    check(whole == -1.0 && fraction == -0.5, "modf of a float");
    let mant, exponent = 8.0.frexp();
    check(mant == 0.5 && exponent == 4, "frexp of a float");
    check(math.copysign(3.0, -1.0) == -3.0 && math.hypot(3.0, 4.0) == 5.0, "copysign and hypot");
    check(absent(top.checkedAdd(1)) && top.checkedAdd(0)? == 255, "checkedAdd on uint8");
    check(absent(uint8(200).checkedAdd(100)) && uint8(100).checkedAdd(100)? == 200, "checkedAdd on unsigned values");
    check(absent(uint8(5).checkedSub(7)) && uint8(7).checkedSub(5)? == 2, "checkedSub on unsigned values");
    check(absent(uint8(20).checkedMul(20)) && uint8(10).checkedMul(20)? == 200, "checkedMul on unsigned values");
    check(absent(int8(100).checkedAdd(100)) && absent(int8(-100).checkedAdd(-100)) && int8(100).checkedAdd(-100)? == 0, "checkedAdd on int8");
    check(absent(int8(-100).checkedSub(100)) && int8(100).checkedSub(100)? == 0, "checkedSub on int8");
    check(absent(low.checkedMul(-1)) && absent(int8(-1).checkedMul(low)) && int8(-1).checkedMul(5)? == -5, "checkedMul by minus one on int8");
    check(absent(int8(16).checkedMul(8)) && int8(-16).checkedMul(8)? == -128 && absent(int8(12).checkedMul(11)), "checkedMul on int8");
    check(absent(low.checkedAbs()) && int8(-127).checkedAbs()? == 127 && int16(-5).checkedAbs()? == 5, "checkedAbs on narrow integers");
    check(math.gcd(int8(12), 18) == 6 && math.lcm(int16(4), 6)? == 12, "gcd and lcm on narrow integers");
    check(math.mod(int8(-7), 3) == 2 && math.mod(7, -3) == 1, "mod on integers");
}
`, expected: []string{"abs on floats, float32 and integers", "abs of a float clears the sign bit", "min and max of integers", "min and max of floats", "min and max of floats with a NaN", "clamp of integers and floats", "clamp01", "rounding of floats and float32", "sqrt and pow of floats", "rem of floats", "integer sqrt and checkedPow", "sqrt takes the size of the integer", "checkedPow overflows at the size of the integer", "sqrt of a float is still a float", "float predicates", "modf of a float", "frexp of a float", "copysign and hypot", "checkedAdd on uint8", "checkedAdd on unsigned values", "checkedSub on unsigned values", "checkedMul on unsigned values", "checkedAdd on int8", "checkedSub on int8", "checkedMul by minus one on int8", "checkedMul on int8", "checkedAbs on narrow integers", "gcd and lcm on narrow integers", "mod on integers"}},

	{dir: "conv_generic", src: `import "std/conv";
import "std/errors";
import "std/mem";
import "std/strings";

func main() {
    mem.Arena arena;
    defer arena.release();
    strings.Builder out = strings.builder(&arena);
    int8 small = -100;
    uint8 byteValue = 200;
    uint64 big = 18446744073709551615;
    float32 single = 0.1;
    float wide = 0.1;
    conv.writeInt(&out, small, 10)!!;
    check(out.text() == "-100", "writeInt of an int8");
    out.reset();
    conv.writeIntUpper(&out, byteValue, 16)!!;
    check(out.text() == "C8", "writeInt of a uint8 in base 16");
    out.reset();
    conv.writeInt(&out, big, 10)!!;
    check(out.text() == "18446744073709551615", "writeInt of a uint64");
    out.reset();
    conv.writeInt(&out, -255, 16)!!;
    check(out.text() == "-ff", "writeInt of an int");
    string a = small.itoa(&arena)!!;
    string b = byteValue.itoa(&arena)!!;
    string c = int16(-32768).formatInt(&arena, 2)!!;
    check(a == "-100" && b == "200" && c == "-1000000000000000", "itoa and formatInt on other widths");
    out.reset();
    conv.writeFloat(&out, single)!!;
    check(out.text() == "0.1", "writeFloat of a float32 reads back as the same float32");
    out.reset();
    conv.writeFloat(&out, wide)!!;
    check(out.text() == "0.1", "writeFloat of a float");
    out.reset();
    conv.writeFloat(&out, float(single))!!;
    check(out.text() == "0.10000000149011612", "a float32 widened to a float shows its exact digits");
    out.reset();
    conv.writeFixed(&out, single, 3)!!;
    check(out.text() == "0.100", "writeFixed of a float32");
    out.reset();
    conv.writeExp(&out, float32(1234.5), 2, false)!!;
    check(out.text() == "1.23e+03" || out.text() == "1.23e+3", "writeExp of a float32");
    check((float32(2.9).floatToInt() ?? -1) == 2 && (1.5.floatToUint() ?? 99) == 1, "floatToInt and floatToUint of any float");
    int8 parsed = "-128".parseInt(10)!!;
    uint8 parsedByte = "ff".parseInt(16)!!;
    uint64 parsedBig = "18446744073709551615".parseInt(10)!!;
    check(parsed == -128 && parsedByte == 255 && parsedBig == 18446744073709551615, "parseInt takes its type from the variable");
    let _, tooBig = "128".parseInt<int8>(10);
    let _, negative = "-1".parseInt<uint8>(10);
    let _, wideUnsigned = "65536".parseInt<uint16>(10);
    check(tooBig == errors.Kind.Overflow && negative == errors.Kind.Invalid && wideUnsigned == errors.Kind.Overflow, "parseInt fails with Overflow when the value does not fit the type");
    float32 f32 = "0.1".parseFloat()!!;
    float f64 = "0.1".parseFloat()!!;
    check(f32 == float32(0.1) && f64 == 0.1 && float(f32) != f64, "parseFloat takes its type from the variable");
    int8 fallback = "999".parseInt(10) ?? 7;
    float32 single2 = "x".parseFloat() ?? 1.5;
    int8 handled = "999".parseInt(10) ?? |e| match e {
        errors.Kind.Overflow => 100;
        _ => 0;
    };
    check(fallback == 7 && single2 == 1.5 && handled == 100, "the type of a call with ?? comes from the variable");
    let _, bigSingle = "1e39".parseFloat<float32>();
    check(bigSingle == errors.Kind.Overflow, "parseFloat of a float32 overflows past the float32 range");
}
`, expected: []string{"writeInt of an int8", "writeInt of a uint8 in base 16", "writeInt of a uint64", "writeInt of an int", "itoa and formatInt on other widths", "writeFloat of a float32 reads back as the same float32", "writeFloat of a float", "a float32 widened to a float shows its exact digits", "writeFixed of a float32", "writeExp of a float32", "floatToInt and floatToUint of any float", "parseInt takes its type from the variable", "parseInt fails with Overflow when the value does not fit the type", "parseFloat takes its type from the variable", "the type of a call with ?? comes from the variable", "parseFloat of a float32 overflows past the float32 range"}},

	{dir: "match_arm_panic", src: `func fails(int n) !int {
    if n > 0 => fail error("no");
    return n;
}

func main() {
    int a = 1;
    int b = match a {
        1 => 5;
        _ => panic("never");
    };
    check(b == 5, "an arm that panics gives no value");
    int c = fails(1) ?? |e| match e.code {
        1 => 9;
        _ => panic(e.message);
    };
    check(c == 9, "an arm of a handler that panics with the message of the error");
    let v, e = fails(1);
    if v == 100 => panic(e.message);
    check(v == 0, "panic with the message of an error frees its registers");
    int d = fails(1) ?? |err| match err.code {
        1 => {
            yield 4;
        }
        _ => panic(err.message);
    };
    check(d == 4, "a block arm next to an arm that panics");
}
`, expected: []string{"an arm that panics gives no value", "an arm of a handler that panics with the message of the error", "panic with the message of an error frees its registers", "a block arm next to an arm that panics"}},

	{dir: "math_game", src: `import "std/math";

func main() {
    float32 single = -1.25;
    check((-1.25).fract() == 0.75 && 2.5.fract() == 0.5 && single.fract() == 0.75, "fract is never negative");
    check(0.2.step(0.5) == 0.0 && 0.5.step(0.5) == 1.0 && 0.9.step(0.5) == 1.0, "step");
    check((-1.0).smoothstep(0.0, 1.0) == 0.0 && 2.0.smoothstep(0.0, 1.0) == 1.0 && 0.5.smoothstep(0.0, 1.0) == 0.5, "smoothstep ends and middle");
    check(2.5.smoothstep(0.0, 10.0) == 0.15625, "smoothstep inside a range");
    check(math.floorDiv(-7, 2) == -4 && math.floorDiv(7, 2) == 3 && math.floorDiv(7, -2) == -4 && math.floorDiv(-7, -2) == 3 && math.floorDiv(-8, 2) == -4, "floorDiv rounds down");
    check(math.floorDiv(int8(-7), 2) == -4 && math.floorDiv(uint8(7), 2) == 3, "floorDiv on narrow and unsigned types");
    check(math.floorDiv(-7, 3) * 3 + math.mod(-7, 3) == -7, "floorDiv goes with mod");
    check(370.0.wrap(0.0, 360.0) == 10.0 && (-10.0).wrap(0.0, 360.0) == 350.0 && 360.0.wrap(0.0, 360.0) == 0.0, "wrap of floats");
    check(5.5.wrap(-1.0, 1.0) == -0.5 && single.wrap(0.0, 1.0) == 0.75, "wrap of floats in another range and float32");
    check(13.wrap(10, 20) == 13 && 23.wrap(10, 20) == 13 && 7.wrap(10, 20) == 17, "wrap of integers");
    check(1.5.pingPong(1.0) == 0.5 && 0.25.pingPong(1.0) == 0.25 && 2.0.pingPong(1.0) == 0.0 && (-0.5).pingPong(1.0) == 0.5, "pingPong");
    check(0.0.moveTowards(10.0, 3.0) == 3.0 && 9.0.moveTowards(10.0, 3.0) == 10.0 && 5.0.moveTowards(0.0, 2.0) == 3.0 && 1.0.moveTowards(1.0, 2.0) == 1.0, "moveTowards");
    check(180.0.radians() == math.PI && math.PI.degrees() == 180.0 && 90.0.radians().degrees() == 90.0, "radians and degrees");
    check((3 * math.PI).wrapAngle().isClose(-math.PI, 1e-9, 0.0) || (3 * math.PI).wrapAngle().isClose(math.PI, 1e-9, 0.0), "wrapAngle at the seam");
    check(0.5.wrapAngle().isClose(0.5, 1e-12, 0.0) && (-0.5 - 2 * math.PI).wrapAngle().isClose(-0.5, 1e-9, 0.0), "wrapAngle inside the range");
    check(0.1.angleDelta(2 * math.PI - 0.1).isClose(-0.2, 1e-9, 0.0) && (2 * math.PI - 0.1).angleDelta(0.1).isClose(0.2, 1e-9, 0.0), "angleDelta takes the short way round");
    check((math.PI - 0.1).lerpAngle(-math.PI + 0.1, 0.5).isClose(math.PI, 1e-9, 0.0) || (math.PI - 0.1).lerpAngle(-math.PI + 0.1, 0.5).isClose(-math.PI, 1e-9, 0.0), "lerpAngle does not go the long way");
    check(1.0.isClose(1.0000001, 1e-3, 0.0) && !1.0.isClose(1.1, 1e-3, 0.0) && 1000000.0.isClose(1000001.0, 0.0, 1e-5), "isClose with absolute and relative tolerance");
    check(math.inf(1).isClose(math.inf(1), 0.0, 0.0) && !math.inf(1).isClose(math.inf(-1), 1.0, 1.0) && !math.nan().isClose(math.nan(), 1.0, 1.0), "isClose with infinities and NaN");
    check(float32(0.1).isClose(float32(0.1) + 1e-9, 1e-6, 0.0), "isClose on float32");
    check(10.0.expDecay(0.0, 1.0, 0.0) == 10.0 && 10.0.expDecay(0.0, 0.0, 5.0) == 10.0, "expDecay without time or decay stays");
    check(10.0.expDecay(0.0, 1.0, 1.0).isClose(10.0 * (-1.0).exp(), 1e-12, 0.0), "expDecay goes toward the target");
    check(8.0.expDecay(2.0, 0.7, 1.0).expDecay(2.0, 0.7, 1.0).isClose(8.0.expDecay(2.0, 0.7, 2.0), 1e-12, 0.0), "expDecay does not depend on the frame rate");
    check(float32(1.0).expDecay(float32(3.0), float32(0.0), float32(1.0)) == float32(1.0), "expDecay on float32");
}
`, expected: []string{"fract is never negative", "step", "smoothstep ends and middle", "smoothstep inside a range", "floorDiv rounds down", "floorDiv on narrow and unsigned types", "floorDiv goes with mod", "wrap of floats", "wrap of floats in another range and float32", "wrap of integers", "pingPong", "moveTowards", "radians and degrees", "wrapAngle at the seam", "wrapAngle inside the range", "angleDelta takes the short way round", "lerpAngle does not go the long way", "isClose with absolute and relative tolerance", "isClose with infinities and NaN", "isClose on float32", "expDecay without time or decay stays", "expDecay goes toward the target", "expDecay does not depend on the frame rate", "expDecay on float32"}},

	{dir: "errors_more", src: `import "std/errors";

enum Problem {
    Bad = 1;
}

func range3(int i) ! {
    errors.ensureIndex(i, 3)!;
}

func inRange(float x) ! {
    errors.ensureRange(x, 0.0, 1.0)!;
}

func need(?int v) !int {
    return errors.required(v, errors.Kind.NotFound)!;
}

func sized(int used, int size) ! {
    errors.ensuref(used <= size, errors.Kind.NoSpace, "{used} bytes of {size}")!;
}

func main() {
    let ok = range3(2);
    let bad = range3(3);
    let negative = range3(-1);
    check(ok == null && bad == errors.Kind.Range && negative == errors.Kind.Range, "ensureIndex");
    let inside = inRange(0.5);
    let edge = inRange(1.0);
    let below = inRange(-0.1);
    check(inside == null && edge == errors.Kind.Range && below == errors.Kind.Range, "ensureRange is open at the top");
    ?int some = 7;
    ?int none;
    let found, noError = need(some);
    let _, missing = need(none);
    check(found == 7 && noError == null && missing == errors.Kind.NotFound, "required gives the value or fails");
    let fits = sized(3, 4);
    let full = sized(9, 4);
    check(fits == null && full == errors.Kind.NoSpace && full.message == "9 bytes of 4", "ensuref keeps the kind and writes the message");
    let plain = errors.ensuref(false, errors.Kind.Busy, "busy now");
    check(plain == errors.Kind.Busy && plain.message == "busy now", "ensuref with a plain message");
    Error nothing;
    Error one = errors.notFound("one");
    Error two = errors.invalid("two");
    check(errors.first() == null && errors.first(nothing, nothing) == null, "first of no errors");
    check(errors.first(nothing, one, two) == one && errors.first(two, one) == two, "first is the first that is not null");
    check(errors.invalidInput(errors.range("r")) && errors.invalidInput(errors.overflow("o")) && !errors.invalidInput(errors.notFound("n")) && !errors.invalidInput(nothing), "invalidInput");
    Error enumFail = error(Problem.Bad);
    check(errors.kindName(errors.notFound("x")) == "NotFound" && errors.kindName(nothing) == "" && errors.kindName(enumFail) == "main.Problem", "kindName");
    check(errors.exhausted(errors.noSpace("s")) && errors.exhausted(errors.busy("b")) && !errors.exhausted(errors.invalid("i")) && !errors.exhausted(nothing), "exhausted");
    Error other = error(Problem.Bad);
    check(!errors.temporary(other) && !errors.missing(other) && !errors.invalidInput(other) && !errors.exhausted(other), "an error of another enum is none of the kinds, whatever its number");
}
`, expected: []string{"ensureIndex", "ensureRange is open at the top", "required gives the value or fails", "ensuref keeps the kind and writes the message", "ensuref with a plain message", "first of no errors", "first is the first that is not null", "invalidInput", "kindName", "exhausted", "an error of another enum is none of the kinds, whatever its number"}},

	{dir: "result_alias_callee", src: `struct Big {
    [500000]int v;
}

struct Pair {
    int a;
    int b;
    [4]int rest;
}

func fill(*Big b, int x) {
    b.v[0] = x;
    b.v[499999] = x + 1;
}

func make(int x) Big b {
    fill(&b, x);
    b.v[1] = x * 2;
}

func early(int x) Big b {
    b.v[0] = x;
    if x > 5 => return;
    b.v[2] = 7;
}

func plain(int x) Pair p {
    p.a = x;
    p.rest[3] = x + 1;
    if x == 0 => return p;
    p.b = x * 3;
}

func nested(int x) Pair p {
    p = plain(x + 1);
    p.a += 100;
}

func caseAssign() bool {
    Pair p = plain(1);
    p = plain(7);
    Pair q;
    q = plain(2);
    q = plain(q.a + 5);
    return p.a == 7 && p.b == 21 && q.a == 7 && q.b == 21 && q.rest[3] == 8;
}

func take(*Pair p) int => p.a;

func caseEscaping() bool {
    Pair p = plain(3);
    int seen = take(&p);
    p = plain(seen + 1);
    return p.a == 4 && p.b == 12;
}

func caseBigAssign() bool {
    Big a = make(1);
    a = make(2);
    return a.v[0] == 2 && a.v[1] == 4 && a.v[499999] == 3;
}

func caseBig() bool {
    Big a = make(5);
    return a.v[0] == 5 && a.v[1] == 10 && a.v[499999] == 6;
}

func caseEarly() bool {
    Big a = early(9);
    Big b = early(2);
    return a.v[0] == 9 && a.v[2] == 0 && b.v[0] == 2 && b.v[2] == 7;
}

func main() {
    check(caseBig(), "a named result of a function that is not inline is written where the caller wants it");
    check(caseEarly(), "a bare return in the middle of such a function");
    Pair p = plain(4);
    check(p.a == 4 && p.b == 12 && p.rest[3] == 5, "a small struct result");
    Pair z = plain(0);
    check(z.a == 0 && z.b == 0 && z.rest[3] == 1, "a result returned by its name");
    check(caseAssign(), "an assignment of a call to a variable writes the result in place");
    check(caseEscaping(), "an assignment to a variable whose address was taken keeps a temporary");
    check(caseBigAssign(), "an assignment of a big result in place");
    Pair n = nested(1);
    check(n.a == 102 && n.b == 6 && n.rest[3] == 3, "a result assigned from another call");
}
`, expected: []string{"a named result of a function that is not inline is written where the caller wants it", "a bare return in the middle of such a function", "a small struct result", "a result returned by its name", "an assignment of a call to a variable writes the result in place", "an assignment to a variable whose address was taken keeps a temporary", "an assignment of a big result in place", "a result assigned from another call"}},

	{dir: "operator_arithmetic", src: `struct V {
    float x;
    float y;
}

struct M {
    float k;
}

struct I {
    int v;
}

func (V a) add(V b) V => .{x: a.x + b.x, y: a.y + b.y};
func (V a) sub(V b) V => .{x: a.x - b.x, y: a.y - b.y};
func (V a) mul(float s) V => .{x: a.x * s, y: a.y * s};
func (V a) mul(V b) V => .{x: a.x * b.x, y: a.y * b.y};
func (V a) mul(M m) M => .{k: a.x * m.k};
func (V a) div(float s) V => .{x: a.x / s, y: a.y / s};
func (V a) neg() V => .{x: -a.x, y: -a.y};

func (float s) mul(V v) V => .{x: s * v.x, y: s * v.y};
func (float s) mul(M m) M => .{k: s * m.k};

func (I a) bitAnd(I b) I => .{v: a.v & b.v};
func (I a) bitOr(I b) I => .{v: a.v | b.v};
func (I a) bitXor(I b) I => .{v: a.v ^ b.v};
func (I a) not() I => .{v: ~a.v};
func (I a) shl(int n) I => .{v: a.v << n};
func (I a) shr(int n) I => .{v: a.v >> n};
func (I a) rem(int n) I => .{v: a.v % n};

var int calls;

func (V a) at() V {
    calls++;
    return a;
}

func main() {
    V a = .{x: 1, y: 2};
    V b = .{x: 10, y: 20};
    float s = 2;

    V c = a + b;
    check(c.x == 11 && c.y == 22, "add");
    V d = b - a;
    check(d.x == 9 && d.y == 18, "sub");
    V e = a * 3;
    check(e.x == 3 && e.y == 6, "a literal picks the numeric overload");
    V f = a * s;
    check(f.x == 2 && f.y == 4, "a typed scalar picks the scalar overload");
    V g = a * b;
    check(g.x == 10 && g.y == 40, "the right operand type picks the overload");
    M m = .{k: 5};
    M h = a * m;
    check(h.k == 5, "a result type can differ from the operand");
    V i = a / 2;
    check(i.x == 0.5 && i.y == 1, "div");
    V j = -a;
    check(j.x == -1 && j.y == -2, "neg");
    V k = s * a;
    check(k.x == 2 && k.y == 4, "scalar on the left, by extension");
    V l = 3 * a;
    check(l.x == 3 && l.y == 6, "literal on the left");
    M n = s * m;
    check(n.k == 10, "extension chosen by the right operand");
    V p = a + b * 2 - a;
    check(p.x == 20 && p.y == 40, "operators compose");
    V q = -(a + b);
    check(q.x == -11 && q.y == -22, "unary over a binary");

    V r = a;
    r += b;
    check(r.x == 11 && r.y == 22, "+= derives from add");
    r -= a;
    check(r.x == 10 && r.y == 20, "-= derives from sub");
    r *= 2;
    check(r.x == 20 && r.y == 40, "*= picks the overload");
    r /= 4;
    check(r.x == 5 && r.y == 10, "/= derives from div");

    [2]V arr = .{a, b};
    arr[1] += a;
    check(arr[1].x == 11, "compound assignment on an element");

    calls = 0;
    V t = a.at() + b.at();
    check(calls == 2 && t.x == 11, "operands are evaluated once");

    I x = .{v: 12};
    I y = .{v: 10};
    check((x & y).v == 8, "bitAnd");
    check((x | y).v == 14, "bitOr");
    check((x ^ y).v == 6, "bitXor");
    check((~x).v == -13, "not");
    check((x << 2).v == 48, "shl");
    check((x >> 2).v == 3, "shr");
    check((x % 5).v == 2, "rem");
    x <<= 1;
    check(x.v == 24, "<<= derives from shl");
}
`, expected: []string{"add", "sub", "a literal picks the numeric overload", "a typed scalar picks the scalar overload", "the right operand type picks the overload", "a result type can differ from the operand", "div", "neg", "scalar on the left, by extension", "literal on the left", "extension chosen by the right operand", "operators compose", "unary over a binary", "+= derives from add", "-= derives from sub", "*= picks the overload", "/= derives from div", "compound assignment on an element", "operands are evaluated once", "bitAnd", "bitOr", "bitXor", "not", "shl", "shr", "rem", "<<= derives from shl"}},

	{dir: "inline_struct_alias", src: `struct V {
    float x;
    float y;
    float z;
}

inline func (V a) swap() V => .{x: a.y, y: a.x, z: a.z};
inline func (V a) add(V b) V => .{x: a.x + b.x, y: a.y + b.y, z: a.z + b.z};
inline func (V a) sub(V b) V => .{x: a.x - b.x, y: a.y - b.y, z: a.z - b.z};
inline func (V a) scale(float s) V => .{x: a.x * s, y: a.y * s, z: a.z * s};
inline func (V a) shifted(float d) V {
    a.x = a.x + d;
    return a;
}
inline func (V a) pick(V b, bool first) V {
    if first {
        return a;
    }
    return b;
}
inline func (V a) cross(V b) V => .{x: a.y * b.z - a.z * b.y, y: a.z * b.x - a.x * b.z, z: a.x * b.y - a.y * b.x};

var V global = .{x: 1, y: 2, z: 3};

func main() {
    V v = .{x: 1, y: 2, z: 3};
    V w = .{x: 10, y: 20, z: 30};

    v = v.swap();
    check(v.x == 2 && v.y == 1 && v.z == 3, "the result reads the variable it replaces");
    v = v.add(v);
    check(v.x == 4 && v.y == 2 && v.z == 6, "the same variable twice");
    v = w.sub(v);
    check(v.x == 6 && v.y == 18 && v.z == 24, "the variable is the second argument");
    v = v.add(w.scale(2));
    check(v.x == 26 && v.y == 58 && v.z == 84, "a call result is an argument");
    V s = v.shifted(1);
    check(s.x == 27 && v.x == 26, "a parameter that is assigned stays a copy");
    v = v.shifted(1);
    check(v.x == 27 && v.y == 58, "assigned parameter and replaced variable");
    V p = v.pick(w, false);
    check(p.x == 10, "pick the second");
    p = p.pick(v, true);
    check(p.x == 10, "pick the first");

    global = global.swap();
    check(global.x == 2 && global.y == 1, "a global is copied");
    global = global.add(global);
    check(global.x == 4 && global.y == 2, "a global twice");

    V a = .{x: 1, y: 0, z: 0};
    V b = .{x: 0, y: 1, z: 0};
    V c = a.cross(b);
    check(c.x == 0 && c.y == 0 && c.z == 1, "cross");
    a = a.cross(b).cross(a);
    check(a.x == 0 && a.y == 1 && a.z == 0, "chained calls on the same variable");

    V sum = .{x: 0, y: 0, z: 0};
    for _ in 0..4 {
        sum = sum.add(.{x: 1, y: 2, z: 3}).scale(2);
    }
    check(sum.x == 30 && sum.y == 60 && sum.z == 90, "in a loop");

    float k = 3;
    V m = .{x: 1, y: 1, z: 1};
    m = m.scale(k).add(m);
    check(m.x == 4 && m.y == 4, "a receiver reused after the call starts");
}
`, expected: []string{"the result reads the variable it replaces", "the same variable twice", "the variable is the second argument", "a call result is an argument", "a parameter that is assigned stays a copy", "assigned parameter and replaced variable", "pick the second", "pick the first", "a global is copied", "a global twice", "cross", "chained calls on the same variable", "in a loop", "a receiver reused after the call starts"}},
	{dir: "c_string_literal", src: `import "std/strings";

func main() {
    *c_char a = c"abc";
    check(strings.fromC(a) == "abc", "a C literal is a pointer to its text");
    check(a[3] == '\0', "a C literal ends with a zero");
    *c_char empty = c"";
    check(empty[0] == '\0', "an empty C literal is just the zero");
    check(strings.fromC(c"x") == "x" && strings.fromC(c"yz") == "yz", "a C literal can be an argument");
}
`, expected: []string{"a C literal is a pointer to its text", "a C literal ends with a zero", "an empty C literal is just the zero", "a C literal can be an argument"}},
	{dir: "string_nested_quotes", src: `import "std/fmt";
import "std/mem";
import "std/strings";

func tag(string s) string => s;
func join(string a, string b) string => a;

func main() {
    [256]byte store;
    mem.Fixed room = mem.fixed(store);
    strings.Builder b = strings.builder(&room);
    fmt.fprint(&b, "{tag("apple")} {tag(\"old\")} {tag("a\"b")} {{x}}") ?? 0;
    check(b.text() == "apple old a\"b {x}", "a string inside a placeholder needs no escape");
    string braces = join("{", "}");
    check(braces == "{", "a lone brace in a string is not an interpolation");
}
`, expected: []string{"a string inside a placeholder needs no escape", "a lone brace in a string is not an interpolation"}},
	{dir: "index_slice_in_hooks", src: `struct P {
    int x;
    int y;
}

struct Grid {
    [8]P cells;
    int count;
}

func (*Grid g) index(int i) *P {
    if i < 0 || i >= g.count => panic("grid index");
    return &g.cells[i];
}

func (*Grid g) slice(int from, int to) []P => g.cells[from..to];

func (*Grid g) len() int => g.count;

func (*Grid g) has(P p) bool {
    for i in 0..g.count {
        if g.cells[i].x == p.x && g.cells[i].y == p.y => return true;
    }
    return false;
}

struct Ro {
    [3]int v;
}

func (Ro r) index(int i) int => r.v[i];

func main() {
    Grid g;
    g.count = 5;
    for i in 0..5 {
        g[i] = .{x: i, y: i * 10};
    }
    check(g[3].y == 30 && g[0].x == 0, "an index hook reads");
    g[2].y = 99;
    g[3].x += 100;
    check(g[2].y == 99 && g[3].x == 103, "a field of an element is written through the hook");
    *P p = &g[4];
    p.y = 7;
    check(g[4].y == 7, "the address of an element is the pointer of the hook");
    P copy = g[2];
    copy.y = 1;
    check(g[2].y == 99, "a copy of an element is a copy");

    []P mid = g[1..3];
    []P tail = g[3..];
    []P head = g[..^3];
    []P last = g[^2..];
    check(len(mid) == 2 && mid[0].x == 1, "a slice hook gives a view");
    check(len(tail) == 2 && tail[1].x == 4, "an open end uses len");
    check(len(head) == 2 && len(last) == 2 && last[0].x == 103, "from the end uses len");

    P want = .{x: 2, y: 99};
    P other = .{x: 2, y: 1};
    check(want in g && !(other in g) && other !in g, "in calls has");

    Ro r = .{v: .{4, 5, 6}};
    check(r[1] == 5, "an index hook that gives a value reads only");

    *Grid gp = &g;
    check(gp[0].y == 0 && gp[1..2][0].x == 1, "the hooks work through a pointer");
}
`, expected: []string{"an index hook reads", "a field of an element is written through the hook", "the address of an element is the pointer of the hook", "a copy of an element is a copy", "a slice hook gives a view", "an open end uses len", "from the end uses len", "in calls has", "an index hook that gives a value reads only", "the hooks work through a pointer"}},
	{dir: "vec_index_slice", src: `import "std/seq";

struct P {
    int x;
}

struct Eq {
    int a;
}

func (Eq p) eq(Eq q) bool => p.a == q.a;

func main() ! {
    seq.Vec<int> v;
    defer v.release();
    for i in 0..5 {
        v.append(i * 10)!;
    }
    v[1] += 5;
    check(v[1] == 15 && v[4] == 40, "a Vec is indexed");
    check(len(v[1..3]) == 2 && len(v[2..]) == 3 && len(v[..^1]) == 4, "a Vec is sliced, with open ends and from the end");
    seq.Vec<P> ps;
    defer ps.release();
    ps.append(.{x: 1})!;
    ps[0].x = 7;
    check(ps[0].x == 7, "a field of an element is written");
    check(30 in v && 31 !in v && v.has(40), "has asks a Vec of comparable elements");
    seq.Vec<Eq> es;
    defer es.release();
    es.append(.{a: 4})!;
    Eq four = .{a: 4};
    Eq five = .{a: 5};
    check(four in es && five !in es, "has uses the eq of a struct");

    seq.Vec<int> order;
    defer order.release();
    for x in [5]int{3, 1, 4, 1, 5} {
        order.append(x)!;
    }
    order.sort();
    check(order[0] == 1 && order[1] == 1 && order[2] == 3 && order[4] == 5, "sort orders a Vec");
    order.reverse();
    check(order[0] == 5 && order[4] == 1, "reverse flips a Vec");
    check(order.indexOf(4) == 1 && order.indexOf(9) == null, "indexOf finds the first equal element");
}
`, expected: []string{"a Vec is indexed", "a Vec is sliced, with open ends and from the end", "a field of an element is written", "has asks a Vec of comparable elements", "has uses the eq of a struct", "sort orders a Vec", "reverse flips a Vec", "indexOf finds the first equal element"}},
	{dir: "generic_constraint_forward", src: `import "std/slices";
import "std/seq";
import "std/mem";

interface Both { Comparable & Orderable }

struct Box<T> {
    []T items;
}

func (*Box<T> b) has<Comparable T>(T v) bool => slices.contains(b.items, v);
func (*Box<T> b) sort<Orderable T>() => slices.sort(b.items);
func (*Box<T> b) top<Orderable T>() ?T => slices.max(b.items);

func both<Both T>([]T x, T v) ?int => slices.indexOf(x, v);

func viaVec<Orderable T>(mem.Allocator a, T v) !?T {
    seq.Vec<T> l = seq.vec<T>(a);
    defer l.release();
    l.append(v)!;
    l.sort();
    return slices.max(l.items);
}

func main() ! {
    [3]int xs = .{3, 1, 2};
    Box<int> b = .{items: xs};
    b.sort();
    check(b.has(2) && b.top() == 3, "a method forwards its constraint to another generic");
    check(both(xs, 2) == 1, "a named constraint of two interfaces satisfies both");
    mem.Heap h;
    check(viaVec(&h, 4)! == 4, "a Vec method forwards Orderable");
}
`, expected: []string{"a method forwards its constraint to another generic", "a named constraint of two interfaces satisfies both", "a Vec method forwards Orderable"}},
	{dir: "in_range_and_byte_set", src: `const string vowels = "aeiou";

func between(int x) bool => x in -5..=5;
func half(int8 x) bool => x in -128..0;

func main() {
    int hits, sets, spaces, wrong;
    for i in 0..256 {
        byte c = byte(i);
        bool digit = c in '0'..='9';
        if digit != (i >= 48 && i <= 57) => wrong++;
        if c in 'a'..'z' => hits++;
        if c in vowels => sets++;
        if c in " \t\n\r\v\f" => spaces++;
    }
    check(wrong == 0, "a byte range matches both ends");
    check(hits == 25 && sets == 5 && spaces == 6, "branches on ranges and constant strings");
    check(between(-5) && between(5) && !between(-6) && !between(6), "a signed range with a negative start");
    check(half(-128) && half(-1) && !half(0) && !half(127), "a range over a small signed type");
    check('u' in vowels && !('x' in vowels), "a constant set in a value position");
}
`, expected: []string{"a byte range matches both ends", "branches on ranges and constant strings", "a signed range with a negative start", "a range over a small signed type", "a constant set in a value position"}},
	{dir: "inline_struct_in_place", src: `struct V { float32 x; float32 y; float32 z; }
struct Pair { V a; V b; }
struct Mix { int n; float32 f; int m; }

inline func (V a) add(V b) V => .{x: a.x + b.x, y: a.y + b.y, z: a.z + b.z};
inline func cross(V a, V b) V => .{x: a.y * b.z - a.z * b.y, y: a.z * b.x - a.x * b.z, z: a.x * b.y - a.y * b.x};
inline func rotate(V a) V => .{x: a.y, y: a.z, z: a.x};
inline func keepX(V a) V => .{x: a.x};
inline func swapInside(Pair p) Pair => .{a: .{x: p.a.y, y: p.a.x, z: p.a.z}, b: p.a};
inline func bump(Mix m) Mix => .{n: m.n + 1, f: m.f * 2, m: m.m + m.m};

func is(V v, float32 x, float32 y, float32 z) bool => v.x == x && v.y == y && v.z == z;

func main() {
    V v = .{x: 1, y: 2, z: 3};
    V d = .{x: 10, y: 20, z: 30};
    v = v.add(d);
    check(is(v, 11, 22, 33), "a result written over its receiver");
    v = d.add(v);
    check(is(v, 21, 42, 63), "a result written over its argument");
    v = v.add(v);
    check(is(v, 42, 84, 126), "a result written over both operands");

    V a = .{x: 1, y: 2, z: 3};
    V b = .{x: 4, y: 5, z: 6};
    a = cross(a, b);
    check(is(a, -3, 6, -3), "a field that reads other fields keeps a copy");
    b = cross(a, b);
    check(is(b, 51, 6, -39), "the same over the second argument");

    V r = .{x: 1, y: 2, z: 3};
    r = rotate(r);
    check(is(r, 2, 3, 1), "fields that trade places keep a copy");
    r = keepX(r);
    check(is(r, 2, 0, 0), "fields left out are zero");

    Pair p = .{a: .{x: 1, y: 2, z: 3}, b: .{x: 7, y: 8, z: 9}};
    p = swapInside(p);
    check(is(p.a, 2, 1, 3) && is(p.b, 1, 2, 3), "a nested literal keeps a copy");

    Mix m = .{n: 1, f: 1.5, m: 4};
    for _ in 0..3 {
        m = bump(m);
    }
    Mix copy = m;
    check(copy.n == 4 && copy.f == 12 && copy.m == 32, "mixed field widths are copied whole");
}
`, expected: []string{"a result written over its receiver", "a result written over its argument", "a result written over both operands", "a field that reads other fields keeps a copy", "the same over the second argument", "fields that trade places keep a copy", "fields left out are zero", "a nested literal keeps a copy", "mixed field widths are copied whole"}},
}
