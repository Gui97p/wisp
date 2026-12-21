package x64

import (
	"github.com/Gui97p/wisp/internal/analyser"
	"github.com/Gui97p/wisp/internal/ast"
	x64context "github.com/Gui97p/wisp/internal/target/x64/context"
)

func (t *X64Target) returnsAlias(stmt *ast.ReturnStmt) bool {
	if len(stmt.Values) != 1 {
		return false
	}
	id, ok := stmt.Values[0].(*ast.IdentLiteral)
	return ok && t.info.Idents[id] == t.resultAlias
}

func (t *X64Target) aliasableResult(body *ast.BlockStmt, result analyser.Type) *analyser.Symbol {
	var named *analyser.Symbol
	for _, stmt := range body.Statements {
		decl, ok := stmt.(*ast.VarStmt)
		if !ok || !decl.Named {
			continue
		}
		if named != nil || len(decl.Vars) != 1 {
			return nil
		}
		named = t.info.VarSymbols[decl][0]
	}
	if named == nil || !named.Type.Equals(result) {
		return nil
	}

	usable := true
	ast.Inspect(body, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.FuncLiteral:
			return false
		case *ast.DeferStmt, *ast.NativeStmt:
			usable = false
		case *ast.ReturnStmt:
			if _, inlined := t.info.InlineReturns[node]; inlined {
				return true
			}
			previous := t.resultAlias
			t.resultAlias = named
			if !t.returnsAlias(node) {
				usable = false
			}
			t.resultAlias = previous
		}
		return usable
	})
	if !usable {
		return nil
	}
	return named
}

func (t *X64Target) rootSymbol(expr ast.Expression) *analyser.Symbol {
	switch e := expr.(type) {
	case *ast.IdentLiteral:
		return t.info.Idents[e]
	case *ast.MemberExpr:
		return t.rootSymbol(e.Object)
	case *ast.IndexExpr:
		return t.rootSymbol(e.Array)
	}
	return nil
}

func (t *X64Target) addressTaken(sym *analyser.Symbol) bool {
	if t.escapes == nil {
		t.escapes = map[*analyser.Symbol]bool{}
		if t.funcBody == nil {
			return true
		}
		ast.Inspect(t.funcBody, func(n ast.Node) bool {
			switch node := n.(type) {
			case *ast.UnaryExpr:
				if node.Operator == "&" {
					if root := t.rootSymbol(node.Value); root != nil {
						t.escapes[root] = true
					}
				}
			case *ast.SliceExpr:
				if root := t.rootSymbol(node.Array); root != nil {
					t.escapes[root] = true
				}
			case *ast.CallExpr:
				if mc, ok := t.info.MethodCalls[node]; ok && mc.PointerReceiver && !mc.ObjectIsPointer {
					if member, isMember := node.Name.(*ast.MemberExpr); isMember {
						if root := t.rootSymbol(member.Object); root != nil {
							t.escapes[root] = true
						}
					}
				}
			}
			return true
		})
		t.escapes[nil] = false
	}
	return t.escapes[sym]
}

func (t *X64Target) directAssign(stmt *ast.AssignStmt) *Mem {
	if len(stmt.Targets) != 1 || len(stmt.Values) != 1 || stmt.Op != "=" {
		return nil
	}
	target, ok := stmt.Targets[0].(*ast.IdentLiteral)
	if !ok {
		return nil
	}
	call, ok := loweredCall(stmt.Values[0])
	if !ok {
		return nil
	}
	sym := t.info.Idents[target]
	if sym == nil || sym.Global || sym.Kind == analyser.CONST || sym == t.resultAlias {
		return nil
	}
	rets := t.info.CallReturns[call]
	if len(rets) != 1 || !(usesSret(rets) || t.inlineStruct(call, rets)) || !rets[0].Equals(sym.Type) {
		return nil
	}
	if mc, isMethod := t.info.MethodCalls[call]; isMethod && mc.Iface != nil {
		return nil
	}
	if t.addressTaken(sym) {
		return nil
	}
	if _, inRegister := t.ctx.Register(sym); inRegister {
		return nil
	}
	mem, ok := t.local(sym).(Mem)
	if !ok || mem.Base != x64context.BP || mem.Index != x64context.NoReg || mem.Label != "" || (usesSret(rets) && sizeOf(sym.Type)%8 != 0) {
		return nil
	}
	t.destCall, t.destMem = call, mem
	return &mem
}

func (t *X64Target) inlineStruct(call *ast.CallExpr, rets []analyser.Type) bool {
	inline, ok := t.info.Inlines[call]
	return ok && !inline.Fallible && len(rets) == 1 && isStructType(rets[0])
}

func loweredCall(expr ast.Expression) (*ast.CallExpr, bool) {
	for {
		switch e := expr.(type) {
		case *ast.CallExpr:
			return e, true
		case *ast.BinaryExpr:
			if e.Lowered == nil {
				return nil, false
			}
			expr = e.Lowered
		case *ast.UnaryExpr:
			if e.Lowered == nil {
				return nil, false
			}
			expr = e.Lowered
		default:
			return nil, false
		}
	}
}
