package analyser

import (
	"math/big"
	"path/filepath"
	"sort"
	"strings"

	"github.com/Gui97p/wisp/internal/ast"
)

func isDerefTarget(expr ast.Expression) bool {
	_, ok := expr.(*ast.DerefExpr)
	return ok
}

func (a *Analyser) checkExpr(expr ast.Expression) Type {
	if t, again := a.reuse[expr]; again {
		delete(a.reuse, expr)
		return t
	}
	var t Type

	switch e := expr.(type) {
	case *ast.SpreadExpr:
		a.spreadError(e)
		a.callValues(e.Value)
		t = InvalidType{}
	case *ast.IntLiteral:
		t = UntypedIntType{}
	case *ast.FloatLiteral:
		t = UntypedFloatType{}
	case *ast.StringLiteral:
		t = PrimitiveType{Name: "string"}
	case *ast.CharLiteral:
		t = UntypedIntType{Char: true}
	case *ast.BoolLiteral:
		t = PrimitiveType{Name: "bool"}
	case *ast.IdentLiteral:
		symbol, ok := a.scope.Resolve(e.Value)
		if !ok && a.lateNames[e.Value] && a.forceLate(e.Value) {
			symbol, ok = a.scope.Resolve(e.Value)
		}
		if !ok && (e.Value == "fields" || e.Value == "variants") {
			a.errorf(expr, "%s(T) only exists as the subject of a static for", e.Value).
				WithHelp("write `static for f in %s(T) { ... }`", e.Value)
			t = InvalidType{}
			break
		}
		if !ok {
			d := a.errorf(expr, "identifier %s not declared in this scope", e.Value)
			if a.moduleScope.hasPrivate(e.Value) {
				d.WithHelp("%s is only defined as private in other files of this module, where only they can use it", e.Value)
			} else if a.lateNames[e.Value] {
				d.WithHelp("%s measures a type, so it is only known after the structs are declared: use it inside a function, or write the size without it", e.Value)
			} else if !a.unavailableHint(d, e.Value) {
				a.suggest(d, e.Value, a.scope.names(func(sym *Symbol) bool {
					return sym.Kind == VAR || sym.Kind == CONST || sym.Kind == PARAM || sym.Kind == FUNC || sym.Kind == MODULE
				}))
			}
			t = InvalidType{}
			break
		}
		if a.privateElsewhere(symbol) {
			a.reportPrivate(expr, symbol)
			symbol.Used = true
			t = InvalidType{}
			break
		}
		if symbol.Kind == HANDLE {
			a.errorf(expr, "%s is a static for variable: use .name, .index, .note(...) or .(%s) on it", e.Value, e.Value)
			t = InvalidType{}
			break
		}
		a.info.Idents[e] = symbol
		symbol.Used = true
		a.noteUse(expr, symbol)
		t = symbol.Type
		if len(e.TypeArgs) > 0 {
			t = a.genericFuncValue(e, symbol)
			break
		}
		if (symbol.Kind == VAR || symbol.Kind == PARAM) && a.scope.captures(e.Value, a.moduleScope) {
			a.errorf(expr, "a function literal cannot use %s, a variable of the function around it", e.Value).
				WithHelp("a function value is only code and carries no variables: pass %s as a parameter", e.Value)
		}
		if a.untilScope != nil && a.untilScope.symbols[e.Value] == symbol {
			if a.loopFrames[a.untilFrame].Continued {
				a.errorf(expr, "%s is declared in the loop body, which uses continue", e.Value).
					WithHelp("a continue can skip the declaration, so until cannot read %s: declare it before the loop", e.Value)
			}
			a.untilSawBody = true
		}
	case *ast.NullLiteral:
		t = NullType{}
	case *ast.FuncLiteral:
		t = a.checkFuncLiteral(e)
	case *ast.ArrayLiteral:
		t = a.checkArrayLiteral(e)
	case *ast.AnonLiteral:
		t = a.checkAnonLiteral(e)
	case *ast.GenericExpr:
		t = a.genericExprValue(e)
	case *ast.BinaryExpr:
		t = a.checkBinaryExpr(e)
	case *ast.UnaryExpr:
		t = a.checkUnaryExpr(e)
	case *ast.DerefExpr:
		t = a.checkDerefExpr(e)
	case *ast.CallExpr:
		t = a.checkCallExprValue(e)
	case *ast.MemberExpr:
		t = a.checkMemberExpr(e)
	case *ast.IndexExpr:
		t = a.checkIndexExpr(e)
	case *ast.SliceExpr:
		t = a.checkSliceExpr(e)
	case *ast.TernaryExpr:
		t = a.checkTernaryExpr(e)
	case *ast.SwitchExpr:
		t = a.checkSwitchExprValue(e)
	case *ast.BlockExpr:
		t = a.checkBlockExpr(e)
	case *ast.CoalesceExpr:
		t = a.checkCoalesceExpr(e)
	case *ast.PropagateExpr:
		t = a.checkPropagateExpr(e)
	case *ast.TupleExpr:
		a.error(e, "a tuple is only valid as the value of ??")
		t = InvalidType{}
	case *ast.CastExpr:
		t = a.info.Types[e]
	case *ast.ConstRef:
		ref := a.info.ConstRefs[e]
		t = ref.Type
		if ref.Enum != nil {
			a.info.EnumValues[e] = *ref.Enum
		}
	case *ast.ConvExpr:
		t = a.checkConvExpr(e)
	case *ast.TypeLabel:
		a.error(e, "a type is only valid as an arm of a match on an any value")
		t = InvalidType{}
	case *ast.InExpr:
		t = a.checkInExpr(e)
	case *ast.StructLiteral:
		t = a.checkStructLiteral(e)
	case *ast.DotIdent:
		t = a.checkDotIdent(e)
	default:
		t = InvalidType{}
	}

	if _, generic := t.(GenericType); generic && expr != a.callee {
		a.errorf(expr, "%s is generic: call it with arguments, or name the types as in %s<...>(...)", ast.ExprText(expr), ast.ExprText(expr))
		t = InvalidType{}
	}

	if t == nil {
		t = InvalidType{}
	}

	a.info.Types[expr] = t
	a.recordFold(expr)
	if ft, ok := t.(*FuncType); ok && ft.Inline && ft.Decl != nil && ft.Decl.HasConstParams() && expr != a.callee {
		switch expr.(type) {
		case *ast.IdentLiteral, *ast.MemberExpr:
			a.errorf(expr, "%s takes const parameters, so it only exists where it is called and cannot be used as a value", ft.label())
		}
	}
	return t
}

func (a *Analyser) checkFuncLiteral(expr *ast.FuncLiteral) Type {
	params := make([]Type, len(expr.Params))
	for i, p := range expr.Params {
		if p.Any {
			a.errorf(expr, "a function literal cannot take ...%s", p.Name).
				WithHelp("an untyped variadic is only for functions and methods")
			params[i] = InvalidType{}
			continue
		}
		params[i] = a.resolveTypeRef(expr, a.scope, p.Type)
	}
	returns := make([]Type, len(expr.ReturnTypes))
	for i, r := range expr.ReturnTypes {
		returns[i] = a.resolveTypeRef(expr, a.scope, r)
	}

	line, col := expr.Position()
	a.enterScope()
	a.scope.lambda = true
	for i, p := range expr.Params {
		paramLine, paramCol := identPos(p, line, col)
		sym := &Symbol{Name: p.Name, Kind: PARAM, Type: params[i], Line: paramLine, Col: paramCol, File: a.currentFile}
		a.scope.Define(sym)
		a.info.VarSymbols[expr] = append(a.info.VarSymbols[expr], sym)
	}

	if len(returns) == 0 {
		if ret, ok := singleReturn(expr.Block); ok {
			returns = a.checkExprList(ret.Values)
		}
	}

	prevReturns, prevFallible, prevFrames := a.currentReturns, a.currentFallible, a.yieldFrames
	prevInline := a.currentInline
	a.currentReturns, a.currentFallible, a.yieldFrames, a.currentInline = returns, expr.Fallible, nil, nil

	a.checkBlock(expr.Block)

	a.currentReturns, a.currentFallible, a.yieldFrames, a.currentInline = prevReturns, prevFallible, prevFrames, prevInline
	a.exitScope()

	if len(returns) > 0 && !a.blockTerminates(expr.Block) {
		a.errorAtEnd(expr.Block, "missing return at end of lambda")
	}

	return &FuncType{Params: params, Returns: returns, Fallible: expr.Fallible}
}

func singleReturn(block *ast.BlockStmt) (*ast.ReturnStmt, bool) {
	if len(block.Statements) != 1 {
		return nil, false
	}
	ret, ok := block.Statements[0].(*ast.ReturnStmt)
	if !ok || len(ret.Values) == 0 {
		return nil, false
	}
	return ret, true
}

func (a *Analyser) checkBinaryExpr(expr *ast.BinaryExpr) Type {
	expr.Lowered = nil
	left := a.checkExpr(expr.Left)
	if held, isInterface := left.(*InterfaceType); isInterface && expr.TypeTest {
		return a.checkInterfaceTypeCase(expr, held)
	}
	_, boxed := left.(BoxedType)
	_, invalid := left.(InvalidType)
	if boxed || (invalid && expr.TypeTest) {
		return a.checkTypeCase(expr)
	}
	if expr.TypeTest {
		a.errorf(expr, "a match on types needs an any value, such as an element of an untyped variadic").
			WithHelp("this one is %s", left.String())
		return InvalidType{}
	}
	if _, isSum := sumOf(left); isSum {
		if t, handled := a.checkSumTest(expr, left); handled {
			return t
		}
	}
	right := a.checkExpr(expr.Right)

	if expr.Operator == "==" || expr.Operator == "!=" {
		for _, side := range []struct {
			node ast.Expression
			tp   Type
		}{{expr.Left, left}, {expr.Right, right}} {
			if ft, fallible := side.tp.(FallibleType); fallible {
				bind := "let value, e = call();"
				if len(ft.Values) == 0 {
					bind = "let e = call();"
				}
				a.errorf(side.node, "a call that can fail cannot be compared directly (%s)", ft.String()).
					WithHelp("bind it first: %s and compare e, or handle the failure with !, ?? or !!", bind)
				return PrimitiveType{Name: "bool"}
			}
		}
	}

	if t, handled := a.lowerOperator(expr, left, right); handled {
		return t
	}
	if t, handled := a.lowerArithmetic(expr, left, right); handled {
		return t
	}

	if expr.Operator == "==" || expr.Operator == "!=" {
		if t, handled := a.checkErrorComparison(expr, left, right); handled {
			return t
		}
		if t, handled := a.checkOptionalComparison(expr, left, right); handled {
			return t
		}
		if a.checkNeverNull(expr, left, right) {
			return PrimitiveType{Name: "bool"}
		}
	}

	if t, handled := a.pointerArithmetic(expr, left, right); handled {
		return t
	}

	switch expr.Operator {
	case "+", "-", "*", "/", "%", "==", "!=", ">", ">=", "<", "<=", "&", "|", "^", "+%", "-%", "*%", "+|", "-|", "*|":
		a.checkBinaryConst(expr.Operator, expr.Left, expr.Right, left, right)
		left, right = a.unifySlots(&expr.Left, &expr.Right, left, right)
		if expr.Operator == "/" || expr.Operator == "%" {
			a.checkDivisor(expr.Right, right)
		}
	case "<<", ">>":
		if neg, mag, ok := intLiteralValue(expr.Right); ok && neg && mag != 0 {
			a.error(expr.Right, "negative shift count")
		}
		if bits, _, ok := integerRange(underlyingOf(left)); ok && !isUntyped(left) {
			a.quiet = true
			count, isConst := a.evalConst(expr.Right)
			a.quiet = false
			if isConst && count.Kind == ConstInt && count.Int.Sign() >= 0 && count.Int.Cmp(big.NewInt(int64(bits))) >= 0 {
				a.errorf(expr.Right, "the shift count %s is not smaller than the %d bits of %s", count.Int, bits, left).
					WithHelp("shifting by the whole width or more has no result: use 0 to say it is cleared")
			}
		}
		a.fixUntyped(expr.Right, PrimitiveType{Name: "int"})
		if isUntyped(right) {
			right = PrimitiveType{Name: "int"}
		}
	}

	switch expr.Operator {
	case "+%", "-%", "*%", "+|", "-|", "*|":
		return a.checkOverflowArithmetic(expr, expr.Operator, left, right)
	case "+", "-", "*", "/", "%":
		return a.checkArithmetic(expr, expr.Operator, left, right)
	case "==", "!=", ">", ">=", "<", "<=":
		result := a.checkComparison(expr, expr.Operator, left, right)
		a.fixMixedUntyped(expr, left, right)
		return result
	case "&", "|", "^", "<<", ">>":
		return a.checkBitwise(expr, expr.Operator, left, right)
	case "&&", "||":
		return a.checkLogical(expr, expr.Operator, left, right)
	default:
		a.errorf(expr, "unknown operator %s", expr.Operator)
		return InvalidType{}
	}
}

func (a *Analyser) fixMixedUntyped(expr *ast.BinaryExpr, left, right Type) {
	_, leftFloat := left.(UntypedFloatType)
	_, rightFloat := right.(UntypedFloatType)
	if !isUntyped(left) || !isUntyped(right) || (!leftFloat && !rightFloat) {
		return
	}
	target := PrimitiveType{Name: "float"}
	a.fixUntyped(expr.Left, target)
	a.fixUntyped(expr.Right, target)
}

func (a *Analyser) checkUnaryExpr(expr *ast.UnaryExpr) Type {
	expr.Lowered = nil
	value := a.checkExpr(expr.Value)

	if _, ok := value.(InvalidType); ok {
		return InvalidType{}
	}
	if t, handled := a.lowerUnary(expr, value); handled {
		return t
	}

	switch expr.Operator {
	case "-":
		if !isNumeric(value) {
			a.errorf(expr, "invalid operator %s for %s", expr.Operator, value)
			return InvalidType{}
		}
		if _, _, ok := integerRange(underlyingOf(value)); ok && !isUntyped(value) {
			if _, signed, _ := integerRange(underlyingOf(value)); !signed {
				a.errorf(expr, "an unsigned %s has no negative", value).
					WithHelp("0 -%% x wraps around to the same bits, and -int(x) is the negative number")
				return InvalidType{}
			}
		}
		return value
	case "~":
		if !isInteger(value) {
			a.errorf(expr, "invalid operator %s for %s", expr.Operator, value)
			return InvalidType{}
		}
		return value
	case "!":
		boolType := PrimitiveType{Name: "bool"}

		if value.Equals(boolType) {
			return boolType
		}

		if _, ok := value.(FallibleType); ok {
			a.error(expr, "a call that can fail is propagated with a postfix !, as in f()!")
			return InvalidType{}
		}

		a.errorf(expr, "expected bool for !, got %s", value.String())
		return InvalidType{}
	case "&":
		if isPendingAnon(value) {
			return AnonType{}
		}
		if _, held := value.(BoxedType); held {
			a.error(expr, "an any cannot have its address taken: no type can name a pointer to it").
				WithHelp("pass the any on, or tell what it holds with match type and take the address of that")
			return InvalidType{}
		}
		if isLiteralTemporary(expr.Value) {
			return PointerType{Element: value}
		}
		if !isAddressable(expr.Value) {
			if isSliceView(value) {
				a.error(expr, "cannot take the address of a temporary slice").
					WithHelp("a slice already points at its memory: `&s[a..b][0]` is its first element, `for x in &s[a..b]` walks the elements by pointer, or keep the slice in a variable first")
			} else {
				a.error(expr, "cannot take the address of a temporary value").
					WithHelp("store the value in a variable first and take the address of that")
			}
			return InvalidType{}
		}
		if name, isConst := a.constantRoot(expr.Value); isConst {
			a.errorf(expr, "cannot take the address of the constant %s", name).
				WithHelp("a constant is read-only data: copy it into a variable first")
			return InvalidType{}
		}
		return PointerType{Element: value}
	default:
		a.errorf(expr, "invalid unary operator: %s", expr.Operator)
		return InvalidType{}
	}
}

func (a *Analyser) checkDerefExpr(expr *ast.DerefExpr) Type {
	value := a.viewAsBase(expr.Value, a.checkExpr(expr.Value))

	if _, ok := value.(InvalidType); ok {
		return InvalidType{}
	}

	ptr, ok := value.(PointerType)
	if !ok {
		a.errorf(expr, "expected a pointer before @, got %s", value.String())
		return InvalidType{}
	}
	if a.rejectOptionalUse(expr, value, "@") {
		return InvalidType{}
	}
	if isVoidPointer(ptr) {
		a.error(expr, "cannot dereference *void: convert it to a typed pointer first")
		return InvalidType{}
	}
	return ptr.Element
}

func (a *Analyser) checkCallExprValue(expr *ast.CallExpr) Type {
	returns := a.checkCallExpr(expr)

	switch len(returns) {
	case 0:
		a.error(expr, "function with no returns can't be used as value")
		return InvalidType{}
	case 1:
		return returns[0]
	default:
		a.errorf(expr, "function returns %d values, expected 1 in this context", len(returns))
		return InvalidType{}
	}
}

func (a *Analyser) checkCallExpr(expr *ast.CallExpr) []Type {
	if expr.Generic != nil && expr.Plain != nil {
		expr.Name, expr.Generic = expr.Generic, nil
		expr.Args, expr.Plain = expr.Plain, nil
	}
	a.unwrapSpreads(expr.Args)
	expected := a.resultHint
	a.resultHint = nil
	if a.isErrorConstructor(expr) {
		returns := []Type{a.checkErrorConstructor(expr)}
		a.info.CallReturns[expr] = returns
		return returns
	}

	if a.isErrorTypeCall(expr) {
		a.error(expr, "Error is a type, not a function: error(...) makes one").
			WithHelp("write error(Kind.NotFound, \"no file\"), or (Error)(p) to convert a pointer")
		a.evalArgTypes(expr)
		a.info.CallReturns[expr] = []Type{InvalidType{}}
		return a.info.CallReturns[expr]
	}

	if a.isBuiltinCall(expr, "sizeof") {
		returns := []Type{a.checkSizeof(expr)}
		a.info.CallReturns[expr] = returns
		return returns
	}

	if a.isBuiltinCall(expr, "memberCount") {
		returns := []Type{a.checkMemberCount(expr)}
		a.info.CallReturns[expr] = returns
		return returns
	}

	if a.isBuiltinCall(expr, "typeName") {
		returns := []Type{a.checkTypeName(expr)}
		a.info.CallReturns[expr] = returns
		return returns
	}

	if a.isBuiltinCall(expr, "alignof") {
		returns := []Type{a.checkAlignof(expr)}
		a.info.CallReturns[expr] = returns
		return returns
	}

	if a.isBuiltinCall(expr, "offsetof") {
		returns := []Type{a.checkOffsetof(expr)}
		a.info.CallReturns[expr] = returns
		return returns
	}

	if a.isBuiltinCall(expr, "staticAssert") {
		a.checkStaticAssert(expr)
		a.info.CallReturns[expr] = nil
		return nil
	}

	for _, name := range []string{"truncate", "saturate"} {
		if a.isBuiltinCall(expr, name) {
			returns := []Type{a.checkWidthBuiltin(expr, name)}
			a.info.CallReturns[expr] = returns
			return returns
		}
	}

	if target, ok := a.typeCallee(expr, true); ok {
		if sum, isSum := target.(*StructType); isSum && sum.Sum != nil {
			t, _ := a.sumConversion(expr, sum)
			returns := []Type{t}
			a.info.CallReturns[expr] = returns
			return returns
		}
	}

	if target, ok := a.conversionTarget(expr); ok {
		returns := []Type{a.checkConversion(expr, target)}
		a.info.CallReturns[expr] = returns
		return returns
	}

	a.callHint = expected
	returns := a.checkCallTypes(expr)
	a.callHint = nil
	a.info.CallReturns[expr] = machineReturns(returns)
	return returns
}

func machineReturns(returns []Type) []Type {
	if len(returns) == 1 {
		if ft, ok := returns[0].(FallibleType); ok {
			return append(append([]Type{}, ft.Values...), ErrorType{})
		}
	}
	return returns
}

func callResults(ft *FuncType) []Type {
	if ft.Fallible {
		return []Type{FallibleType{Values: ft.Returns}}
	}
	return ft.Returns
}

func (a *Analyser) checkCallTypes(expr *ast.CallExpr) []Type {
	expected := a.callHint
	a.callHint = nil
	if member, ok := expr.Name.(*ast.MemberExpr); ok {
		objType := a.checkExpr(member.Object)
		if _, ok := objType.(InvalidType); ok {
			a.evalArgTypes(expr)
			return []Type{InvalidType{}}
		}
		a.keepChecked(member.Object, objType)
		defer delete(a.reuse, member.Object)
		if mod, isModule := objType.(*ModuleType); isModule && len(expr.Args) > 0 {
			if _, exported := mod.Exports[member.Field]; !exported {
				if extensions := mod.extensions(member.Field); len(extensions) > 1 {
					if returns, handled := a.extensionOf(expr, member, mod, extensions, expected); handled {
						return returns
					}
				}
			}
		}
		if it, isInterface := objType.(*InterfaceType); isInterface {
			methods := MethodsOf(it)
			if _, found := methods[member.Field]; !found {
				if returns, handled := a.extension(expr, member, objType, nil, expected); handled {
					return returns
				}
				names := make([]string, 0, len(methods))
				for name := range methods {
					names = append(names, name)
				}
				sort.Strings(names)
				d := a.errorf(member, "interface %s has no method %s", it.Name, member.Field)
				a.suggest(d, member.Field, names)
				a.importHint(d, member.Field, objType)
				a.evalArgTypes(expr)
				return []Type{InvalidType{}}
			}
		}
		if methods := MethodsOf(objType); methods != nil {
			if ft, ok := methods[member.Field]; ok && ft.GenericMethod != nil {
				return a.callGenericMethod(expr, member, objType, ft, nil)
			}
			if ft, ok := methods[member.Field]; ok {
				_, pointerRecv := ft.Receiver.(PointerType)
				_, objectPtr := objType.(PointerType)
				if pointerRecv && !objectPtr && !isAddressable(member.Object) && !isSliceView(objType) {
					a.errorf(expr, "method %s needs a pointer receiver, but the value is a temporary", member.Field)
				}
				owner, _, ownerExported := methodOwner(objType)
				viaBound := ft.Module != a.module && (a.waiveAccess || a.boundGuarantees(objType, member.Field) || isGeneratedName(ft))
				if ft.Module != a.module && !viaBound && !(ft.Exported && ownerExported) {
					a.errorf(expr, "method %s of %s is not public", member.Field, owner)
				} else if ft.Private && ft.DeclFile != "" && a.currentFile != "" && filepath.Clean(ft.DeclFile) != filepath.Clean(a.currentFile) {
					file := filepath.Base(ft.DeclFile)
					a.errorf(expr, "method %s of %s is private to %s", member.Field, owner, file).WithHelp("only %s can call it: mark it internal to share it with the project, or public to share it with everyone", file)
				} else if ft.Module != a.module && !viaBound && ft.InternalDir != "" && !insideDir(a.currentFile, ft.InternalDir) {
					a.errorf(expr, "method %s of %s is internal to the project %q", member.Field, owner, filepath.Base(ft.InternalDir))
				}
				symbolModule := ft.Module
				if ft.Template != nil && !ft.Inline {
					owner = ft.Template.Owner
					ft = a.instanceOfMethod(expr, ft)
					symbolModule = a.home
				} else if ft.Inline {
					if st, ok := instanceStruct(objType); ok {
						owner = st.Instance.Decl.Name
					}
				}
				a.info.MethodCalls[expr] = &MethodCall{
					Iface:           ft.Iface,
					Slot:            ft.Slot,
					Owner:           owner,
					Module:          symbolModule,
					Func:            ft,
					PointerReceiver: pointerRecv,
					ObjectIsPointer: objectPtr,
					Receiver:        a.receiverArgument(member.Object, objType, pointerRecv, objectPtr),
				}
				a.checkCallArgs(expr, ft)
				a.expandInline(expr, ft)
				return callResults(ft)
			}
		}
		if returns, handled := a.extension(expr, member, objType, nil, expected); handled {
			return returns
		}
	}

	if generic, ok := expr.Name.(*ast.GenericExpr); ok {
		if member, isMember := generic.Base.(*ast.MemberExpr); isMember {
			objType := a.checkExpr(member.Object)
			if methods := MethodsOf(objType); methods != nil {
				if ft, found := methods[member.Field]; found && ft.GenericMethod != nil {
					return a.callGenericMethod(expr, member, objType, ft, generic.Args)
				}
			}
			if returns, handled := a.extension(expr, member, objType, generic.Args, expected); handled {
				return returns
			}
		}
		a.callee = generic.Base
		baseType := a.checkExpr(generic.Base)
		a.callHint = expected
		return a.callGeneric(expr, baseType, generic.Args)
	}

	a.callee = expr.Name
	nameType := a.checkExpr(expr.Name)
	if a.rejectOptionalUse(expr, nameType, "a call") {
		a.evalArgTypes(expr)
		return []Type{InvalidType{}}
	}
	if nt, isNamed := nameType.(NamedType); isNamed {
		if _, isFunc := nt.Underlying.(*FuncType); isFunc {
			nameType = nt.Underlying
		}
	}

	switch ct := nameType.(type) {
	case GenericType:
		a.callHint = expected
		return a.callGeneric(expr, ct, nil)
	case *FuncType:
		a.checkCallArgs(expr, ct)
		a.expandInline(expr, ct)
		return callResults(ct)
	case InvalidType:
		a.evalArgTypes(expr)
		return []Type{InvalidType{}}
	default:
		a.errorf(expr, "%s is not a function", nameType.String())
		a.evalArgTypes(expr)
		return nil
	}
}

func (a *Analyser) receiverArgument(object ast.Expression, objType Type, pointerRecv, objectPtr bool) ast.Expression {
	var node ast.Expression
	var tp Type

	switch {
	case pointerRecv && !objectPtr:
		node = &ast.UnaryExpr{Operator: "&", Value: object}
		tp = PointerType{Element: objType}
	case !pointerRecv && objectPtr:
		node = &ast.DerefExpr{Value: object}
		tp = objType.(PointerType).Element
	default:
		return object
	}

	line, col := object.Position()
	endLine, endCol := object.EndPosition()
	node.SetPos(line, col)
	node.SetEndPos(endLine, endCol)
	a.info.Types[node] = tp
	return node
}

func (a *Analyser) checkCallArgs(expr *ast.CallExpr, ft *FuncType) {
	a.supplyHere(expr, ft)
	a.expandFormat(expr, ft)
	a.checkCallArgsWith(expr, ft, a.evalArgTypesFor(expr, ft))
}

func (a *Analyser) checkCallArgsWith(expr *ast.CallExpr, ft *FuncType, argTypes []Type) {
	if ft.Decl != nil && ft.Decl.Receiver == nil && ft.Decl.TagNamed("test") != nil && !strings.HasPrefix(a.module, ".wisp-test-main") {
		a.errorf(expr, "%s is a test: only `wisp test` runs it, so it cannot be called", ft.label()).
			WithHelp("move what it does into a function, and call that from the test")
	}

	if expr.Spread && (!ft.Variadic || ft.CVariadic) {
		a.errorf(expr, "... passes a slice on to a variadic parameter, and %s has none", ft.label())
		return
	}

	if hasSpread(a, expr.Args) {
		switch {
		case ft.CVariadic:
			a.error(expr, "a call cannot be spread into the arguments of a C variadic")
			return
		case ft.Inline || (ft.Decl != nil && ft.Decl.Inline):
			a.flattenSpreads(expr)
		}
		if ft.Variadic && hasSpread(a, expr.Args) {
			for i, arg := range expr.Args {
				if i < len(ft.Params)-1 && a.spreadArgs[arg] {
					a.error(arg, "a spread has to come after the fixed arguments of a variadic function")
					return
				}
			}
		}
	}

	if a.isBuiltinFunc(ft, "len") {
		if len(argTypes) != 1 {
			a.errorf(expr, "len expects 1 argument, got %d", len(argTypes))
			return
		}
		if len(expr.Args) == 1 {
			argTypes[0] = a.viewAsBase(expr.Args[0], argTypes[0])
		}
		switch t := argTypes[0].(type) {
		case ArrayType, SpanType, InvalidType:
		case PrimitiveType:
			if t.Name != "string" {
				a.errorf(expr, "len expects array, span or string, got %s", argTypes[0])
			}
		default:
			a.errorf(expr, "len expects array, span or string, got %s", argTypes[0])
		}
		return
	}

	if ft.CVariadic {
		a.checkCVariadicArgs(expr, ft, argTypes)
		return
	}

	if ft.Variadic {
		fixedCount := len(ft.Params) - 1
		if len(argTypes) < fixedCount {
			a.errorf(expr, "function %s expects at least %d arguments, got %d", ft.label(), fixedCount, len(argTypes)).WithHelp("%s", signatureHelp(ft))
			return
		}
		for i := range fixedCount {
			if _, ok := argTypes[i].(InvalidType); ok {
				continue
			}
			if !a.coerceAt(expr.Args, len(argTypes), i, argTypes[i], ft.Params[i]) {
				a.argumentMismatch(expr, i, ft, argTypes[i])
				continue
			}
			a.checkConstFits(a.valueAt(expr.Args, len(argTypes), i), ft.Params[i])
		}

		variadicType := ft.Params[len(ft.Params)-1]
		if _, boxed := variadicType.(BoxedType); boxed {
			a.checkBoxedArgs(expr, argTypes, fixedCount)
			return
		}
		end := len(argTypes)
		if expr.Spread {
			end--
			if array, isArray := argTypes[end].(ArrayType); isArray && end >= fixedCount && array.Element.Equals(variadicType) {
				span := SpanType{Element: variadicType}
				if a.coerceAt(expr.Args, len(argTypes), end, argTypes[end], span) {
					argTypes[end] = span
				}
			}
			span, isSpan := argTypes[end].(SpanType)
			switch {
			case end < fixedCount:
				a.error(expr, "... passes a slice on to the variadic of the function, and has to come after its other arguments")
				return
			case !isSpan:
				a.errorf(expr, "... passes a slice on, got %s", argTypes[end].String()).WithHelp("%s", signatureHelp(ft))
				return
			case !span.Element.Equals(variadicType):
				a.errorf(expr, "... passes a slice of %s on, and %s takes %s", span.Element.String(), ft.label(), variadicType.String()).WithHelp("%s", signatureHelp(ft))
				return
			}
		}
		for i := fixedCount; i < end; i++ {
			if _, ok := argTypes[i].(InvalidType); ok {
				continue
			}
			if _, isAny := variadicType.(AnyType); !isAny && !a.coerceAt(expr.Args, len(argTypes), i, argTypes[i], variadicType) {
				a.errorf(expr, "argument %d from %s: expected %s (variadic), got %s", i+1, ft.label(), variadicType.String(), argTypes[i].String()).WithHelp("%s", signatureHelp(ft))
				continue
			}
			a.checkConstFits(a.valueAt(expr.Args, len(argTypes), i), variadicType)
		}
		return
	}

	if len(argTypes) != len(ft.Params) {
		a.errorf(expr, "function %s expects %d arguments, got %d", ft.label(), len(ft.Params), len(argTypes)).WithHelp("%s", signatureHelp(ft))
		return
	}

	for i, at := range argTypes {
		if _, ok := at.(InvalidType); ok {
			continue
		}
		if !a.coerceAt(expr.Args, len(argTypes), i, at, ft.Params[i]) {
			a.argumentMismatch(expr, i, ft, at)
			continue
		}
		a.checkConstFits(a.valueAt(expr.Args, len(argTypes), i), ft.Params[i])
	}
}

func (a *Analyser) checkExprList(exprs []ast.Expression) []Type {
	var types []Type
	voidCallOK := a.voidCallOK
	a.voidCallOK = false
	hint := a.hint
	a.hint = nil
	if len(hint) != len(exprs) {
		hint = nil
	}

	for index, e := range exprs {
		if pe, ok := e.(*ast.PropagateExpr); ok {
			if hint != nil {
				a.resultHint = hint[index]
			}
			values := a.checkPropagate(pe)
			a.resultHint = nil
			a.recordValues(pe, values)
			types = append(types, values...)
			continue
		}

		if ce, ok := e.(*ast.CoalesceExpr); ok {
			if hint != nil {
				a.resultHint = hint[index]
			}
			values := a.checkCoalesce(ce)
			a.resultHint = nil
			a.recordValues(ce, values)
			types = append(types, values...)
			continue
		}

		if be, ok := e.(*ast.BlockExpr); ok {
			if hint != nil {
				a.blockHint = hint[index]
			}
			values := a.checkBlockValues(be)
			a.blockHint = nil
			a.recordValues(be, values)
			types = append(types, values...)
			continue
		}

		if se, ok := e.(*ast.SwitchExpr); ok {
			var expected []Type
			if hint != nil {
				expected = hint[index : index+1]
				a.hintedSwitch = true
			}
			values := a.checkSwitchExpr(se, expected)
			if len(values) == 0 {
				a.error(se, "this match gives no value").
					WithHelp("at least one arm has to give a value")
				types = append(types, InvalidType{})
				continue
			}
			a.recordValues(se, values)
			types = append(types, values...)
			continue
		}

		if call, ok := e.(*ast.CallExpr); ok {
			if hint != nil && rangeChain(call) {
				a.rangeHint = rangeElement(hint[index])
			}
			if hint != nil {
				a.resultHint = hint[index]
			}
			returns := a.checkCallExpr(call)
			a.resultHint = nil
			a.rangeHint = nil
			if len(returns) == 0 {
				if voidCallOK || a.calleeNoReturn(call) {
					continue
				}
				a.error(e, "function doesn't expect any return")
				types = append(types, InvalidType{})
				continue
			}
			if len(returns) == 1 {
				a.info.Types[call] = returns[0]
			}
			types = append(types, returns...)
		} else {
			types = append(types, a.checkExpr(e))
		}
	}

	return types
}

func (a *Analyser) recordValues(expr ast.Expression, values []Type) {
	if len(values) > 0 {
		a.info.Types[expr] = values[0]
	} else {
		a.info.Types[expr] = VoidType{}
	}
}

func isHintable(e ast.Expression) bool {
	switch e.(type) {
	case *ast.SwitchExpr, *ast.BlockExpr:
		return true
	}
	return false
}

func (a *Analyser) evalArgTypes(expr *ast.CallExpr) []Type {
	return a.evalArgTypesFor(expr, nil)
}

func (a *Analyser) evalArgTypesFor(expr *ast.CallExpr, ft *FuncType) []Type {
	if !hasSpread(a, expr.Args) {
		types := make([]Type, len(expr.Args))
		for i, arg := range expr.Args {
			if isHintable(arg) && ft != nil && i < len(ft.Params) && !(ft.Variadic && i == len(ft.Params)-1) && isEnumType(ft.Params[i]) {
				a.hint = ft.Params[i : i+1]
				types[i] = InvalidType{}
				if values := a.checkExprList([]ast.Expression{arg}); len(values) == 1 {
					types[i] = values[0]
				}
				continue
			}
			types[i] = a.checkExpr(arg)
		}
		return a.rejectFallible(expr.Args, types)
	}

	var types []Type
	for i, arg := range expr.Args {
		if !a.spreadArgs[arg] {
			t := a.checkExpr(arg)
			types = append(types, a.rejectFallible([]ast.Expression{arg}, []Type{t})...)
			continue
		}
		values := a.spreadValues(arg)
		if i == len(expr.Args)-1 && len(values) == 1 {
			if _, isSpan := values[0].(SpanType); isSpan {
				expr.Spread = true
				delete(a.spreadArgs, arg)
				delete(a.info.SpreadTypes, arg)
				expr.Args[i] = arg.(*ast.SpreadExpr).Value
			}
		}
		types = append(types, values...)
	}
	return types
}

func (a *Analyser) checkMemberExpr(expr *ast.MemberExpr) Type {
	if enum, ok := a.enumTypeExpr(expr.Object); ok {
		return a.checkEnumMember(expr, enum)
	}
	if sum, ok := a.sumTypeExpr(expr.Object); ok {
		variant, found := sum.Sum.Find(expr.Field)
		switch {
		case !found:
			a.suggest(a.errorf(expr, "%s has no variant %s", sum.Name, expr.Field), expr.Field, variantNames(sum))
			return InvalidType{}
		case variant.Payload != nil:
			a.errorf(expr, "variant %s has data: write %s.%s{...} with its fields", expr.Field, sum.Name, expr.Field)
			return InvalidType{}
		}
		a.info.Members[expr] = &MemberInfo{Kind: MemberVariant}
		a.info.Variants[expr] = &VariantInfo{Sum: sum, Variant: variant}
		return sum
	}

	objType := a.checkExpr(expr.Object)

	if _, ok := objType.(InvalidType); ok {
		return InvalidType{}
	}

	if mod, ok := objType.(*ModuleType); ok {
		sym, ok := mod.Exports[expr.Field]
		if !ok {
			if extensions := mod.extensions(expr.Field); len(extensions) > 0 {
				if len(extensions) > 1 {
					a.errorf(expr, "%s names %d extensions of this module, for different types: call it as a method, so the type of the value picks one", expr.Field, len(extensions))
					return InvalidType{}
				}
				sym, ok = extensions[0], true
				a.nameExtension(sym)
			}
		}
		if !ok {
			if folder, hidden := mod.Hidden[expr.Field]; hidden {
				a.errorf(expr, "%s is internal to the project %q", expr.Field, folder).WithHelp("only the files of %s can use it: make it public to share it with the projects that depend on it", folder)
				return InvalidType{}
			}
			a.suggest(a.errorf(expr, "module has no public %s", expr.Field), expr.Field, exportNames(mod.Exports))
			return InvalidType{}
		}
		a.info.Members[expr] = &MemberInfo{Kind: MemberModule}
		a.noteUse(expr, sym)
		return sym.Type
	}

	if _, ok := objType.(ErrorType); ok {
		fieldType, ok := errorFields[expr.Field]
		if !ok {
			names := make([]string, 0, len(errorFields))
			for name := range errorFields {
				names = append(names, name)
			}
			sort.Strings(names)
			d := a.errorf(expr, "Error has no field %s", expr.Field)
			a.suggest(d, expr.Field, names)
			if d.Help == "" {
				d.WithHelp("the fields of Error are %s", strings.Join(names, ", "))
			}
			return InvalidType{}
		}
		a.info.Members[expr] = &MemberInfo{Kind: MemberErrorField}
		return fieldType
	}

	byPointer := false
	if ptr, ok := objType.(PointerType); ok {
		if ptr.Nullable {
			a.rejectOptionalUse(expr, objType, "a field access")
			return InvalidType{}
		}
		objType = ptr.Element
		byPointer = true
	}

	if it, isInterface := objType.(*InterfaceType); isInterface {
		a.errorf(expr, "%s is an interface: it has methods and no fields", it.Name).
			WithHelp("call a method, or use a match on types to reach the value behind it")
		return InvalidType{}
	}

	st, ok := objType.(*StructType)
	if !ok {
		a.nonStructMember(expr, objType)
		return InvalidType{}
	}

	fieldType, ok := st.Fields[expr.Field]
	if !ok {
		if st.Optional != nil {
			a.rejectOptionalUse(expr, objType, "a field access")
			return InvalidType{}
		}
		d := a.errorf(expr, "invalid field %s in struct %s", expr.Field, st.Name)
		a.suggest(d, expr.Field, st.Order)
		a.importHint(d, expr.Field, objType)
		return InvalidType{}
	}

	if !a.checkFieldReach(expr, st, expr.Field) {
		return InvalidType{}
	}

	a.info.Members[expr] = &MemberInfo{Kind: MemberField, Struct: st, ByPointer: byPointer}
	return fieldType
}

func (a *Analyser) viewAsBase(expr ast.Expression, t Type) Type {
	base := definedBase(t)
	if _, named := t.(NamedType); named {
		if _, same := base.(NamedType); !same {
			a.info.Types[expr] = base
		}
	}
	return base
}

func (a *Analyser) checkIndexExpr(expr *ast.IndexExpr) Type {
	arrType := a.viewAsBase(expr.Array, a.checkExpr(expr.Array))
	a.lowerFromEnd(expr.Array, arrType, &expr.Index)
	idxType := a.checkExpr(expr.Index)

	if _, ok := arrType.(InvalidType); ok {
		return InvalidType{}
	}
	if t, handled := a.lowerIndex(expr, arrType); handled {
		return t
	}

	switch t := arrType.(type) {
	case ArrayType:
		a.requireNumeric(expr, idxType, "array index")
		a.checkConstIndex(expr.Index, t.Size)
		return t.Element
	case SpanType:
		a.requireNumeric(expr, idxType, "span index")
		a.checkConstIndex(expr.Index, -1)
		return t.Element
	case PointerType:
		if a.rejectOptionalUse(expr, t, "an index") {
			return InvalidType{}
		}
		if isVoidPointer(t) {
			a.error(expr, "cannot index *void: convert it to a typed pointer first")
			return InvalidType{}
		}
		if _, invalid := idxType.(InvalidType); !invalid && !isInteger(idxType) {
			a.errorf(expr, "pointer index must be an integer, got %s", idxType.String())
		}
		return t.Element
	case PrimitiveType:
		if t.Name != "string" {
			a.errorf(expr, "%s can't be indexed", arrType.String())
			return InvalidType{}
		}
		a.requireNumeric(expr, idxType, "string index")
		a.checkConstIndex(expr.Index, -1)
		return PrimitiveType{Name: "uint8"}
	default:
		a.errorf(expr, "%s can't be indexed", arrType.String())
		return InvalidType{}
	}
}

func (a *Analyser) checkSliceExpr(expr *ast.SliceExpr) Type {
	original := a.checkExpr(expr.Array)
	arrType := a.viewAsBase(expr.Array, original)
	a.lowerFromEnd(expr.Array, arrType, &expr.Start)
	a.lowerFromEnd(expr.Array, arrType, &expr.End)
	if _, invalid := arrType.(InvalidType); !invalid {
		if t, handled := a.lowerSlice(expr, arrType); handled {
			return t
		}
	}
	if expr.Start != nil {
		a.requireNumeric(expr.Start, a.checkExpr(expr.Start), "slice start")
	}
	if expr.End != nil {
		a.requireNumeric(expr.End, a.checkExpr(expr.End), "slice end")
	}

	switch t := arrType.(type) {
	case ArrayType:
		if name, isConst := a.constantRoot(expr.Array); isConst {
			a.errorf(expr, "cannot slice the constant %s", name).
				WithHelp("a constant is read-only data: copy it into a variable first, or index it")
			return InvalidType{}
		}
		a.checkConstSlice(expr, t.Size)
		return SpanType{Element: t.Element}
	case SpanType:
		a.checkConstSlice(expr, -1)
		if _, named := original.(NamedType); named {
			return original
		}
		return t
	case PointerType:
		if a.rejectOptionalUse(expr, t, "a slice") {
			return InvalidType{}
		}
		if isVoidPointer(t) {
			a.error(expr, "cannot slice *void: convert it to a typed pointer first")
			return InvalidType{}
		}
		if expr.End == nil {
			a.error(expr, "slicing a pointer needs an end, as in p[..n]")
			return InvalidType{}
		}
		a.checkConstSlice(expr, -1)
		return SpanType{Element: t.Element}
	case PrimitiveType:
		if t.Name == "string" {
			if _, named := original.(NamedType); named {
				return original
			}
			return t
		}
	case InvalidType:
		return InvalidType{}
	}

	a.errorf(expr, "%s can't be sliced", arrType)
	return InvalidType{}
}

func (a *Analyser) checkTernaryExpr(expr *ast.TernaryExpr) Type {
	if expr.Capture != "" {
		a.lowerTernaryCapture(expr)
	}
	condType := a.checkExpr(expr.Condition)
	a.requireBool(expr.Condition, condType, "if condition")

	thenType := a.checkExpr(expr.Then)
	elseType := a.checkExpr(expr.Else)

	if _, ok := thenType.(InvalidType); ok {
		return elseType
	}
	if _, ok := elseType.(InvalidType); ok {
		return thenType
	}

	_, thenNull := thenType.(NullType)
	_, elseNull := elseType.(NullType)
	switch {
	case isPendingAnon(thenType) && (isPendingAnon(elseType) || elseNull),
		isPendingAnon(elseType) && thenNull:
		return AnonType{}
	case isPendingAnon(thenType) && buildsAnon(elseType):
		if t, ok := a.resolveAnon(&expr.Then, elseType); ok {
			thenType = t
		}
	case isPendingAnon(elseType) && buildsAnon(thenType):
		if t, ok := a.resolveAnon(&expr.Else, thenType); ok {
			elseType = t
		}
	}

	thenType, elseType = a.unifySlots(&expr.Then, &expr.Else, thenType, elseType)
	if !thenType.Equals(elseType) {
		a.errorf(expr, "the two sides of the if give incompatible types (%s & %s)", thenType.String(), elseType.String())
		return InvalidType{}
	}

	return thenType
}

func (a *Analyser) checkPropagateExpr(expr *ast.PropagateExpr) Type {
	values := a.checkPropagate(expr)
	switch len(values) {
	case 1:
		return values[0]
	case 0:
		a.error(expr, "this call has no value to use")
	default:
		a.errorf(expr, "call yields %d values, expected 1 in this context", len(values))
	}
	return InvalidType{}
}

func callName(call *ast.CallExpr) string {
	switch n := call.Name.(type) {
	case *ast.IdentLiteral:
		return n.Value
	case *ast.MemberExpr:
		return n.Field
	}
	return "this call"
}

func (a *Analyser) checkPropagate(expr *ast.PropagateExpr) []Type {
	var operand Type
	if call, isCall := expr.Value.(*ast.CallExpr); isCall {
		returns := a.checkCallExpr(call)
		switch len(returns) {
		case 0:
			op := "!"
			if expr.Assert {
				op = "!!"
			}
			a.errorf(expr, "%s gives no value and cannot fail, so %s has nothing to check", callName(call), op).
				WithHelp("call it as a statement: %s(...);", callName(call))
			return []Type{InvalidType{}}
		case 1:
			a.info.Types[call] = returns[0]
			operand = returns[0]
		default:
			a.errorf(call, "function returns %d values, expected 1 in this context", len(returns))
			return []Type{InvalidType{}}
		}
	} else {
		operand = a.checkExpr(expr.Value)
	}
	if _, bad := operand.(InvalidType); bad {
		return []Type{InvalidType{}}
	}

	if element, optional := optionalElement(operand); optional {
		if expr.Null {
			if conv, isConv := expr.Value.(*ast.ConvExpr); isConv {
				if site, known := a.info.CastSites[conv]; known {
					a.info.AssertMessages[expr] = site.Message()
				}
			}
			return []Type{element}
		}
		if expr.Assert {
			a.errorRange(operatorAt(expr, 2), "!! stops on an error, and %s has none: use ? to stop when it is null", operand.String())
		} else {
			a.errorRange(operatorAt(expr, 1), "! passes an error up, and %s has none: use ? to stop when it is null, or ?? to give a value", operand.String())
		}
		return []Type{InvalidType{}}
	}

	if expr.Null {
		if _, fallible := operand.(FallibleType); fallible {
			a.errorRange(operatorAt(expr, 2), "? is for an optional, and this call can fail: handle the error first with ! or !!")
		} else {
			a.errorRange(operatorAt(expr, 2), "? expects an optional (?T), got %s", operand.String())
		}
		return []Type{InvalidType{}}
	}

	ft, ok := operand.(FallibleType)
	if !ok {
		if expr.Assert {
			a.errorf(expr, "!! expects a call that can fail, got %s", operand.String())
		} else {
			a.errorf(expr, "! expects a call that can fail, got %s", operand.String())
		}
		return []Type{InvalidType{}}
	}

	if _, isCall := expr.Value.(*ast.CallExpr); !isCall {
		a.errorf(expr, "%s must be applied directly to a call that can fail: this expression is not a call, so bind it with let v, e = ... or handle it with ??", map[bool]string{true: "!!", false: "!"}[expr.Assert])
		return []Type{InvalidType{}}
	}

	if !expr.Assert && a.currentInline != nil {
		a.info.InlinePropagates[expr] = a.currentInline
	}

	if !expr.Assert && !a.currentFallible {
		a.error(expr, "cannot propagate outside a fallible function: mark it with !, or handle the error with ?? or let v, e = ...")
		return []Type{InvalidType{}}
	}

	return ft.Values
}

func (a *Analyser) defineErrorBind(expr *ast.CoalesceExpr) {
	if expr.ErrorBind == "" {
		return
	}
	line, col := expr.Position()
	if expr.ErrorBindAt.Line != 0 {
		line, col = expr.ErrorBindAt.Line, expr.ErrorBindAt.Col
	}
	sym := &Symbol{Name: expr.ErrorBind, Kind: VAR, Type: ErrorType{}, Line: line, Col: col, File: a.currentFile}
	a.scope.Define(sym)
	a.info.VarSymbols[expr] = []*Symbol{sym}
	a.info.VarTypes[expr] = []Type{ErrorType{}}
}

func (a *Analyser) checkCoalesceExpr(expr *ast.CoalesceExpr) Type {
	values := a.checkCoalesce(expr)
	switch len(values) {
	case 1:
		return values[0]
	case 0:
		a.error(expr, "this call has no value to use")
	default:
		a.errorf(expr, "call yields %d values, expected 1 in this context", len(values))
	}
	return InvalidType{}
}

func (a *Analyser) checkCoalesce(expr *ast.CoalesceExpr) []Type {
	invalid := []Type{InvalidType{}}

	left := a.checkExpr(expr.Left)
	if _, bad := left.(InvalidType); bad {
		return invalid
	}

	if element, optional := optionalElement(left); optional {
		return a.checkOptionalCoalesce(expr, element)
	}

	ft, ok := left.(FallibleType)
	if !ok {
		a.errorf(expr, "?? can only be used on a call that can fail or on an optional (?T), got %s", left)
		return invalid
	}

	if len(ft.Values) == 0 && implicitHandler(expr) {
		a.error(expr, "?? on a call without a value needs a handler block")
		return invalid
	}

	if !a.checkHandlerBlock(expr, ft.Values) {
		return invalid
	}
	return ft.Values
}

func implicitHandler(expr *ast.CoalesceExpr) bool {
	block, ok := expr.Block.(*ast.BlockStmt)
	if !ok || len(block.Statements) != 1 {
		return false
	}
	yield, ok := block.Statements[0].(*ast.YieldStmt)
	return ok && yield.Implicit
}

func (a *Analyser) checkHandlerBlock(expr *ast.CoalesceExpr, values []Type) bool {
	valueless := len(values) == 0
	b, ok := expr.Block.(*ast.BlockStmt)
	if !ok {
		a.errorf(expr, "expected valid block for ??")
		return false
	}
	a.enterScope()
	a.defineErrorBind(expr)
	a.yieldFrames = append(a.yieldFrames, yieldFrame{values: values, bound: expr.ErrorBind != ""})
	a.checkBlock(b)
	a.yieldFrames = a.yieldFrames[:len(a.yieldFrames)-1]
	a.exitScope()

	if !valueless && !a.blockDiverges(b) {
		d := a.errorAtEnd(b, "the handler block must end with yield, return, break or continue")
		if endsInSwitch(b) {
			d.WithHelp("a match handler needs a `_` arm, and every arm must end with yield, return, continue or a labeled break: a plain break only leaves the match")
		}
		return false
	}
	return true
}

func endsInSwitch(block *ast.BlockStmt) bool {
	if len(block.Statements) == 0 {
		return false
	}
	last, ok := block.Statements[len(block.Statements)-1].(*ast.IfStmt)
	return ok && last.IsSwitch
}

func (a *Analyser) blockDiverges(block *ast.BlockStmt) bool {
	return a.listDiverges(block.Statements, false)
}

func (a *Analyser) listDiverges(list []ast.Statement, inSwitch bool) bool {
	if len(list) == 0 {
		return false
	}
	return a.stmtDiverges(list[len(list)-1], inSwitch)
}

func (a *Analyser) stmtDiverges(stmt ast.Statement, inSwitch bool) bool {
	switch s := stmt.(type) {
	case *ast.ReturnStmt, *ast.ContinueStmt, *ast.YieldStmt:
		return true
	case *ast.BreakStmt:
		return s.Label != "" || !inSwitch
	case *ast.IfStmt:
		if s.Else == nil {
			return false
		}
		inSwitch = inSwitch || s.IsSwitch
		return a.listDiverges(s.Then.Statements, inSwitch) && a.stmtDiverges(s.Else, inSwitch)
	case *ast.BlockStmt:
		return a.listDiverges(s.Statements, inSwitch)
	case *ast.ExpressionStmt:
		return a.isPanicCall(s.Expr)
	}
	return a.stmtTerminates(stmt)
}

func (a *Analyser) rejectFallible(exprs []ast.Expression, types []Type) []Type {
	for i, t := range types {
		ft, ok := t.(FallibleType)
		if !ok {
			continue
		}
		var node ast.Node = exprs[0]
		if len(exprs) == len(types) {
			node = exprs[i]
		}
		a.errorf(node, "unhandled error: the call can fail (%s); use !, ??, or bind the error with let v, e = ...", ft.String())
		types[i] = InvalidType{}
	}
	return types
}

func (a *Analyser) expandFallible(values []ast.Expression, types []Type, want int) ([]Type, bool) {
	if len(values) != 1 || len(types) != 1 {
		return types, false
	}
	ft, ok := types[0].(FallibleType)
	if !ok || want != len(ft.Values)+1 {
		return types, false
	}
	results := make([]Type, len(ft.Values), len(ft.Values)+1)
	for i, v := range ft.Values {
		results[i] = absentOnError(v)
	}
	return append(results, ErrorType{}), true
}

func (a *Analyser) isErrorConstructor(expr *ast.CallExpr) bool {
	return a.isBuiltinCall(expr, "error")
}

func (a *Analyser) isErrorTypeCall(expr *ast.CallExpr) bool {
	id, ok := expr.Name.(*ast.IdentLiteral)
	if !ok || id.Value != "Error" {
		return false
	}
	sym, found := a.scope.Resolve("Error")
	if !found || !sym.Builtin {
		return false
	}
	_, isError := sym.Type.(ErrorType)
	return isError
}

func (a *Analyser) checkErrorConstructor(expr *ast.CallExpr) Type {
	if len(expr.Args) < 1 || len(expr.Args) > 2 {
		a.error(expr, "error expects an enum member and an optional message, or just a message")
		a.evalArgTypes(expr)
		return ErrorType{}
	}

	codeType := a.checkExpr(expr.Args[0])
	if _, isPtr := underlyingOf(codeType).(PointerType); isPtr && len(expr.Args) == 1 {
		cast := &ast.CastExpr{Value: expr.Args[0]}
		a.at(expr, cast)
		a.info.Types[cast] = ErrorType{}
		expr.Cast = cast
		return ErrorType{}
	}
	if isString(underlyingOf(codeType)) && len(expr.Args) == 1 {
		text, isConst := a.evalConst(expr.Args[0])
		if !isConst || text.Kind != ConstString {
			a.error(expr.Args[0], "the message of an Error must be a constant string").
				WithHelp("a message with values is made at run time by fmt.errorf(\"no file {path}\")")
			return ErrorType{}
		}
		line, col := expr.Position()
		endLine, endCol := expr.EndPosition()
		a.info.ErrorLiterals[expr] = &ErrorLiteral{
			Code:    1,
			Message: text.Str,
			File:    a.errorFile(),
			Line:    line,
			Col:     col,
			EndLine: endLine,
			EndCol:  endCol,
		}
		return ErrorType{}
	}
	if dot, isDot := codeType.(ImplicitEnumType); isDot {
		a.dropDot(expr.Args[0])
		a.errorf(expr.Args[0], "cannot infer the enum of .%s inside Error: write Enum.%s", dot.Name, dot.Name)
		return ErrorType{}
	}
	enum, ok := codeType.(NamedType)
	if _, bad := codeType.(InvalidType); bad {
		return ErrorType{}
	}
	if !ok || !enum.Enum {
		a.errorf(expr.Args[0], "the first argument of Error must be an enum member, got %s", codeType.String())
		return ErrorType{}
	}

	code, isConst := a.evalConst(expr.Args[0])
	if !isConst || code.Kind != ConstInt {
		a.error(expr.Args[0], "the first argument of Error must be a constant enum member")
		return ErrorType{}
	}

	member := enum.Name
	if value, isMember := a.info.EnumValues[expr.Args[0]]; isMember {
		member = value.Name
	}
	message := enum.Name + "." + member

	if code.Bits() == 0 {
		a.warnf(expr.Args[0], "error code %s.%s is 0, so an unhandled error exits with status 0 (success)", enum.Name, member).
			WithHelp("start the error members at 1, as in `First = 1`")
	}

	if len(expr.Args) == 2 {
		messageType := a.checkExpr(expr.Args[1])
		if _, bad := messageType.(InvalidType); !bad {
			text, isConst := a.evalConst(expr.Args[1])
			if !messageType.Equals(PrimitiveType{Name: "string"}) || !isConst || text.Kind != ConstString {
				a.error(expr.Args[1], "the message of Error must be a constant string").
					WithHelp("a message with values is made at run time by fmt.errorf(Enum.Member, \"no file {path}\")")
				return ErrorType{}
			}
			message = text.Str
		}
	}

	line, col := expr.Position()
	endLine, endCol := expr.EndPosition()
	a.info.ErrorLiterals[expr] = &ErrorLiteral{
		Domain:  enum.Module + "." + enum.Name,
		Code:    code.Bits(),
		Message: message,
		File:    a.errorFile(),
		Line:    line,
		Col:     col,
		EndLine: endLine,
		EndCol:  endCol,
	}
	return ErrorType{}
}

func (a *Analyser) checkConstIndex(index ast.Expression, size int64) {
	value, ok := a.evalConst(index)
	if !ok || value.Kind != ConstInt {
		return
	}
	if value.Int.Sign() < 0 {
		a.error(index, "index out of range: negative index")
		return
	}
	if size >= 0 && value.Int.Cmp(big.NewInt(size)) >= 0 {
		a.errorf(index, "index out of range: %s is not below the array size %d", value.Int, size)
	}
}

func (a *Analyser) checkConstSlice(expr *ast.SliceExpr, size int64) {
	var start, end *big.Int
	for i, bound := range []ast.Expression{expr.Start, expr.End} {
		if bound == nil {
			continue
		}
		value, ok := a.evalConst(bound)
		if !ok || value.Kind != ConstInt {
			continue
		}
		if value.Int.Sign() < 0 {
			a.error(bound, "slice out of range: negative bound")
			return
		}
		if size >= 0 && value.Int.Cmp(big.NewInt(size)) > 0 {
			a.errorf(bound, "slice out of range: %s is above the array size %d", value.Int, size)
			return
		}
		if i == 0 {
			start = value.Int
		} else {
			end = value.Int
		}
	}
	if start != nil && end != nil && start.Cmp(end) > 0 {
		a.error(expr.End, "slice out of range: the start is above the end")
	}
}

func (a *Analyser) checkDivisor(divisor ast.Expression, tp Type) {
	if !isInteger(tp) {
		return
	}
	if value, ok := a.evalConst(divisor); ok && value.Kind == ConstInt && value.Int.Sign() == 0 {
		a.error(divisor, "division by zero")
	}
}

func (a *Analyser) isErrorField(expr ast.Expression) bool {
	member, ok := expr.(*ast.MemberExpr)
	if !ok {
		return false
	}
	_, isError := a.info.Types[member.Object].(ErrorType)
	return isError
}

func (a *Analyser) checkErrorComparison(expr *ast.BinaryExpr, left, right Type) (Type, bool) {
	_, leftErr := left.(ErrorType)
	_, rightErr := right.(ErrorType)
	if !leftErr && !rightErr {
		return nil, false
	}

	boolType := PrimitiveType{Name: "bool"}
	if leftErr && rightErr {
		return boolType, true
	}

	other := right
	if rightErr {
		other = left
	}
	a.retypeNull(expr.Left, left, right)
	a.retypeNull(expr.Right, right, left)

	switch o := other.(type) {
	case ImplicitEnumType:
		a.dropDot(expr.Left)
		a.dropDot(expr.Right)
		a.errorf(expr, "cannot infer the enum of .%s when comparing an Error: write Enum.%s", o.Name, o.Name)
		return boolType, true
	case NullType, InvalidType:
		return boolType, true
	case NamedType:
		if o.Enum {
			return boolType, true
		}
	}

	a.errorf(expr, "cannot compare Error with %s", other.String())
	return boolType, true
}

func (a *Analyser) checkInExpr(expr *ast.InExpr) Type {
	expr.Lowered = nil
	left := a.checkExpr(expr.Left)
	right := a.checkExpr(expr.Right)
	boolType := PrimitiveType{Name: "bool"}

	if _, ok := left.(InvalidType); ok {
		return boolType
	}
	if _, ok := right.(InvalidType); ok {
		return boolType
	}

	switch rt := right.(type) {
	case ArrayType:
		if !a.coerce(&expr.Left, left, rt.Element) {
			a.errorf(expr, "'in' expects %s, got %s", rt.Element, left)
		}
		a.checkConstFits(expr.Left, rt.Element)
		if t, handled := a.lowerIn(expr, rt.Element); handled {
			return t
		}
	case SpanType:
		if !a.coerce(&expr.Left, left, rt.Element) {
			a.errorf(expr, "'in' expects %s, got %s", rt.Element, left)
		}
		a.checkConstFits(expr.Left, rt.Element)
		if t, handled := a.lowerIn(expr, rt.Element); handled {
			return t
		}
	case PrimitiveType:
		if rt.Name != "string" {
			a.errorf(expr, "'in' not supported for %s", right)
			break
		}
		if lit, isLit := expr.Left.(*ast.CharLiteral); isLit && isUntypedChar(left) && lit.Value < 0x80 {
			left = PrimitiveType{Name: "uint8"}
			a.fixUntyped(expr.Left, left)
		}
		if _, untyped := left.(UntypedIntType); untyped || (!isByte(left) && !isString(left)) {
			a.errorf(expr, "'in' expects byte or string, got %s", left)
		}
	default:
		if t, handled := a.lowerHas(expr, right); handled {
			return t
		}
		a.errorf(expr, "'in' not supported for %s", right)
	}

	return boolType
}

func (a *Analyser) isBuiltinCall(expr *ast.CallExpr, name string) bool {
	id, ok := expr.Name.(*ast.IdentLiteral)
	if !ok || id.Value != name {
		return false
	}
	sym, found := a.scope.Resolve(name)
	if !found || !sym.Builtin || sym.Name != name {
		return false
	}
	a.info.Idents[id] = sym
	return true
}

func (a *Analyser) checkCVariadicArgs(expr *ast.CallExpr, ft *FuncType, argTypes []Type) {
	if len(argTypes) < len(ft.Params) {
		a.errorf(expr, "function %s expects at least %d arguments, got %d", ft.label(), len(ft.Params), len(argTypes))
		return
	}

	for i, at := range argTypes {
		if _, ok := at.(InvalidType); ok {
			continue
		}

		if i < len(ft.Params) {
			if !a.coerceAt(expr.Args, len(argTypes), i, at, ft.Params[i]) {
				a.errorf(expr, "argument %d from %s: expected %s, got %s", i+1, ft.label(), ft.Params[i].String(), at.String())
				continue
			}
			a.checkConstFits(a.valueAt(expr.Args, len(argTypes), i), ft.Params[i])
			continue
		}

		value := a.valueAt(expr.Args, len(argTypes), i)
		switch at.(type) {
		case UntypedIntType:
			a.fixUntyped(value, PrimitiveType{Name: "int"})
		case UntypedFloatType:
			a.fixUntyped(value, PrimitiveType{Name: "float64"})
		default:
			if pt, isPrimitive := at.(PrimitiveType); isPrimitive && pt.Name == "float32" {
				if slot := a.valueSlot(expr.Args, len(argTypes), i); slot != nil {
					a.insertCast(slot, PrimitiveType{Name: "float64"})
				}
				break
			}
			if !cCompatible(at) {
				d := a.errorf(expr, "argument %d from %s has type %s, which C cannot take", i+1, ft.label(), at)
				if isString(at) {
					d.WithHelp("pass the address of the bytes instead, as in *int8(s)")
				}
			}
		}
	}
}

func signatureHelp(ft *FuncType) string {
	return FuncSignature(ft.label(), ft, nil)
}

func (a *Analyser) isBuiltinFunc(ft *FuncType, name string) bool {
	return ft.Name == name && ft.Decl == nil && ft.Receiver == nil && ft.Template == nil && ft.DeclFile == ""
}

func operatorAt(expr ast.Node, width int) ast.Position {
	endLine, endCol := expr.EndPosition()
	return ast.Position{Line: endLine, Col: endCol - width + 1, EndLine: endLine, EndCol: endCol}
}
