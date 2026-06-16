package main

import (
	"fmt"
	"os"
)

func main() {
	roots := os.Args[1:]
	if len(roots) == 0 {
		fmt.Fprintln(os.Stderr, "usage: sysdeps <path>...")
		os.Exit(2)
	}
	deps, err := scanTree(roots, defaultLibDirs)
	if err != nil {
		fmt.Fprintf(os.Stderr, "sysdeps: %v\n", err)
		os.Exit(2)
	}
	missing := 0
	for _, d := range deps {
		fmt.Println(formatDep(d))
		if d.Missing {
			missing++
		}
	}
	if missing > 0 {
		os.Exit(1)
	}
}
