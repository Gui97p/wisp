package modanalysis

import (
	"fmt"

	"github.com/Gui97p/wisp/internal/analyser"
	"github.com/Gui97p/wisp/internal/ast"
	"github.com/Gui97p/wisp/internal/module"
)

type Result struct {
	Info     map[string]*analyser.ModuleInfo
	Programs map[string]*ast.Program
	Modules  map[string]*module.Module
}

func (r *Result) Of(file string) (*module.Module, bool) {
	for _, mod := range r.Modules {
		for _, f := range mod.FilePaths {
			if f == file {
				return mod, true
			}
		}
	}
	return nil, false
}

func Analyse(modules []*module.Module) (*Result, error) {
	result := &Result{
		Info:     map[string]*analyser.ModuleInfo{},
		Programs: map[string]*ast.Program{},
		Modules:  map[string]*module.Module{},
	}
	for _, mod := range modules {
		if len(mod.Parts) > 0 {
			analyser.LinkPackage(result.Info, mod.Path, mod.Parts)
		}
	}

	for _, group := range module.Groups(modules) {
		paths := make([]string, len(group))
		for i, mod := range group {
			if mod.ParseError != nil {
				return nil, fmt.Errorf("%s has syntax errors: run `wisp check`", mod.ParseError.Path)
			}
			paths[i] = mod.Path
		}
		analyser.PendingExports(result.Info, paths)

		analysers := make([]*analyser.Analyser, len(group))
		for i, mod := range group {
			merged, declFiles := mod.Merge()
			a := analyser.NewAnalyser(merged, result.Info, declFiles, mod.Path)
			a.SetImportErrors(mod.ImportErrors)
			a.SetPackageParts(mod.Parts)
			analysers[i] = a
			result.Programs[mod.Path] = merged
			result.Modules[mod.Path] = mod
		}
		analyser.AnalyzeGroup(analysers)

		for i, mod := range group {
			analyser.SetExports(result.Info, mod.Path, analysers[i].Exports())
		}
	}
	return result, nil
}
