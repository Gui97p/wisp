package lsp

import (
	"fmt"
	"log"
	"maps"
	"net/url"
	"path/filepath"
	"runtime/debug"
	"slices"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/Gui97p/wisp/internal/analyser"
	"github.com/Gui97p/wisp/internal/ast"
	"github.com/Gui97p/wisp/internal/diag"
	"github.com/Gui97p/wisp/internal/module"
)

type moduleAnalysis struct {
	mod       *module.Module
	merged    *ast.Program
	info      *analyser.Info
	diags     diag.List
	declFiles map[ast.Declaration]string
	layered   bool
}

type projectAnalysis struct {
	modules []moduleAnalysis
	tests   []moduleAnalysis
}

type analysisSlot struct {
	gen   uint64
	value *projectAnalysis
	err   error
}

var (
	generation   atomic.Uint64
	analysisMu   sync.Mutex
	analysisHold = map[string]analysisSlot{}
)

func invalidateAnalysis() {
	generation.Add(1)
}

func cachedAnalysis(key string, gen uint64, run func() (*projectAnalysis, error)) (*projectAnalysis, error) {
	if slot, ok := analysisHold[key]; ok && slot.gen == gen {
		return slot.value, slot.err
	}
	value, err := run()
	analysisHold[key] = analysisSlot{gen, value, err}
	return value, err
}

func analyseProject(path string) (*projectAnalysis, error) {
	gen := generation.Load()
	root := module.FindProjectRoot(filepath.Dir(path))

	analysisMu.Lock()
	defer analysisMu.Unlock()

	tg := analysisTarget(path)
	whole, err := cachedAnalysis("project:"+root+"|"+tg, gen, func() (*projectAnalysis, error) {
		return runProjectAnalysis(path, fileBuffer)
	})
	if err == nil && whole != nil && analysisHas(whole, path) {
		return whole, nil
	}

	entry := resolveProjectEntry(path)
	return cachedAnalysis("entry:"+entry+"|"+analysisTarget(entry), gen, func() (*projectAnalysis, error) {
		return runAnalysis(entry)
	})
}

func analysisHas(pa *projectAnalysis, path string) bool {
	for _, group := range [][]moduleAnalysis{pa.modules, pa.tests} {
		for _, m := range group {
			if slices.Contains(m.mod.FilePaths, path) {
				return true
			}
		}
	}
	return false
}

func runProjectAnalysis(path string, buffers map[string][]byte) (result *projectAnalysis, err error) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("analyser panic: %v\n%s", r, debug.Stack())
			result, err = nil, fmt.Errorf("the analysis failed")
		}
	}()

	modules, err := discoverProjectGraph(path, buffers)
	if err != nil {
		return nil, err
	}
	return analyseModules(modules), nil
}

func runAnalysis(entry string) (result *projectAnalysis, err error) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("analyser panic: %v\n%s", r, debug.Stack())
			result, err = nil, fmt.Errorf("the analysis failed")
		}
	}()

	modules, err := buildProjectGraph(entry, fileBuffer)
	if err != nil {
		return nil, err
	}

	return analyseModules(modules), nil
}

func analyseModules(modules []*module.Module) *projectAnalysis {
	result := &projectAnalysis{}
	exports := map[string]*analyser.ModuleInfo{}
	bases := make([]*module.Module, len(modules))
	complete := map[string]*module.Module{}
	for i, mod := range modules {
		bases[i] = mod.WithoutTestFiles()
		if bases[i] != mod {
			complete[mod.Path] = mod
		}
	}
	for _, mod := range bases {
		if len(mod.Parts) > 0 {
			analyser.LinkPackage(exports, mod.Path, mod.Parts)
		}
	}

	var tested [][]*module.Module
	for _, group := range module.Groups(bases) {
		items, ok := analyseGroup(group, exports)
		if !ok {
			continue
		}
		hasTests := false
		for i := range items {
			if _, has := complete[items[i].mod.Path]; has {
				items[i].layered = true
				hasTests = true
			}
		}
		result.modules = append(result.modules, items...)
		if hasTests {
			tested = append(tested, group)
		}
	}

	for _, group := range tested {
		full := make([]*module.Module, len(group))
		for i, mod := range group {
			full[i] = mod
			if original, has := complete[mod.Path]; has {
				original.PartOf = mod.PartOf
				full[i] = original
			}
		}
		items, ok := analyseGroup(full, maps.Clone(exports))
		if !ok {
			continue
		}
		for _, item := range items {
			if _, has := complete[item.mod.Path]; has {
				result.tests = append(result.tests, item)
			}
		}
	}
	return result
}

func analyseGroup(group []*module.Module, exports map[string]*analyser.ModuleInfo) (items []moduleAnalysis, ok bool) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("analyser panic: %v\n%s", r, debug.Stack())
			items, ok = nil, false
		}
	}()

	paths := make([]string, len(group))
	for i, mod := range group {
		paths[i] = mod.Path
	}
	analyser.PendingExports(exports, paths)

	analysers := make([]*analyser.Analyser, len(group))
	merges := make([]*ast.Program, len(group))
	declMaps := make([]map[ast.Declaration]string, len(group))
	for i, mod := range group {
		analyser.SetModuleDoc(exports, mod.Path, mod.Doc())
		merged, declFiles := mod.Merge()
		a := analyser.NewAnalyser(merged, exports, declFiles, mod.Path)
		a.SetImportErrors(mod.ImportErrors)
		a.SetPackageParts(mod.Parts)
		a.SetPhantoms(true)
		analysers[i], merges[i], declMaps[i] = a, merged, declFiles
	}
	analyser.AnalyzeGroup(analysers)

	for i, mod := range group {
		a := analysers[i]
		merges[i].Declarations = withoutGenerated(merges[i].Declarations)
		item := moduleAnalysis{mod: mod, merged: merges[i], info: a.Info(), declFiles: declMaps[i]}
		analyser.MirrorTemplates(merges[i], item.info)
		if a.HasDiagnostics() {
			item.diags = a.Errors()
		}
		analyser.SetExports(exports, mod.Path, a.Exports())
		items = append(items, item)
	}
	return items, true
}

func analyseEntry(path string) (*ast.Program, *analyser.Info) {
	program, info, _ := analyseEntryChecked(path)
	return program, info
}

func analyseEntryChecked(path string) (program *ast.Program, info *analyser.Info, clean bool) {
	pa, err := analyseProject(path)
	if err != nil || pa == nil {
		return nil, nil, false
	}

	if m := pa.moduleOf(path); m != nil {
		return m.merged, m.info, m.mod.ParseError == nil
	}
	return nil, nil, false
}

func bindModuleFile(info *analyser.Info, path string) {
	if info != nil && info.Module != nil {
		file := path
		info.Module.BindFile(&file)
	}
}

func declarationFiles(path string) map[ast.Declaration]string {
	pa, err := analyseProject(path)
	if err != nil || pa == nil {
		return nil
	}
	if m := pa.moduleOf(path); m != nil {
		return m.declFiles
	}
	return nil
}

func declarationsOf(program *ast.Program, files map[ast.Declaration]string, path string) *ast.Program {
	own := &ast.Program{}
	var templates []ast.Declaration
	for _, d := range program.Declarations {
		if files != nil {
			if file, known := files[d]; known && file != path {
				continue
			}
		}
		if fd, ok := d.(*ast.FuncDecl); ok && (len(fd.TypeParams) > 0 || (fd.Receiver != nil && len(fd.Receiver.Type.Args) > 0)) {
			templates = append(templates, d)
			continue
		}
		own.Declarations = append(own.Declarations, d)
	}
	own.Declarations = append(own.Declarations, templates...)
	return own
}

func withoutGenerated(decls []ast.Declaration) []ast.Declaration {
	kept := make([]ast.Declaration, 0, len(decls))
	for _, d := range decls {
		if fd, ok := d.(*ast.FuncDecl); ok {
			if fd.Generated {
				continue
			}
			if fd.Synthesized {
				fd.Body = nil
			}
		}
		kept = append(kept, d)
	}
	return kept
}

func uriToPath(uri string) string {
	u, err := url.Parse(uri)
	if err != nil {
		return strings.TrimPrefix(uri, "file://")
	}
	return u.Path
}

func pathToURI(path string) string {
	return (&url.URL{Scheme: "file", Path: path}).String()
}

type importablesSlot struct {
	gen   uint64
	value []module.ImportCandidate
}

var (
	importablesMu    sync.Mutex
	importablesCache = map[string]importablesSlot{}
)

func importablePaths(root string) []module.ImportCandidate {
	gen := generation.Load()
	importablesMu.Lock()
	slot, ok := importablesCache[root]
	importablesMu.Unlock()
	if ok && slot.gen == gen {
		return slot.value
	}
	value := module.ImportablePaths(root)
	importablesMu.Lock()
	importablesCache[root] = importablesSlot{gen, value}
	importablesMu.Unlock()
	return value
}
