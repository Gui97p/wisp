package lsp

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/Gui97p/wisp/internal/analyser"
	"github.com/Gui97p/wisp/internal/ast"
	"github.com/Gui97p/wisp/internal/lexer"
	"github.com/Gui97p/wisp/internal/module"
	"github.com/Gui97p/wisp/internal/parser"
	protocol "github.com/tliron/glsp/protocol_3_16"
)

func typedWord(prefix string) string {
	end := len(prefix)
	start := end
	for start > 0 && isIdentByte(prefix[start-1]) {
		start--
	}
	return prefix[start:end]
}

func matchesWord(name, word string) bool {
	return strings.HasPrefix(strings.ToLower(name), strings.ToLower(word))
}

func shortcutItems(path string, scope *analyser.Scope, word, suffix string, skip func(*analyser.Symbol) bool) []protocol.CompletionItem {
	if word == "" {
		return nil
	}
	var items []protocol.CompletionItem
	items = append(items, receiverMembers(path, scope, word, suffix, skip)...)
	if len(word) >= 2 {
		items = append(items, importedMembers(scope, word, suffix)...)
		items = append(items, unimportedMembers(path, scope, word, suffix, nil)...)
		items = append(items, unimportedModules(path, scope, word)...)
	}
	return items
}

const (
	membersPerVariable = 6
	membersOfVariables = 30
)

func receiverMembers(path string, scope *analyser.Scope, word, suffix string, skip func(*analyser.Symbol) bool) []protocol.CompletionItem {
	var items []protocol.CompletionItem
	others := 0
	for _, sym := range scope.Visible() {
		isParam := sym.Kind == analyser.PARAM
		if !isParam && (sym.Kind != analyser.VAR || len(word) < 2) {
			continue
		}
		if sym.Name == "" || strings.HasPrefix(sym.Name, "_") || (skip != nil && skip(sym)) {
			continue
		}
		if !isParam && others >= membersOfVariables {
			continue
		}
		tp := sym.Type
		if pt, ok := tp.(analyser.PointerType); ok {
			tp = pt.Element
		}

		fieldRank, methodRank := "0a", "0b"
		if !isParam {
			fieldRank, methodRank = "0c", "0d"
		}
		offered := 0
		full := func() bool { return !isParam && offered >= membersPerVariable }

		if st := nativeStructOf(tp); st != nil {
			if st.Optional != nil {
				continue
			}
			for _, field := range st.Order {
				if full() || hiddenField(field) || !matchesWord(field, word) || !analyser.FieldAccessible(st, field, path) {
					continue
				}
				it := item(sym.Name+"."+field, protocol.CompletionItemKindField, analyser.TypeText(st.Fields[field]))
				it.FilterText = new(field)
				it.SortText = new(fieldRank + field)
				items = append(items, it)
				offered++
			}
		}

		methods := accessibleMethods(path, tp)
		names := make([]string, 0, len(methods))
		for name := range methods {
			names = append(names, name)
		}
		sort.Strings(names)
		for _, name := range names {
			if full() || !matchesWord(name, word) {
				continue
			}
			ft := methods[name]
			it := item(sym.Name+"."+name, protocol.CompletionItemKindMethod, analyser.FuncSignature(name, ft, nil))
			it.FilterText = new(name)
			it.SortText = new(methodRank + name)
			items = append(items, callable(it, len(ft.Params), suffix))
			offered++
		}
		if !isParam {
			others += offered
		}
	}
	return items
}

func importedMembers(scope *analyser.Scope, word, suffix string) []protocol.CompletionItem {
	var items []protocol.CompletionItem
	for _, sym := range scope.Visible() {
		mt, ok := sym.Type.(*analyser.ModuleType)
		if sym.Kind != analyser.MODULE || !ok || sym.Name == "" {
			continue
		}
		names := make([]string, 0, len(mt.Exports))
		for name := range mt.Exports {
			names = append(names, name)
		}
		sort.Strings(names)
		for _, name := range names {
			if !matchesWord(name, word) {
				continue
			}
			qualified := *mt.Exports[name]
			qualified.Name = sym.Name + "." + name
			it := symbolItem(&qualified, suffix)
			it.FilterText = ptr(name)
			it.SortText = ptr("6" + name)
			items = append(items, it)
		}
	}
	return items
}

type exportEntry struct {
	name     string
	kind     protocol.CompletionItemKind
	detail   string
	callable bool
	params   int

	internalDir string

	extension *ast.FuncDecl
}

type exportCacheEntry struct {
	modified time.Time
	size     int64
	entries  []exportEntry
}

var (
	exportCache   = map[string]exportCacheEntry{}
	exportCacheMu sync.Mutex
)

func unimportedMembers(path string, scope *analyser.Scope, word, suffix string, only func(exportEntry) bool) []protocol.CompletionItem {
	root := module.FindProjectRoot(filepath.Dir(path))
	imported := importedPaths(path)

	byPath := map[string]string{}
	candidates := module.ImportablePaths(root)
	for _, c := range candidates {
		byPath[c.Path] = c.File
	}

	var items []protocol.CompletionItem
	for _, c := range candidates {
		alias := moduleAlias(c.Path)
		if c.Contains(path) || imported[c.Path] || alias == "" {
			continue
		}
		if _, taken := scope.Resolve(alias); taken {
			continue
		}

		edit, ok := importEdit(path, c.Path)
		if !ok {
			continue
		}
		for _, e := range candidateExports(c, byPath) {
			if !matchesWord(e.name, word) || (e.internalDir != "" && !module.InsideFolder(path, e.internalDir)) {
				continue
			}
			if e.extension != nil || (only != nil && !only(e)) {
				continue
			}
			it := item(alias+"."+e.name, e.kind, "auto import "+c.Path+"  "+e.detail)
			it.FilterText = ptr(e.name)
			it.SortText = ptr("z" + e.name)
			it.AdditionalTextEdits = []protocol.TextEdit{edit}
			if e.callable {
				it = callable(it, e.params, suffix)
			}
			items = append(items, it)
		}
	}
	return items
}

func moduleAlias(importPath string) string {
	return importPath[strings.LastIndex(importPath, "/")+1:]
}

func importedPaths(path string) map[string]bool {
	imported := map[string]bool{}
	if src, ok := fileBuffer[path]; ok {
		for _, im := range importLinePattern.FindAllStringSubmatch(string(src), -1) {
			imported[im[1]] = true
		}
	}
	return imported
}

func isImportLine(line string) bool {
	t := strings.TrimSpace(line)
	return strings.HasPrefix(t, "import ") || strings.HasPrefix(t, "import<")
}

func isDirectiveLine(t string) bool {
	for _, name := range []string{"#target", "#standalone", "#allow"} {
		if strings.HasPrefix(t, name) {
			rest := t[len(name):]
			if rest == "" || rest[0] == ' ' || rest[0] == '\t' || strings.HasPrefix(rest, "//") {
				return true
			}
		}
	}
	return false
}

func importEdit(path, importPath string) (protocol.TextEdit, bool) {
	src, ok := fileBuffer[path]
	if !ok {
		return protocol.TextEdit{}, false
	}
	lines := splitLines(src)

	last := -1
	for i, l := range lines {
		if isImportLine(l) {
			last = i
		}
	}

	line := fmt.Sprintf("import %q;\n", importPath)
	at := uint32(last + 1)
	if last < 0 {
		first := 0
		inBlock := false
		for i, l := range lines {
			t := strings.TrimSpace(l)
			if inBlock {
				if strings.Contains(t, "*/") {
					inBlock = false
				}
				first = i + 1
				continue
			}
			if strings.HasPrefix(t, "/*") {
				inBlock = !strings.Contains(t, "*/")
				first = i + 1
				continue
			}
			if strings.HasPrefix(t, "///") {
				break
			}
			if strings.HasPrefix(t, "//") || t == "" || isDirectiveLine(t) {
				first = i + 1
				continue
			}
			break
		}
		at = uint32(first)
		line += "\n"
	}

	pos := protocol.Position{Line: at, Character: 0}
	return protocol.TextEdit{Range: protocol.Range{Start: pos, End: pos}, NewText: line}, true
}

func moduleExports(file string, byPath map[string]string, seen map[string]bool, depth int) []exportEntry {
	if depth > 4 || seen[file] {
		return nil
	}
	seen[file] = true

	var src []byte
	var modified time.Time
	var size int64
	if open, ok := fileBuffer[file]; ok {
		src = open
	} else {
		info, err := os.Stat(file)
		if err != nil {
			return nil
		}
		modified, size = info.ModTime(), info.Size()

		exportCacheMu.Lock()
		cached, ok := exportCache[file]
		exportCacheMu.Unlock()
		if ok && cached.modified.Equal(modified) && cached.size == size {
			return cached.entries
		}

		data, err := os.ReadFile(file)
		if err != nil {
			return nil
		}
		src = data
	}

	program := parser.NewParser(lexer.NewLexer(src)).ParseProgram()

	var entries []exportEntry
	imports := map[string]string{}
	for _, d := range program.Declarations {
		if imp, ok := d.(*ast.ImportDecl); ok {
			imports[imp.Alias] = imp.Path
		}
	}

	own := map[string]bool{}
	for _, d := range program.Declarations {
		switch decl := d.(type) {
		case *ast.StructDecl:
			own[decl.Name] = true
		case *ast.TypeDecl:
			own[decl.Name] = true
		}
	}

	seenFuncs := map[string]bool{}
	for _, d := range program.Declarations {
		switch decl := d.(type) {
		case *ast.FuncDecl:
			if decl.Exported && analyser.IsExtensionDecl(decl, own) {
				entries = append(entries, exportEntry{name: decl.Name, kind: protocol.CompletionItemKindMethod, extension: decl, internalDir: reachFolder(decl.Reach, file)})
				continue
			}
			if decl.Exported && decl.Receiver == nil && !seenFuncs[decl.Name] {
				seenFuncs[decl.Name] = true
				entries = append(entries, exportEntry{name: decl.Name, kind: protocol.CompletionItemKindFunction, detail: funcDeclText(decl), callable: true, params: len(decl.Params), internalDir: reachFolder(decl.Reach, file)})
			}
		case *ast.StructDecl:
			if decl.Exported {
				entries = append(entries, exportEntry{name: decl.Name, kind: protocol.CompletionItemKindStruct, detail: "struct", internalDir: reachFolder(decl.Reach, file)})
			}
		case *ast.InterfaceDecl:
			if decl.Exported {
				entries = append(entries, exportEntry{name: decl.Name, kind: protocol.CompletionItemKindInterface, detail: "interface", internalDir: reachFolder(decl.Reach, file)})
			}
		case *ast.TypeDecl:
			if decl.Exported {
				kind, detail := protocol.CompletionItemKindClass, "type"
				if decl.IsEnum {
					kind, detail = protocol.CompletionItemKindEnum, "enum"
				}
				entries = append(entries, exportEntry{name: decl.Name, kind: kind, detail: detail, internalDir: reachFolder(decl.Reach, file)})
			}
		case *ast.ConstDecl:
			if decl.Exported {
				for _, v := range decl.Vars {
					entries = append(entries, exportEntry{name: v.Name, kind: protocol.CompletionItemKindConstant, detail: "const", internalDir: reachFolder(decl.Reach, file)})
				}
			}
		case *ast.VarDecl:
			if decl.Exported {
				for _, v := range decl.Vars {
					entries = append(entries, exportEntry{name: v.Name, kind: protocol.CompletionItemKindVariable, detail: "var", internalDir: reachFolder(decl.Reach, file)})
				}
			}
		}
	}

	if _, open := fileBuffer[file]; !open && depth == 0 {
		exportCacheMu.Lock()
		exportCache[file] = exportCacheEntry{modified: modified, size: size, entries: entries}
		exportCacheMu.Unlock()
	}
	return entries
}

func funcDeclText(decl *ast.FuncDecl) string {
	params := make([]string, 0, len(decl.Params))
	for _, p := range decl.Params {
		switch {
		case p.Any:
			params = append(params, "..."+p.Name)
		case p.Variadic:
			params = append(params, refText(p.Type)+" ..."+p.Name)
		default:
			params = append(params, refText(p.Type)+" "+p.Name)
		}
	}
	text := "func " + decl.Name + "(" + strings.Join(params, ", ") + ")"
	if decl.Fallible {
		text += " !"
	}
	if len(decl.ReturnTypes) > 0 {
		rets := make([]string, len(decl.ReturnTypes))
		for i, r := range decl.ReturnTypes {
			rets[i] = refText(r)
		}
		text += " " + strings.Join(rets, ", ")
	}
	return text
}

func shortWord(uri protocol.DocumentUri, pos protocol.Position) bool {
	before := textBefore(uriToPath(uri), int(pos.Line), int(pos.Character))
	word := typedWord(before)
	if len(word) != 1 {
		return false
	}
	rest := before[:len(before)-1]
	return !strings.HasSuffix(rest, ".")
}

func reachFolder(reach int, file string) string {
	return analyser.ReachDir(reach, file)
}

func pathIndex(candidates []module.ImportCandidate) map[string]string {
	byPath := make(map[string]string, len(candidates))
	for _, c := range candidates {
		byPath[c.Path] = c.File
	}
	return byPath
}

func exportsNothing(importer string, c module.ImportCandidate, byPath map[string]string) bool {
	for _, e := range candidateExports(c, byPath) {
		if e.internalDir == "" || module.InsideFolder(importer, e.internalDir) {
			return false
		}
	}
	return true
}

func moduleOfFile(path string) string {
	pa, err := analyseProject(path)
	if err != nil || pa == nil {
		return ""
	}
	if m := pa.moduleOf(path); m != nil {
		return m.mod.Path
	}
	return ""
}

func accessibleMethods(path string, t analyser.Type) map[string]*analyser.FuncType {
	all := analyser.MethodsOf(t)
	if all == nil {
		return nil
	}
	current := moduleOfFile(path)
	visible := make(map[string]*analyser.FuncType, len(all))
	for name, ft := range all {
		if analyser.MethodAccessible(t, ft, current, path) {
			visible[name] = ft
		}
	}
	return visible
}

func unimportedModules(path string, scope *analyser.Scope, word string) []protocol.CompletionItem {
	root := module.FindProjectRoot(filepath.Dir(path))
	imported := importedPaths(path)

	candidates := module.ImportablePaths(root)
	byPath := pathIndex(candidates)

	var items []protocol.CompletionItem
	for _, c := range candidates {
		alias := moduleAlias(c.Path)
		if c.Contains(path) || imported[c.Path] || alias == "" || !matchesWord(alias, word) {
			continue
		}
		if _, taken := scope.Resolve(alias); taken {
			continue
		}
		if exportsNothing(path, c, byPath) {
			continue
		}
		edit, ok := importEdit(path, c.Path)
		if !ok {
			continue
		}

		it := item(alias, protocol.CompletionItemKindModule, "auto import "+c.Path)
		it.SortText = ptr("z" + alias)
		it.AdditionalTextEdits = []protocol.TextEdit{edit}
		items = append(items, it)
	}
	return items
}

func candidateExports(c module.ImportCandidate, byPath map[string]string) []exportEntry {
	var entries []exportEntry
	seen := map[string]bool{}
	for _, file := range c.Files {
		entries = append(entries, moduleExports(file, byPath, seen, 0)...)
	}
	return entries
}

func isTypeEntry(e exportEntry) bool {
	switch e.kind {
	case protocol.CompletionItemKindStruct, protocol.CompletionItemKindClass, protocol.CompletionItemKindEnum, protocol.CompletionItemKindInterface:
		return true
	}
	return false
}

func unimportedTypeItems(path string, scope *analyser.Scope, word string) []protocol.CompletionItem {
	if len(word) < 2 {
		return nil
	}
	items := unimportedMembers(path, scope, word, "", isTypeEntry)
	return append(items, unimportedModules(path, scope, word)...)
}

type extensionImport struct {
	candidate module.ImportCandidate
	symbol    *analyser.Symbol
}

func extensionImports(path string, scope *analyser.Scope, t analyser.Type, name string) []extensionImport {
	root := module.FindProjectRoot(filepath.Dir(path))
	imported := importedPaths(path)

	byPath := map[string]string{}
	candidates := module.ImportablePaths(root)
	for _, c := range candidates {
		byPath[c.Path] = c.File
	}

	var found []extensionImport
	for _, c := range candidates {
		alias := moduleAlias(c.Path)
		if c.Contains(path) || imported[c.Path] || alias == "" {
			continue
		}
		if scope != nil {
			if _, clash := scope.Resolve(alias); clash {
				continue
			}
		}
		declares := false
		for _, e := range candidateExports(c, byPath) {
			if e.extension != nil && (name == "" || e.name == name) {
				declares = true
				break
			}
		}
		if !declares {
			continue
		}
		for _, sym := range analyser.FitExtensions(candidateExtensions(c), path, t) {
			if name == "" || sym.Ext.Name == name {
				found = append(found, extensionImport{candidate: c, symbol: sym})
			}
		}
	}
	return found
}

func missingMethodPaths(file string, scope *analyser.Scope, t analyser.Type, name string) []string {
	var paths []string
	seen := map[string]bool{}
	for _, found := range extensionImports(file, scope, t, name) {
		if !seen[found.candidate.Path] {
			seen[found.candidate.Path] = true
			paths = append(paths, found.candidate.Path)
		}
	}
	return paths
}

func init() {
	analyser.MissingMethodHint = missingMethodPaths
}

func unimportedExtensions(path string, scope *analyser.Scope, t analyser.Type, taken map[string]bool, suffix string) []protocol.CompletionItem {
	var items []protocol.CompletionItem
	for _, found := range extensionImports(path, scope, t, "") {
		name := found.symbol.Ext.Name
		if taken[name] {
			continue
		}
		edit, ok := importEdit(path, found.candidate.Path)
		if !ok {
			continue
		}
		fd := found.symbol.Generic.Func
		it := item(name, protocol.CompletionItemKindMethod, "auto import "+found.candidate.Path+"  extension  "+analyser.ExtensionText(fd))
		it.SortText = ptr("2" + name)
		it.AdditionalTextEdits = []protocol.TextEdit{edit}
		items = append(items, callable(it, len(fd.Params)-1, suffix))
	}
	return items
}
