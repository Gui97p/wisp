package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/Gui97p/wisp/internal/analyser"
	"github.com/Gui97p/wisp/internal/ast"
	"github.com/Gui97p/wisp/internal/lsp"
	"github.com/Gui97p/wisp/internal/modanalysis"
	"github.com/Gui97p/wisp/internal/module"
	"github.com/spf13/cobra"
)

var docCmd = &cobra.Command{
	Use:   "doc [module [symbol]]",
	Short: "Show the exported API of a module with its doc comments",
	Long: `Show the exported API of a module with its doc comments.

Without arguments it lists the modules that can be imported. With a module
path, as written in an import, it lists what the module exports. With a
symbol too, it shows just that one.`,
	Args:         cobra.MaximumNArgs(2),
	RunE:         runDoc,
	SilenceUsage: true,
}

func init() {
	addProjectFlags(docCmd)
}

func runDoc(cmd *cobra.Command, args []string) error {
	root, _, err := openProject(cmd)
	if err != nil {
		return err
	}

	if len(args) == 0 {
		for _, c := range module.ImportablePaths(root) {
			fmt.Println(c.Path)
		}
		return nil
	}

	files, err := module.ResolveImport(root, args[0])
	if err != nil {
		return err
	}

	modules, err := module.BuildGraphOfFiles(files)
	if err != nil {
		return err
	}

	analysed, err := modanalysis.Analyse(modules)
	if err != nil {
		return err
	}
	var program *ast.Program
	var exports, extensions map[string]*analyser.Symbol
	moduleDoc := ""
	if mod, found := analysed.Of(files[0]); found {
		program = analysed.Programs[mod.Path]
		exports = analysed.Info[mod.Path].Exports
		extensions = analysed.Info[mod.Path].Extensions
		moduleDoc = mod.Doc()
	}

	if exports == nil {
		return fmt.Errorf("module %q was not analysed", args[0])
	}

	names := make([]string, 0, len(exports))
	for name := range exports {
		names = append(names, name)
	}
	sort.Strings(names)

	if len(args) == 2 {
		sym, ok := exports[args[1]]
		if !ok {
			shown := false
			for _, ext := range extensions {
				shown = shown || ext.Ext.Name == args[1]
			}
			if !shown {
				return fmt.Errorf("module %q does not make %q public", args[0], args[1])
			}
			printExtensions(extensions, args[1])
			return nil
		}
		printSymbol(args[1], sym, program)
		return nil
	}

	if moduleDoc != "" {
		fmt.Println(moduleDoc)
		fmt.Println()
	}
	for i, name := range names {
		if i > 0 {
			fmt.Println()
		}
		printSymbol(name, exports[name], program)
	}
	printExtensions(extensions, "")
	return nil
}

func printExtensions(extensions map[string]*analyser.Symbol, only string) {
	list := make([]*analyser.Symbol, 0, len(extensions))
	for _, sym := range extensions {
		if sym.Generic != nil && sym.Generic.Func != nil && (only == "" || sym.Ext.Name == only) {
			list = append(list, sym)
		}
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].Ext.Name != list[j].Ext.Name {
			return list[i].Ext.Name < list[j].Ext.Name
		}
		return list[i].Ext.Receiver < list[j].Ext.Receiver
	})
	for _, sym := range list {
		fmt.Println()
		fmt.Println(analyser.ExtensionText(sym.Generic.Func))
		printDoc(sym.Doc, "    ")
	}
}

func printSymbol(name string, sym *analyser.Symbol, program *ast.Program) {
	fmt.Println(symbolLine(name, sym, program))
	printDoc(sym.Doc, "    ")
	printMethods(sym)
}

func printDoc(doc, indent string) {
	if doc == "" {
		return
	}
	for _, line := range strings.Split(doc, "\n") {
		fmt.Println(indent + line)
	}
}

func printMethods(sym *analyser.Symbol) {
	if sym.Generic != nil {
		type method struct {
			fd      *ast.FuncDecl
			generic bool
		}
		var decls []method
		for _, fd := range sym.Generic.Methods {
			decls = append(decls, method{fd, false})
		}
		for _, own := range sym.Generic.GenericMethods {
			if own.Generic != nil && own.Generic.Func != nil {
				decls = append(decls, method{own.Generic.Func, true})
			}
		}
		sort.Slice(decls, func(i, j int) bool { return decls[i].fd.Name < decls[j].fd.Name })
		for _, m := range decls {
			if !m.fd.Exported {
				continue
			}
			text := lsp.MethodDeclText(m.fd)
			if m.generic {
				text = lsp.GenericMethodDeclText(m.fd)
			}
			fmt.Println()
			fmt.Println("  " + text)
			printDoc(m.fd.Doc, "      ")
		}
		return
	}

	var methods map[string]*analyser.FuncType
	switch t := sym.Type.(type) {
	case *analyser.StructType:
		methods = t.Methods
	case analyser.NamedType:
		methods = t.Methods
	}
	names := make([]string, 0, len(methods))
	for name, ft := range methods {
		if ft.Exported {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	for _, name := range names {
		ft := methods[name]
		fmt.Println()
		fmt.Println("  " + analyser.FuncSignature(name, ft, ft.Decl))
		if ft.Decl != nil {
			printDoc(ft.Decl.Doc, "      ")
		}
	}
}

func symbolLine(name string, sym *analyser.Symbol, program *ast.Program) string {
	if sym.Generic != nil {
		if text := lsp.GenericDeclText(sym); text != "" {
			return text
		}
	}
	switch sym.Kind {
	case analyser.INTERFACE:
		for _, d := range program.Declarations {
			if decl, ok := d.(*ast.InterfaceDecl); ok && decl.Name == name {
				return lsp.InterfaceDeclText(decl)
			}
		}
		return "interface " + name
	case analyser.FUNC:
		if ft, ok := sym.Type.(*analyser.FuncType); ok {
			var decl *ast.FuncDecl
			for _, d := range program.Declarations {
				if fd, ok := d.(*ast.FuncDecl); ok && fd.Receiver == nil && fd.Name == name {
					decl = fd
				}
			}
			return analyser.FuncSignature(name, ft, decl)
		}
	case analyser.STRUCT:
		if st, ok := sym.Type.(*analyser.StructType); ok {
			return analyser.StructBody(st)
		}
	case analyser.TYPE:
		if nt, ok := sym.Type.(analyser.NamedType); ok {
			if nt.Enum {
				return analyser.EnumText(nt)
			}
			return fmt.Sprintf("type %s %s", name, analyser.TypeText(nt.Underlying))
		}
	case analyser.CONST:
		if sym.Const != nil {
			value := sym.Const.String()
			if sym.Const.Kind == analyser.ConstString {
				value = strconv.Quote(sym.Const.Str)
			}
			return fmt.Sprintf("const %s = %s", name, value)
		}
	case analyser.MODULE:
		return "module " + name
	}
	if sym.Type == nil {
		return name
	}
	return fmt.Sprintf("%s %s", analyser.TypeText(sym.Type), name)
}
