package lsp

import (
	"fmt"
	"os"
	"reflect"
	"strings"

	"github.com/Gui97p/wisp/internal/analyser"
	"github.com/Gui97p/wisp/internal/ast"
	protocol "github.com/tliron/glsp/protocol_3_16"
)

func declarationAt(m *moduleAnalysis, own *ast.Program, path string, line, col int) *protocol.Location {
	for _, decl := range own.Declarations {
		switch d := decl.(type) {
		case *ast.StructDecl:
			for i := range d.Members {
				if paramContains(&d.Members[i], line, col) {
					loc := pointLocation(path, d.Members[i].Line, d.Members[i].Col)
					return &loc
				}
			}
		case *ast.TypeDecl:
			if !d.IsEnum {
				continue
			}
			for _, member := range d.Members {
				for i := range member.Fields {
					if paramContains(&member.Fields[i], line, col) {
						loc := pointLocation(path, member.Fields[i].Line, member.Fields[i].Col)
						return &loc
					}
				}
				if positionContains(ast.Position{Line: member.Line, Col: member.Col, EndLine: member.EndLine, EndCol: member.EndCol}, line, col) {
					loc := pointLocation(path, member.Line, member.Col)
					return &loc
				}
			}
		case *ast.FuncDecl:
			if d.Receiver != nil && positionContains(d.NameAt, line, col) {
				startLine, startCol := d.Position()
				loc := pointLocation(path, startLine, startCol)
				return &loc
			}
		}
	}
	if sym := symbolAt(own, m.info, path, fileBuffer[path], line, col); sym != nil {
		return symbolLocation(sym)
	}
	return nil
}

func sameStart(a, b protocol.Location) bool {
	return a.URI == b.URI && a.Range.Start == b.Range.Start
}

func references(uri protocol.DocumentUri, pos protocol.Position, includeDeclaration bool) []protocol.Location {
	path := uriToPath(uri)
	if locations, handled := labelReferences(uri, pos, includeDeclaration); handled {
		return locations
	}
	pa, err := analyseProject(path)
	if err != nil || pa == nil {
		return nil
	}
	if m := pa.moduleOf(path); m != nil {
		line, col := int(pos.Line)+1, int(pos.Character)+1
		own := declarationsOf(m.merged, m.declFiles, path)
		if hit := typeParamAt(own, line, col); hit != nil {
			var out []protocol.Location
			for _, site := range hit.sites {
				if !includeDeclaration && site.Line == hit.param.At.Line && site.Col == hit.param.At.Col {
					continue
				}
				out = append(out, protocol.Location{URI: pathToURI(path), Range: rangeOf(site.Line, site.Col, site.Line, site.Col+len(hit.param.Name)-1)})
			}
			return out
		}
		if locations, handled := moduleReferences(m, own, path, line, col, includeDeclaration); handled {
			return locations
		}
	}

	locations, _ := definitionTarget(uri, pos)
	if len(locations) != 1 {
		return nil
	}
	target := locations[0]

	var out []protocol.Location
	seen := map[string]bool{}
	add := func(file string, line, col, length int) {
		key := fmt.Sprintf("%s:%d:%d", pathToURI(file), line, col)
		if seen[key] {
			return
		}
		seen[key] = true
		out = append(out, protocol.Location{URI: pathToURI(file), Range: rangeOf(line, col, line, col+length-1)})
	}

	if includeDeclaration {
		file := uriToPath(target.URI)
		line, col := int(target.Range.Start.Line)+1, int(target.Range.Start.Character)+1
		length := 1
		if nameAt := declNameAt(pa, file, line, col); nameAt != nil {
			line, col = nameAt.Line, nameAt.Col
		}
		if lines := fileLines(file); line <= len(lines) {
			if word := wordRange([]byte(strings.Join(lines, "\n")), line, col); word != nil && word.End.Character > word.Start.Character {
				length = int(word.End.Character - word.Start.Character)
				col = int(word.Start.Character) + 1
			}
		}
		add(file, line, col, length)
	}

	hits := func(mm *moduleAnalysis, expr ast.Expression, line, col, length int, file string) {
		if defs := exprDefinition(pa, mm, expr, line, col); len(defs) > 0 && sameStart(defs[0], target) {
			add(file, line, col, length)
		}
	}

	skip := map[ast.Expression]bool{}
	for _, group := range [][]moduleAnalysis{pa.modules, pa.tests} {
		for gi := range group {
			mm := &group[gi]
			for _, d := range mm.merged.Declarations {
				file := mm.declFiles[d]
				if file == "" {
					continue
				}
				bindModuleFile(mm.info, file)
				prog := &ast.Program{Declarations: []ast.Declaration{d}}
				noteReferences(pa, mm, d, target, func(line, col, length int) { add(file, line, col, length) })
				walkProgram(prog, func(expr ast.Expression) {
					switch e := expr.(type) {
					case *ast.IdentLiteral:
						if sym := mm.info.Idents[e]; sym != nil && sym.Kind == analyser.MODULE {
							return
						}
						if !e.Synthetic && !skip[e] {
							line, col := e.Position()
							col, length := identSpan(file, line, col, e.Value)
							hits(mm, e, line, col, length, file)
						}
					case *ast.CallExpr:
						if g, ok := e.Generic.(*ast.GenericExpr); ok {
							skip[e.Name] = true
							switch base := g.Base.(type) {
							case *ast.MemberExpr:
								hits(mm, base, base.FieldAt.Line, base.FieldAt.Col, len(base.Field), file)
							case *ast.IdentLiteral:
								line, col := base.Position()
								hits(mm, base, line, col, len(base.Value), file)
							}
						}
					case *ast.MemberExpr:
						hits(mm, e, e.FieldAt.Line, e.FieldAt.Col, len(e.Field), file)
					case *ast.DotIdent:
						line, col := e.Position()
						hits(mm, e, line, col, len(e.Name)+1, file)
					case *ast.StructLiteral:
						line, col := e.Position()
						nameCol := col
						if e.Module != "" {
							nameCol += len(e.Module) + 1
						}
						if v, ok := mm.info.Variants[e]; ok {
							if e.Name != "" {
								if loc := literalNameLocation(e, mm.info, line, nameCol); loc != nil && sameStart(*loc, target) {
									add(file, line, nameCol, len(e.Name))
								}
								nameCol += len(e.Name) + 1
							} else if e.Dot {
								nameCol++
							}
							if defs := pa.variant(v); len(defs) > 0 && sameStart(defs[0], target) {
								add(file, line, nameCol, len(v.Variant.Name))
							}
							for i, at := range e.KeyAt {
								if i < len(e.Keys) && v.Variant.Payload != nil {
									if defs := pa.structField(v.Variant.Payload, e.Keys[i]); len(defs) > 0 && sameStart(defs[0], target) {
										add(file, at.Line, at.Col, len(e.Keys[i]))
									}
								}
							}
							return
						}
						for i, at := range e.KeyAt {
							if i < len(e.Keys) {
								hits(mm, e, at.Line, at.Col, len(e.Keys[i]), file)
							}
						}
						hits(mm, e, line, nameCol, len(e.Name), file)
					default:
						if v, ok := mm.info.Variants[expr]; ok {
							line, col := expr.Position()
							hits(mm, expr, line, col, len(v.Variant.Name)+1, file)
						}
					}
				})
				walkTypeRefs(reflect.ValueOf(prog), func(ref ast.TypeRef) {
					if ref.Name == "" || ref.IsFunc || ref.Line == 0 {
						return
					}
					col := ref.Col
					if ref.Module != "" {
						col += len(ref.Module) + 1
					}
					if loc := symbolLocation(typeRefSymbol(&ref, mm.info, ref.Line, col)); loc != nil && sameStart(*loc, target) {
						add(file, ref.Line, col, len(ref.Name))
					}
				})
			}
		}
	}
	return out
}

func declNameAt(pa *projectAnalysis, file string, line, col int) *ast.Position {
	m := pa.moduleOf(file)
	if m == nil {
		return nil
	}
	for _, d := range m.merged.Declarations {
		if m.declFiles[d] != file {
			continue
		}
		dl, dc := d.Position()
		if dl != line || dc != col {
			continue
		}
		if f, ok := d.(*ast.FuncDecl); ok && f.NameAt.Line > 0 {
			return &f.NameAt
		}
		field := reflect.Indirect(reflect.ValueOf(d)).FieldByName("Name")
		lines, ok := bufferLines(file)
		if !field.IsValid() || field.Kind() != reflect.String || !ok || line > len(lines) {
			return nil
		}
		text, name := lines[line-1], field.String()
		for at := col - 1; name != "" && at+len(name) <= len(text); at++ {
			if text[at:at+len(name)] != name {
				continue
			}
			before := at == 0 || !isWordByte(text[at-1])
			after := at+len(name) == len(text) || !isWordByte(text[at+len(name)])
			if before && after {
				return &ast.Position{Line: line, Col: at + 1}
			}
		}
	}
	return nil
}

func moduleReferences(m *moduleAnalysis, own *ast.Program, path string, line, col int, includeDeclaration bool) ([]protocol.Location, bool) {
	alias := ""
	for _, d := range m.merged.Declarations {
		if imp, ok := d.(*ast.ImportDecl); ok && m.declFiles[d] == path && contains(imp, line, col) {
			alias = imp.Alias
		}
	}
	if alias == "" {
		if ident, ok := exprInProgram(own, line, col).(*ast.IdentLiteral); ok {
			if sym := m.info.Idents[ident]; sym != nil && sym.Kind == analyser.MODULE {
				alias = ident.Value
			}
		}
	}
	if alias == "" {
		if ref := typeRefAt(own, line, col); ref != nil && ref.Module != "" && line == ref.Line && col >= ref.Col && col < ref.Col+len(ref.Module) {
			alias = ref.Module
		}
	}
	if alias == "" {
		return nil, false
	}

	var out []protocol.Location
	seenAt := map[[2]int]bool{}
	add := func(l, c, length int) {
		if seenAt[[2]int{l, c}] {
			return
		}
		seenAt[[2]int{l, c}] = true
		out = append(out, protocol.Location{URI: pathToURI(path), Range: rangeOf(l, c, l, c+length-1)})
	}
	for _, d := range m.merged.Declarations {
		if m.declFiles[d] != path {
			continue
		}
		if imp, ok := d.(*ast.ImportDecl); ok {
			if imp.Alias == alias && includeDeclaration {
				l, c := imp.Position()
				add(l, c, 1)
				out[len(out)-1].Range.End.Character = uint32(imp.EndCol)
			}
			continue
		}
		prog := &ast.Program{Declarations: []ast.Declaration{d}}
		walkProgram(prog, func(expr ast.Expression) {
			switch e := expr.(type) {
			case *ast.StructLiteral:
				if e.Module == alias {
					l, c := e.Position()
					add(l, c, len(alias))
				}
			case *ast.CallExpr:
				if g, ok := e.Generic.(*ast.GenericExpr); ok {
					if member, ok := g.Base.(*ast.MemberExpr); ok {
						if object, ok := member.Object.(*ast.IdentLiteral); ok && object.Value == alias {
							l, c := object.Position()
							add(l, c, len(alias))
						}
					}
				}
			}
			_, isVariant := m.info.Variants[expr]
			_, isEnum := m.info.EnumValues[expr]
			if _, isIdent := expr.(*ast.IdentLiteral); !isIdent && (isVariant || isEnum) {
				l, c := expr.Position()
				if lines, ok := bufferLines(path); ok && l <= len(lines) && strings.HasPrefix(lines[l-1][min(c-1, len(lines[l-1])):], alias+".") {
					add(l, c, len(alias))
				}
			}
			if ident, ok := expr.(*ast.IdentLiteral); ok && !ident.Synthetic && ident.Value != alias {
				l, c := ident.Position()
				if lines := fileLines(path); l >= 1 && l <= len(lines) && c >= 1 && c <= len(lines[l-1]) && strings.HasPrefix(lines[l-1][c-1:], alias+".") {
					add(l, c, len(alias))
				}
			}
			if ident, ok := expr.(*ast.IdentLiteral); ok && !ident.Synthetic && ident.Value == alias {
				if sym := m.info.Idents[ident]; sym != nil && sym.Kind == analyser.MODULE {
					l, c := ident.Position()
					add(l, c, len(alias))
				}
			}
		})
		walkTypeRefs(reflect.ValueOf(prog), func(ref ast.TypeRef) {
			if ref.Module == alias && ref.Line > 0 {
				add(ref.Line, ref.Col, len(alias))
			}
		})
	}
	return out, true
}

func isWordByte(c byte) bool {
	return c == '_' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= 0x80
}

func fileLines(file string) []string {
	if src, ok := fileBuffer[file]; ok {
		return splitLines(src)
	}
	if data, err := os.ReadFile(file); err == nil {
		return splitLines(data)
	}
	return nil
}

func identSpan(file string, line, col int, value string) (int, int) {
	lines := fileLines(file)
	if line < 1 || line > len(lines) || col < 1 || col > len(lines[line-1]) {
		return col, len(value)
	}
	text := lines[line-1]
	if strings.HasPrefix(text[col-1:], value) {
		return col, len(value)
	}
	end := col - 1
	for end < len(text) && (isIdentByte(text[end]) || text[end] == '.') {
		end++
	}
	segment := text[col-1 : end]
	dot := strings.LastIndexByte(segment, '.')
	if dot < 0 || dot == len(segment)-1 {
		return col, len(value)
	}
	return col + dot + 1, len(segment) - dot - 1
}
