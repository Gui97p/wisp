package analyser

import (
	"path/filepath"
	"strings"

	"github.com/Gui97p/wisp/internal/ast"
)

func (a *Analyser) registerTypeAliases() {
	for _, d := range a.program.Declarations {
		a.currentFile = a.declFiles[d]
		td, ok := d.(*ast.TypeDecl)
		if !ok || td.Data || len(td.TypeParams) > 0 {
			continue
		}

		underlyingType := a.resolveTypeRef(td, a.scope, td.Underlying)
		if underlyingType == nil {
			continue
		}

		nt := NamedType{
			Name:       a.emitFor(td.Name, td.Reach),
			Underlying: underlyingType,
			Methods:    make(map[string]*FuncType),
			Enum:       td.IsEnum,
			Module:     a.module,
			Dir:        filepath.Dir(a.currentFile),
			Exported:   td.Exported,
		}
		if td.IsEnum {
			a.checkEnumUnderlying(td, underlyingType)
			nt.Members = make(map[string]int64, len(td.Members))
			nt.MemberDocs = make(map[string]string, len(td.Members))
			for _, m := range td.Members {
				nt.MemberDocs[m.Name] = m.Doc
				nt.Members[m.Name] = m.Value
				nt.MemberOrder = append(nt.MemberOrder, m.Name)
				if notes := a.resolveNotes(a.scope, m.Notes); len(notes) > 0 {
					if nt.MemberNotes == nil {
						nt.MemberNotes = map[string][]ResolvedNote{}
					}
					nt.MemberNotes[m.Name] = notes
				}
			}
		}

		nt.Impl = a.newImplSet(td.Implements, nt, td, a.moduleScope, nil)

		line, col := td.Position()
		td.Emit = a.emitOrEmpty(td.Name, td.Reach)
		symbol := &Symbol{Name: td.Name, Kind: TYPE, Type: nt, Line: line, Col: col, File: a.currentFile, Doc: td.Doc, Private: td.Reach == ast.ReachFile}

		if !a.defineTop(symbol) {
			a.errorAlreadyDeclared(td, TYPE, td.Name)
		}
	}
}

func (a *Analyser) registerConsts() {
	a.lateNames = map[string]bool{}
	for _, d := range a.program.Declarations {
		a.currentFile = a.declFiles[d]
		switch decl := d.(type) {
		case *ast.ConstDecl:
			if a.usesLayout(decl) {
				for _, v := range decl.Vars {
					a.lateNames[v.Name] = true
				}
				a.lateDecls = append(a.lateDecls, d)
				continue
			}
			a.checkConstDecl(decl)
		case *ast.StaticAssertDecl:
			a.lateDecls = append(a.lateDecls, d)
		}
	}
}

func (a *Analyser) registerGlobals() {
	for _, d := range a.program.Declarations {
		a.currentFile = a.declFiles[d]
		if decl, ok := d.(*ast.VarDecl); ok {
			a.checkGlobalDecl(decl)
		}
	}
}

func (a *Analyser) checkGlobalDecl(decl *ast.VarDecl) {
	a.checkVarsAndValues(decl, decl.Vars, decl.Values, VAR)

	for _, sym := range a.info.VarSymbols[decl] {
		sym.Global = true
		sym.Module = a.module
	}

	for _, value := range decl.Values {
		if !a.constantInitializer(value) {
			a.error(value, "the initializer of a global must be a constant expression")
			continue
		}
		a.recordConstLeaves(value)
	}
}

func (a *Analyser) recordConstLeaves(expr ast.Expression) {
	switch e := expr.(type) {
	case *ast.ArrayLiteral:
		for _, element := range e.Elements {
			a.recordConstLeaves(element)
		}
	case *ast.StructLiteral:
		for _, value := range e.Values {
			a.recordConstLeaves(value)
		}
	default:
		if value, ok := a.evalConst(expr); ok {
			a.info.ConstValues[expr] = value
		}
	}
}

func (a *Analyser) constantInitializer(expr ast.Expression) bool {
	switch e := expr.(type) {
	case *ast.IntLiteral, *ast.FloatLiteral, *ast.StringLiteral, *ast.CharLiteral, *ast.BoolLiteral, *ast.NullLiteral, *ast.DotIdent:
		return true
	case *ast.FuncLiteral:
		return true
	case *ast.CallExpr:
		if a.info.ErrorLiterals[e] != nil {
			return true
		}
	case *ast.ConvExpr:
		if e.Cast != nil && len(e.Args) == 1 {
			if _, isNull := e.Args[0].(*ast.NullLiteral); isNull {
				return true
			}
		}
	case *ast.IdentLiteral:
		if sym, ok := a.scope.Resolve(e.Value); ok && sym.Kind == FUNC {
			return true
		}
	case *ast.CastExpr:
		if _, converted := a.info.IfaceConversions[e]; converted {
			if address, isAddress := e.Value.(*ast.UnaryExpr); isAddress && address.Operator == "&" {
				if id, isIdent := address.Value.(*ast.IdentLiteral); isIdent {
					if sym, ok := a.scope.Resolve(id.Value); ok && sym.Kind == VAR && sym.Global {
						return true
					}
				}
			}
		}
	case *ast.GenericExpr:
		if _, isFunc := a.info.Types[e].(*FuncType); isFunc && a.info.GenericFuncs[e] != nil {
			return true
		}
	case *ast.MemberExpr:
		if _, isFunc := a.info.Types[e].(*FuncType); isFunc && a.info.Members[e].Kind == MemberModule {
			return true
		}
	case *ast.ArrayLiteral:
		for _, element := range e.Elements {
			if !a.constantInitializer(element) {
				return false
			}
		}
		return true
	case *ast.StructLiteral:
		for _, value := range e.Values {
			if !a.constantInitializer(value) {
				return false
			}
		}
		return true
	}

	_, ok := a.evalConst(expr)
	return ok
}

func (a *Analyser) registerMethods() {
	for _, d := range a.program.Declarations {
		a.currentFile = a.declFiles[d]
		fd, ok := d.(*ast.FuncDecl)
		if !ok || fd.Receiver == nil || isGenericMethod(fd) {
			continue
		}

		recvType := a.resolveTypeRef(fd, a.scope, fd.Receiver.Type)
		if recvType == nil {
			continue
		}
		if len(fd.TypeParams) > 0 {
			a.registerGenericMethodEntry(fd, recvType)
			continue
		}

		methods := MethodsOf(recvType)
		if methods == nil {
			a.errorf(fd, "cannot declare method on %s", recvType)
			continue
		}
		if _, owner, _ := methodOwner(recvType); owner != a.module && filepath.Dir(a.currentFile) != typeDir(recvType) {
			a.errorAtRef(fd, fd.Receiver.Type, "cannot declare a method on %s, a type from another folder", recvType).
				WithHelp("a method lives in the folder of its type, so declare it in %s, or write a function that takes the value", owner)
			continue
		}
		if owner, _, _ := methodOwner(recvType); owner != "" && owner != fd.Receiver.Type.Name {
			fd.Emit = owner + "_" + fd.Name
		}
		line, _ := fd.Position()
		key := fd.Name
		previous, exists := methods[key]
		sameDecl := exists && previous.DeclFile == a.currentFile && previous.DeclLine == line
		if exists && !sameDecl && looksLikeOperator(fd, previous) {
			key, previous, exists, sameDecl = operatorSlot(methods, fd.Name, a.currentFile, line)
			if owner, _, _ := methodOwner(recvType); owner != "" {
				fd.Emit = owner + "_" + key
			}
		}
		if exists && !sameDecl {
			a.errorAtName(fd, "method %s already declared for %s", fd.Name, recvType)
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

		a.checkInlineDecl(fd)
		a.checkOperatorMethodDecl(fd, recvType)

		receiverName := ""
		if fd.Receiver != nil {
			receiverName = fd.Receiver.Name
		}
		if !sameDecl {
			methods[key] = &FuncType{Decl: fd, Scope: a.scope, Inline: fd.Inline, DeclFile: a.currentFile, DeclLine: line, Name: fd.Name, Params: params, ParamNames: names, ReceiverName: receiverName, Returns: returns, Variadic: variadic, Fallible: fd.Fallible, Receiver: recvType, Exported: fd.Exported, InternalDir: reachDir(fd.Reach, a.currentFile), Private: fd.Reach == ast.ReachFile, Module: a.module}
		}
		a.info.FuncReturns[fd] = returns
		_, _, ownerExported := methodOwner(recvType)
		a.info.MethodVisible[fd] = fd.Exported && ownerExported
	}
}

func (a *Analyser) checkConstDecl(decl *ast.ConstDecl) {
	a.checkVarsAndValues(decl, decl.Vars, decl.Values, CONST)
}

func (a *Analyser) checkVarsAndValues(node ast.Node, vars []ast.Param, values []ast.Expression, kind SymbolKind) {
	hasExplicitType := vars[0].Type.Name != "" || vars[0].Type.IsFunc
	line, col := node.Position()
	errorsBefore := a.errorCount()

	if len(values) == 0 {
		for _, v := range vars {
			t := a.resolveTypeRef(node, a.scope, v.Type)
			if t == nil {
				t = InvalidType{}
			}
			symLine, symCol := identPos(v, line, col)
			sym := &Symbol{Name: v.Name, Kind: kind, Type: t, Line: symLine, Col: symCol, File: a.currentFile, Doc: docOf(node), Private: nodeReach(node) == ast.ReachFile, Emit: a.emitOrEmpty(v.Name, nodeReach(node))}
			if !a.defineTop(sym) {
				a.errorAlreadyDeclared(node, kind, v.Name)
			}
			if decl, isVar := node.(*ast.VarStmt); !isVar || !decl.Result || decl.Named {
				a.requireZeroValue(node, v.Name, t)
			}

			a.info.VarTypes[node] = append(a.info.VarTypes[node], t)
			a.info.VarSymbols[node] = append(a.info.VarSymbols[node], sym)
		}
		return
	}

	if hasExplicitType && len(vars) == len(values) && hasHintable(values) {
		declared := make([]Type, len(vars))
		for i, v := range vars {
			declared[i] = a.resolveTypeRef(node, a.scope, v.Type)
			if declared[i] == nil {
				declared = nil
				break
			}
		}
		a.hint = declared
	}
	valueTypes := a.checkExprList(values)
	valueTypes, destructured := a.expandFallible(values, valueTypes, len(vars))
	valueTypes = a.rejectFallible(values, valueTypes)

	if len(valueTypes) != len(vars) && !singleInvalid(valueTypes) {
		a.errorf(node, "expected %s, got %d", count(len(vars), "value"), len(valueTypes))
	}

	for i, v := range vars {
		var valueType Type

		if i < len(valueTypes) {
			valueType = valueTypes[i]
		} else {
			valueType = InvalidType{}
		}

		var finalType Type
		if hasExplicitType {
			saved := a.inferSize
			a.inferSize = true
			declaredType := a.resolveTypeRef(node, a.scope, v.Type)
			a.inferSize = saved
			if declaredType == nil {
				declaredType = InvalidType{}
			}
			if _, invalid := valueType.(InvalidType); !invalid {
				if _, declInvalid := declaredType.(InvalidType); !declInvalid {
					if _, anon := valueType.(AnonType); anon {
						if slot := a.valueSlot(values, len(vars), i); slot != nil {
							if resolved, ok := a.resolveAnon(slot, declaredType); ok {
								valueType = resolved
							} else {
								valueType = InvalidType{}
							}
						}
					}
					if _, invalid := valueType.(InvalidType); !invalid {
						sized, ok := a.inferredSize(declaredType, valueType)
						if !ok {
							a.errorf(node, "[_] takes its size from an array value, got %s", valueType.String())
							valueType = InvalidType{}
						}
						declaredType = sized
					}
					if _, invalid := valueType.(InvalidType); invalid {
					} else if !a.coerceAt(values, len(vars), i, valueType, declaredType) {
						a.errorDeclaredAs(node, v.Name, declaredType, valueType)
					} else {
						a.checkConstFits(a.valueAt(values, len(vars), i), declaredType)
					}
				}
			}
			finalType = declaredType
		} else if kind == CONST {
			finalType = valueType
		} else {
			if _, untyped := valueType.(UntypedIntType); untyped {
				a.checkConstFits(a.valueAt(values, len(vars), i), PrimitiveType{Name: "int"})
			}
			finalType = defaultType(valueType)
			if isUntyped(valueType) {
				if value := a.valueAt(values, len(vars), i); value != nil {
					a.fixUntyped(value, finalType)
				}
			}
		}

		symLine, symCol := identPos(v, line, col)
		sym := &Symbol{Name: v.Name, Kind: kind, Type: finalType, Line: symLine, Col: symCol, File: a.currentFile, Doc: docOf(node), Private: nodeReach(node) == ast.ReachFile, Emit: a.emitOrEmpty(v.Name, nodeReach(node))}
		if kind == CONST {
			sym.Const = a.constantFor(node, values, len(vars), i, finalType, a.errorCount() > errorsBefore)
			if sym.Const != nil && sym.Const.aggregate() && a.scope == a.moduleScope {
				sym.Module = a.module
			}
		}
		if v.Name == "_" {
			sym.Used = true
		} else {
			if destructured && i == len(vars)-1 {
				sym.MustUse = true
				a.mustUse = append(a.mustUse, sym)
			}
			if !a.defineTop(sym) {
				a.errorAlreadyDeclared(node, kind, v.Name)
			}
		}

		a.info.VarTypes[node] = append(a.info.VarTypes[node], finalType)
		a.info.VarSymbols[node] = append(a.info.VarSymbols[node], sym)
	}
}

func (a *Analyser) warnUnusedFuncs() {
	if a.hasSkippedBodies() {
		return
	}
	for _, d := range a.program.Declarations {
		decl, ok := d.(*ast.FuncDecl)
		if !ok || decl.Receiver != nil || decl.MethodOf != "" || decl.Exported || decl.Extern || decl.CExport != "" || decl.Name == "main" || decl.TagNamed("test") != nil || silencesUnused(decl.Name) {
			continue
		}
		sym, found := a.scope.topLevel(decl.Name, a.declFiles[d])
		if !found || sym.Used {
			continue
		}
		at := decl.NameAt
		if at.Line == 0 {
			line, col := decl.Position()
			col += len("func ")
			at = ast.Position{Line: line, Col: col, EndLine: line, EndCol: col + len(decl.Name) - 1}
		}
		a.errors.Warn(a.declFiles[d], at.Line, at.Col, at.EndLine, at.EndCol, "function %s is never used", decl.Name).
			WithLint("dead_code").
			WithHelp("remove it, or make it public if other modules use it")
	}
}

func (a *Analyser) warnUnusedGlobals() {
	if a.hasSkippedBodies() {
		return
	}
	for _, d := range a.program.Declarations {
		var vars []ast.Param
		var exported bool
		var kind SymbolKind

		switch decl := d.(type) {
		case *ast.VarDecl:
			vars, exported, kind = decl.Vars, decl.Exported, VAR
		case *ast.ConstDecl:
			vars, exported, kind = decl.Vars, decl.Exported, CONST
		default:
			continue
		}
		if exported {
			continue
		}

		for _, v := range vars {
			sym, ok := a.scope.topLevel(v.Name, a.declFiles[d])
			if !ok || sym.Used || silencesUnused(v.Name) {
				continue
			}
			a.errors.Warn(a.declFiles[d], v.Line, v.Col, v.EndLine, v.EndCol, "%s %s is never used", kind, v.Name).
				WithLint("dead_code").
				WithHelp("remove it, or make it public if other modules use it")
		}
	}
}

func identPos(p ast.Param, line, col int) (int, int) {
	if p.Line != 0 {
		return p.Line, p.Col
	}
	if strings.HasPrefix(p.Name, "__wisp_") {
		return 0, 0
	}
	return line, col
}

func docOf(node ast.Node) string {
	switch n := node.(type) {
	case *ast.ConstDecl:
		return n.Doc
	case *ast.VarDecl:
		return n.Doc
	}
	return ""
}

func hasHintable(values []ast.Expression) bool {
	for _, v := range values {
		switch v := v.(type) {
		case *ast.SwitchExpr, *ast.BlockExpr, *ast.CallExpr:
			return true
		case *ast.PropagateExpr:
			if _, isCall := v.Value.(*ast.CallExpr); isCall {
				return true
			}
		case *ast.CoalesceExpr:
			if _, isCall := v.Left.(*ast.CallExpr); isCall {
				return true
			}
		}
	}
	return false
}

func (a *Analyser) checkEnumUnderlying(td *ast.TypeDecl, underlying Type) {
	if td.Underlying.Line == 0 {
		return
	}
	at := ast.Position{Line: td.Underlying.Line, Col: td.Underlying.Col, EndLine: td.Underlying.EndLine, EndCol: td.Underlying.EndCol}
	bits, signed, ok := integerRange(underlying)
	if !ok || isFloat(underlying) {
		a.errorRange(at, "an enum holds an integer, and %s is not one", underlying.String())
		return
	}
	if td.Data {
		a.errorRange(at, "an enum with data has no integer type: its members carry fields, and the tag is chosen by the compiler")
		return
	}
	for _, m := range td.Members {
		neg := m.Value < 0
		mag := uint64(m.Value)
		if neg {
			mag = uint64(-m.Value)
		}
		if !fitsInteger(neg, mag, bits, signed) {
			a.errorRange(ast.Position{Line: m.Line, Col: m.Col, EndLine: m.EndLine, EndCol: m.EndCol}, "%s = %d does not fit %s", m.Name, m.Value, underlying.String())
		}
	}
}
