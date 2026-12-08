package analyser

import (
	"github.com/Gui97p/wisp/internal/ast"
	"github.com/Gui97p/wisp/internal/parser"
)

const payloadBuildTemplate = "{ let wispp = wispsubject; yield wisplit; }"
const payloadValueTemplate = "{ let wispp = wispsubject; wispopt wispfound; if wispp.wisptag == wispk { wispfound = wispval; } yield wispfound; }"
const payloadViewTemplate = "{ let wispp = wispsubject; yield if wispp.wisptag == wispk => wispaddr : null; }"

func (a *Analyser) typeSlot(tp Type) int {
	for i, known := range a.resolvedTypes {
		if known == tp {
			return i + 1
		}
	}
	a.resolvedTypes = append(a.resolvedTypes, tp)
	return len(a.resolvedTypes)
}

func payloadOwner(from Type) (*StructType, bool) {
	st, ok := from.(*StructType)
	if !ok || st.PayloadOf == nil {
		return nil, false
	}
	return st, true
}

func (a *Analyser) lowerPayloadBuild(expr ast.Node, sum *StructType, payload *StructType, arg ast.Expression) (ast.Expression, Type) {
	variant, found := sum.Sum.Find(payload.PayloadVariant)
	if !found || payload.PayloadOf != sum {
		return nil, InvalidType{}
	}
	parsed, problem := parser.ParseExpressionText(payloadBuildTemplate)
	if parsed == nil {
		a.errorf(expr, "internal error lowering a conversion: %s", problem)
		return nil, InvalidType{}
	}
	literal := &ast.StructLiteral{Variant: variant.Name, Resolved: a.typeSlot(sum)}
	for _, field := range payload.Order {
		literal.Keys = append(literal.Keys, field)
		literal.KeyAt = append(literal.KeyAt, ast.Position{})
		literal.Values = append(literal.Values, &ast.MemberExpr{Object: &ast.IdentLiteral{Value: "__wisp_payload"}, Field: field})
	}
	lowered := a.fillPayloadTemplate(expr, parsed, arg, "__wisp_payload", map[string]ast.Expression{"wisplit": literal}, nil)
	got := a.checkLowered(lowered)
	if isInvalidType(got) {
		return nil, InvalidType{}
	}
	return lowered, sum
}

func (a *Analyser) lowerPayloadView(expr *ast.ConvExpr, sum *StructType, payload *StructType, arg ast.Expression, result Type) Type {
	variant, found := sum.Sum.Find(payload.PayloadVariant)
	if !found || payload.PayloadOf != sum {
		return InvalidType{}
	}
	parsed, problem := parser.ParseExpressionText(payloadViewTemplate)
	if parsed == nil {
		a.errorf(expr, "internal error lowering a conversion: %s", problem)
		return InvalidType{}
	}
	subject := &ast.IdentLiteral{Value: "__wisp_view"}
	var address ast.Expression
	if variant.Payload != nil {
		address = &ast.UnaryExpr{Operator: "&", Value: &ast.MemberExpr{Object: subject, Field: variant.Field}}
	} else {
		address = &ast.ConvExpr{Type: ast.TypeRef{Resolved: a.typeSlot(payload), Layers: []ast.TypeLayer{{Pointer: true}}}, Args: []ast.Expression{&ast.IdentLiteral{Value: "__wisp_view"}}}
	}
	tag := &ast.IntLiteral{Value: variant.Tag}
	lowered := a.fillPayloadTemplate(expr, parsed, arg, "__wisp_view", map[string]ast.Expression{"wispaddr": address, "wispk": tag}, map[string]string{"wisptag": sumTag})
	got := a.checkLowered(lowered)
	expr.Lowered = lowered
	if isInvalidType(got) {
		return InvalidType{}
	}
	return result
}

func (a *Analyser) fillPayloadTemplate(expr ast.Node, parsed ast.Expression, subject ast.Expression, hidden string, fill map[string]ast.Expression, members map[string]string) ast.Expression {
	ast.Inspect(parsed, func(n ast.Node) bool {
		a.at(expr, n)
		switch node := n.(type) {
		case *ast.IdentLiteral:
			if node.Value == "wispp" {
				node.Value = hidden
			}
		case *ast.VarStmt:
			for i := range node.Vars {
				if node.Vars[i].Name == "wispp" {
					node.Vars[i].Name = hidden
				}
			}
		case *ast.MemberExpr:
			if renamed, ok := members[node.Field]; ok {
				node.Field = renamed
			}
		}
		return true
	})
	for _, replacement := range fill {
		ast.Inspect(replacement, func(n ast.Node) bool {
			a.at(expr, n)
			return true
		})
	}
	return ast.Clone(parsed, ast.CloneOptions{Replace: func(n ast.Node) (ast.Node, bool) {
		id, ok := n.(*ast.IdentLiteral)
		if !ok {
			return nil, false
		}
		if id.Value == "wispsubject" {
			return ast.Clone(subject, ast.CloneOptions{}), true
		}
		if replacement, found := fill[id.Value]; found {
			return replacement, true
		}
		return nil, false
	}})
}

func (a *Analyser) checkPayloadBuild(expr *ast.ConvExpr, sum *StructType) (Type, bool) {
	arg := expr.Args[0]
	from := a.checkExpr(arg)
	payload, ok := payloadOwner(from)
	if !ok {
		a.errorf(expr, "cannot convert %s to %s: only the data of one of its variants can become a %s", from.String(), sum.Name, sum.Name)
		return InvalidType{}, true
	}
	if payload.PayloadOf != sum {
		a.errorf(expr, "%s is the data of a variant of %s, not of %s", payload.Name, payload.PayloadOf.Name, sum.Name)
		return InvalidType{}, true
	}
	lowered, got := a.lowerPayloadBuild(expr, sum, payload, arg)
	expr.Lowered = lowered
	return got, true
}

func (a *Analyser) sumConversion(expr *ast.CallExpr, target Type) (Type, bool) {
	sum, ok := target.(*StructType)
	if !ok || sum.Sum == nil {
		return nil, false
	}
	if len(expr.Args) != 1 {
		a.errorf(expr, "conversion to %s expects 1 argument, got %d", sum.Name, len(expr.Args))
		a.evalArgTypes(expr)
		return InvalidType{}, true
	}
	arg := expr.Args[0]
	from := a.checkExpr(arg)
	if isInvalidType(from) {
		return InvalidType{}, true
	}
	payload, isPayload := payloadOwner(from)
	if !isPayload {
		a.errorf(expr, "cannot convert %s to %s: only the data of one of its variants can become a %s", from.String(), sum.Name, sum.Name)
		return InvalidType{}, true
	}
	if payload.PayloadOf != sum {
		a.errorf(expr, "%s is the data of a variant of %s, not of %s", payload.Name, payload.PayloadOf.Name, sum.Name)
		return InvalidType{}, true
	}
	lowered, got := a.lowerPayloadBuild(expr, sum, payload, arg)
	if lowered == nil {
		return got, true
	}
	cast := &ast.CastExpr{Value: lowered}
	a.at(expr, cast)
	a.info.Types[cast] = sum
	expr.Cast = cast
	return sum, true
}

func (a *Analyser) checkPayloadView(expr *ast.ConvExpr, arg ast.Expression, from Type, to PointerType, result Type) (Type, bool) {
	payload, ok := payloadOwner(to.Element)
	if !ok || !to.Nullable {
		return nil, false
	}
	pointer, isPointer := from.(PointerType)
	if !isPointer {
		return nil, false
	}
	sum, isSum := pointer.Element.(*StructType)
	if !isSum || sum.Sum == nil {
		return nil, false
	}
	if payload.PayloadOf != sum {
		a.errorf(expr, "%s is the data of a variant of %s, not of %s", payload.Name, payload.PayloadOf.Name, sum.Name)
		return InvalidType{}, true
	}
	return a.lowerPayloadView(expr, sum, payload, arg, result), true
}

func (a *Analyser) lowerPayloadValue(expr *ast.ConvExpr, sum *StructType, payload *StructType, arg ast.Expression, opt Type) Type {
	variant, found := sum.Sum.Find(payload.PayloadVariant)
	if !found || payload.PayloadOf != sum {
		return InvalidType{}
	}
	parsed, problem := parser.ParseExpressionText(payloadValueTemplate)
	if parsed == nil {
		a.errorf(expr, "internal error lowering a conversion: %s", problem)
		return InvalidType{}
	}
	ast.Inspect(parsed, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.IdentLiteral:
			if node.Value == "wispfound" {
				node.Value = "__wisp_found"
			}
		case *ast.VarStmt:
			for i := range node.Vars {
				if node.Vars[i].Name == "wispfound" {
					node.Vars[i].Name = "__wisp_found"
				}
			}
		}
		return true
	})
	var value ast.Expression
	if variant.Payload != nil {
		value = &ast.MemberExpr{Object: &ast.IdentLiteral{Value: "__wisp_view"}, Field: variant.Field}
	} else {
		value = &ast.StructLiteral{Resolved: a.typeSlot(payload)}
	}
	tag := &ast.IntLiteral{Value: variant.Tag}
	lowered := a.fillPayloadTemplate(expr, parsed, arg, "__wisp_view", map[string]ast.Expression{"wispval": value, "wispk": tag}, map[string]string{"wisptag": sumTag})
	slot := a.typeSlot(opt)
	ast.Inspect(lowered, func(n ast.Node) bool {
		if v, ok := n.(*ast.VarStmt); ok {
			for i := range v.Vars {
				if v.Vars[i].Type.Name == "wispopt" {
					v.Vars[i].Type = ast.TypeRef{Resolved: slot}
				}
			}
		}
		return true
	})
	got := a.checkLowered(lowered)
	expr.Lowered = lowered
	if isInvalidType(got) {
		return InvalidType{}
	}
	return opt
}
