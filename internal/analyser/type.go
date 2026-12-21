package analyser

import (
	"fmt"
	"strings"

	"github.com/Gui97p/wisp/internal/ast"
)

type Type interface {
	String() string
	Equals(Type) bool
}

type InvalidType struct {
	Name string
}

func (t InvalidType) String() string {
	if t.Name != "" {
		return t.Name
	}
	return "<invalid>"
}

func (InvalidType) Equals(other Type) bool {
	return true
}

type PrimitiveType struct {
	Name string
}

func (p PrimitiveType) String() string {
	return p.Name
}

func (p PrimitiveType) Equals(other Type) bool {
	if u, ok := other.(UntypedIntType); ok {
		if p.Name == "char" {
			return u.Char
		}
		return isNumeric(p)
	}
	if _, ok := other.(UntypedFloatType); ok {
		return isFloatName(p.Name)
	}
	o, ok := other.(PrimitiveType)
	if !ok {
		return false
	}
	return p.Name == o.Name
}

type PointerType struct {
	Element  Type
	Nullable bool
}

func (p PointerType) String() string {
	if p.Nullable {
		return "?*" + p.Element.String()
	}
	return "*" + p.Element.String()
}

func (p PointerType) Equals(other Type) bool {
	if _, ok := other.(NullType); ok {
		return p.Nullable
	}
	o, ok := other.(PointerType)
	if !ok || p.Nullable != o.Nullable {
		return false
	}
	if _, isVoid := p.Element.(VoidType); isVoid {
		return true
	}
	if _, isVoid := o.Element.(VoidType); isVoid {
		return true
	}
	return p.Element.Equals(o.Element)
}

type AnyType struct{}

func (AnyType) String() string {
	return "any"
}

func (AnyType) Equals(other Type) bool {
	return true
}

type BoxedType struct{}

func (BoxedType) String() string {
	return "any"
}

func (BoxedType) Equals(other Type) bool {
	_, ok := other.(BoxedType)
	return ok
}

type UntypedIntType struct {
	Char bool
}

var charType = PrimitiveType{Name: "char"}

func isUntypedChar(t Type) bool {
	u, ok := t.(UntypedIntType)
	return ok && u.Char
}

func isCharType(t Type) bool {
	p, ok := definedBase(t).(PrimitiveType)
	return ok && p.Name == "char"
}

func (u UntypedIntType) String() string {
	if u.Char {
		return "untyped char"
	}
	return "untyped int"
}
func (u UntypedIntType) Equals(other Type) bool {
	if isCharType(other) {
		return u.Char
	}
	if nt, ok := other.(NamedType); ok {
		return isNumeric(nt.Underlying)
	}
	return isNumeric(other)
}

type UntypedFloatType struct{}

func (UntypedFloatType) String() string {
	return "untyped float"
}
func (UntypedFloatType) Equals(other Type) bool {
	switch other.(type) {
	case UntypedFloatType, UntypedIntType:
		return true
	}
	if nt, ok := other.(NamedType); ok {
		return isFloat(nt.Underlying)
	}
	p, ok := other.(PrimitiveType)
	if !ok {
		return false
	}
	return isFloatName(p.Name)
}

type AnonType struct{}

func (AnonType) String() string {
	return ".{...}"
}

func (AnonType) Equals(other Type) bool {
	_, ok := other.(AnonType)
	return ok
}

type NullType struct{}

func (NullType) String() string {
	return "null"
}

func (NullType) Equals(other Type) bool {
	switch o := other.(type) {
	case PointerType:
		return o.Nullable
	case *FuncType:
		return o.Nullable
	case NamedType:
		_, isFunc := o.Underlying.(*FuncType)
		return isFunc && o.Nullable
	case *StructType:
		return o.Optional != nil
	case ErrorType:
		return true
	}
	return false
}

type VoidType struct{}

func (VoidType) String() string {
	return "void"
}
func (VoidType) Equals(other Type) bool {
	_, ok := other.(VoidType)
	return ok
}

type ArrayType struct {
	Element Type
	Size    int64
}

func (a ArrayType) String() string {
	return fmt.Sprintf("[%d]%s", a.Size, a.Element)
}

func (a ArrayType) Equals(other Type) bool {
	o, ok := other.(ArrayType)
	if !ok {
		return false
	}
	return a.Size == o.Size && a.Element.Equals(o.Element)
}

type SpanType struct {
	Element Type
}

func (s SpanType) String() string {
	return "[]" + s.Element.String()
}

func (s SpanType) Equals(other Type) bool {
	o, ok := other.(SpanType)
	if !ok {
		return false
	}
	return s.Element.Equals(o.Element)
}

type NamedType struct {
	Name        string
	Underlying  Type
	Methods     map[string]*FuncType
	Enum        bool
	Module      string
	Dir         string
	Exported    bool
	Members     map[string]int64
	MemberNotes map[string][]ResolvedNote
	MemberOrder []string
	MemberDocs  map[string]string
	Nullable    bool
	Instance    *InstanceInfo
	Impl        *ImplSet
	Opaque      bool
	Ordered     bool
}

type ImplicitEnumType struct {
	Name string
}

func (i ImplicitEnumType) String() string {
	return "." + i.Name
}

func (ImplicitEnumType) Equals(other Type) bool {
	_, ok := other.(ImplicitEnumType)
	return ok
}

func (n NamedType) String() string {
	if n.Nullable {
		return "?" + n.Name
	}
	return n.Name
}

func (n NamedType) Equals(other Type) bool {
	if _, ok := other.(UntypedIntType); ok {
		return isNumeric(n.Underlying)
	}
	if _, ok := other.(UntypedFloatType); ok {
		return isFloat(n.Underlying)
	}

	if ft, isFunc := n.Underlying.(*FuncType); isFunc {
		switch o := other.(type) {
		case *FuncType:
			return n.Nullable == o.Nullable && ft.sameSignature(o)
		case NullType:
			return n.Nullable
		}
	}

	o, ok := other.(NamedType)
	return ok && n.Name == o.Name && n.Nullable == o.Nullable
}

type StructType struct {
	Name            string
	Opaque          bool
	Fields          map[string]Type
	Order           []string
	Methods         map[string]*FuncType
	FieldDocs       map[string]string
	FieldDirs       map[string]string
	FieldFiles      map[string]string
	FieldModuleOnly map[string]bool
	ModuleFiles     map[string]bool
	Module          string
	Dir             string
	Exported        bool
	Optional        Type
	Sum             *SumInfo
	layout          *StructLayout
	complete        bool
	Packed          bool
	Note            bool
	Notes           map[string][]ResolvedNote
	PayloadOf       *StructType
	PayloadVariant  string

	key        string
	Instance   *InstanceInfo
	Impl       *ImplSet
	methodInit func()
}

type SumVariant struct {
	Name    string
	Tag     int64
	Payload *StructType
	Empty   *StructType
	Field   string
}

func (v SumVariant) PayloadType() *StructType {
	if v.Payload != nil {
		return v.Payload
	}
	return v.Empty
}

type SumInfo struct {
	Variants []SumVariant
	ByName   map[string]int
	Notes    map[string][]ResolvedNote
}

func (s *SumInfo) Find(name string) (SumVariant, bool) {
	i, ok := s.ByName[name]
	if !ok {
		return SumVariant{}, false
	}
	return s.Variants[i], true
}

func (s *StructType) String() string {
	return s.Name
}

func (s *StructType) Equals(other Type) bool {
	o, ok := other.(*StructType)
	if !ok {
		return false
	}
	if s.key != "" || o.key != "" {
		return s.key == o.key
	}
	return s.Name == o.Name
}

type FuncType struct {
	Name          string
	Params        []Type
	ParamNames    []string
	ReceiverName  string
	Returns       []Type
	Variadic      bool
	CVariadic     bool
	Fallible      bool
	Receiver      Type
	Exported      bool
	InternalDir   string
	Private       bool
	Module        string
	DeclFile      string
	DeclLine      int
	Decl          *ast.FuncDecl
	Scope         *Scope
	Inline        bool
	Nullable      bool
	Template      *MethodTemplate
	Generic       *InstanceInfo
	Source        string
	Iface         *InterfaceType
	Slot          int
	GenericMethod *Symbol
	Unsatisfied   bool
}

func (f *FuncType) String() string {
	var b strings.Builder
	if f.Nullable {
		b.WriteString("?")
	}
	b.WriteString("func ")
	b.WriteString(f.Name)
	b.WriteRune('(')
	for i, tp := range f.Params {
		b.WriteString(tp.String())
		if i != len(f.Params)-1 {
			b.WriteString(", ")
		}
	}
	b.WriteRune(')')

	b.WriteString(" ")
	if f.Fallible {
		b.WriteString("!")
	}
	b.WriteString("(")
	for i, tp := range f.Returns {
		b.WriteString(tp.String())
		if i != len(f.Returns)-1 {
			b.WriteString(", ")
		}
	}
	b.WriteRune(')')

	return b.String()
}

func (f *FuncType) Equals(other Type) bool {
	if _, ok := other.(NullType); ok {
		return f.Nullable
	}
	if nt, isNamed := other.(NamedType); isNamed {
		if of, ok := nt.Underlying.(*FuncType); ok {
			return f.Nullable == nt.Nullable && f.sameSignature(of)
		}
	}
	o, ok := other.(*FuncType)
	if !ok || f.Nullable != o.Nullable {
		return false
	}
	return f.sameSignature(o)
}

func (f *FuncType) sameSignature(o *FuncType) bool {
	if len(f.Params) != len(o.Params) || len(f.Returns) != len(o.Returns) || f.Fallible != o.Fallible {
		return false
	}
	for i := range f.Params {
		if !f.Params[i].Equals(o.Params[i]) {
			return false
		}
	}
	for i := range f.Returns {
		if !f.Returns[i].Equals(o.Returns[i]) {
			return false
		}
	}
	return true
}

type FallibleType struct {
	Values []Type
}

func (f FallibleType) String() string {
	switch len(f.Values) {
	case 0:
		return "!"
	case 1:
		return "!" + f.Values[0].String()
	}

	parts := make([]string, len(f.Values))
	for i, v := range f.Values {
		parts[i] = v.String()
	}
	return "!(" + strings.Join(parts, ", ") + ")"
}

func (f FallibleType) Equals(other Type) bool {
	o, ok := other.(FallibleType)
	if !ok || len(f.Values) != len(o.Values) {
		return false
	}
	for i := range f.Values {
		if !f.Values[i].Equals(o.Values[i]) {
			return false
		}
	}
	return true
}

type ErrorType struct{}

func (ErrorType) String() string {
	return "Error"
}

func (ErrorType) Equals(other Type) bool {
	switch other.(type) {
	case ErrorType, NullType:
		return true
	}
	return false
}

var errorFields = map[string]Type{
	"domain":  PrimitiveType{Name: "string"},
	"code":    PrimitiveType{Name: "int"},
	"message": PrimitiveType{Name: "string"},
	"file":    PrimitiveType{Name: "string"},
	"line":    PrimitiveType{Name: "int"},
}

var primitives = map[string]bool{
	"int": true, "int8": true, "int16": true, "int32": true, "int64": true,
	"uint": true, "uint8": true, "uint16": true, "uint32": true, "uint64": true, "char": true,
	"float": true, "float32": true, "float64": true,
	"string": true,
	"bool":   true,
}

func MethodsOf(t Type) map[string]*FuncType {
	if pt, ok := t.(PointerType); ok {
		t = pt.Element
	}
	switch tt := t.(type) {
	case *StructType:
		if tt.methodInit != nil {
			init := tt.methodInit
			tt.methodInit = nil
			init()
		}
		return tt.Methods
	case NamedType:
		return tt.Methods
	case *InterfaceType:
		return tt.methodTable()
	default:
		return nil
	}
}

func typeDir(t Type) string {
	if pt, ok := t.(PointerType); ok {
		t = pt.Element
	}
	switch tt := t.(type) {
	case *StructType:
		return tt.Dir
	case NamedType:
		return tt.Dir
	}
	return ""
}

func methodOwner(t Type) (name, module string, exported bool) {
	if pt, ok := t.(PointerType); ok {
		t = pt.Element
	}
	switch tt := t.(type) {
	case *StructType:
		return tt.Name, tt.Module, tt.Exported
	case NamedType:
		return tt.Name, tt.Module, tt.Exported
	case *InterfaceType:
		return tt.Name, tt.Module, true
	}
	return "", "", false
}

func instanceStruct(t Type) (*StructType, bool) {
	if pt, ok := t.(PointerType); ok {
		t = pt.Element
	}
	st, ok := t.(*StructType)
	return st, ok && st.Instance != nil
}

func isString(t Type) bool {
	p, ok := t.(PrimitiveType)
	if !ok {
		return false
	}
	return p.Name == "string"
}

func isByte(t Type) bool {
	p, ok := t.(PrimitiveType)
	if !ok {
		return false
	}
	return p.Name == "uint8"
}

func isNumeric(t Type) bool {
	return isInteger(t) || isFloat(t)
}

func definedBase(t Type) Type {
	if nt, ok := t.(NamedType); ok && !nt.Enum {
		return underlyingOf(nt)
	}
	return t
}

func isInteger(t Type) bool {
	t = definedBase(t)
	if _, ok := t.(UntypedIntType); ok {
		return true
	}
	p, ok := t.(PrimitiveType)
	if !ok {
		return false
	}
	switch p.Name {
	case "int", "int8", "int16", "int32", "int64",
		"uint", "uint8", "uint16", "uint32", "uint64":
		return true
	}
	return false
}

func isFloat(t Type) bool {
	t = definedBase(t)
	if _, ok := t.(UntypedFloatType); ok {
		return true
	}
	p, ok := t.(PrimitiveType)
	if !ok {
		return false
	}
	return isFloatName(p.Name)
}

func isFloatName(name string) bool {
	return name == "float" || name == "float32" || name == "float64"
}

func isAddressable(expr ast.Expression) bool {
	switch expr.(type) {
	case *ast.IdentLiteral, *ast.MemberExpr, *ast.IndexExpr, *ast.DerefExpr:
		return true
	default:
		return false
	}
}

func sliceable(expr ast.Expression) bool {
	if _, literal := expr.(*ast.ArrayLiteral); literal {
		return true
	}
	return isAddressable(expr)
}

func (ft *FuncType) label() string {
	if ft.Source != "" {
		return ft.Source
	}
	return ft.Name
}
