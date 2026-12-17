package analyser

import (
	"reflect"

	"github.com/Gui97p/wisp/internal/ast"
)

func (a *Analyser) checkDeferStmt(s *ast.DeferStmt) {
	if s.OnError && !a.currentFallible {
		a.error(s, "defer! needs a function that can fail").
			WithHelp("mark the function with ! before its return list, or use defer")
	}

	a.rejectDeferredExits(s)

	a.enterScope()
	a.info.Scopes[s] = a.scope
	a.info.ScopeFiles[s] = a.currentFile
	if s.ErrorBind != "" {
		line, col := s.Position()
		if s.ErrorBindAt.Line != 0 {
			line, col = s.ErrorBindAt.Line, s.ErrorBindAt.Col
		}
		sym := &Symbol{Name: s.ErrorBind, Kind: VAR, Type: ErrorType{}, Line: line, Col: col, File: a.currentFile}
		a.scope.Define(sym)
		a.info.VarSymbols[s] = []*Symbol{sym}
		a.info.VarTypes[s] = []Type{ErrorType{}}
	}
	switch body := s.Body.(type) {
	case *ast.BlockStmt:
		a.checkBlock(body)
	default:
		a.checkStmt(body)
	}
	a.exitScope()

	if s.ErrorBind != "" {
		a.checkErrorAssignments(s)
	}

	if !s.OnError {
		a.recordDeferredFree(s)
	}
}

func (a *Analyser) recordDeferredFree(d *ast.DeferStmt) {
	stmt, ok := d.Body.(*ast.ExpressionStmt)
	if !ok {
		return
	}
	call, ok := stmt.Expr.(*ast.CallExpr)
	if !ok {
		return
	}
	if !a.isMemFree(call) {
		return
	}

	if a.deferredFree == nil {
		a.deferredFree = map[*Symbol]*ast.DeferStmt{}
	}
	for _, arg := range call.Args[min(1, len(call.Args)):] {
		if cast, isCast := arg.(*ast.CastExpr); isCast && cast.Implicit {
			arg = cast.Value
		}
		id, isIdent := arg.(*ast.IdentLiteral)
		if !isIdent {
			continue
		}
		if sym, found := a.scope.Resolve(id.Value); found {
			a.deferredFree[sym] = d
		}
	}
}

func (a *Analyser) isMemFree(call *ast.CallExpr) bool {
	member, ok := call.Name.(*ast.MemberExpr)
	if !ok || member.Field != "free" {
		return false
	}
	object, ok := member.Object.(*ast.IdentLiteral)
	if !ok {
		return false
	}
	sym, found := a.scope.Resolve(object.Value)
	if !found {
		return false
	}
	mt, isModule := sym.Type.(*ModuleType)
	if !isModule {
		return false
	}
	free, exported := mt.Exports["free"]
	return exported && free.Module == "std/mem"
}

func (a *Analyser) warnReturnedFree(stmt *ast.ReturnStmt) {
	for _, value := range stmt.Values {
		id, ok := value.(*ast.IdentLiteral)
		if !ok {
			continue
		}
		sym, found := a.scope.Resolve(id.Value)
		if !found {
			continue
		}
		d, deferred := a.deferredFree[sym]
		if !deferred {
			continue
		}

		line, col := d.Position()
		endLine, endCol := d.EndPosition()
		a.warnf(id, "%s is returned, but a deferred free releases it first", id.Value).
			Note(a.currentFile, line, col, endLine, endCol, "freed here").
			WithHelp("use defer! to free it only when the function fails")
	}
}

func (a *Analyser) rejectDeferredExits(d *ast.DeferStmt) {
	labels := map[string]bool{}
	var collect func(v reflect.Value)
	collect = func(v reflect.Value) {
		switch v.Kind() {
		case reflect.Ptr:
			if v.IsNil() {
				return
			}
			switch n := v.Interface().(type) {
			case *ast.FuncLiteral:
				return
			case *ast.ForStmt:
				if n.Label != "" {
					labels[n.Label] = true
				}
			case *ast.LoopStmt:
				if n.Label != "" {
					labels[n.Label] = true
				}
			case *ast.BlockStmt:
				if n.Label != "" {
					labels[n.Label] = true
				}
			case *ast.BlockExpr:
				if n.Label != "" {
					labels[n.Label] = true
				}
			}
			collect(v.Elem())
		case reflect.Interface:
			if !v.IsNil() {
				collect(v.Elem())
			}
		case reflect.Struct:
			for i := 0; i < v.NumField(); i++ {
				collect(v.Field(i))
			}
		case reflect.Slice:
			for i := 0; i < v.Len(); i++ {
				collect(v.Index(i))
			}
		}
	}
	collect(reflect.ValueOf(d.Body))

	var walk func(v reflect.Value, loops, handlers int)
	walk = func(v reflect.Value, loops, handlers int) {
		switch v.Kind() {
		case reflect.Ptr:
			if v.IsNil() {
				return
			}
			next, nextHandlers := loops, handlers
			switch n := v.Interface().(type) {
			case *ast.FuncLiteral:
				return
			case *ast.ReturnStmt:
				a.error(n, "a deferred statement cannot return").
					WithHelp("deferred code runs while the block is already being left")
			case *ast.YieldStmt:
				if handlers == 0 && (n.Target == "" || !labels[n.Target]) {
					a.error(n, "a deferred statement cannot yield").
						WithHelp("a yield belongs to the ?? handler it is written in")
				}
			case *ast.CoalesceExpr:
				if n.Block != nil {
					nextHandlers++
				}
			case *ast.BreakStmt:
				if (n.Label == "" && loops == 0) || (n.Label != "" && !labels[n.Label]) {
					a.error(n, "a deferred statement cannot break out of its block")
				}
			case *ast.ContinueStmt:
				if (n.Label == "" && loops == 0) || (n.Label != "" && !labels[n.Label]) {
					a.error(n, "a deferred statement cannot continue a loop outside of it")
				}
			case *ast.PropagateExpr:
				switch {
				case n.Assert || n.Null:
				case d.OnError:
					a.error(n, "a defer! runs while an error is already leaving the function, so it cannot pass another up").
						WithHelp("handle it here, for instance with ??")
				case !a.currentFallible:
				default:
					d.Fallible = true
				}
			case *ast.ForStmt, *ast.LoopStmt:
				next++
			case *ast.IfStmt:
				if n.IsSwitch || n.EachArm {
					next++
				}
			}
			walk(v.Elem(), next, nextHandlers)
		case reflect.Interface:
			if !v.IsNil() {
				walk(v.Elem(), loops, handlers)
			}
		case reflect.Struct:
			for i := 0; i < v.NumField(); i++ {
				walk(v.Field(i), loops, handlers)
			}
		case reflect.Slice:
			for i := 0; i < v.Len(); i++ {
				walk(v.Index(i), loops, handlers)
			}
		}
	}
	walk(reflect.ValueOf(d.Body), 0, 0)
}

func (a *Analyser) checkErrorAssignments(s *ast.DeferStmt) {
	bound := a.info.VarSymbols[s][0]
	ast.Inspect(s.Body, func(n ast.Node) bool {
		assign, ok := n.(*ast.AssignStmt)
		if !ok {
			return true
		}
		for i, target := range assign.Targets {
			id, isIdent := target.(*ast.IdentLiteral)
			if !isIdent || a.info.Idents[id] != bound {
				continue
			}
			s.Assigned = true
			if len(assign.Values) == len(assign.Targets) {
				if _, isNull := assign.Values[i].(*ast.NullLiteral); isNull {
					a.errorf(assign, "a defer! cannot clear the error that is leaving: %s must stay an error", bound.Name)
				}
			}
		}
		return true
	})
}
