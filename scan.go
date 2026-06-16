package main

import (
	"debug/elf"
	"debug/macho"
	"debug/pe"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
)

// defaultLibDirs is the search path used when no --lib-dir flag is given.
var defaultLibDirs = []string{"/lib", "/lib64", "/usr/lib", "/usr/lib64", "/usr/local/lib"}

// Dep is one shared library referenced by one binary.
type Dep struct {
	Binary  string `json:"binary"`
	Library string `json:"library"`
	Missing bool   `json:"missing"`
}

// scanTree walks every root and collects dependencies for each regular file
// that parses as a binary. Anything else is skipped quietly.
func scanTree(roots, libDirs []string) ([]Dep, error) {
	var out []Dep
	seen := make(map[string]bool)
	for _, root := range roots {
		info, err := os.Stat(root)
		if err != nil {
			return nil, err
		}
		if !info.IsDir() {
			deps, derr := depsForFile(root, libDirs)
			if derr == nil {
				out = append(out, deps...)
			}
			continue
		}
		err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() || !d.Type().IsRegular() || seen[path] {
				return nil
			}
			seen[path] = true
			deps, derr := depsForFile(path, libDirs)
			if derr != nil {
				return nil
			}
			out = append(out, deps...)
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	sortDeps(out)
	return out, nil
}

// depsForFile returns one Dep per imported library, marking entries the search
// path cannot resolve.
func depsForFile(path string, libDirs []string) ([]Dep, error) {
	names, err := importNames(path)
	if err != nil {
		return nil, err
	}
	deps := make([]Dep, 0, len(names))
	for _, name := range names {
		if name == "" {
			continue
		}
		_, ok := resolveLib(name, libDirs)
		deps = append(deps, Dep{Binary: path, Library: name, Missing: !ok})
	}
	return deps, nil
}

// importNames reads the dynamic import table of an elf, macho or pe file.
func importNames(path string) ([]string, error) {
	if f, err := elf.Open(path); err == nil {
		defer f.Close()
		return f.ImportedLibraries()
	}
	if f, err := macho.Open(path); err == nil {
		defer f.Close()
		return f.ImportedLibraries()
	}
	if f, err := pe.Open(path); err == nil {
		defer f.Close()
		return f.ImportedLibraries()
	}
	return nil, fmt.Errorf("%s: not an elf, macho or pe binary", path)
}

// resolveLib looks for name inside dirs, in the order given.
func resolveLib(name string, dirs []string) (string, bool) {
	if filepath.IsAbs(name) {
		if isFile(name) {
			return name, true
		}
		return "", false
	}
	for _, dir := range dirs {
		candidate := filepath.Join(dir, name)
		if isFile(candidate) {
			return candidate, true
		}
	}
	return "", false
}

func isFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}

// filterMissing keeps only unresolved rows when onlyMissing is set.
func filterMissing(deps []Dep, onlyMissing bool) []Dep {
	if !onlyMissing {
		return deps
	}
	out := make([]Dep, 0, len(deps))
	for _, d := range deps {
		if d.Missing {
			out = append(out, d)
		}
	}
	return out
}

// formatDep renders one row for the plain text report.
func formatDep(d Dep) string {
	if d.Missing {
		return fmt.Sprintf("%s -> %s (missing)", d.Binary, d.Library)
	}
	return fmt.Sprintf("%s -> %s", d.Binary, d.Library)
}

func sortDeps(deps []Dep) {
	sort.Slice(deps, func(i, j int) bool {
		if deps[i].Binary != deps[j].Binary {
			return deps[i].Binary < deps[j].Binary
		}
		return deps[i].Library < deps[j].Library
	})
}
