package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"github.com/Gui97p/wisp/internal/diag"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/Gui97p/wisp/internal/module"
	"github.com/Gui97p/wisp/internal/target"
)

type stdCache struct {
	dir       string
	announced bool
}

func cacheBase() (string, error) {
	if base := os.Getenv("WISP_CACHE_DIR"); base != "" {
		return base, nil
	}

	userCache, err := os.UserCacheDir()
	if err != nil {
		return "", fmt.Errorf("cannot locate the cache directory (%s)", diag.Reason(err))
	}

	return filepath.Join(userCache, "wisp"), nil
}

func openStdCache(t target.Target) (*stdCache, error) {
	base, err := cacheBase()
	if err != nil {
		return nil, err
	}

	key, err := cacheKey()
	if err != nil {
		return nil, err
	}

	sum := sha256.Sum256([]byte(t.CompileKey()))
	dir := fmt.Sprintf("%s-%s", t.Name, hex.EncodeToString(sum[:])[:8])

	pruneCache(base, key)

	return &stdCache{dir: filepath.Join(base, key, dir)}, nil
}

func cacheKey() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	exeData, err := os.ReadFile(exe)
	if err != nil {
		return "", err
	}

	sum := sha256.Sum256(exeData)
	return hex.EncodeToString(sum[:])[:16], nil
}

type sourceHasher struct {
	modules map[string]*module.Module
	memo    map[string]string
	active  map[string]bool
}

func newSourceHasher(compiled []compiledModule) *sourceHasher {
	h := &sourceHasher{modules: map[string]*module.Module{}, memo: map[string]string{}, active: map[string]bool{}}
	for _, c := range compiled {
		h.modules[c.mod.Path] = c.mod
	}
	return h
}

func (h *sourceHasher) of(path string) string {
	if sum, ok := h.memo[path]; ok {
		return sum
	}
	mod, ok := h.modules[path]
	if !ok || h.active[path] {
		return ""
	}
	h.active[path] = true
	defer delete(h.active, path)

	sum := sha256.New()
	fmt.Fprintf(sum, "%s\x00", path)

	order := make([]int, len(mod.FilePaths))
	for i := range order {
		order[i] = i
	}
	sort.Slice(order, func(a, b int) bool {
		return filepath.Base(mod.FilePaths[order[a]]) < filepath.Base(mod.FilePaths[order[b]])
	})
	for _, i := range order {
		if i < len(mod.Buffers) {
			fmt.Fprintf(sum, "%s\x00%d\x00", filepath.Base(mod.FilePaths[i]), len(mod.Buffers[i]))
			sum.Write(mod.Buffers[i])
		}
	}

	deps := map[string]bool{}
	for _, imp := range mod.Imports {
		deps[imp.Path] = true
	}
	if path != "std/runtime" {
		deps["std/runtime"] = true
	}
	names := make([]string, 0, len(deps))
	for dep := range deps {
		names = append(names, dep)
	}
	sort.Strings(names)
	for _, dep := range names {
		fmt.Fprintf(sum, "%s=%s\x00", dep, h.of(dep))
	}

	result := hex.EncodeToString(sum.Sum(nil))[:16]
	h.memo[path] = result
	return result
}

func (c *stdCache) object(modPath, sourceKey string, build func(objPath string) error) (string, error) {
	objPath := filepath.Join(c.dir, filepath.FromSlash(modPath)+"."+sourceKey+".o")
	if _, err := os.Stat(objPath); err == nil {
		now := time.Now()
		os.Chtimes(objPath, now, now)
		return objPath, nil
	}

	if !c.announced {
		c.announced = true
		status("building the standard library modules this program uses (kept for the next builds)")
	}

	if err := os.MkdirAll(filepath.Dir(objPath), 0755); err != nil {
		return "", err
	}

	tmp := fmt.Sprintf("%s.tmp%d", objPath, os.Getpid())
	defer os.Remove(tmp)

	if err := build(tmp); err != nil {
		return "", err
	}
	if err := os.Rename(tmp, objPath); err != nil {
		return "", err
	}

	return objPath, nil
}

const (
	cacheMaxAge     = 7 * 24 * time.Hour
	cachePruneEvery = 24 * time.Hour
)

func pruneCache(base, current string) {
	marker := filepath.Join(base, ".pruned")
	if info, err := os.Stat(marker); err == nil && time.Since(info.ModTime()) < cachePruneEvery {
		return
	}
	os.MkdirAll(base, 0755)
	os.WriteFile(marker, nil, 0644)

	entries, err := os.ReadDir(base)
	if err != nil {
		return
	}
	cutoff := time.Now().Add(-cacheMaxAge)
	for _, e := range entries {
		if !e.IsDir() || !cacheKeyDir.MatchString(e.Name()) {
			continue
		}
		dir := filepath.Join(base, e.Name())
		if e.Name() == current {
			prunePlain(dir, cutoff)
			continue
		}
		if newestUse(dir).Before(cutoff) {
			os.RemoveAll(dir)
		}
	}
}

func newestUse(dir string) time.Time {
	var newest time.Time
	filepath.WalkDir(dir, func(_ string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if info, err := d.Info(); err == nil && info.ModTime().After(newest) {
			newest = info.ModTime()
		}
		return nil
	})
	return newest
}

func prunePlain(dir string, cutoff time.Time) {
	filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(p) != ".o" {
			return nil
		}
		if info, err := d.Info(); err == nil && info.ModTime().Before(cutoff) {
			os.Remove(p)
		}
		return nil
	})
}
