package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

const usageText = `sysdeps reports the shared libraries linked by a tree of binaries.

usage:
  sysdeps <path>... [flags]

flags:
  --missing-only   show only libraries that cannot be resolved
  --lib-dir <dir>  extra library search directory, repeatable
  --json           emit one JSON object per dependency
`

type stringList []string

func (s *stringList) String() string { return strings.Join(*s, ",") }

func (s *stringList) Set(v string) error {
	*s = append(*s, v)
	return nil
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("sysdeps", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() { fmt.Fprint(stderr, usageText) }

	missingOnly := fs.Bool("missing-only", false, "show only unresolved libraries")
	asJSON := fs.Bool("json", false, "emit JSON lines")
	var extraDirs stringList
	fs.Var(&extraDirs, "lib-dir", "extra library search directory")

	if err := fs.Parse(args); err != nil {
		return 2
	}
	roots := fs.Args()
	if len(roots) == 0 {
		fs.Usage()
		return 2
	}

	dirs := append(append([]string{}, defaultLibDirs...), extraDirs...)
	deps, err := scanTree(roots, dirs)
	if err != nil {
		fmt.Fprintf(stderr, "sysdeps: %v\n", err)
		return 2
	}
	rows := filterMissing(deps, *missingOnly)

	enc := json.NewEncoder(stdout)
	missing := 0
	for _, row := range rows {
		if row.Missing {
			missing++
		}
		if *asJSON {
			if err := enc.Encode(row); err != nil {
				fmt.Fprintf(stderr, "sysdeps: %v\n", err)
				return 2
			}
			continue
		}
		fmt.Fprintln(stdout, formatDep(row))
	}
	if missing > 0 {
		return 1
	}
	return 0
}
