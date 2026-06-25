package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolveLibFindsSibling(t *testing.T) {
	dir := t.TempDir()
	lib := filepath.Join(dir, "libdemo.so.1")
	if err := os.WriteFile(lib, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, ok := resolveLib("libdemo.so.1", []string{dir})
	if !ok || got != lib {
		t.Fatalf("resolveLib = %q, %v", got, ok)
	}
	if _, ok := resolveLib("libnope.so", []string{dir}); ok {
		t.Fatal("unexpected resolve of missing library")
	}
}

func TestScanTreeSkipsPlainFiles(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "notes.txt"), []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	deps, err := scanTree([]string{dir}, nil)
	if err != nil {
		t.Fatalf("scanTree: %v", err)
	}
	if len(deps) != 0 {
		t.Fatalf("expected no deps, got %d", len(deps))
	}
}

func TestImportNamesOnSelf(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Skip("no executable path")
	}
	names, err := importNames(exe)
	if err != nil {
		t.Skipf("test binary not parseable: %v", err)
	}
	if len(names) == 0 {
		t.Skip("no dynamic imports in test binary")
	}
}

func TestFilterMissing(t *testing.T) {
	deps := []Dep{
		{Binary: "bin/a", Library: "libc.so.6"},
		{Binary: "bin/a", Library: "libz.so.1", Missing: true},
	}
	got := filterMissing(deps, true)
	if len(got) != 1 || got[0].Library != "libz.so.1" {
		t.Fatalf("filterMissing = %+v", got)
	}
	if len(filterMissing(deps, false)) != 2 {
		t.Fatal("filterMissing should pass rows through when disabled")
	}
}

func TestFormatDep(t *testing.T) {
	line := formatDep(Dep{Binary: "bin/a", Library: "libz.so.1", Missing: true})
	want := "bin/a -> libz.so.1 (missing)"
	if line != want {
		t.Fatalf("formatDep = %q, want %q", line, want)
	}
}
