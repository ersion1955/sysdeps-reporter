package main

import (
	"io"
	"strings"
	"testing"
)

func TestRunEmptyDirExitsZero(t *testing.T) {
	dir := t.TempDir()
	var out, errb strings.Builder
	if code := run([]string{dir}, &out, &errb); code != 0 {
		t.Fatalf("run = %d, want 0", code)
	}
	if out.String() != "" {
		t.Fatalf("unexpected output %q", out.String())
	}
}

func TestRunWithoutArgsExitsTwo(t *testing.T) {
	if code := run(nil, io.Discard, io.Discard); code != 2 {
		t.Fatalf("run = %d, want 2", code)
	}
}
