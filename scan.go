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

// Dep is one shared library referenced by one binary.
type Dep struct {
	Binary  string `json:"binary"`
	Library string `json:"library"`
}

// scanTree walks every root and collects dependencies for each regular file
// that parses as a binary. Anything else is skipped quietly.
func scanTree(roots []string) ([]Dep, error) {
	var out []Dep
	seen := make(map[string]bool)
	for _, root := range roots {
		info, err := os.Stat(root)
		if err != nil {
			return nil, err
		}
		if !info.IsDir() {
			deps, derr := depsForFile(root)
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
			deps, derr := depsForFile(path)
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

func depsForFile(path string) ([]Dep, error) {
	names, err := importNames(path)
	if err != nil {
		return nil, err
	}
	deps := make([]Dep, 0, len(names))
	for _, name := range names {
		if name == "" {
			continue
		}
		deps = append(deps, Dep{Binary: path, Library: name})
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

func sortDeps(deps []Dep) {
	sort.Slice(deps, func(i, j int) bool {
		if deps[i].Binary != deps[j].Binary {
			return deps[i].Binary < deps[j].Binary
		}
		return deps[i].Library < deps[j].Library
	})
}
