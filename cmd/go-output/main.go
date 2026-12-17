// Command go-output self-identifies the installed library build: name,
// version (VCS-stamped per the fleet version-stamp standard), and the
// format enum values the root package defines. The per-format renderers
// (JSON, CSV, D2, ...) activate by importing their sub-module in the
// consumer's program — this binary only reports what the root carries.
package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/larsartmann/go-output"
	"github.com/larsartmann/go-output/pkg/version"
)

func main() {
	fmt.Printf("go-output %s\n", version.Version)
	fmt.Println("core formats: " + strings.Join(formats(), ", "))

	if len(os.Args) > 1 && os.Args[1] != "version" {
		fmt.Fprintf(os.Stderr, "unknown command %q; this binary only supports \"version\"\n", os.Args[1])
		os.Exit(2)
	}
}

func formats() []string {
	names := output.AllFormats
	out := make([]string, 0, len(names))

	for _, f := range names {
		out = append(out, string(f))
	}

	return out
}
