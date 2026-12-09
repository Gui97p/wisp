package analyser

import (
	"fmt"
	"sort"

	"github.com/Gui97p/wisp/internal/ast"
)

func count(n int, noun string) string {
	if n == 1 {
		return "1 " + noun
	}
	return fmt.Sprintf("%d %ss", n, noun)
}

func singleInvalid(types []Type) bool {
	if len(types) != 1 {
		return false
	}
	_, bad := types[0].(InvalidType)
	return bad
}

func (a *Analyser) nonStructMember(expr *ast.MemberExpr, objType Type) {
	names := []string{}
	for name := range MethodsOf(objType) {
		names = append(names, name)
	}
	sort.Strings(names)

	kind := ""
	if named, isNamed := objType.(NamedType); isNamed && named.Enum {
		kind = "enum "
	}
	if a.callee == expr {
		d := a.errorf(expr, "%s%s has no method %s", kind, objType.String(), expr.Field)
		a.suggest(d, expr.Field, names)
		a.importHint(d, expr.Field, objType)
		return
	}
	if kind != "" {
		a.suggest(a.errorf(expr, "enum %s has no field or method %s", objType.String(), expr.Field), expr.Field, names)
		return
	}
	a.suggest(a.errorf(expr, "%s is not a struct, so it has no field %s", objType.String(), expr.Field), expr.Field, names)
}

func isSliceView(t Type) bool {
	_, isSpan := underlyingOf(t).(SpanType)
	return isSpan
}

func fieldNames(st *StructType) []string {
	names := append([]string{}, st.Order...)
	sort.Strings(names)
	return names
}
