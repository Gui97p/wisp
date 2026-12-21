package analyser

import "github.com/Gui97p/wisp/internal/ast"

var SkipBody func(file string) bool

func (a *Analyser) registerFuncSignatures() {
	for _, d := range a.program.Declarations {
		a.currentFile = a.declFiles[d]
		fd, ok := d.(*ast.FuncDecl)
		if !ok {
			continue
		}

		if fd.Name == "main" {
			a.checkMainFunc(fd)
			continue
		}
		if fd.Receiver != nil && len(fd.TypeParams) > 0 {
			continue
		}
		if isGenericMethod(fd) {
			continue
		}
		if len(fd.TypeParams) > 0 {
			a.registerGenericFunc(fd)
			continue
		}

		params := make([]Type, 0, len(fd.Params))
		names := make([]string, 0, len(fd.Params))
		variadic := false

		for _, p := range fd.Params {
			var t Type = BoxedType{}
			if !p.Any {
				t = a.resolveTypeRef(fd, a.scope, p.Type)
			}
			if t == nil {
				continue
			}
			params = append(params, t)
			names = append(names, p.Name)
			if p.Variadic {
				variadic = true
			}
		}

		returns := make([]Type, 0, len(fd.ReturnTypes))
		for _, r := range fd.ReturnTypes {
			t := a.resolveTypeRef(fd, a.scope, r)
			if t == nil {
				t = InvalidType{}
			}
			returns = append(returns, t)
		}

		ft := &FuncType{Name: fd.Name, Params: params, ParamNames: names, Returns: returns, Variadic: variadic, Fallible: fd.Fallible, Module: a.module, DeclFile: a.currentFile, Decl: fd, Scope: a.scope, Inline: fd.Inline}
		a.checkInlineDecl(fd)
		a.info.VarTypes[fd] = params
		a.info.FuncReturns[fd] = returns
		if fd.Receiver != nil {
			continue
		}
		line, col := fd.Position()
		symbol := &Symbol{Name: fd.Name, Kind: FUNC, Type: ft, Line: line, Col: col, File: a.currentFile, Module: a.module, Doc: fd.Doc, Private: fd.Reach == ast.ReachFile, Emit: a.emitOrEmpty(fd.Name, fd.Reach)}
		fd.Emit = symbol.Emit
		ft.CVariadic = fd.CVariadic
		if fd.Extern {
			a.checkCSignature(fd, "an extern function", params, returns, variadic)
			symbol.CName = fd.ExternName
			symbol.Extern = true
		}
		if fd.CExport != "" {
			a.checkCExport(fd, params, returns, variadic)
			symbol.CName = fd.CExport
		}

		if !a.defineTop(symbol) {
			a.errorAlreadyDeclared(fd, FUNC, fd.Name)
		}
	}
}

func (a *Analyser) hasSkippedBodies() bool {
	if SkipBody == nil {
		return false
	}
	for _, file := range a.declFiles {
		if SkipBody(file) {
			return true
		}
	}
	return false
}

func (a *Analyser) checkFuncBodies() {
	a.markGenericUses()
	for _, d := range a.program.Declarations {
		a.currentFile = a.declFiles[d]
		fd, ok := d.(*ast.FuncDecl)
		if !ok || isGenericDecl(fd) || fd.Instance != "" {
			continue
		}
		if SkipBody != nil && SkipBody(a.currentFile) {
			continue
		}
		if fd.Body != nil {
			a.checkFuncBody(fd)
		}
	}
	a.instantiatePhantoms()
	a.drainInstances()
}

func (a *Analyser) checkFuncBody(fd *ast.FuncDecl) {
	var ft *FuncType
	var recvType Type

	if fd.Receiver != nil {
		recvType = a.resolveTypeRef(fd, a.scope, fd.Receiver.Type)
		if recvType == nil {
			return
		}
		methods := MethodsOf(recvType)
		if methods == nil {
			return
		}
		ft = methodOfDecl(methods, fd)
		if ft == nil {
			return
		}
	} else {
		symbol, _ := a.scope.Resolve(fd.Name)
		ft = symbol.Type.(*FuncType)
	}

	a.checkFuncBodyOf(fd, ft, recvType)
}

func (a *Analyser) checkFuncBodyOf(fd *ast.FuncDecl, ft *FuncType, recvType Type) {
	placeholders := fd.Inline && fd.HasConstParams()
	a.enterScope()
	defer a.exitScope()
	if a.phantomBuilding && a.phantomNote != "" {
		a.scope.MarkSample()
	}

	line, col := fd.Position()

	if fd.Receiver != nil {
		recvLine, recvCol := identPos(*fd.Receiver, line, col)
		recvSym := &Symbol{Name: fd.Receiver.Name, Kind: PARAM, Type: recvType, Line: recvLine, Col: recvCol, File: a.currentFile}
		if fd.Receiver.Name != "" {
			if !a.scope.Define(recvSym) {
				a.errorf(fd, "duplicated receiver %s", fd.Receiver.Name)
			}
		}
		a.info.VarSymbols[fd] = append(a.info.VarSymbols[fd], recvSym)
	}

	var declared []*Symbol
	for i, p := range fd.Params {
		if i >= len(ft.Params) {
			break
		}
		paramType := ft.Params[i]
		if placeholders && p.Const {
			continue
		}
		if p.Variadic {
			paramType = SpanType{Element: paramType}
		}
		paramLine, paramCol := identPos(p, line, col)
		paramSym := &Symbol{Name: p.Name, Kind: PARAM, Type: paramType, Line: paramLine, Col: paramCol, File: a.currentFile}
		if !a.scope.Define(paramSym) {
			a.errorf(fd, "duplicated %s parameter", p.Name)
		}
		a.info.VarSymbols[fd] = append(a.info.VarSymbols[fd], paramSym)
		declared = append(declared, paramSym)
	}

	a.info.Scopes[fd] = a.scope
	a.info.ScopeFiles[fd] = a.currentFile

	prevReturns, prevFallible := a.currentReturns, a.currentFallible
	a.currentReturns, a.currentFallible = ft.Returns, ft.Fallible
	defer func() { a.currentReturns, a.currentFallible = prevReturns, prevFallible }()

	body := fd.Body
	if placeholders {
		body = a.placeholderBody(fd, ft, body)
	}

	naked := fd.TagNamed("naked") != nil
	if naked {
		a.nakedParams = nakedRegisters(ft, fd)
		defer func() { a.nakedParams = nil }()
	}
	if body == nil {
		return
	}
	a.checkBlock(body)
	if naked {
		a.checkNaked(fd)
		return
	}
	a.warnUnusedParams(fd, declared)
	a.warnInfiniteRecursion(fd)
	a.warnDeferredResults(fd)

	if len(ft.Returns) > 0 && !a.blockTerminates(fd.Body) {
		a.errorAtEnd(fd.Body, "missing return at end of function %s", fd.Name)
	}
	if fd.TagNamed("noreturn") != nil {
		a.checkNoReturn(fd)
	}
}

func (a *Analyser) warnUnusedParams(fd *ast.FuncDecl, params []*Symbol) {
	if fd.Generated {
		return
	}
	for _, sym := range params {
		if sym.Used || sym.Line == 0 || silencesUnused(sym.Name) {
			continue
		}
		a.errors.Warn(sym.File, sym.Line, sym.Col, sym.Line, sym.Col+len(sym.Name)-1, "parameter %s is never used", sym.Name).
			WithLint("unused_variables").
			WithHelp("remove it, or rename it to _%s to keep it", sym.Name)
	}
}

func (a *Analyser) checkMainFunc(fd *ast.FuncDecl) {
	params := []Type{}
	if len(fd.Params) > 0 {
		a.error(fd, "main takes no parameters").
			WithHelp("read the arguments of the program with os.args()")
	}

	returns := []Type{}
	switch len(fd.ReturnTypes) {
	case 0:
		// implicit exit code 0
	case 1:
		t := a.resolveTypeRef(fd, a.scope, fd.ReturnTypes[0])
		if t != nil && !t.Equals(PrimitiveType{Name: "int"}) {
			a.errorf(fd, "main function must return int, got %s", t.String())
		}
		if t != nil {
			returns = append(returns, t)
		}
	default:
		a.errorf(fd, "main function must return nothing or a single int, got %d values", len(fd.ReturnTypes))
	}

	ft := &FuncType{Name: fd.Name, Params: params, Returns: returns, Variadic: false, Fallible: fd.Fallible}
	a.info.VarTypes[fd] = params
	a.info.FuncReturns[fd] = returns
	line, col := fd.Position()
	symbol := &Symbol{Name: fd.Name, Kind: FUNC, Type: ft, Line: line, Col: col, File: a.currentFile, Module: a.module, Doc: fd.Doc}

	if !a.scope.Define(symbol) {
		a.errorAlreadyDeclared(fd, FUNC, fd.Name)
	}
}

func (a *Analyser) checkMustUse() {
	for _, sym := range a.mustUse {
		if sym.Used {
			continue
		}
		a.errors.Add(sym.File, sym.Line, sym.Col, sym.Line, sym.Col+len(sym.Name), "error %s is never used: handle it, or bind it to _", sym.Name)
	}
}

func cCompatible(t Type) bool {
	switch u := underlyingOf(t).(type) {
	case PrimitiveType:
		return u.Name != "string"
	case PointerType:
		return true
	case *StructType:
		return cStruct(u)
	}
	return false
}

func cStruct(st *StructType) bool {
	if st.Optional != nil || st.Sum != nil || st.Packed || st.Opaque || len(st.Order) == 0 {
		return false
	}
	for _, name := range st.Order {
		field := st.Fields[name]
		for {
			array, ok := underlyingOf(field).(ArrayType)
			if !ok {
				break
			}
			field = array.Element
		}
		if !cCompatible(field) {
			return false
		}
	}
	return true
}

func (a *Analyser) checkCExport(fd *ast.FuncDecl, params, returns []Type, variadic bool) {
	if !fd.Exported {
		a.errorf(fd, "#symbol(%q) gives a C name to a public function: write public func %s", fd.CExport, fd.Name)
	}
	if fd.Receiver != nil {
		a.error(fd, "a method cannot have a C name")
	}
	a.checkCSignature(fd, "a function with a C name", params, returns, variadic)
}

func (a *Analyser) checkCSignature(fd *ast.FuncDecl, what string, params, returns []Type, variadic bool) {
	if fd.Fallible && fd.TagNamed("fails") == nil {
		a.errorf(fd, "%s cannot be fallible: C has no Wisp error values", what).
			WithHelp("an extern function becomes fallible with #fails(code < 0, ...) and a name for the result, as in !c_int code, which tests what C returned")
	}
	if fd.ResultName != "" && fd.TagNamed("fails") == nil {
		a.errorf(fd, "%s has a name for its result, which only #fails uses", what)
	}
	if variadic {
		a.errorf(fd, "%s cannot be variadic yet", what)
	}
	if len(fd.ReturnTypes) > 1 {
		a.errorf(fd, "%s returns at most one value", what)
	}

	for i, t := range params {
		if _, ok := t.(InvalidType); !ok && !cCompatible(t) && i < len(fd.Params) {
			a.errorf(fd, "parameter %s has type %s, which C cannot take: use integers, bool, byte, floats, pointers or structs of them", fd.Params[i].Name, t.String())
		}
	}
	for _, t := range returns {
		if _, ok := t.(InvalidType); !(ok || cCompatible(t)) {
			a.errorf(fd, "function %s returns %s, which C cannot return: use an integer, bool, byte, float, pointer or a struct of them", fd.Name, t.String())
		}
	}
}

func (a *Analyser) warnDeferredResults(fd *ast.FuncDecl) {
	if fd.Body == nil || len(a.inlineStack) > 0 {
		return
	}
	names := map[string]bool{}
	for _, stmt := range fd.Body.Statements {
		if decl, ok := stmt.(*ast.VarStmt); ok && decl.Named {
			for _, v := range decl.Vars {
				names[v.Name] = true
			}
		}
	}
	if len(names) == 0 {
		return
	}

	changed := ""
	ast.Inspect(fd.Body, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.FuncLiteral:
			return false
		case *ast.DeferStmt:
			ast.Inspect(node.Body, func(inner ast.Node) bool {
				if assign, ok := inner.(*ast.AssignStmt); ok {
					for _, target := range assign.Targets {
						if id, isIdent := target.(*ast.IdentLiteral); isIdent && names[id.Value] && changed == "" {
							changed = id.Value
						}
					}
				}
				return true
			})
			return false
		}
		return true
	})
	if changed == "" {
		return
	}

	ast.Inspect(fd.Body, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.FuncLiteral:
			return false
		case *ast.ReturnStmt:
			if !node.Final && len(node.Values) > 0 {
				a.warnf(node, "this return fixes its values before the defers run, and a defer changes %s: write `return;` to give the variables after the defers", changed)
			}
		}
		return true
	})
}
