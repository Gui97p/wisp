package analyser

import (
	"fmt"
	"math/big"

	"github.com/Gui97p/wisp/internal/ast"
	"github.com/Gui97p/wisp/internal/parser"
)

const typeTestTemplate = "{ ?" + castPlaceholder + " wispfound; match type wispsubject { " + castPlaceholder + " |wispvalue| => wispfound = wispvalue; _ => {} } yield wispfound; }"

func (a *Analyser) checkOptionalCast(expr *ast.ConvExpr) (Type, bool) {
	layers := expr.Type.Layers
	if len(layers) == 0 || !layers[0].Optional {
		return nil, false
	}
	if len(layers) > 1 && layers[1].Pointer {
		return nil, false
	}
	if len(expr.Args) != 1 {
		a.errorf(expr, "conversion to %s expects 1 argument, got %d", expr.Type.String(), len(expr.Args))
		for _, arg := range expr.Args {
			a.checkExpr(arg)
		}
		return InvalidType{}, true
	}

	inner := expr.Type
	inner.Layers = layers[1:]
	a.constraintAsTest = true
	target := a.resolveTypeRef(expr, a.scope, inner)
	a.constraintAsTest = false
	if target == nil || isInvalidType(target) {
		a.checkExpr(expr.Args[0])
		return InvalidType{}, true
	}

	from := a.checkExpr(expr.Args[0])
	if isInvalidType(from) {
		return InvalidType{}, true
	}
	from = defaultType(from)

	if it, isInterface := target.(*InterfaceType); isInterface {
		if it.builtin != "" || it.ConstraintOnly() {
			return a.familyCast(expr, from, it), true
		}
		a.errorf(expr, "a value cannot become a ?%s: an interface keeps its own methods", it.Name).
			WithHelp("only a pointer can be brought back from an interface: (?*Square)(s)")
		return InvalidType{}, true
	}

	if _, boxed := from.(BoxedType); boxed {
		return a.typeTestCast(expr, inner), true
	}

	opt, reason := tryOptionalOf(target)
	if reason != "" {
		a.errorf(expr, "%s", reason)
		return InvalidType{}, true
	}

	if payload, isPayload := payloadOwner(target); isPayload {
		if sum, isSum := from.(*StructType); isSum && sum.Sum != nil {
			if payload.PayloadOf != sum {
				a.errorf(expr, "%s is the data of a variant of %s, not of %s", payload.Name, payload.PayloadOf.Name, sum.Name)
				return InvalidType{}, true
			}
			return a.lowerPayloadValue(expr, sum, payload, expr.Args[0], opt), true
		}
	}

	if from.Equals(target) {
		slot := expr.Args[0]
		a.coerce(&slot, from, opt)
		expr.Lowered = slot
		return opt, true
	}

	fp, fromPrimitive := from.(PrimitiveType)
	tp, toPrimitive := target.(PrimitiveType)
	if fromPrimitive && toPrimitive {
		fromBits, fromSigned, fromInt := integerRange(fp)
		toBits, toSigned, toInt := integerRange(tp)
		switch {
		case fromInt && toInt:
			return a.integerCast(expr, fp, tp, fromBits, fromSigned, toBits, toSigned, opt), true
		case isFloatName(tp.Name) && (fromInt || isFloatName(fp.Name)):
			return a.wideningCast(expr, fp, tp, opt), true
		case fromInt && isFloatName(tp.Name):
		case isFloatName(fp.Name) && toInt:
			a.errorf(expr, "a float cannot become a ?%s yet: conv.floatToInt gives an error when it does not fit", tp.Name)
			return InvalidType{}, true
		}
	}

	if a.instanceContext != nil || a.phantomBuilding {
		a.makeAbsent(expr, opt)
		return opt, true
	}

	a.errorf(expr, "cannot convert %s to ?%s", from.String(), target.String())
	return InvalidType{}, true
}

func (a *Analyser) makeAbsent(expr *ast.ConvExpr, opt Type) {
	null := &ast.NullLiteral{}
	a.at(expr, null)
	a.info.Types[null] = NullType{}
	var slot ast.Expression = null
	a.coerce(&slot, NullType{}, opt)
	expr.Lowered = slot
	a.info.StaticAbsent[expr] = true
}

func (a *Analyser) familyCast(expr *ast.ConvExpr, from Type, family *InterfaceType) Type {
	if _, boxed := from.(BoxedType); boxed {
		a.errorf(expr, "%s describes a family of types, which an untyped argument cannot be tested against yet: use a match on types", family.Name)
		return InvalidType{}
	}
	opt, reason := tryOptionalOf(from)
	if reason != "" {
		a.errorf(expr, "%s", reason)
		return InvalidType{}
	}
	if a.satisfiesInterface(from, family) == "" {
		slot := expr.Args[0]
		a.coerce(&slot, from, opt)
		expr.Lowered = slot
		return opt
	}
	a.makeAbsent(expr, opt)
	return opt
}

func (a *Analyser) typeTestCast(expr *ast.ConvExpr, inner ast.TypeRef) Type {
	parsed, problem := parser.ParseExpressionText(typeTestTemplate)
	if parsed == nil {
		a.errorf(expr, "internal error lowering a conversion: %s", problem)
		return InvalidType{}
	}
	optional := inner
	optional.Layers = append([]ast.TypeLayer{{Optional: true}}, inner.Layers...)
	lowered := a.fillCastTemplate(expr, parsed, expr.Args[0], inner, optional, nil)
	got := a.checkLowered(lowered)
	expr.Lowered = lowered
	return got
}

func (a *Analyser) integerCast(expr *ast.ConvExpr, from, to PrimitiveType, fromBits int, fromSigned bool, toBits int, toSigned bool, opt Type) Type {
	fromMin, fromMax := integerLimits(fromBits, fromSigned)
	toMin, toMax := integerLimits(toBits, toSigned)
	low, high := toMin, toMax
	if fromMin.Cmp(low) > 0 {
		low = fromMin
	}
	if fromMax.Cmp(high) < 0 {
		high = fromMax
	}

	condition := "true"
	if low.Cmp(fromMin) > 0 {
		condition = fmt.Sprintf("wispsource >= %s", low.String())
	}
	if high.Cmp(fromMax) < 0 {
		bound := fmt.Sprintf("wispsource <= %s", high.String())
		if condition == "true" {
			condition = bound
		} else {
			condition += " && " + bound
		}
	}

	text := fmt.Sprintf("{ %s wispsource = %s; ?%s wispfound; if %s { wispfound = %s(wispsource); } yield wispfound; }", castPlaceholder, "wispsubject", to.Name, condition, to.Name)
	parsed, problem := parser.ParseExpressionText(text)
	if parsed == nil {
		a.errorf(expr, "internal error lowering a conversion: %s", problem)
		return InvalidType{}
	}
	source := ast.TypeRef{Name: from.Name}
	lowered := a.fillCastTemplate(expr, parsed, expr.Args[0], source, ast.TypeRef{}, map[string]string{"wispsource": "__wisp_source"})
	got := a.checkLowered(lowered)
	expr.Lowered = lowered
	if isInvalidType(got) {
		return InvalidType{}
	}
	return opt
}

func (a *Analyser) wideningCast(expr *ast.ConvExpr, from, to PrimitiveType, opt Type) Type {
	text := fmt.Sprintf("{ ?%s wispfound = %s(wispsubject); yield wispfound; }", to.Name, to.Name)
	parsed, problem := parser.ParseExpressionText(text)
	if parsed == nil {
		a.errorf(expr, "internal error lowering a conversion: %s", problem)
		return InvalidType{}
	}
	lowered := a.fillCastTemplate(expr, parsed, expr.Args[0], ast.TypeRef{}, ast.TypeRef{}, nil)
	got := a.checkLowered(lowered)
	expr.Lowered = lowered
	if isInvalidType(got) {
		return InvalidType{}
	}
	return opt
}

func integerLimits(bits int, signed bool) (*big.Int, *big.Int) {
	one := big.NewInt(1)
	if signed {
		high := new(big.Int).Lsh(one, uint(bits-1))
		low := new(big.Int).Neg(high)
		return low, high.Sub(high, one)
	}
	high := new(big.Int).Lsh(one, uint(bits))
	return big.NewInt(0), high.Sub(high, one)
}

func (a *Analyser) fillCastTemplate(expr *ast.ConvExpr, parsed ast.Expression, subject ast.Expression, label, optional ast.TypeRef, extra map[string]string) ast.Expression {
	hidden := map[string]string{"wispfound": "__wisp_found", "wispvalue": "__wisp_value", "wispsubject": "__wisp_subject"}
	for k, v := range extra {
		hidden[k] = v
	}
	ast.Inspect(parsed, func(n ast.Node) bool {
		a.at(expr, n)
		switch node := n.(type) {
		case *ast.IdentLiteral:
			if name, ok := hidden[node.Value]; ok {
				node.Value = name
			}
		case *ast.VarStmt:
			for i := range node.Vars {
				if name, ok := hidden[node.Vars[i].Name]; ok {
					node.Vars[i].Name = name
				}
			}
		case *ast.BinaryExpr:
			if node.Bind != nil {
				if name, ok := hidden[node.Bind.Name]; ok {
					node.Bind.Name = name
				}
			}
		}
		return true
	})

	lowered := ast.Clone(parsed, ast.CloneOptions{Replace: func(n ast.Node) (ast.Node, bool) {
		if id, ok := n.(*ast.IdentLiteral); ok && id.Value == "__wisp_subject" {
			return ast.Clone(subject, ast.CloneOptions{}), true
		}
		return nil, false
	}})

	ast.Inspect(lowered, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.TypeLabel:
			if node.Type.Name == castPlaceholder {
				node.Type.Module, node.Type.Name, node.Type.Args, node.Type.Layers = label.Module, label.Name, label.Args, label.Layers
			}
		case *ast.BinaryExpr:
			if id, ok := node.Right.(*ast.IdentLiteral); ok && node.TypeTest && id.Value == castPlaceholder {
				typeLabel := &ast.TypeLabel{Type: label}
				a.at(expr, typeLabel)
				node.Right = typeLabel
			}
		case *ast.VarStmt:
			for i := range node.Vars {
				if node.Vars[i].Type.Name == castPlaceholder {
					replacement := optional
					if len(replacement.Layers) == 0 && replacement.Name == "" {
						replacement = label
					}
					node.Vars[i].Type.Module, node.Vars[i].Type.Name, node.Vars[i].Type.Args, node.Vars[i].Type.Layers = replacement.Module, replacement.Name, replacement.Args, replacement.Layers
				}
			}
		}
		return true
	})
	return lowered
}

func (a *Analyser) captureIsAbsent(stmt *ast.IfStmt) bool {
	return stmt.CaptureSrc != nil && a.absentCaptures[stmt.CaptureSrc.Value]
}

func (a *Analyser) pruneAbsentCapture(stmt *ast.IfStmt) {
	if a.phantomBuilding && a.currentInline == nil && stmt.CaptureSrc != nil {
		bind := &ast.TypeBind{Name: stmt.Capture, Line: stmt.CaptureAt.Line, Col: stmt.CaptureAt.Col, EndLine: stmt.CaptureAt.EndLine, EndCol: stmt.CaptureAt.EndCol}
		a.shadowArm(stmt.Then, bind, stmt.CaptureSrc, "")
	}
	never := &ast.BoolLiteral{Value: false}
	a.at(stmt, never)
	stmt.Condition = never
	stmt.Then = &ast.BlockStmt{}
	a.at(stmt, stmt.Then)
	stmt.Capture, stmt.CaptureSrc = "", nil
}
