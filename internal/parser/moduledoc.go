package parser

import (
	"strings"

	"github.com/Gui97p/wisp/internal/ast"
	"github.com/Gui97p/wisp/internal/lexer"
)

func (p *Parser) moduleDoc(program *ast.Program) string {
	firstLine := 0
	var first ast.Declaration
	for _, d := range program.Declarations {
		line, _ := d.Position()
		if line > 0 && (first == nil || line < firstLine) {
			first, firstLine = d, line
		}
	}

	var block []lexer.Comment
	for _, c := range p.l.Comments() {
		if !c.Standalone || !strings.HasPrefix(c.Text, "///") {
			if len(block) > 0 {
				break
			}
			continue
		}
		if firstLine > 0 && c.Line >= firstLine {
			break
		}
		if len(block) > 0 && c.Line != block[len(block)-1].EndLine+1 {
			break
		}
		block = append(block, c)
	}
	if len(block) == 0 {
		return ""
	}

	lines := make([]string, len(block))
	for i, c := range block {
		lines[i] = commentText(c.Text)
	}
	text := strings.Join(lines, "\n")

	if first != nil {
		if _, isImport := first.(*ast.ImportDecl); !isImport && declarationDoc(first) == text {
			return ""
		}
	}
	return text
}

func declarationDoc(d ast.Declaration) string {
	switch decl := d.(type) {
	case *ast.FuncDecl:
		return decl.Doc
	case *ast.StructDecl:
		return decl.Doc
	case *ast.TypeDecl:
		return decl.Doc
	case *ast.InterfaceDecl:
		return decl.Doc
	case *ast.ConstDecl:
		return decl.Doc
	case *ast.VarDecl:
		return decl.Doc
	}
	return ""
}
