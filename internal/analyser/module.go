package analyser

import (
	"fmt"
	"maps"
	"path/filepath"
	"sort"
	"strings"

	"github.com/Gui97p/wisp/internal/ast"
	"github.com/Gui97p/wisp/internal/folders"
)

type ModuleInfo struct {
	Exports    map[string]*Symbol
	Extensions map[string]*Symbol
	Pending    bool
	Doc        string

	own   map[string]*Symbol
	Parts []*ModuleInfo
	Entry *ModuleInfo
}

func (m *ModuleInfo) Replace(exports map[string]*Symbol) {
	m.own = make(map[string]*Symbol, len(exports))
	maps.Copy(m.own, exports)
	m.refresh()
	if m.Entry != nil {
		m.Entry.refresh()
	}
}

func (m *ModuleInfo) refresh() {
	if m.Exports == nil {
		m.Exports = make(map[string]*Symbol, len(m.own))
	}
	clear(m.Exports)
	clear(m.Extensions)
	place := func(name string, sym *Symbol, own bool) {
		if sym.Ext != nil {
			if m.Extensions == nil {
				m.Extensions = map[string]*Symbol{}
			}
			m.Extensions[name] = sym
			return
		}
		if _, taken := m.Exports[name]; own || !taken {
			m.Exports[name] = sym
		}
	}
	for name, sym := range m.own {
		place(name, sym, true)
	}
	for _, part := range m.Parts {
		for name, sym := range part.own {
			place(name, sym, false)
		}
	}
}

func infoFor(exports map[string]*ModuleInfo, path string) *ModuleInfo {
	info, ok := exports[path]
	if !ok {
		info = &ModuleInfo{Exports: map[string]*Symbol{}}
		exports[path] = info
	}
	return info
}

func LinkPackage(exports map[string]*ModuleInfo, entry string, parts []string) {
	entryInfo := infoFor(exports, entry)
	entryInfo.Parts = entryInfo.Parts[:0]
	for _, part := range parts {
		partInfo := infoFor(exports, part)
		partInfo.Entry = entryInfo
		entryInfo.Parts = append(entryInfo.Parts, partInfo)
	}
}

func (a *Analyser) Exports() map[string]*Symbol {
	if a.exports != nil {
		return a.exports
	}
	return a.buildExports(false)
}

func (a *Analyser) checkPartConflicts() {
	if len(a.parts) == 0 {
		return
	}

	owners := map[string]string{}
	for name := range a.exports {
		owners[name] = a.module
	}
	for _, part := range a.parts {
		info, ok := a.modules[part]
		if !ok {
			continue
		}
		names := make([]string, 0, len(info.own))
		for name := range info.own {
			names = append(names, name)
		}
		sort.Strings(names)

		var visible []string
		for _, name := range names {
			if other, taken := owners[name]; taken {
				file, line, col := a.entryPosition(other, name)
				a.errors.Add(file, line, col, line, col+len(name), "%s is public in %s and in %s", name, part, other)
				continue
			}
			owners[name] = part
			visible = append(visible, name)
		}
		a.info.PartExports[part] = visible
	}
}

func (a *Analyser) buildExports(quiet bool) map[string]*Symbol {
	exports := map[string]*Symbol{}

	reach := ast.ReachNone
	add := func(node ast.Node, name string, sym *Symbol) {
		if reach != ast.ReachNone {
			sym.ScopeDir = reachDir(reach, sym.File)
		}
		if _, exists := exports[name]; exists {
			if !quiet {
				a.errorf(node, "%s already declared in the public scope", name)
			}
			return
		}
		exports[name] = sym
	}

	for _, d := range a.program.Declarations {
		a.currentFile = a.declFiles[d]
		reach = declReach(d)
		switch decl := d.(type) {
		case *ast.FuncDecl:
			if decl.Receiver != nil || !decl.Exported {
				continue
			}
			if sym, ok := a.scope.Resolve(decl.Name); ok {
				add(decl, decl.Name, sym)
			}
		case *ast.StructDecl:
			if !decl.Exported {
				continue
			}
			if sym, ok := a.scope.Resolve(decl.Name); ok {
				add(decl, decl.Name, sym)
			}
		case *ast.TypeDecl:
			if !decl.Exported {
				continue
			}
			if sym, ok := a.scope.Resolve(decl.Name); ok {
				add(decl, decl.Name, sym)
			}
		case *ast.InterfaceDecl:
			if !decl.Exported {
				continue
			}
			if sym, ok := a.scope.Resolve(decl.Name); ok {
				add(decl, decl.Name, sym)
			}
		case *ast.ConstDecl:
			if !decl.Exported {
				continue
			}
			for _, v := range decl.Vars {
				if sym, ok := a.scope.Resolve(v.Name); ok {
					add(decl, v.Name, sym)
				}
			}
		case *ast.VarDecl:
			if !decl.Exported {
				continue
			}
			for _, v := range decl.Vars {
				if sym, ok := a.scope.Resolve(v.Name); ok {
					add(decl, v.Name, sym)
				}
			}
		}
	}

	return exports
}

func declReach(d ast.Declaration) int {
	switch decl := d.(type) {
	case *ast.FuncDecl:
		return decl.Reach
	case *ast.StructDecl:
		return decl.Reach
	case *ast.TypeDecl:
		return decl.Reach
	case *ast.InterfaceDecl:
		return decl.Reach
	case *ast.ConstDecl:
		return decl.Reach
	case *ast.VarDecl:
		return decl.Reach
	}
	return ast.ReachNone
}

func MethodAccessible(recv Type, ft *FuncType, module, file string) bool {
	_, _, ownerExported := methodOwner(recv)
	if ft.Module == module {
		return true
	}
	if !(ft.Exported && ownerExported) {
		return false
	}
	return ft.InternalDir == "" || insideDir(file, ft.InternalDir)
}

func reachDir(reach int, file string) string {
	if reach != ast.ReachProject || file == "" {
		return ""
	}
	if root := folders.UnitRoot(file); root != "" {
		return root
	}
	if strings.HasPrefix(filepath.Base(file), "<") {
		return filepath.Dir(file)
	}
	return ""
}

func ReachDir(reach int, file string) string {
	return reachDir(reach, file)
}

func insideDir(file, dir string) bool {
	return folders.Inside(file, dir)
}

func visibleExports(exports map[string]*Symbol, importer string) (map[string]*Symbol, map[string]string) {
	var hidden map[string]string
	var visible map[string]*Symbol
	for name, sym := range exports {
		if sym.ScopeDir != "" && !insideDir(importer, sym.ScopeDir) {
			if visible == nil {
				visible = make(map[string]*Symbol, len(exports))
				for n, s := range exports {
					visible[n] = s
				}
				hidden = map[string]string{}
			}
			delete(visible, name)
			hidden[name] = filepath.Base(sym.ScopeDir)
		}
	}
	if visible == nil {
		return exports, nil
	}
	return visible, hidden
}

type ModuleType struct {
	Exports map[string]*Symbol
	Hidden  map[string]string
	Ext     map[string]*Symbol

	ext map[string][]*Symbol
}

func (m *ModuleType) String() string {
	return "module"
}

func (m *ModuleType) Equals(other Type) bool {
	_, ok := other.(*ModuleType)
	return ok
}

func (a *Analyser) registerImports() {
	for _, d := range a.program.Declarations {
		a.currentFile = a.declFiles[d]
		imp, ok := d.(*ast.ImportDecl)
		if !ok {
			continue
		}
		line, col := imp.Position()
		mod, ok := a.modules[imp.Path]
		message, known := a.importErrors[imp.Path]
		if !ok || known {
			if !known {
				message = fmt.Sprintf("unresolved import %q", imp.Path)
			}
			message, help, _ := strings.Cut(message, "\n")
			d := a.error(imp, message)
			if help != "" {
				d.WithHelp("%s", help)
			}
			a.defineImport(imp, &Symbol{Name: imp.Alias, Kind: MODULE, Type: InvalidType{}, Line: line, Col: col, File: a.currentFile, Used: true})
			continue
		}
		mt := &ModuleType{}
		symbol := &Symbol{Name: imp.Alias, Kind: MODULE, Type: mt, Line: line, Col: col, File: a.currentFile, ImportPath: imp.Path, Doc: mod.Doc}
		a.defineImport(imp, symbol)
		link := &importLink{imp: imp, symbol: symbol, mt: mt, target: mod, file: a.currentFile}
		link.pendingAtStart = mod.Pending
		a.links = append(a.links, link)
		if !mod.Pending {
			a.applyLink(link, true)
		}
	}
}

func (a *Analyser) defineImport(imp *ast.ImportDecl, symbol *Symbol) {
	file := filepath.Clean(a.currentFile)
	if _, repeated := a.moduleScope.privates[file][symbol.Name]; repeated {
		a.errorAlreadyDeclared(imp, MODULE, imp.Alias)
		return
	}
	a.moduleScope.addPrivate(symbol)
}

type importLink struct {
	imp    *ast.ImportDecl
	symbol *Symbol
	mt     *ModuleType
	target *ModuleInfo
	file   string

	pendingAtStart bool
}

func (a *Analyser) applyLink(link *importLink, check bool) {
	exports, hidden := visibleExports(link.target.Exports, link.file)
	link.mt.Exports, link.mt.Hidden = exports, hidden
	link.mt.Ext, _ = visibleExports(link.target.Extensions, link.file)
	link.mt.ext = nil
	if !check {
		return
	}
	a.currentFile = link.file
	switch {
	case len(link.target.Exports) == 0 && len(link.target.Extensions) == 0:
		a.error(link.imp, fmt.Sprintf("module %q exports nothing", link.imp.Path)).WithHelp("a package entry with no exports only marks its folder as a package")
		link.symbol.Type = InvalidType{}
		link.symbol.Used = true
	case len(exports) == 0 && len(link.mt.Ext) == 0:
		folder := ""
		for _, f := range hidden {
			folder = f
			break
		}
		a.error(link.imp, fmt.Sprintf("module %q is internal to the project %q", link.imp.Path, folder)).WithHelp("everything it exports is only visible to the files of %s", folder)
		link.symbol.Type = InvalidType{}
		link.symbol.Used = true
	}
}

func PendingExports(exports map[string]*ModuleInfo, paths []string) {
	if len(paths) < 2 {
		return
	}
	for _, path := range paths {
		infoFor(exports, path).Pending = true
	}
}

func SetModuleDoc(exports map[string]*ModuleInfo, path, doc string) {
	infoFor(exports, path).Doc = doc
}

func SetExports(exports map[string]*ModuleInfo, path string, module map[string]*Symbol) {
	info := infoFor(exports, path)
	info.Replace(module)
	info.Pending = false
}

func (a *Analyser) entryPosition(owner, name string) (string, int, int) {
	if sym, ok := a.exports[name]; ok && owner == a.module {
		return sym.File, sym.Line, sym.Col
	}
	file := ""
	for _, d := range a.program.Declarations {
		file = a.declFiles[d]
		break
	}
	return file, 1, 1
}

func nodeReach(node ast.Node) int {
	if d, ok := node.(ast.Declaration); ok {
		return declReach(d)
	}
	return ast.ReachNone
}

func (a *Analyser) privateElsewhere(sym *Symbol) bool {
	if sym == nil || !sym.Private || sym.File == "" || a.currentFile == "" {
		return false
	}
	return filepath.Clean(sym.File) != filepath.Clean(a.currentFile)
}

func (a *Analyser) reportPrivate(node ast.Node, sym *Symbol) {
	file := filepath.Base(sym.File)
	a.errorf(node, "%s %s is private to %s", sym.Kind, sym.Name, file).WithHelp("only %s can use it: mark it internal to share it with the project, or public to share it with everyone", file)
}

func (a *Analyser) defineTop(sym *Symbol) bool {
	if a.scope != a.moduleScope {
		return a.scope.Define(sym)
	}
	if sym.Private && a.privateCollisions()[sym.Name] {
		file := filepath.Clean(sym.File)
		if _, repeated := a.moduleScope.privates[file][sym.Name]; repeated {
			return false
		}
		if _, taken := a.moduleScope.symbols[sym.Name]; taken {
			return false
		}
		a.moduleScope.addPrivate(sym)
		return true
	}
	if a.moduleScope.hasPrivate(sym.Name) {
		return false
	}
	return a.scope.Define(sym)
}

func (a *Analyser) privateCollisions() map[string]bool {
	if a.collisions != nil {
		return a.collisions
	}
	files := map[string]map[string]bool{}
	note := func(name, file string) {
		if files[name] == nil {
			files[name] = map[string]bool{}
		}
		files[name][filepath.Clean(file)] = true
	}
	for _, d := range a.program.Declarations {
		if declReach(d) != ast.ReachFile {
			continue
		}
		file := a.declFiles[d]
		switch decl := d.(type) {
		case *ast.FuncDecl:
			if decl.Receiver == nil {
				note(decl.Name, file)
			}
		case *ast.StructDecl:
			note(decl.Name, file)
		case *ast.TypeDecl:
			note(decl.Name, file)
		case *ast.InterfaceDecl:
			note(decl.Name, file)
		case *ast.ConstDecl:
			for _, v := range decl.Vars {
				note(v.Name, file)
			}
		case *ast.VarDecl:
			for _, v := range decl.Vars {
				note(v.Name, file)
			}
		}
	}
	a.collisions = map[string]bool{}
	for name, owners := range files {
		if len(owners) > 1 {
			a.collisions[name] = true
		}
	}
	return a.collisions
}

func (a *Analyser) emitFor(name string, reach int) string {
	if reach == ast.ReachFile && a.privateCollisions()[name] {
		emit := name + "__" + fileSuffix(a.currentFile)
		if a.mangled == nil {
			a.mangled = map[string]string{}
		}
		a.mangled[emit] = name
		return emit
	}
	return name
}

func (a *Analyser) demangle(text string) string {
	for emit, name := range a.mangled {
		text = strings.ReplaceAll(text, emit, name)
	}
	return text
}

func (a *Analyser) emitOrEmpty(name string, reach int) string {
	if emit := a.emitFor(name, reach); emit != name {
		return emit
	}
	return ""
}

func fileSuffix(file string) string {
	base := strings.TrimSuffix(filepath.Base(file), ".wsp")
	return strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_' {
			return r
		}
		return '_'
	}, base)
}
