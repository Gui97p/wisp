package analyser

import (
	"github.com/Gui97p/wisp/internal/ast"
	"github.com/Gui97p/wisp/internal/lexer"
	"github.com/Gui97p/wisp/internal/parser"
)

const rangeFile = "<builtin range>"

const (
	rangeCallName     = "__wisp_range"
	rangeOpenCallName = "__wisp_range_open"
)

const rangeSource = `
/// Something that gives its values one at a time: next returns the next one, and null when there are no more.
/// What for walks has to declare it, and the functions that take an iterator ask for it.
public interface Iterator<T> {
	func next() ?T;
}

/// A type that makes an iterator when asked: the declaration says it has an iter() that gives an Iterator<T>, and
/// then for can walk a value of the type directly.
public interface Iterable<T> {
}

/// The values from start up to end, counting by one: end is left out for start..end and included for start..=end.
/// Give it another step with step(range, n), and walk it backwards with rev(range).
public struct Range<T> implements Iterable<T> {
	public T start;
	public T end;
	internal int by;
	internal bool open;
}

/// Walks a range once: what for gives when it takes a range.
public struct RangeIter<T> implements Iterator<T> {
	internal T cur;
	internal T end;
	internal int by;
	internal bool done;
	internal bool open;
}

public func makeRange<T>(T start, T end) Range<T> {
	return Range<T>{start: start, end: end};
}

public func makeRangeOpen<T>(T start, T end) Range<T> {
	return Range<T>{start: start, end: end, open: true};
}

/// The same range counting by n, which has to be positive: the direction stays the one the range already has.
public func step<T>(Range<T> r, int n) Range<T> {
	if n <= 0 {
		panic("the step of a range must be positive: use rev(...) to count down");
	}
	int by = n;
	if r.by < 0 {
		by = -n;
	}
	return Range<T>{start: r.start, end: r.end, by: by, open: r.open};
}

/// The range that visits the same values from the last to the first: rev(0..n) is n-1 down to 0.
public func rev<T>(Range<T> r) Range<T> {
	int n = r.count();
	if n == 0 {
		return Range<T>{start: r.start, end: r.start, open: true};
	}
	return Range<T>{start: r.at(n - 1), end: r.start, by: -r.stride()};
}

func (Range<T> r) stride() int {
	if r.by == 0 {
		return 1;
	}
	return r.by;
}

/// A fresh walk of the range, which for uses to visit its values.
public func (Range<T> r) iter() RangeIter<T> {
	return RangeIter<T>{cur: r.start, end: r.end, by: r.stride(), open: r.open};
}

/// Whether the value is one the range visits, counting its step.
public func (Range<T> r) contains(T v) bool {
	int by = r.stride();
	if by > 0 {
		if v < r.start || v > r.end || (r.open && v == r.end) {
			return false;
		}
		return (truncate(uint64, v) -% truncate(uint64, r.start)) % uint64(by) == 0;
	}
	if v > r.start || v < r.end || (r.open && v == r.end) {
		return false;
	}
	return (truncate(uint64, r.start) -% truncate(uint64, v)) % uint64(-by) == 0;
}

/// How many values the range visits.
public func (Range<T> r) count() int {
	int by = r.stride();
	if by > 0 {
		if r.end < r.start || (r.open && r.end == r.start) {
			return 0;
		}
		uint64 span = truncate(uint64, r.end) -% truncate(uint64, r.start);
		if r.open {
			span -= 1;
		}
		return int(span / uint64(by)) + 1;
	}
	if r.end > r.start || (r.open && r.end == r.start) {
		return 0;
	}
	uint64 span = truncate(uint64, r.start) -% truncate(uint64, r.end);
	if r.open {
		span -= 1;
	}
	return int(span / uint64(-by)) + 1;
}

/// The value the range visits at position i, counting from 0, so r.at(0) is the
/// start and r.at(r.count() - 1) is the last one. Panics when i is outside the
/// range.
public func (Range<T> r) at(int i) T {
	if i < 0 || i >= r.count() {
		panic("the position is outside the range");
	}
	return truncate(T, truncate(uint64, r.start) +% truncate(uint64, i) *% truncate(uint64, r.stride()));
}

/// The next value of the walk, or null when it is over.
public func (*RangeIter<T> it) next() ?T {
	if it.done {
		return null;
	}
	T v = it.cur;
	if it.by > 0 {
		if v > it.end || (it.open && v == it.end) {
			it.done = true;
			return null;
		}
		uint64 left = truncate(uint64, it.end) -% truncate(uint64, v);
		if it.open {
			left -= 1;
		}
		if left < uint64(it.by) {
			it.done = true;
		} else {
			it.cur = truncate(T, truncate(uint64, v) +% uint64(it.by));
		}
		return v;
	}
	if v < it.end || (it.open && v == it.end) {
		it.done = true;
		return null;
	}
	uint64 left = truncate(uint64, v) -% truncate(uint64, it.end);
	if it.open {
		left -= 1;
	}
	if left < uint64(-it.by) {
		it.done = true;
	} else {
		it.cur = truncate(T, truncate(uint64, v) -% uint64(-it.by));
	}
	return v;
}
`

const sampleSource = `
public struct Record<T> {
	public T first;
	public string second;
	public bool third;
}

public enum Union<T> {
	None;
	One{T value;};
	Pair{T first; string second;};
}
`

const (
	sampleRecord = "__wisp_sample_record"
	sampleUnion  = "__wisp_sample_union"
)

func (a *Analyser) registerSamples() {
	program := parser.NewParser(lexer.NewLexer([]byte(sampleSource))).ParseProgram()
	for _, d := range program.Declarations {
		switch decl := d.(type) {
		case *ast.StructDecl:
			decl.Name = sampleRecord
			g := &GenericDecl{Name: decl.Name, File: rangeFile, Scope: a.universe, Params: decl.TypeParams, Struct: decl, Exported: true}
			symbol := &Symbol{Name: decl.Name, Kind: STRUCT, Type: GenericType{Decl: g}, File: rangeFile, Generic: g, Used: true}
			g.Symbol = symbol
			a.universe.Define(symbol)
		case *ast.TypeDecl:
			decl.Name = sampleUnion
			g := &GenericDecl{Name: decl.Name, File: rangeFile, Scope: a.universe, Params: decl.TypeParams, Sum: decl, Exported: true}
			symbol := &Symbol{Name: decl.Name, Kind: TYPE, Type: GenericType{Decl: g}, File: rangeFile, Generic: g, Used: true}
			g.Symbol = symbol
			a.universe.Define(symbol)
		}
	}
}

func (a *Analyser) registerRange() {
	a.registerSamples()
	program := parser.NewParser(lexer.NewLexer([]byte(rangeSource))).ParseProgram()

	define := func(name string, kind SymbolKind, g *GenericDecl, doc string) {
		symbol := &Symbol{Name: name, Kind: kind, Type: GenericType{Decl: g}, File: rangeFile, Generic: g, Used: true, Doc: doc}
		g.Symbol = symbol
		a.universe.Define(symbol)
	}

	for _, d := range program.Declarations {
		switch decl := d.(type) {
		case *ast.StructDecl:
			g := &GenericDecl{Name: decl.Name, File: rangeFile, Scope: a.universe, Params: decl.TypeParams, Struct: decl, Exported: true}
			define(decl.Name, STRUCT, g, decl.Doc)
		case *ast.InterfaceDecl:
			g := &GenericDecl{Name: decl.Name, File: rangeFile, Scope: a.universe, Params: decl.TypeParams, Interface: decl, Exported: true}
			define(decl.Name, INTERFACE, g, decl.Doc)
		}
	}

	for _, d := range program.Declarations {
		fd, ok := d.(*ast.FuncDecl)
		if !ok {
			continue
		}
		if fd.Receiver == nil {
			switch fd.Name {
			case "makeRange":
				fd.Name = rangeCallName
			case "makeRangeOpen":
				fd.Name = rangeOpenCallName
			}
			g := &GenericDecl{Name: fd.Name, File: rangeFile, Scope: a.universe, Params: fd.TypeParams, Func: fd, Exported: true}
			define(fd.Name, FUNC, g, fd.Doc)
			continue
		}
		symbol, found := a.universe.Resolve(fd.Receiver.Type.Name)
		if found && symbol.Generic != nil {
			symbol.Generic.Methods = append(symbol.Generic.Methods, fd)
		}
	}
}

func rangeElement(t Type) Type {
	st, ok := t.(*StructType)
	if !ok || st.Instance == nil || st.Instance.Decl == nil || st.Instance.Decl.File != rangeFile || st.Instance.Decl.Name != "Range" || len(st.Instance.Args) != 1 {
		return nil
	}
	return st.Instance.Args[0].Type
}

func allUntyped(types []Type) bool {
	for _, t := range types {
		if !isUntyped(t) {
			return false
		}
	}
	return len(types) > 0
}

func fitsUntyped(bound, defaulted Type) bool {
	base := underlyingOf(bound)
	if isCharType(defaulted) {
		return isCharType(base) || isInteger(base)
	}
	if isInteger(defaulted) {
		return isInteger(base) || isFloatType(base)
	}
	return isFloatType(base) && isFloatType(defaulted)
}

func rangeChain(call *ast.CallExpr) bool {
	if call.Range {
		return true
	}
	id, ok := call.Name.(*ast.IdentLiteral)
	if !ok || len(call.Args) == 0 || (id.Value != "step" && id.Value != "rev") {
		return false
	}
	inner, ok := call.Args[0].(*ast.CallExpr)
	return ok && rangeChain(inner)
}
