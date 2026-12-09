package lsp

import (
	"crypto/sha256"
	"fmt"
	"log"
	"os"
	"runtime/debug"
	"strings"
	"sync"

	"github.com/Gui97p/wisp/internal/analyser"
	"github.com/Gui97p/wisp/internal/modanalysis"
	"github.com/Gui97p/wisp/internal/module"
)

type candidateSlot struct {
	stamp      string
	extensions map[string]*analyser.Symbol
}

func candidateStamp(c module.ImportCandidate) string {
	var b strings.Builder
	for _, file := range c.Files {
		if open, ok := fileBuffer[file]; ok {
			fmt.Fprintf(&b, "%s:buffer:%x;", file, sha256.Sum256(open))
			continue
		}
		if info, err := os.Stat(file); err == nil {
			fmt.Fprintf(&b, "%s:%d:%d;", file, info.ModTime().UnixNano(), info.Size())
		}
	}
	return b.String()
}

var (
	candidateHold = map[string]candidateSlot{}
	candidateMu   sync.Mutex
)

func candidateExtensions(c module.ImportCandidate) map[string]*analyser.Symbol {
	stamp := candidateStamp(c)
	key := c.Path

	candidateMu.Lock()
	defer candidateMu.Unlock()
	if slot, ok := candidateHold[key]; ok && slot.stamp == stamp {
		return slot.extensions
	}
	extensions := analyseCandidate(c)
	candidateHold[key] = candidateSlot{stamp, extensions}
	return extensions
}

func analyseCandidate(c module.ImportCandidate) (extensions map[string]*analyser.Symbol) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("analyser panic: %v\n%s", r, debug.Stack())
			extensions = nil
		}
	}()

	modules, err := module.BuildGraphOfFiles(c.Files)
	if err != nil {
		return nil
	}
	analysed, err := modanalysis.Analyse(modules)
	if err != nil {
		return nil
	}
	if mod, found := analysed.Of(c.Files[0]); found {
		return analysed.Info[mod.Path].Extensions
	}
	return nil
}
