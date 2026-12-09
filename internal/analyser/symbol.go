package analyser

import (
	"path/filepath"
	"slices"
)

type SymbolKind int

const (
	VAR SymbolKind = iota
	CONST
	PARAM
	FUNC
	STRUCT
	TYPE
	MODULE
	INTERFACE
	HANDLE
)

func (s SymbolKind) String() string {
	switch s {
	case VAR:
		return "variable"
	case CONST:
		return "constant"
	case PARAM:
		return "parameter"
	case FUNC:
		return "function"
	case STRUCT:
		return "struct"
	case TYPE:
		return "type"
	case MODULE:
		return "module"
	case INTERFACE:
		return "interface"
	case HANDLE:
		return "static for variable"
	default:
		return "unknown"
	}
}

type Symbol struct {
	Name string
	Type Type
	Kind SymbolKind

	Line   int
	Col    int
	File   string
	Module string

	Const  *ConstValue
	Global bool
	CName  string
	Extern bool
	Doc    string

	ScopeDir string
	Private  bool
	Emit     string

	ImportPath string

	MustUse  bool
	Used     bool
	Started  bool
	Replaced bool

	Deprecated *string

	Generic *GenericDecl
	Ext     *ExtInfo
	Handle  *compHandle
	Builtin bool
	Phantom string
	Shared  bool
}

func (s *Symbol) EmitName() string {
	if s.Emit != "" {
		return s.Emit
	}
	return s.Name
}

type Scope struct {
	parent  *Scope
	symbols map[string]*Symbol
	lambda  bool
	shadow  bool
	sample  bool

	extensions   map[string][]*Symbol
	privates     map[string]map[string]*Symbol
	privateFiles map[string]int
	file         *string
}

func NewScope(parent *Scope) *Scope {
	return &Scope{
		parent:  parent,
		symbols: make(map[string]*Symbol),
	}
}

func (s *Scope) Define(symbol *Symbol) bool {
	if _, ok := s.symbols[symbol.Name]; ok {
		return false
	}
	s.symbols[symbol.Name] = symbol
	return true
}

func (s *Scope) Resolve(name string) (*Symbol, bool) {
	if s.privates != nil && s.file != nil && *s.file != "" {
		if symbol, ok := s.privates[filepath.Clean(*s.file)][name]; ok {
			return symbol, true
		}
	}
	if symbol, ok := s.symbols[name]; ok {
		return symbol, true
	}
	if s.parent != nil {
		return s.parent.Resolve(name)
	}
	return nil, false
}

func (s *Scope) captures(name string, module *Scope) bool {
	crossed := false
	for scope := s; scope != nil; scope = scope.parent {
		if _, ok := scope.symbols[name]; ok {
			return crossed && scope != module
		}
		if scope.lambda {
			crossed = true
		}
	}
	return false
}

func (s *Scope) Depths() map[*Symbol]int {
	depths := map[*Symbol]int{}
	seen := map[string]bool{}
	depth := 0
	for scope := s; scope != nil; scope = scope.parent {
		for name, sym := range scope.symbols {
			if seen[name] {
				continue
			}
			seen[name] = true
			depths[sym] = depth
		}
		depth++
	}
	return depths
}

func (s *Scope) Visible() []*Symbol {
	seen := map[string]bool{}
	var out []*Symbol
	for scope := s; scope != nil; scope = scope.parent {
		if scope.privates != nil && scope.file != nil && *scope.file != "" {
			for name, sym := range scope.privates[filepath.Clean(*scope.file)] {
				if !seen[name] {
					seen[name] = true
					out = append(out, sym)
				}
			}
		}
		for name, sym := range scope.symbols {
			if seen[name] {
				continue
			}
			seen[name] = true
			out = append(out, sym)
		}
	}
	return out
}

func (s *Scope) BindFile(file *string) (restore func()) {
	saved := s.file
	s.file = file
	return func() { s.file = saved }
}

func (s *Scope) bindFiles(file *string) (restore func()) {
	var restores []func()
	for scope := s; scope != nil; scope = scope.parent {
		if scope.privates != nil || scope == s {
			restores = append(restores, scope.BindFile(file))
		}
	}
	return func() {
		for _, restore := range slices.Backward(restores) {
			restore()
		}
	}
}

func (s *Scope) BoundFile() string {
	if s.file == nil {
		return ""
	}
	return *s.file
}

func (s *Scope) hasPrivate(name string) bool {
	return s.privateFiles[name] > 0
}

func (s *Scope) addPrivate(sym *Symbol) {
	if s.privates == nil {
		s.privates = map[string]map[string]*Symbol{}
		s.privateFiles = map[string]int{}
	}
	file := filepath.Clean(sym.File)
	if s.privates[file] == nil {
		s.privates[file] = map[string]*Symbol{}
	}
	s.privates[file][sym.Name] = sym
	s.privateFiles[sym.Name]++
}

func (s *Scope) topLevel(name, file string) (*Symbol, bool) {
	if sym, ok := s.privates[filepath.Clean(file)][name]; ok {
		return sym, true
	}
	sym, ok := s.symbols[name]
	return sym, ok
}

func (s *Scope) MarkShadow() { s.shadow = true }

func (s *Scope) MarkSample() { s.sample = true }

func (s *Scope) Rank() int {
	rank := 0
	for scope := s; scope != nil; scope = scope.parent {
		if scope.shadow {
			return 2
		}
		if scope.sample {
			rank = 1
		}
	}
	return rank
}
