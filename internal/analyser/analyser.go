package analyser

import (
	"fmt"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/Gui97p/wisp/internal/ast"
	"github.com/Gui97p/wisp/internal/diag"
)

type Analyser struct {
	shadowedBodies map[shadowKey]bool
	armTypes       map[*ast.IfStmt]armType
	shadowedArms   map[[2]int]bool
	program        *ast.Program

	info  *Info
	scope *Scope

	currentReturns   []Type
	currentFallible  bool
	yieldFrames      []yieldFrame
	hint             []Type
	hintedSwitch     bool
	blockHint        Type
	extOperand       Type
	rangeHint        Type
	resultHint       Type
	callHint         Type
	extHint          Type
	constraintAsTest bool
	deferredFree     map[*Symbol]*ast.DeferStmt
	loopFrames       []loopFrame
	untilScope       *Scope
	untilFrame       int
	untilSawBody     bool

	mustUse        []*Symbol
	pendingDots    map[*ast.DotIdent]bool
	pendingDotLits map[*ast.StructLiteral]bool
	pendingAnon    map[*ast.AnonLiteral]string
	spreadArgs     map[ast.Expression]bool
	anonOrigin     map[ast.Expression]*ast.AnonLiteral
	outlineNext    bool
	absentCaptures map[string]bool
	unspread       map[*ast.CallExpr][]ast.Expression
	inferSize      bool
	voidCallOK     bool
	quiet          bool

	inlineStack   []*ast.FuncDecl
	currentInline *InlineCall
	iterCount     int
	siteFile      string
	callee        ast.Expression
	unavailable   map[string][]string
	droppedUses   map[string]map[string]bool

	modules map[string]*ModuleInfo
	links   []*importLink
	parts   []string
	exports map[string]*Symbol

	importErrors map[string]string
	module       string
	home         string

	universe          *Scope
	moduleScope       *Scope
	moduleFiles       map[string]bool
	collisions        map[string]bool
	mangled           map[string]string
	ownNames          map[string]bool
	ownMethods        map[string]bool
	reuse             map[ast.Expression]Type
	genericMethodSyms map[*ast.FuncDecl]*Symbol

	declFiles   map[ast.Declaration]string
	arraySizes  map[ast.Expression]arraySizeResult
	currentFile string

	staticVars       map[*Symbol]ConstValue
	staticSeq        int
	resolvedTypes    []Type
	activeHandles    []activeHandle
	staticExpansions map[*ast.FuncDecl]*InlineCall
	nakedParams      map[string]string
	staticSteps      int
	staticDepth      int
	lateDecls        []ast.Declaration
	lateNames        map[string]bool
	lateDone         map[ast.Declaration]bool
	lateBusy         map[string]bool
	structDecls      map[string]*ast.StructDecl
	fieldsStarted    map[*ast.StructDecl]bool

	instances            map[string]*StructType
	aliases              map[string]Type
	ifaceInstances       map[string]*InterfaceType
	pendingImpls         []*ImplSet
	funcInstances        map[string]*Symbol
	methodInstances      map[string]*FuncType
	checkFuncInstances   map[string]*Symbol
	checkMethodInstances map[string]*FuncType
	phantomNote          string
	comparisonNode       ast.Node
	instanceContext      *instanceContext
	waiveAccess          bool
	vtables              map[string][]VtableEntry
	ifaceWrappers        map[string]VtableEntry
	pending              []pendingBody
	instanceDepth        int
	bodyDepth            int
	phantoms             bool
	phantomBuilding      bool

	errors diag.List
}

func (a *Analyser) SetPackageParts(parts []string) {
	a.parts = parts
}

func (a *Analyser) SetPhantoms(on bool) {
	a.phantoms = on
}

func (a *Analyser) SetImportErrors(errors map[string]string) {
	a.importErrors = errors
}

func NewAnalyser(program *ast.Program, modules map[string]*ModuleInfo, declFiles map[ast.Declaration]string, module string) *Analyser {
	universe := NewScope(nil)
	moduleScope := NewScope(universe)
	a := &Analyser{
		program:              program,
		info:                 NewInfo(),
		universe:             universe,
		scope:                moduleScope,
		moduleScope:          moduleScope,
		modules:              modules,
		declFiles:            declFiles,
		module:               module,
		home:                 module,
		instances:            map[string]*StructType{},
		aliases:              map[string]Type{},
		ifaceInstances:       map[string]*InterfaceType{},
		vtables:              map[string][]VtableEntry{},
		ifaceWrappers:        map[string]VtableEntry{},
		staticExpansions:     map[*ast.FuncDecl]*InlineCall{},
		funcInstances:        map[string]*Symbol{},
		methodInstances:      map[string]*FuncType{},
		checkFuncInstances:   map[string]*Symbol{},
		checkMethodInstances: map[string]*FuncType{},
		pendingDots:          map[*ast.DotIdent]bool{},
		pendingDotLits:       map[*ast.StructLiteral]bool{},
		pendingAnon:          map[*ast.AnonLiteral]string{},
		spreadArgs:           map[ast.Expression]bool{},
		anonOrigin:           map[ast.Expression]*ast.AnonLiteral{},
		unspread:             map[*ast.CallExpr][]ast.Expression{},
	}
	moduleScope.file = &a.currentFile
	return a
}

func (a *Analyser) Analyze() *Info {
	AnalyzeGroup([]*Analyser{a})
	return a.info
}

func AnalyzeGroup(group []*Analyser) {
	for _, a := range group {
		a.selectVariants()
		a.info.Module = a.scope
		a.registerBuiltins()
		a.registerImports()
		a.expandFailing()
		a.checkTags()
		a.registerInterfaceNames()
		a.registerStructNames()
		a.attachGenericMethods()
	}
	publish(group, false)
	for _, a := range group {
		a.registerTypeAliases()
		a.registerConsts()
		a.generateEnumNames()
		a.fillInterfaces()
	}
	publish(group, false)
	for _, a := range group {
		a.liftExtensions()
		a.registerMethods()
		a.registerStructFields()
		a.checkInfiniteTypes()
		a.registerFuncSignatures()
		a.registerLateDecls()
		a.checkImplements()
	}
	publish(group, false)
	for _, a := range group {
		a.registerGlobals()
		a.applyTagSymbols()
	}
	publish(group, true)
	for _, a := range group {
		a.warnShadowedExtensions()
		a.checkFuncBodies()
		a.warnUnusedGlobals()
		a.warnUnusedFuncs()
		a.warnUnusedImports()
		a.defaultUntyped()
		a.reportUnresolvedDots()
		a.reportUnresolvedAnon()
		a.checkMustUse()
		a.dropAllowedWarnings()
		a.exports = a.buildExports(false)
		a.checkPartConflicts()
		a.dropExpandedDuplicates()
		a.friendlyDiagnostics()
		a.dedupeDiagnostics()
	}
}

func publish(group []*Analyser, final bool) {
	if len(group) == 1 && !group[0].pendingLinks() {
		return
	}
	for _, a := range group {
		if self, ok := a.modules[a.module]; ok && self.Pending {
			self.Replace(a.buildExports(true))
		}
	}
	if final {
		for _, a := range group {
			if self, ok := a.modules[a.module]; ok {
				self.Pending = false
			}
		}
	}
	for _, a := range group {
		for _, link := range a.links {
			if link.target.Pending || final {
				a.applyLink(link, final && link.pendingAtStart)
			}
		}
	}
}

func (a *Analyser) pendingLinks() bool {
	for _, l := range a.links {
		if l.pendingAtStart {
			return true
		}
	}
	return false
}

func (a *Analyser) resolveTypeRef(node ast.Node, scope *Scope, ref ast.TypeRef) Type {
	var result Type

	if ref.Binder != "" {
		a.errorAtRef(node, ref, "<%s> names a type only in an arm of a match type: write `[]<%s>` as an arm, or a type that exists", ref.Binder, ref.Binder)
		return InvalidType{}
	}

	if ref.IsFunc {
		params := make([]Type, len(ref.FuncParams))
		for i, p := range ref.FuncParams {
			params[i] = a.resolveTypeRef(node, scope, p)
		}
		returns := make([]Type, len(ref.FuncReturns))
		for i, r := range ref.FuncReturns {
			returns[i] = a.resolveTypeRef(node, scope, r)
		}
		if slices.Contains(params, nil) || slices.Contains(returns, nil) {
			return InvalidType{}
		}
		result = &FuncType{Params: params, Returns: returns, Fallible: ref.FuncFallible}
	} else if ref.Resolved > 0 {
		result = a.resolvedTypes[ref.Resolved-1]
	} else if primitives[ref.Name] {
		result = PrimitiveType{Name: ref.Name}
	} else if ref.Name == "void" && ref.Module == "" && len(ref.Layers) > 0 && ref.Layers[len(ref.Layers)-1].Pointer {
		result = VoidType{}
	} else {
		symbol, ok := a.lookupType(scope, ref.Module, ref.Name)
		if ok {
			a.noteUseRef(ref, symbol)
		}
		if !ok {
			d := a.errorAtRef(node, ref, "unknown type %s", qualified(ref.Module, ref.Name))
			if ref.Module == "" && a.unavailableHint(d, ref.Name) {
				return nil
			}
			if a.notImported(d, scope, ref.Module) {
				return InvalidType{}
			}
			a.suggest(d, ref.Name, append(scope.names(func(sym *Symbol) bool {
				return sym.Kind == STRUCT || sym.Kind == TYPE
			}), "int", "int8", "int16", "int32", "int64", "uint", "uint8", "uint16", "uint32", "uint64", "float", "float32", "float64", "byte", "string", "bool"))
			return InvalidType{}
		}
		if a.privateElsewhere(symbol) {
			a.reportPrivate(node, symbol)
			return InvalidType{}
		}
		switch symbol.Kind {
		case STRUCT, TYPE:
			result = symbol.Type
			if st, isStruct := result.(*StructType); isStruct && st.Opaque && (len(ref.Layers) == 0 || !ref.Layers[len(ref.Layers)-1].Pointer) {
				a.errorAtRef(node, ref, "%s is an extern type: it has no size here, so it only exists behind a pointer", st.Name).
					WithHelp("write *%s", st.Name)
				return InvalidType{}
			}
			if symbol.Generic != nil && (symbol.Generic.Struct != nil || symbol.Generic.Alias != nil || symbol.Generic.Sum != nil) {
				if len(ref.Args) == 0 {
					a.errorAtRef(node, ref, "%s is generic: write %s<...>", qualified(ref.Module, ref.Name), qualified(ref.Module, ref.Name)).
						WithHelp("%s takes %d type arguments: %s", ref.Name, len(symbol.Generic.Params), symbol.Type.String())
					return InvalidType{}
				}
				result = a.instantiateStructRef(node, symbol.Generic, ref.Args, scope)
				if _, invalid := result.(InvalidType); invalid {
					return InvalidType{}
				}
			} else if len(ref.Args) > 0 {
				a.errorAtRef(node, ref, "%s takes no type arguments", qualified(ref.Module, ref.Name))
				return InvalidType{}
			}
		case INTERFACE:
			result = symbol.Type
			if g := symbol.Generic; g != nil {
				if len(ref.Args) == 0 {
					a.errorAtRef(node, ref, "%s is generic: write %s<...>", qualified(ref.Module, ref.Name), qualified(ref.Module, ref.Name))
					return InvalidType{}
				}
				result = a.instantiateStructRef(node, g, ref.Args, scope)
				if _, invalid := result.(InvalidType); invalid {
					return InvalidType{}
				}
			} else if len(ref.Args) > 0 {
				a.errorAtRef(node, ref, "%s takes no type arguments", qualified(ref.Module, ref.Name))
				return InvalidType{}
			}
			if it, isInterface := result.(*InterfaceType); isInterface {
				it.ensure()
				if it.hasFields() && !it.ConstraintOnly() && !a.constraintAsTest {
					a.errorAtRef(node, ref, "%s asks for fields, so it only limits a type parameter: it cannot be the type of a value", it.Name).
						WithHelp("write <%s T> and use T, or give %s methods instead of fields", it.Name, it.Name)
					return InvalidType{}
				}
				if it.ConstraintOnly() && !a.constraintAsTest {
					a.errorAtRef(node, ref, "%s is a constraint, not a contract: it cannot be the type of a value", it.Name).
						WithHelp("it constrains a type parameter, as in <%s T>", it.Name)
					return InvalidType{}
				}
			}
		default:
			a.errorAtRef(node, ref, "%s is not a type", qualified(ref.Module, ref.Name))
			return InvalidType{}
		}
	}

	for _, layer := range slices.Backward(ref.Layers) {
		switch {
		case layer.Pointer:
			result = PointerType{Element: result}
		case layer.Optional:
			result = a.optionalOf(node, result)
		case layer.IsSpan:
			result = SpanType{Element: result}
		case layer.Expr != nil && isInferredSize(layer.Expr):
			if !a.inferSize {
				a.errorf(node, "[_] needs a value to count").
					WithHelp("write it where a value gives the size: [_]int values = .{1, 2, 3}")
				return nil
			}
			result = ArrayType{Element: result, Size: -1}
		case layer.Expr != nil:
			size, ok := a.arraySizeIn(scope, layer.Expr)
			if !ok {
				return nil
			}
			result = ArrayType{Element: result, Size: size}
		default:
			result = ArrayType{Element: result, Size: layer.Size}
		}
	}

	return result
}

func (a *Analyser) enterScope() *Scope {
	a.scope = NewScope(a.scope)
	return a.scope
}

const largeLocalBytes = 1 << 20

func humanBytes(n int) string {
	switch {
	case n >= 1000000000:
		return fmt.Sprintf("%.1f GB", float64(n)/1e9)
	case n >= 1000000:
		return fmt.Sprintf("%.1f MB", float64(n)/1e6)
	}
	return fmt.Sprintf("%d KB", n/1000)
}

func (a *Analyser) warnLargeLocals(scope *Scope) {
	if len(a.inlineStack) > 0 {
		return
	}
	for _, sym := range scope.symbols {
		if sym.Kind != VAR || sym.Line == 0 || sym.Type == nil || sym.Global {
			continue
		}
		if _, invalid := sym.Type.(InvalidType); invalid {
			continue
		}
		size := SizeOf(sym.Type)
		if size < largeLocalBytes {
			continue
		}
		a.errors.Warn(sym.File, sym.Line, sym.Col, sym.Line, sym.Col+len(sym.Name)-1, "variable %s takes %s, and a local variable lives on the stack, which is about 8 MB on Linux and 1 MB on Windows", sym.Name, humanBytes(size)).
			WithHelp("allocate it from an allocator of std/mem and keep a pointer to it, or make it a global").
			WithLint("large_locals")
	}
}

func (a *Analyser) exitScope() {
	a.warnLargeLocals(a.scope)
	a.warnUnused(a.scope)
	a.scope = a.scope.parent
}

func (a *Analyser) warnUnused(scope *Scope) {
	if len(a.inlineStack) > 0 {
		return
	}
	var unused []*Symbol
	for _, sym := range scope.symbols {
		if (sym.Kind == VAR || sym.Kind == CONST) && !sym.Used && sym.Name != "" && !silencesUnused(sym.Name) && sym.Line > 0 {
			unused = append(unused, sym)
		}
	}
	sort.Slice(unused, func(i, j int) bool {
		if unused[i].Line != unused[j].Line {
			return unused[i].Line < unused[j].Line
		}
		return unused[i].Col < unused[j].Col
	})
	for _, sym := range unused {
		if sym.Replaced {
			a.errors.Warn(sym.File, sym.Line, sym.Col, sym.Line, sym.Col+len(sym.Name)-1, "the starting value of %s is never read: the value after => is the result", sym.Name).
				WithHelp("use %s in that value, or write the body in braces", sym.Name).WithLint("unused_variables")
			continue
		}
		a.errors.Warn(sym.File, sym.Line, sym.Col, sym.Line, sym.Col+len(sym.Name)-1, "%s %s is never used", sym.Kind, sym.Name).WithLint("unused_variables")
	}
}

func (a *Analyser) notImported(d *diag.Diagnostic, scope *Scope, alias string) bool {
	if alias == "" || d == nil {
		return false
	}
	if sym, found := scope.Resolve(alias); found && sym.Kind == MODULE {
		return false
	}
	d.WithHelp("the module %s is not imported in this file: add its import", alias)
	return true
}

func (a *Analyser) warnUnusedImports() {
	for _, d := range a.program.Declarations {
		imp, ok := d.(*ast.ImportDecl)
		if !ok {
			continue
		}
		a.currentFile = a.declFiles[d]
		if SkipBody != nil && SkipBody(a.currentFile) {
			continue
		}
		sym, ok := a.moduleScope.privates[filepath.Clean(a.currentFile)][imp.Alias]
		if !ok || sym.Used || sym.Kind != MODULE || silencesUnused(imp.Alias) || a.droppedUses[a.currentFile][imp.Alias] {
			continue
		}
		a.warnf(imp, "import %s is never used", imp.Alias).WithLint("unused_imports")
	}
}

func (a *Analyser) requireBool(node ast.Node, t Type, context string) {
	if _, ok := t.(InvalidType); ok {
		return
	}
	if !t.Equals(PrimitiveType{Name: "bool"}) {
		a.errorf(node, "%s must be bool, got %s", context, t.String())
	}
}

func (a *Analyser) requireNumeric(node ast.Node, t Type, context string) {
	if _, ok := t.(InvalidType); ok {
		return
	}
	if !isNumeric(t) {
		a.errorf(node, "%s must be numeric, got %s", context, t.String())
	}
}

type loopFrame struct {
	Label            string
	SupportsContinue bool
	Continued        bool
	Block            bool
}

func (a *Analyser) pushLoop(label string) {
	a.loopFrames = append(a.loopFrames, loopFrame{Label: label, SupportsContinue: true})
}

func (a *Analyser) pushSwitch() {
	a.loopFrames = append(a.loopFrames, loopFrame{SupportsContinue: false})
}

func (a *Analyser) popLoop() {
	a.loopFrames = a.loopFrames[:len(a.loopFrames)-1]
}

func (a *Analyser) hasContinuableLoop() bool {
	for _, f := range a.loopFrames {
		if f.SupportsContinue {
			return true
		}
	}
	return false
}

func rootIdentifier(expr ast.Expression) *ast.IdentLiteral {
	switch e := expr.(type) {
	case *ast.IdentLiteral:
		return e
	case *ast.MemberExpr:
		return rootIdentifier(e.Object)
	case *ast.IndexExpr:
		return rootIdentifier(e.Array)
	case *ast.DerefExpr:
		return rootIdentifier(e.Value)
	}
	return nil
}

func qualified(module, name string) string {
	if module == "" {
		return name
	}
	return module + "." + name
}

func (a *Analyser) lookupType(scope *Scope, module, name string) (*Symbol, bool) {
	if module == "" {
		return scope.Resolve(name)
	}
	if head, enumName, qualifiedEnum := strings.Cut(module, "."); qualifiedEnum {
		return a.lookupModuleVariant(scope, head, enumName, name)
	}
	modSym, ok := scope.Resolve(module)
	if ok && modSym.Kind == HANDLE && modSym.Handle != nil {
		return modSym.Handle.typeSymbol(name)
	}
	if ok && modSym.Kind == STRUCT {
		if st, isStruct := modSym.Type.(*StructType); isStruct && st.Sum != nil {
			if v, found := st.Sum.Find(name); found {
				return &Symbol{Name: name, Kind: STRUCT, Type: v.PayloadType()}, true
			}
		}
	}
	if !ok || modSym.Kind != MODULE {
		return nil, false
	}
	modSym.Used = true
	mt, ok := modSym.Type.(*ModuleType)
	if !ok {
		return nil, false
	}
	sym, ok := mt.Exports[name]
	return sym, ok
}

func (a *Analyser) lookupModuleVariant(scope *Scope, module, enumName, variant string) (*Symbol, bool) {
	modSym, ok := scope.Resolve(module)
	if !ok || modSym.Kind != MODULE {
		return nil, false
	}
	mt, ok := modSym.Type.(*ModuleType)
	if !ok {
		return nil, false
	}
	modSym.Used = true
	enumSym, ok := mt.Exports[enumName]
	if !ok || enumSym.Kind != STRUCT {
		return nil, false
	}
	st, isStruct := enumSym.Type.(*StructType)
	if !isStruct || st.Sum == nil {
		return nil, false
	}
	v, found := st.Sum.Find(variant)
	if !found {
		return nil, false
	}
	return &Symbol{Name: variant, Kind: STRUCT, Type: v.PayloadType()}, true
}

func silencesUnused(name string) bool {
	return strings.HasPrefix(name, "_")
}

func (a *Analyser) Info() *Info {
	return a.info
}

func (a *Analyser) errorCount() int {
	count := 0
	for _, d := range a.errors {
		if d.Severity == diag.SeverityError {
			count++
		}
	}
	return count
}
