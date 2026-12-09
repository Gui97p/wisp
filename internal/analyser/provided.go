package analyser

import (
	"github.com/Gui97p/wisp/internal/ast"
)

type ProvidedMethod struct {
	Name  string
	Decl  *ast.FuncDecl
	Doc   string
	scope *Scope
}

func (p ProvidedMethod) symbol() *Symbol {
	sym, found := p.scope.Resolve(p.Decl.Name)
	if !found || sym.Generic == nil {
		return nil
	}
	return sym
}

func (a *Analyser) fillProvided(it *InterfaceType, decl *ast.InterfaceDecl, scope *Scope) {
	for _, hidden := range decl.Provided {
		if hasMethodNamed(it.Methods, hidden.MethodOf) {
			a.errorRange(hidden.NameAt, "duplicated method %s in interface %s", hidden.MethodOf, decl.Name)
			continue
		}
		if a.mangled == nil {
			a.mangled = map[string]string{}
		}
		a.mangled[hidden.Name] = hidden.MethodOf
		it.Provided = append(it.Provided, ProvidedMethod{Name: hidden.MethodOf, Decl: hidden, Doc: hidden.Doc, scope: scope})
	}
}

func (i *InterfaceType) providedAll() []ProvidedMethod {
	i.ensure()
	all := append([]ProvidedMethod(nil), i.Provided...)
	if i.Expr != nil {
		walkConstraintAtoms(i.Expr, func(atom *ConstraintExpr) {
			if atom.Iface == nil || atom.Iface.builtin != "" {
				return
			}
			for _, p := range atom.Iface.providedAll() {
				if !hasProvidedNamed(all, p.Name) {
					all = append(all, p)
				}
			}
		})
	}
	return all
}

func hasProvidedNamed(list []ProvidedMethod, name string) bool {
	for _, p := range list {
		if p.Name == name {
			return true
		}
	}
	return false
}

func providedEntry(p ProvidedMethod, receiver Type, module string) *FuncType {
	sym := p.symbol()
	if sym == nil {
		return nil
	}
	line, _ := p.Decl.Position()
	return &FuncType{
		Name: p.Name, Receiver: receiver, Exported: true, Module: module,
		DeclFile: sym.File, DeclLine: line, Decl: p.Decl, GenericMethod: sym,
	}
}

func (a *Analyser) attachProvided(set *ImplSet) {
	methods := MethodsOf(set.typ)
	if methods == nil {
		return
	}
	_, module, _ := methodOwner(set.typ)
	receiver := PointerType{Element: set.typ}
	for _, entry := range set.explicit {
		for _, p := range entry.iface.providedAll() {
			sym := p.symbol()
			if sym == nil {
				continue
			}
			have, exists := methods[p.Name]
			switch {
			case !exists:
				methods[p.Name] = providedEntry(p, receiver, module)
			case have.GenericMethod == sym:
			case have.GenericMethod != nil && have.Decl != nil && have.Decl.MethodOf != "" && have.Decl.Receiver == nil:
				a.errorAtRef(set.node, entry.ref, "%s implements two interfaces that both provide the method %s", elementName(set.typ), p.Name)
			default:
				a.errorAtRef(set.node, entry.ref, "%s declares implements %s, which provides the method %s: %s cannot define it", elementName(set.typ), entry.iface.Name, p.Name, elementName(set.typ)).
					WithHelp("rename the method of %s, or remove it and use the one of %s", elementName(set.typ), entry.iface.Name)
			}
		}
	}
}

func (a *Analyser) opaqueProvided(impl *ImplSet, methods map[string]*FuncType, receiver Type, module string) {
	for _, d := range impl.declared {
		for _, p := range d.providedAll() {
			if _, exists := methods[p.Name]; !exists {
				if entry := providedEntry(p, receiver, module); entry != nil {
					methods[p.Name] = entry
				}
			}
		}
	}
}

func (a *Analyser) checkProvidedClash(decl *ast.InterfaceDecl, it *InterfaceType) {
	owners := map[string]*InterfaceType{}
	for _, own := range it.Provided {
		owners[own.Name] = it
	}
	walkConstraintAtoms(it.Expr, func(atom *ConstraintExpr) {
		if atom.Iface == nil || atom.Iface.builtin != "" {
			return
		}
		for _, p := range atom.Iface.providedAll() {
			if first, seen := owners[p.Name]; seen && first != atom.Iface {
				a.errorf(decl, "%s and %s both provide the method %s", first.Name, atom.Iface.Name, p.Name)
				continue
			}
			owners[p.Name] = atom.Iface
		}
	})
}

func hasFieldNamed(fields []FieldSig, name string) bool {
	for _, f := range fields {
		if f.Name == name {
			return true
		}
	}
	return false
}

func (i *InterfaceType) allFields() []FieldSig {
	i.ensure()
	all := append([]FieldSig(nil), i.Fields...)
	if i.Expr != nil {
		walkConstraintAtoms(i.Expr, func(atom *ConstraintExpr) {
			if atom.Iface == nil || atom.Iface.builtin != "" {
				return
			}
			for _, f := range atom.Iface.allFields() {
				if !hasFieldNamed(all, f.Name) {
					all = append(all, f)
				}
			}
		})
	}
	return all
}

func (i *InterfaceType) hasFields() bool {
	return len(i.allFields()) > 0
}

func (i *InterfaceType) valueless() bool {
	return i.ConstraintOnly() || i.hasFields()
}

func (a *Analyser) fillFields(it *InterfaceType, decl *ast.InterfaceDecl, scope *Scope, file string) {
	it.File = file
	for _, f := range decl.Fields {
		switch {
		case hasFieldNamed(it.Fields, f.Name):
			a.errorRange(f.NameAt, "duplicated field %s in interface %s", f.Name, decl.Name)
			continue
		case hasMethodNamed(it.Methods, f.Name):
			a.errorRange(f.NameAt, "%s is a field and a method of interface %s", f.Name, decl.Name)
			continue
		}
		for _, m := range decl.Provided {
			if m.MethodOf == f.Name {
				a.errorRange(f.NameAt, "%s is a field and a method of interface %s", f.Name, decl.Name)
			}
		}
		t := a.resolveTypeRef(decl, scope, f.Type)
		if t == nil {
			continue
		}
		it.Fields = append(it.Fields, FieldSig{Name: f.Name, Type: t, Doc: f.Doc, File: file, Line: f.NameAt.Line, Col: f.NameAt.Col})
	}
}

func (a *Analyser) checkFieldClash(decl *ast.InterfaceDecl, it *InterfaceType) {
	seen := map[string]FieldSig{}
	for _, f := range it.Fields {
		seen[f.Name] = f
	}
	walkConstraintAtoms(it.Expr, func(atom *ConstraintExpr) {
		if atom.Iface == nil || atom.Iface.builtin != "" {
			return
		}
		for _, f := range atom.Iface.allFields() {
			if first, dup := seen[f.Name]; dup && typeKey(first.Type) != typeKey(f.Type) {
				a.errorf(decl, "the interfaces joined here ask for the field %s with different types: %s and %s", f.Name, first.Type, f.Type)
				continue
			}
			seen[f.Name] = f
		}
	})
}

func (a *Analyser) fieldProblems(t Type, iface *InterfaceType) []string {
	fields := iface.allFields()
	if len(fields) == 0 {
		return nil
	}
	st, isStruct := underlyingOf(unwrapPointer(t)).(*StructType)
	if !isStruct {
		return []string{elementName(t) + " has no fields, and " + iface.Name + " asks for " + fields[0].Name}
	}
	var problems []string
	for _, f := range fields {
		have, found := st.Fields[f.Name]
		switch {
		case !found:
			problems = append(problems, "missing field "+f.Type.String()+" "+f.Name)
		case typeKey(have) != typeKey(f.Type):
			problems = append(problems, "field "+f.Name+" is "+have.String()+", and "+iface.Name+" asks for "+f.Type.String())
		case !FieldAccessible(st, f.Name, iface.File):
			problems = append(problems, "field "+f.Name+" cannot be reached by the code of "+iface.Name+": write public, or internal, in front of it")
		}
	}
	return problems
}
