package lsp

import (
	"net/url"
	"path/filepath"
	"slices"
	"strings"

	"github.com/Gui97p/wisp/internal/analyser"
	"github.com/Gui97p/wisp/internal/ast"
	protocol "github.com/tliron/glsp/protocol_3_16"
)

func definition(uri protocol.DocumentUri, pos protocol.Position) []protocol.Location {
	locations, isDeclaration := definitionTarget(uri, pos)
	if isDeclaration && len(locations) == 1 {
		path := uriToPath(uri)
		if word := wordRange(fileBuffer[path], int(pos.Line)+1, int(pos.Character)+1); word != nil && word.End.Character > word.Start.Character {
			return []protocol.Location{{URI: uri, Range: *word}}
		}
	}
	return locations
}

func definitionTarget(uri protocol.DocumentUri, pos protocol.Position) ([]protocol.Location, bool) {
	path := uriToPath(uri)
	line := int(pos.Line) + 1
	col := int(pos.Character) + 1

	if locations := labelDefinition(path, pos, uri); len(locations) > 0 {
		return locations, false
	}

	pa, err := analyseProject(path)
	if err != nil || pa == nil {
		return nil, false
	}
	m := pa.moduleOf(path)
	if m == nil {
		return nil, false
	}

	for _, d := range m.merged.Declarations {
		if imp, ok := d.(*ast.ImportDecl); ok && m.declFiles[d] == path && contains(imp, line, col) {
			return pa.moduleFile(imp.Path), false
		}
	}

	own := declarationsOf(m.merged, m.declFiles, path)

	if hit := typeParamAt(own, line, col); hit != nil {
		return typeParamLocation(path, hit), false
	}

	if locations := noteDefinition(pa, m, own, line, col); len(locations) > 0 {
		return locations, false
	}

	if sym := nativeSymbolAt(m.info, path, line, col); sym != nil {
		if loc := symbolLocation(sym); loc != nil {
			return []protocol.Location{*loc}, false
		}
	}

	if call, _ := operatorAt(own, line, col); call != nil {
		if sym := m.info.Extensions[call]; sym != nil {
			if loc := symbolLocation(sym); loc != nil {
				return []protocol.Location{*loc}, false
			}
		}
		if locations := exprDefinition(pa, m, call.Name, line, col); len(locations) > 0 {
			return locations, false
		}
	}

	if expr := exprInProgram(own, line, col); expr != nil {
		if ref := exprTypeRef(expr); ref != nil && refContains(ref, line, col) {
			if loc := symbolLocation(typeRefSymbol(ref, m.info, line, col)); loc != nil {
				return []protocol.Location{*loc}, false
			}
		}
		if locations := exprDefinition(pa, m, expr, line, col); len(locations) > 0 {
			return locations, false
		}
	}

	if ref := typeRefAt(own, line, col); ref != nil {
		if ref.Module != "" && line == ref.Line && col >= ref.Col && col < ref.Col+len(ref.Module) {
			return pa.moduleLocations(m, scopeFor(m.info, line, col), ref.Module), false
		}
		if loc := symbolLocation(typeRefSymbol(ref, m.info, line, col)); loc != nil {
			return []protocol.Location{*loc}, false
		}
	}

	if loc := declarationAt(m, own, path, line, col); loc != nil {
		return []protocol.Location{*loc}, true
	}
	return nil, false
}

func (pa *projectAnalysis) moduleOf(path string) *moduleAnalysis {
	for _, group := range [][]moduleAnalysis{pa.modules, pa.tests} {
		for i := range group {
			if slices.Contains(group[i].mod.FilePaths, path) {
				bindModuleFile(group[i].info, path)
				return &group[i]
			}
		}
	}
	return nil
}

func (pa *projectAnalysis) moduleByPath(modulePath string) *moduleAnalysis {
	for i := range pa.modules {
		if pa.modules[i].mod.Path == modulePath {
			return &pa.modules[i]
		}
	}
	return nil
}

func (pa *projectAnalysis) moduleFile(modulePath string) []protocol.Location {
	target := pa.moduleByPath(modulePath)
	if target == nil || len(target.mod.FilePaths) == 0 {
		return nil
	}
	primary := target.mod.PrimaryFile()
	locations := []protocol.Location{pointLocation(primary, 1, 1)}
	for _, file := range target.mod.NonTestFiles() {
		if file != primary {
			locations = append(locations, pointLocation(file, 1, 1))
		}
	}
	return locations
}

func (pa *projectAnalysis) moduleLocations(m *moduleAnalysis, scope *analyser.Scope, name string) []protocol.Location {
	var locations []protocol.Location
	sym, ok := scope.Resolve(name)
	if !ok || sym.Kind != analyser.MODULE {
		return nil
	}
	if sym.File != "" && sym.Line > 0 {
		locations = append(locations, pointLocation(sym.File, sym.Line, sym.Col))
	}
	for _, d := range m.merged.Declarations {
		imp, isImport := d.(*ast.ImportDecl)
		if !isImport || imp.Alias != name {
			continue
		}
		locations = append(locations, pa.moduleFile(imp.Path)...)
		break
	}
	return locations
}

func (pa *projectAnalysis) variant(v *analyser.VariantInfo) []protocol.Location {
	target := pa.moduleByPath(v.Sum.Module)
	if target == nil {
		return nil
	}
	for _, d := range target.merged.Declarations {
		decl, ok := d.(*ast.TypeDecl)
		if !ok || decl.Name != v.Sum.Name {
			continue
		}
		for _, member := range decl.Members {
			if member.Name == v.Variant.Name && member.Line > 0 {
				return []protocol.Location{pointLocation(target.declFiles[d], member.Line, member.Col)}
			}
		}
	}
	return nil
}

func exprDefinition(pa *projectAnalysis, m *moduleAnalysis, expr ast.Expression, line, col int) []protocol.Location {
	info := m.info

	if v, ok := info.Variants[expr]; ok {
		if locations := pa.variant(v); len(locations) > 0 {
			return locations
		}
	}

	switch e := expr.(type) {
	case *ast.IdentLiteral:
		sym := info.Idents[e]
		if sym == nil {
			if found, ok := scopeFor(info, line, col).Resolve(e.Value); ok {
				sym = found
			}
		}
		if sym == nil {
			return nil
		}
		if sym.Kind == analyser.MODULE {
			return pa.moduleLocations(m, scopeFor(info, line, col), sym.Name)
		}
		if loc := symbolLocation(sym); loc != nil {
			return []protocol.Location{*loc}
		}
	case *ast.DotIdent:
		if value, ok := info.EnumValues[e]; ok {
			return pa.enumMember(value)
		}
	case *ast.MemberExpr:
		if value, ok := info.EnumValues[e]; ok {
			return pa.enumMember(value)
		}
		if sym := moduleMember(e, info, scopeFor(info, line, col)); sym != nil {
			if loc := symbolLocation(sym); loc != nil {
				return []protocol.Location{*loc}
			}
		}
		if member := info.Members[e]; member != nil && member.Struct != nil && member.Kind == analyser.MemberField {
			return pa.structField(member.Struct, e.Field)
		}
		for _, call := range info.MethodCalls {
			if name, ok := methodName(call, info, e); ok {
				if call.Iface != nil {
					return interfaceMethodLocation(call.Iface, name)
				}
				return pa.method(call, name)
			}
		}
	case *ast.StructLiteral:
		if loc := literalNameLocation(e, info, line, col); loc != nil {
			return []protocol.Location{*loc}
		}
		st, ok := info.Types[e].(*analyser.StructType)
		if !ok {
			return nil
		}
		for i, at := range e.KeyAt {
			if i < len(e.Keys) && positionContains(at, line, col) {
				return pa.structField(st, e.Keys[i])
			}
		}
	}
	return nil
}

func moduleMember(e *ast.MemberExpr, info *analyser.Info, scope *analyser.Scope) *analyser.Symbol {
	if mt, ok := info.Types[e.Object].(*analyser.ModuleType); ok {
		return mt.Exports[e.Field]
	}
	if ident, ok := e.Object.(*ast.IdentLiteral); ok {
		if sym, found := scope.Resolve(ident.Value); found && sym.Kind == analyser.MODULE {
			if mt, isModule := sym.Type.(*analyser.ModuleType); isModule {
				return mt.Exports[e.Field]
			}
		}
	}
	return nil
}

func methodName(call *analyser.MethodCall, info *analyser.Info, member *ast.MemberExpr) (string, bool) {
	for expr, candidate := range info.MethodCalls {
		if candidate != call {
			continue
		}
		if m, ok := expr.Name.(*ast.MemberExpr); ok && m == member {
			return m.Field, true
		}
	}
	return "", false
}

func (pa *projectAnalysis) structField(st *analyser.StructType, field string) []protocol.Location {
	module, name := st.Module, st.Name
	if st.Instance != nil {
		module, name = st.Instance.Decl.Module, st.Instance.Decl.Name
	}
	target := pa.moduleByPath(module)
	if target == nil {
		return nil
	}
	enumName, variantName, isVariant := strings.Cut(name, ".")
	for _, d := range target.merged.Declarations {
		if isVariant {
			decl, ok := d.(*ast.TypeDecl)
			if !ok || !decl.IsEnum || decl.Name != enumName {
				continue
			}
			for _, member := range decl.Members {
				if member.Name != variantName {
					continue
				}
				for _, param := range member.Fields {
					if param.Name == field && param.Line > 0 {
						return []protocol.Location{pointLocation(target.declFiles[d], param.Line, param.Col)}
					}
				}
			}
			continue
		}
		decl, ok := d.(*ast.StructDecl)
		if !ok || decl.Name != name {
			continue
		}
		for _, member := range decl.Members {
			if member.Name == field && member.Line > 0 {
				return []protocol.Location{pointLocation(target.declFiles[d], member.Line, member.Col)}
			}
		}
	}
	return nil
}

func (pa *projectAnalysis) enumMember(value analyser.EnumValue) []protocol.Location {
	target := pa.moduleByPath(value.Type.Module)
	if target == nil {
		return nil
	}
	for _, d := range target.merged.Declarations {
		decl, ok := d.(*ast.TypeDecl)
		if !ok || !decl.IsEnum || decl.Name != value.Type.Name {
			continue
		}
		for _, member := range decl.Members {
			if member.Name == value.Name && member.Line > 0 {
				return []protocol.Location{pointLocation(target.declFiles[d], member.Line, member.Col)}
			}
		}
	}
	return nil
}

func (pa *projectAnalysis) method(call *analyser.MethodCall, name string) []protocol.Location {
	target := pa.moduleByPath(call.Module)
	if target == nil {
		return nil
	}
	name = baseMethodName(name)
	for _, d := range target.merged.Declarations {
		decl, ok := d.(*ast.FuncDecl)
		if !ok || decl.Receiver == nil || decl.Name != name || decl.Receiver.Type.Name != call.Owner {
			continue
		}
		line, col := decl.Position()
		return []protocol.Location{pointLocation(target.declFiles[d], line, col)}
	}
	return nil
}

func pointLocation(file string, line, col int) protocol.Location {
	target := protocol.Position{Line: uint32(line - 1), Character: uint32(col - 1)}
	return protocol.Location{URI: pathToURI(file), Range: protocol.Range{Start: target, End: target}}
}

func resolveSymbol(expr ast.Expression, info *analyser.Info) *analyser.Symbol {
	switch e := expr.(type) {
	case *ast.IdentLiteral:
		return info.Idents[e]
	case *ast.MemberExpr:
		if mt, ok := info.Types[e.Object].(*analyser.ModuleType); ok {
			return mt.Exports[e.Field]
		}
	}
	return nil
}

func symbolLocation(sym *analyser.Symbol) *protocol.Location {
	if sym == nil || sym.File == "" {
		return nil
	}
	loc := pointLocation(sym.File, sym.Line, sym.Col)
	return &loc
}

func literalNameLocation(e *ast.StructLiteral, info *analyser.Info, line, col int) *protocol.Location {
	startLine, startCol := e.Position()
	if line != startLine || e.Dot || e.Variant != "" {
		return nil
	}
	nameCol := startCol
	if e.Module != "" {
		nameCol += len(e.Module) + 1
	}
	if col < nameCol || col >= nameCol+len(e.Name) {
		return nil
	}
	sym, ok := scopeFor(info, line, col).Resolve(e.Name)
	if e.Module != "" {
		owner, found := scopeFor(info, line, col).Resolve(e.Module)
		if !found {
			return nil
		}
		mt, isModule := owner.Type.(*analyser.ModuleType)
		if !isModule {
			return nil
		}
		sym, ok = mt.Exports[e.Name], mt.Exports[e.Name] != nil
	}
	if !ok {
		return nil
	}
	return symbolLocation(sym)
}

func interfaceMethodLocation(it *analyser.InterfaceType, name string) []protocol.Location {
	for _, m := range it.AllMethods() {
		if m.Name == name && m.File != "" && m.Line > 0 {
			return []protocol.Location{pointLocation(m.File, m.Line, m.Col)}
		}
	}
	return nil
}

func withoutBuiltin(locations []protocol.Location) []protocol.Location {
	kept := locations[:0:0]
	for _, loc := range locations {
		name, _ := url.PathUnescape(strings.TrimPrefix(loc.URI, "file://"))
		if strings.HasPrefix(filepath.Base(name), "<") {
			continue
		}
		kept = append(kept, loc)
	}
	return kept
}
