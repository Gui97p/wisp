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
