package analyser

import (
	"github.com/Gui97p/wisp/internal/ast"
)

var signedNames = map[string]bool{"int": true, "int8": true, "int16": true, "int32": true, "int64": true}
var unsignedNames = map[string]bool{"uint": true, "uint8": true, "uint16": true, "uint32": true, "uint64": true, "byte": true}

func armRef(test *ast.BinaryExpr) (ast.TypeRef, bool) {
	var ref ast.TypeRef
	switch right := test.Right.(type) {
	case *ast.TypeLabel:
		ref = right.Type
	case *ast.IdentLiteral:
		ref = ast.TypeRef{Name: right.Value}
	case *ast.MemberExpr:
		module, isIdent := right.Object.(*ast.IdentLiteral)
		if !isIdent {
			return ref, false
		}
		ref = ast.TypeRef{Module: module.Value, Name: right.Field}
	default:
		return ref, false
	}
	if ref.Line == 0 {
		ref.Line, ref.Col = test.Right.Position()
	}
	return ref, true
}

func layersCover(earlier, later []ast.TypeLayer) bool {
	if len(earlier) != len(later) {
		return false
	}
	for i, e := range earlier {
		l := later[i]
		if e.Pointer != l.Pointer || e.Optional != l.Optional || e.IsSpan != l.IsSpan {
			return false
		}
		if !e.Pointer && !e.Optional && !e.IsSpan && e.Text != "_" && (l.Text == "_" || e.Text != l.Text || e.Size != l.Size) {
			return false
		}
	}
	return true
}

func armCovers(earlier, later ast.TypeRef) bool {
	if earlier.IsFunc || later.IsFunc {
		return false
	}
	if !layersCover(earlier.Layers, later.Layers) {
		return false
	}
	if earlier.Module == "" && earlier.Name == "_" {
		return true
	}
	if earlier.Module != later.Module {
		return false
	}
	if earlier.Name == later.Name {
		a, b := earlier, later
		a.Layers, b.Layers, a.Line, b.Line, a.Col, b.Col, a.EndLine, b.EndLine, a.EndCol, b.EndCol = nil, nil, 0, 0, 0, 0, 0, 0, 0, 0
		return a.String() == b.String()
	}
	if len(earlier.Layers) == 0 && earlier.Module == "" {
		switch earlier.Name {
		case "signed":
			return signedNames[later.Name]
		case "unsigned":
			return unsignedNames[later.Name]
		}
	}
	return false
}

func (a *Analyser) warnShadowedArms(stmt *ast.IfStmt) {
	var seen []ast.TypeRef
	for arm := stmt; arm != nil; {
		tests, isTest := typeTests(arm.Condition)
		if !isTest {
			return
		}
		var these []ast.TypeRef
		for _, test := range tests {
			ref, ok := armRef(test)
			if !ok {
				continue
			}
			for _, before := range seen {
				if armCovers(before, ref) {
					key := [2]int{ref.Line, ref.Col}
					if !a.shadowedArms[key] {
						if a.shadowedArms == nil {
							a.shadowedArms = map[[2]int]bool{}
						}
						a.shadowedArms[key] = true
						a.warnf(test.Right, "this arm never runs: an earlier arm already matches every type it does").WithLint("unreachable_code")
					}
					break
				}
			}
			these = append(these, ref)
		}
		seen = append(seen, these...)
		block, ok := arm.Else.(*ast.BlockStmt)
		if !ok || len(block.Statements) != 1 {
			return
		}
		next, ok := block.Statements[0].(*ast.IfStmt)
		if !ok {
			return
		}
		arm = next
	}
}

func armBinder(test *ast.BinaryExpr) string {
	ref, ok := armRef(test)
	if !ok {
		return ""
	}
	return ref.Binder
}
