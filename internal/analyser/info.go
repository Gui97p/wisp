package analyser

import (
	"fmt"

	"github.com/Gui97p/wisp/internal/ast"
	"github.com/Gui97p/wisp/internal/diag"
)

type Info struct {
	Module             *Scope
	VarTypes           map[ast.Node][]Type
	VarSymbols         map[ast.Node][]*Symbol
	Types              map[ast.Expression]Type
	CallReturns        map[*ast.CallExpr][]Type
	FuncReturns        map[*ast.FuncDecl][]Type
	ErrorReturns       map[*ast.ReturnStmt]bool
	ErrorLiterals      map[*ast.CallExpr]*ErrorLiteral
	Idents             map[*ast.IdentLiteral]*Symbol
	Members            map[*ast.MemberExpr]*MemberInfo
	GenericFuncs       map[*ast.GenericExpr]*Symbol
	IfaceConversions   map[*ast.CastExpr]*IfaceConversion
	MethodCalls        map[*ast.CallExpr]*MethodCall
	Extensions         map[*ast.CallExpr]*Symbol
	MethodVisible      map[*ast.FuncDecl]bool
	UntilSeesBody      map[*ast.LoopStmt]bool
	EnumValues         map[ast.Expression]EnumValue
	Scopes             map[ast.Node]*Scope
	ScopeFiles         map[ast.Node]string
	PartExports        map[string][]string
	SizeOf             map[*ast.CallExpr]Type
	ConstValues        map[ast.Expression]ConstValue
	Folds              map[ast.Expression]ConstValue
	Inlines            map[*ast.CallExpr]*InlineCall
	InlineReturns      map[*ast.ReturnStmt]*InlineCall
	InlinePropagates   map[*ast.PropagateExpr]*InlineCall
	ConstRefs          map[*ast.ConstRef]ConstRefInfo
	Boxes              map[ast.Expression]Type
	SpreadTypes        map[ast.Expression][]Type
	SpreadBoxes        map[ast.Expression][]Type
	DynamicImpls       []*IfaceConversion
	TypeCases          map[*ast.BinaryExpr]*TypeCase
	Narrowed           map[*Symbol]*Symbol
	CastSites          map[*ast.ConvExpr]CastSite
	StaticAbsent       map[*ast.ConvExpr]bool
	AssertMessages     map[*ast.PropagateExpr]string
	SwitchValues       map[*ast.SwitchExpr][]Type
	BlockValues        map[*ast.BlockExpr][]Type
	Variants           map[ast.Expression]*VariantInfo
	SumTests           map[*ast.BinaryExpr]*SumTest
	Natives            map[*ast.NativeStmt]*NativeInfo
	LayoutValues       map[*ast.CallExpr]int
	TypeNames          map[*ast.CallExpr]string
	Statics            map[*ast.BlockExpr]ConstValue
	StaticAsserts      map[*ast.CallExpr]bool
	FormatSites        []FormatSite
	FormatLiterals     []ast.Position
	FormatLiteralFiles []string
}

type VariantInfo struct {
	Sum     *StructType
	Variant SumVariant
}

type SumTest struct {
	Sum     *StructType
	Variant SumVariant
	Subject ast.Expression
}

type TypeCase struct {
	Type  Type
	Group bool
	Iface *InterfaceType

	Dynamic *InterfaceType
}

type VtableEntry struct {
	Owner  string
	Module string
	Name   string
}

type IfaceConversion struct {
	Iface   *InterfaceType
	From    PointerType
	Entries []VtableEntry
}

func NewInfo() *Info {
	return &Info{
		VarTypes:         make(map[ast.Node][]Type),
		ConstValues:      make(map[ast.Expression]ConstValue),
		Folds:            make(map[ast.Expression]ConstValue),
		Inlines:          make(map[*ast.CallExpr]*InlineCall),
		InlineReturns:    make(map[*ast.ReturnStmt]*InlineCall),
		InlinePropagates: make(map[*ast.PropagateExpr]*InlineCall),
		ConstRefs:        make(map[*ast.ConstRef]ConstRefInfo),
		SizeOf:           make(map[*ast.CallExpr]Type),
		VarSymbols:       make(map[ast.Node][]*Symbol),
		Types:            make(map[ast.Expression]Type),
		CallReturns:      make(map[*ast.CallExpr][]Type),
		FuncReturns:      make(map[*ast.FuncDecl][]Type),
		ErrorReturns:     make(map[*ast.ReturnStmt]bool),
		ErrorLiterals:    make(map[*ast.CallExpr]*ErrorLiteral),
		Idents:           make(map[*ast.IdentLiteral]*Symbol),
		Members:          make(map[*ast.MemberExpr]*MemberInfo),
		MethodCalls:      make(map[*ast.CallExpr]*MethodCall),
		Extensions:       make(map[*ast.CallExpr]*Symbol),
		MethodVisible:    make(map[*ast.FuncDecl]bool),
		UntilSeesBody:    make(map[*ast.LoopStmt]bool),
		EnumValues:       make(map[ast.Expression]EnumValue),
		Scopes:           make(map[ast.Node]*Scope),
		ScopeFiles:       make(map[ast.Node]string),
		PartExports:      make(map[string][]string),
		Boxes:            make(map[ast.Expression]Type),
		SpreadTypes:      make(map[ast.Expression][]Type),
		SpreadBoxes:      make(map[ast.Expression][]Type),
		TypeCases:        make(map[*ast.BinaryExpr]*TypeCase),
		Narrowed:         make(map[*Symbol]*Symbol),
		CastSites:        make(map[*ast.ConvExpr]CastSite),
		StaticAbsent:     make(map[*ast.ConvExpr]bool),
		AssertMessages:   make(map[*ast.PropagateExpr]string),
		SwitchValues:     make(map[*ast.SwitchExpr][]Type),
		BlockValues:      make(map[*ast.BlockExpr][]Type),
		GenericFuncs:     make(map[*ast.GenericExpr]*Symbol),
		IfaceConversions: make(map[*ast.CastExpr]*IfaceConversion),
		Variants:         make(map[ast.Expression]*VariantInfo),
		Natives:          make(map[*ast.NativeStmt]*NativeInfo),
		LayoutValues:     make(map[*ast.CallExpr]int),
		TypeNames:        make(map[*ast.CallExpr]string),
		Statics:          make(map[*ast.BlockExpr]ConstValue),
		StaticAsserts:    make(map[*ast.CallExpr]bool),
		SumTests:         make(map[*ast.BinaryExpr]*SumTest),
	}
}

type EnumValue struct {
	Type  NamedType
	Name  string
	Value int64
}

type MethodCall struct {
	Iface           *InterfaceType
	Slot            int
	Owner           string
	Module          string
	Func            *FuncType
	PointerReceiver bool
	ObjectIsPointer bool
	Receiver        ast.Expression
}

type MemberKind int

const (
	MemberField MemberKind = iota
	MemberModule
	MemberErrorField
	MemberEnum
	MemberVariant
)

type MemberInfo struct {
	Kind      MemberKind
	Struct    *StructType
	ByPointer bool
}

type ErrorLiteral struct {
	Domain  string
	Code    int64
	Message string
	File    string
	Line    int
	Col     int
	EndLine int
	EndCol  int
	Block   string
}

func (i *Info) RenderErrorBlocks(buffers map[string][]byte) {
	for _, lit := range i.ErrorLiterals {
		source, ok := buffers[lit.File]
		if !ok {
			continue
		}
		header := fmt.Sprintf("error[%s]: %s", lit.Domain, lit.Message)
		if lit.Domain == "" {
			header = fmt.Sprintf("error: %s", lit.Message)
		}
		lit.Block = diag.RuntimeBlock(header, lit.File, source, lit.Line, lit.Col, lit.EndLine, lit.EndCol, "raised here")
	}
}

type CastSite struct {
	Interface string
	Target    string
}

func (c CastSite) Message() string {
	return fmt.Sprintf("this %s does not hold a %s", c.Interface, c.Target)
}
