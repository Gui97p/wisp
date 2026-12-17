package analyser

import (
	"fmt"

	"github.com/Gui97p/wisp/internal/ast"
)

type compHandle struct {
	variant bool
	name    string
	index   int
	offset  int
	size    int
	field   Type
	payload Type
	tag     int64
	notes   []ResolvedNote
}

type HandleType struct {
	Variant bool
}

func (h HandleType) String() string {
	if h.Variant {
		return "variant"
	}
	return "field"
}

func (h HandleType) Equals(other Type) bool {
	o, ok := other.(HandleType)
	return ok && o.Variant == h.Variant
}

func (h *compHandle) typeSymbol(name string) (*Symbol, bool) {
	switch {
	case !h.variant && name == "Type":
		return &Symbol{Name: name, Kind: TYPE, Type: h.field}, true
	case h.variant && name == "Payload" && h.payload != nil:
		return &Symbol{Name: name, Kind: STRUCT, Type: h.payload}, true
	}
	return nil, false
}

func (a *Analyser) compHandles(call *ast.CallExpr, which string) ([]*compHandle, bool) {
	if len(call.Args) != 1 {
		a.errorf(call, "%s takes one type, got %d arguments", which, len(call.Args))
		return nil, false
	}
	tp := a.typeOperand(call.Args[0])
	if tp == nil {
		a.errorf(call.Args[0], "%s needs a type", which)
		return nil, false
	}
	if _, invalid := tp.(InvalidType); invalid {
		return nil, false
	}
	if which == "fields" {
		st, ok := underlying(tp).(*StructType)
		if !ok || st.Sum != nil || st.Optional != nil {
			if a.phantomBuilding {
				return nil, true
			}
			a.errorf(call.Args[0], "%s has no fields to walk", tp.String()).
				WithHelp("fields(T) takes a struct; for an enum write variants(T)")
			return nil, false
		}
		if !a.complete(st) {
			a.errorf(call.Args[0], "%s is not complete yet, so its fields are not known here", tp.String())
			return nil, false
		}
		layout := LayoutOf(st)
		var out []*compHandle
		for i, name := range st.Order {
			field := layout.Fields[name]
			out = append(out, &compHandle{name: name, index: i, offset: field.Offset, size: field.Size, field: st.Fields[name], notes: st.Notes[name]})
		}
		return out, true
	}

	if st, ok := underlying(tp).(*StructType); ok && st.Sum != nil {
		var out []*compHandle
		for i, v := range st.Sum.Variants {
			out = append(out, &compHandle{variant: true, name: v.Name, index: i, tag: v.Tag, payload: payloadOrNil(v), notes: st.Sum.Notes[v.Name]})
		}
		return out, true
	}
	if named, ok := tp.(NamedType); ok && named.Enum {
		var out []*compHandle
		for i, name := range named.MemberOrder {
			out = append(out, &compHandle{variant: true, name: name, index: i, tag: named.Members[name], notes: named.MemberNotes[name]})
		}
		return out, true
	}
	if a.phantomBuilding {
		return nil, true
	}
	a.errorf(call.Args[0], "%s is not an enum, so it has no variants", tp.String())
	return nil, false
}

func payloadOrNil(v SumVariant) Type {
	if p := v.PayloadType(); p != nil {
		return p
	}
	return nil
}

func (a *Analyser) checkStaticFor(stmt *ast.ForStmt) {
	call, ok := stmt.Range.(*ast.CallExpr)
	which := ""
	if ok {
		if id, isIdent := call.Name.(*ast.IdentLiteral); isIdent {
			which = id.Value
		}
	}
	if !ok || (which != "fields" && which != "variants") {
		a.errorf(stmt, "a static for walks fields(T) or variants(T)")
		return
	}
	if stmt.Var == "" || stmt.Var2 != "" {
		a.errorf(stmt, "a static for takes one name: static for f in %s(T)", which)
		return
	}
	handles, ok := a.compHandles(call, which)
	if !ok {
		a.markMentioned(stmt.Body)
		return
	}
	if len(handles) == 0 {
		a.markMentioned(stmt.Body)
	}

	a.staticSeq++
	id := a.staticSeq
	breakLabel := fmt.Sprintf("sf%d", id)
	var used jumpUse
	var copies []*ast.BlockStmt

	a.loopFrames = append(a.loopFrames, loopFrame{Label: breakLabel, Block: true})
	for i, h := range handles {
		copyLabel := fmt.Sprintf("sf%dc%d", id, i)
		body := ast.Clone(stmt.Body, a.handleOptions(stmt.Var, h))
		rewriteStaticJumps(body, breakLabel, copyLabel, &used)

		a.loopFrames = append(a.loopFrames, loopFrame{Label: copyLabel, Block: true})
		a.enterScope()
		a.scope.Define(&Symbol{Name: stmt.Var, Kind: HANDLE, Type: HandleType{Variant: h.variant}, Handle: h, Used: true})
		a.activeHandles = append(a.activeHandles, activeHandle{name: stmt.Var, handle: h})
		a.checkBlock(body)
		a.activeHandles = a.activeHandles[:len(a.activeHandles)-1]
		a.exitScope()
		a.popLoop()

		if used.cont {
			body.Label = copyLabel
		}
		copies = append(copies, body)
		used.cont = false
	}
	a.popLoop()

	outer := &ast.BlockStmt{}
	outer.SetPos(stmt.Position())
	outer.SetEndPos(stmt.EndPosition())
	for _, c := range copies {
		outer.Statements = append(outer.Statements, c)
	}
	if used.brk {
		outer.Label = breakLabel
	}
	stmt.Lowered = outer
}

func (a *Analyser) checkStaticIf(stmt *ast.IfStmt) {
	a.checkExpr(stmt.Condition)
	cond, ok := a.evalConst(stmt.Condition)
	if !ok || cond.Kind != ConstBool {
		a.errorf(stmt.Condition, "the condition of a static if must be known at compile time")
		return
	}
	var chosen, dropped ast.Statement
	if cond.Bool {
		chosen = stmt.Then
		dropped = stmt.Else
	} else {
		chosen = stmt.Else
		dropped = stmt.Then
	}
	if dropped != nil {
		a.markMentioned(dropped)
		a.shadowDropped(dropped)
	}
	if chosen == nil {
		empty := &ast.BlockStmt{}
		empty.SetPos(stmt.Position())
		empty.SetEndPos(stmt.EndPosition())
		stmt.Lowered = empty
		return
	}
	if chained, isIf := chosen.(*ast.IfStmt); isIf {
		chained.Static = true
	}
	a.checkStmt(chosen)
	if lowered := loweredOf(chosen); lowered != nil {
		chosen = lowered
	}
	stmt.Lowered = chosen
}

func loweredOf(stmt ast.Statement) ast.Statement {
	switch s := stmt.(type) {
	case *ast.IfStmt:
		return s.Lowered
	case *ast.ForStmt:
		return s.Lowered
	}
	return nil
}

type jumpUse struct {
	brk  bool
	cont bool
}

func rewriteStaticJumps(block *ast.BlockStmt, breakLabel, continueLabel string, used *jumpUse) {
	for i, s := range block.Statements {
		block.Statements[i] = rewriteStaticJump(s, breakLabel, continueLabel, used)
	}
}

func rewriteStaticJump(stmt ast.Statement, breakLabel, continueLabel string, used *jumpUse) ast.Statement {
	switch s := stmt.(type) {
	case *ast.BreakStmt:
		if s.Label != "" {
			return stmt
		}
		used.brk = true
		jump := &ast.BreakStmt{Label: breakLabel, FromYield: true}
		jump.NodePos = s.NodePos
		return jump
	case *ast.ContinueStmt:
		if s.Label != "" {
			return stmt
		}
		used.cont = true
		jump := &ast.BreakStmt{Label: continueLabel, FromYield: true}
		jump.NodePos = s.NodePos
		return jump
	case *ast.BlockStmt:
		rewriteStaticJumps(s, breakLabel, continueLabel, used)
	case *ast.IfStmt:
		if s.EachArm {
			return stmt
		}
		rewriteStaticJumps(s.Then, breakLabel, continueLabel, used)
		if s.Else != nil {
			s.Else = rewriteStaticJump(s.Else, breakLabel, continueLabel, used)
		}
	}
	return stmt
}

func (a *Analyser) handleOptions(name string, h *compHandle) ast.CloneOptions {
	var options ast.CloneOptions
	options = ast.CloneOptions{
		Replace: func(node ast.Node) (ast.Node, bool) {
			switch n := node.(type) {
			case *ast.MemberExpr:
				return a.replaceHandleMember(n, name, h, options)
			case *ast.CallExpr:
				return a.replaceHandleCall(n, name, h, options)
			}
			return nil, false
		},
	}
	return options
}

type activeHandle struct {
	name   string
	handle *compHandle
}

func (a *Analyser) withHandles(options ast.CloneOptions) ast.CloneOptions {
	if len(a.activeHandles) == 0 {
		return options
	}
	final := options
	final.Replace = func(node ast.Node) (ast.Node, bool) {
		for i := len(a.activeHandles) - 1; i >= 0; i-- {
			active := a.activeHandles[i]
			switch n := node.(type) {
			case *ast.MemberExpr:
				if replaced, ok := a.replaceHandleMember(n, active.name, active.handle, final); ok {
					return replaced, true
				}
			case *ast.CallExpr:
				if replaced, ok := a.replaceHandleCall(n, active.name, active.handle, final); ok {
					return replaced, true
				}
			}
		}
		return nil, false
	}
	return final
}

func isHandleIdent(expr ast.Expression, name string) bool {
	id, ok := expr.(*ast.IdentLiteral)
	return ok && id.Value == name
}

func positioned[T ast.Node](node T, near ast.Node) T {
	line, col := near.Position()
	endLine, endCol := near.EndPosition()
	node.SetPos(line, col)
	node.SetEndPos(endLine, endCol)
	return node
}

func (a *Analyser) replaceHandleMember(n *ast.MemberExpr, name string, h *compHandle, options ast.CloneOptions) (ast.Node, bool) {
	if n.Splice != nil {
		if !isHandleIdent(n.Splice, name) {
			return nil, false
		}
		if h.variant {
			a.errorf(n, "a variant has no member to splice here: use its Payload type and a conversion")
			return nil, false
		}
		object := ast.Clone(n.Object, options)
		member := &ast.MemberExpr{Object: object, Field: h.name, FieldAt: n.FieldAt, Handle: true}
		return positioned(member, n), true
	}
	if !isHandleIdent(n.Object, name) {
		return nil, false
	}
	switch n.Field {
	case "name":
		return positioned(&ast.StringLiteral{Value: h.name}, n), true
	case "index":
		return positioned(&ast.IntLiteral{Value: int64(h.index)}, n), true
	case "offset", "size":
		if h.variant {
			a.errorf(n, "a variant has no %s", n.Field)
			return nil, false
		}
		value := h.offset
		if n.Field == "size" {
			value = h.size
		}
		return positioned(&ast.IntLiteral{Value: int64(value)}, n), true
	case "tag":
		if !h.variant {
			a.errorf(n, "a field has no tag")
			return nil, false
		}
		return positioned(&ast.IntLiteral{Value: h.tag}, n), true
	}
	if n.Field == "Type" && !h.variant || n.Field == "Payload" && h.variant {
		return nil, false
	}
	what := "field"
	known := "name, index, offset, size, Type and note(...)"
	if h.variant {
		what = "variant"
		known = "name, index, tag, Payload and note(...)"
	}
	a.errorf(n, "a %s has no %s: it has %s", what, n.Field, known)
	return nil, false
}

func (a *Analyser) replaceHandleCall(n *ast.CallExpr, name string, h *compHandle, options ast.CloneOptions) (ast.Node, bool) {
	member, ok := n.Name.(*ast.MemberExpr)
	if !ok || member.Splice != nil || !isHandleIdent(member.Object, name) || member.Field != "note" {
		return nil, false
	}
	if len(n.Args) != 1 {
		a.errorf(n, "note takes the type of a note, as in f.note(json.Rule)")
		return nil, false
	}
	tp := a.typeOperand(n.Args[0])
	st, isStruct := tp.(*StructType)
	if tp == nil || !isStruct || !st.Note {
		a.errorf(n.Args[0], "note needs the type of a note, as in f.note(json.Rule)")
		return nil, false
	}
	value, found := ConstValue{}, false
	for _, resolved := range h.notes {
		if resolved.Type == st {
			value, found = resolved.Value, true
			break
		}
	}
	if !found {
		zero, ok := zeroValue(st)
		if !ok {
			return nil, false
		}
		value = zero
	}
	ref := positioned(&ast.ConstRef{}, n)
	a.info.ConstRefs[ref] = ConstRefInfo{Value: value, Type: st}
	return ref, true
}

func (a *Analyser) markMentioned(node ast.Node) {
	names := map[string]bool{}
	ast.Mentions(node, names)
	for name := range names {
		if sym, found := a.scope.Resolve(name); found {
			sym.Used = true
		}
	}
}
