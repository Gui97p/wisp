package module

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Gui97p/wisp/internal/ast"
	"github.com/Gui97p/wisp/internal/diag"
)

const defaultEmbedLimit = 16 << 20

func resolveEmbeds(file string, program *ast.Program, errs *diag.List) {
	var decls []ast.Declaration
	for _, e := range program.Embeds {
		data, ok := readEmbedded(file, e, errs)
		if !ok {
			continue
		}
		value := &ast.StringLiteral{Value: escapeBytes(data)}
		value.SetPos(e.PathAt.Line, e.PathAt.Col)
		value.SetEndPos(e.PathAt.EndLine, e.PathAt.EndCol)

		decl := &ast.ConstDecl{Exported: e.Public}
		decl.Vars = []ast.Param{{Name: e.Name, Line: e.At.Line, Col: e.At.Col, EndLine: e.At.EndLine, EndCol: e.At.EndCol}}
		decl.Values = []ast.Expression{value}
		decl.SetPos(e.At.Line, e.At.Col)
		decl.SetEndPos(e.PathAt.EndLine, e.PathAt.EndCol)
		decls = append(decls, decl)
	}
	program.Declarations = append(decls, program.Declarations...)
}

func readEmbedded(file string, e ast.Embed, errs *diag.List) ([]byte, bool) {
	fail := func(format string, args ...any) *diag.Diagnostic {
		return errs.Add("", e.PathAt.Line, e.PathAt.Col, e.PathAt.EndLine, e.PathAt.EndCol, format, args...)
	}

	relative := filepath.FromSlash(e.Path)
	if e.Path == "" || filepath.IsAbs(relative) || strings.HasPrefix(e.Path, "/") {
		fail("the path of an #embed is relative to this file, and %q is not", e.Path)
		return nil, false
	}
	clean := filepath.Clean(relative)
	if clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		fail("an #embed cannot reach outside the folder of this file: %s", e.Path)
		return nil, false
	}

	path := filepath.Join(filepath.Dir(file), clean)
	info, err := os.Stat(path)
	if err != nil {
		fail("cannot embed %s: the file does not exist", e.Path)
		return nil, false
	}
	if info.IsDir() {
		fail("cannot embed %s: it is a folder", e.Path)
		return nil, false
	}

	limit := int64(defaultEmbedLimit)
	if e.LimitAt.Line != 0 {
		limit = e.Limit
	}
	if info.Size() > limit {
		fail("%s has %s, more than the limit of %s", e.Path, byteCount(info.Size()), byteCount(limit)).
			WithHelp("raise it with limit, as in #embed %s %q limit %d", e.Name, e.Path, info.Size())
		return nil, false
	}

	data, err := os.ReadFile(path)
	if err != nil {
		fail("cannot embed %s: %v", e.Path, err)
		return nil, false
	}
	return data, true
}

func byteCount(n int64) string {
	if n == 1 {
		return "1 byte"
	}
	return fmt.Sprintf("%d bytes", n)
}

func escapeBytes(data []byte) string {
	var b strings.Builder
	b.Grow(len(data))
	for _, c := range data {
		switch {
		case c == '\\' || c == '"':
			b.WriteByte('\\')
			b.WriteByte(c)
		case c == '\n':
			b.WriteString(`\n`)
		case c >= 0x20 && c < 0x7F:
			b.WriteByte(c)
		default:
			fmt.Fprintf(&b, `\x%02x`, c)
		}
	}
	return b.String()
}
