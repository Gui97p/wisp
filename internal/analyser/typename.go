package analyser

import (
	"fmt"

	"github.com/Gui97p/wisp/internal/ast"
)

func (a *Analyser) checkTypeName(expr *ast.CallExpr) Type {
	text := PrimitiveType{Name: "string"}

	if len(expr.Args) != 1 {
		a.errorf(expr, "typeName expects 1 argument, got %d", len(expr.Args))
		a.evalArgTypes(expr)
		return text
	}

	named := a.typeOperand(expr.Args[0])
	if named == nil {
		named = a.checkExpr(expr.Args[0])
	}
	switch named.(type) {
	case InvalidType:
		return text
	case AnyType, VoidType, ImplicitEnumType:
		a.errorf(expr, "typeName cannot name %s", named.String()).
			WithHelp("a value of type any holds a type that is only known at run time: use match type to tell them apart")
		return text
	}

	a.info.TypeNames[expr] = qualifiedTypeName(named)
	return text
}

func qualifiedTypeName(t Type) string {
	switch v := t.(type) {
	case NamedType:
		if v.Module != "" {
			return v.Module + "." + v.Name
		}
	case *StructType:
		if v.Module != "" {
			return v.Module + "." + v.Name
		}
	case PointerType:
		prefix := "*"
		if v.Nullable {
			prefix = "?*"
		}
		return prefix + qualifiedTypeName(v.Element)
	case SpanType:
		return "[]" + qualifiedTypeName(v.Element)
	case ArrayType:
		return fmt.Sprintf("[%d]%s", v.Size, qualifiedTypeName(v.Element))
	}
	return t.String()
}

func (a *Analyser) checkMemberCount(expr *ast.CallExpr) Type {
	count := PrimitiveType{Name: "int"}

	if len(expr.Args) != 1 {
		a.errorf(expr, "memberCount expects 1 argument, got %d", len(expr.Args))
		a.evalArgTypes(expr)
		return count
	}

	counted := a.typeOperand(expr.Args[0])
	if counted == nil {
		counted = a.checkExpr(expr.Args[0])
	}
	if _, bad := counted.(InvalidType); bad {
		return count
	}
	named, ok := counted.(NamedType)
	if !ok || !named.Enum {
		a.errorf(expr, "memberCount counts the members of an enum, got %s", counted.String())
		return count
	}
	a.info.LayoutValues[expr] = len(named.MemberOrder)
	return count
}
