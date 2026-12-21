package analyser

import (
	"fmt"

	"github.com/Gui97p/wisp/internal/ast"
)

var binaryOperatorMethods = map[string]string{
	"+": "add", "-": "sub", "*": "mul", "/": "div", "%": "rem",
	"&": "bitAnd", "|": "bitOr", "^": "bitXor", "<<": "shl", ">>": "shr",
}

var unaryOperatorMethods = map[string]string{
	"-": "neg", "~": "not",
}

func isBinaryOperatorMethod(name string) bool {
	for _, method := range binaryOperatorMethods {
		if method == name {
			return true
		}
	}
	return false
}

func isUnaryOperatorMethod(name string) bool {
	for _, method := range unaryOperatorMethods {
		if method == name {
			return true
		}
	}
	return false
}

func looksLikeOperator(fd *ast.FuncDecl, previous *FuncType) bool {
	wantParams := 1
	switch {
	case isBinaryOperatorMethod(fd.Name):
	case isUnaryOperatorMethod(fd.Name):
		wantParams = 0
	default:
		return false
	}
	if fd.Fallible || len(fd.Params) != wantParams || len(fd.ReturnTypes) != 1 {
		return false
	}
	if previous == nil || previous.Fallible || len(previous.Params) != wantParams || len(previous.Returns) != 1 {
		return false
	}
	_, pointer := previous.Receiver.(PointerType)
	return !pointer && !(len(fd.Receiver.Type.Layers) > 0 && fd.Receiver.Type.Layers[0].Pointer)
}

func operatorSlot(methods map[string]*FuncType, name, file string, line int) (key string, previous *FuncType, exists, same bool) {
	for n := 2; ; n++ {
		key = fmt.Sprintf("%s__%d", name, n)
		previous, exists = methods[key]
		if !exists {
			return key, nil, false, false
		}
		if previous.DeclFile == file && previous.DeclLine == line {
			return key, previous, true, true
		}
	}
}

func overloads(t Type, name string) []string {
	methods := MethodsOf(t)
	if methods == nil {
		return nil
	}
	var keys []string
	if _, ok := methods[name]; !ok {
		return nil
	}
	keys = append(keys, name)
	for n := 2; ; n++ {
		key := fmt.Sprintf("%s__%d", name, n)
		if _, ok := methods[key]; !ok {
			return keys
		}
		keys = append(keys, key)
	}
}

func operandFits(param, operand Type) bool {
	if _, bad := operand.(InvalidType); bad {
		return true
	}
	if param.Equals(operand) {
		return true
	}
	if isUntyped(operand) {
		return numericLike(param) && (isFloat(param) || !isUntypedFloat(operand))
	}
	return false
}

func isUntypedFloat(t Type) bool {
	_, ok := t.(UntypedFloatType)
	return ok
}

func (a *Analyser) pickOperator(left Type, method string, right Type) (key string, ambiguous bool) {
	for _, candidate := range overloads(left, method) {
		ft := MethodsOf(left)[candidate]
		if ft == nil || ft.Fallible || len(ft.Params) != 1 || len(ft.Returns) != 1 {
			continue
		}
		if !operandFits(ft.Params[0], right) {
			continue
		}
		if isUntyped(right) && ft.Params[0].Equals(defaultType(right)) {
			return candidate, false
		}
		if key != "" {
			return key, true
		}
		key = candidate
	}
	return key, false
}

func (a *Analyser) operatorCall(expr ast.Node, receiver ast.Expression, method string, args ...ast.Expression) ast.Expression {
	name := &ast.MemberExpr{Object: receiver, Field: method}
	a.at(expr, name)
	call := &ast.CallExpr{Name: name, Args: args}
	a.at(expr, call)
	return call
}

func (a *Analyser) lowerArithmetic(expr *ast.BinaryExpr, left, right Type) (Type, bool) {
	method, ok := binaryOperatorMethods[expr.Operator]
	if !ok {
		return nil, false
	}
	_, leftStruct := structValue(left)
	_, rightStruct := structValue(right)
	if !leftStruct && !rightStruct {
		return nil, false
	}

	var lowered ast.Expression
	switch {
	case leftStruct && len(overloads(left, method)) > 0:
		key, ambiguous := a.pickOperator(left, method, right)
		switch {
		case ambiguous:
			a.errorf(expr, "%s of %s takes %s in more than one declaration, and the operator cannot tell which one to use", method, left, right)
			return InvalidType{}, true
		case key == "":
			a.errorf(expr, "%s has no %s for %s", left, method, right).
				WithHelp("declare func (%s a) %s(%s b) %s", left, method, right, left)
			return InvalidType{}, true
		}
		lowered = a.operatorCall(expr, a.pristine(expr.Left), key, a.pristine(expr.Right))
	case a.hasExtensionNamed(method):
		a.extOperand = right
		lowered = a.operatorCall(expr, a.pristine(expr.Left), method, a.pristine(expr.Right))
	case leftStruct && !a.phantomBuilding:
		a.errorf(expr, "%s has no %s, so it has no operator %s", left, method, expr.Operator).
			WithHelp("declare func (%s a) %s(%s b) %s", left, method, left, left)
		return InvalidType{}, true
	default:
		return nil, false
	}

	result := a.checkLowered(lowered)
	a.extOperand = nil
	expr.Lowered = lowered
	return result, true
}

func (a *Analyser) hasExtensionNamed(name string) bool {
	return len(a.extensionCandidates(name)) > 0
}

func (a *Analyser) lowerUnary(expr *ast.UnaryExpr, value Type) (Type, bool) {
	method, ok := unaryOperatorMethods[expr.Operator]
	if !ok {
		return nil, false
	}
	if _, isStruct := structValue(value); !isStruct {
		return nil, false
	}
	ft := operatorMethod(value, method)
	if ft == nil && !a.hasExtensionNamed(method) {
		if a.phantomBuilding {
			return nil, false
		}
		a.errorf(expr, "%s has no %s, so it has no operator %s", value, method, expr.Operator).
			WithHelp("declare func (%s a) %s() %s", value, method, value)
		return InvalidType{}, true
	}
	if ft != nil && (ft.Fallible || len(ft.Params) != 0 || len(ft.Returns) != 1) {
		a.errorf(expr, "%s of %s has to be func (%s a) %s() %s", method, value, value, method, value)
		return InvalidType{}, true
	}
	lowered := a.operatorCall(expr, a.pristine(expr.Value), method)
	result := a.checkLowered(lowered)
	expr.Lowered = lowered
	return result, true
}

func (a *Analyser) lowerCompound(s *ast.AssignStmt, target, value Type) bool {
	baseOp := s.Op[:len(s.Op)-1]
	if _, ok := binaryOperatorMethods[baseOp]; !ok || len(s.Targets) != 1 {
		return false
	}
	_, targetStruct := structValue(target)
	if !targetStruct {
		return false
	}
	method := binaryOperatorMethods[baseOp]
	if len(overloads(target, method)) == 0 && !a.hasExtensionNamed(method) {
		return false
	}
	if !isPureTarget(s.Targets[0]) {
		a.error(s.Targets[0], "the target of an operator assignment has to be a name or a field: write the full assignment")
		return true
	}
	binary := &ast.BinaryExpr{Left: a.pristine(s.Targets[0]), Operator: baseOp, Right: s.Values[0], OpAt: s.OpAt, OpLen: s.OpLen}
	a.at(s, binary)
	s.Op = "="
	s.Values[0] = binary
	got := a.checkExpr(binary)
	if _, bad := got.(InvalidType); bad {
		return true
	}
	if !a.coerceAt(s.Values, 1, 0, got, target) {
		a.errorf(s.Targets[0], "%s %s %s gives %s, and %s cannot take it", target, baseOp, value, got, target)
	}
	return true
}

func methodOfDecl(methods map[string]*FuncType, fd *ast.FuncDecl) *FuncType {
	ft := methods[fd.Name]
	if ft == nil || ft.Decl == fd || !isOperatorMethodName(fd.Name) {
		return ft
	}
	for n := 2; ; n++ {
		other := methods[fmt.Sprintf("%s__%d", fd.Name, n)]
		if other == nil {
			return ft
		}
		if other.Decl == fd {
			return other
		}
	}
}

func isOperatorMethodName(name string) bool {
	return isBinaryOperatorMethod(name) || isUnaryOperatorMethod(name)
}

func (a *Analyser) extensionOperandFits(c extCandidate, operand Type) bool {
	g := c.sym.Generic
	if g == nil || g.Func == nil || len(g.Func.Params) < 2 {
		return false
	}
	param := a.resolveTypeRef(g.Func, g.Scope, g.Func.Params[1].Type)
	if param == nil {
		return false
	}
	return operandFits(param, operand)
}

func isPureTarget(expr ast.Expression) bool {
	switch e := expr.(type) {
	case *ast.IndexExpr:
		return isPureTarget(e.Array) && isPureTarget(e.Index)
	case *ast.DerefExpr:
		return isPureTarget(e.Value)
	case *ast.MemberExpr:
		return isPureTarget(e.Object)
	}
	return isPureOperand(expr)
}
