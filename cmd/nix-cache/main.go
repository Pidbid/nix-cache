// Command nix-cache keeps a Nix binary cache on a plain bucket: it pushes closures with the roots
// that keep them, and sweeps what no kept root reaches (docs/spec.md). It has no command yet.
package main

import (
	"fmt"
	"io"
	"os"
)

// version is set by the package's build.
var version = "dev"

const usage = `usage: nix-cache <command>

A Nix binary cache on a plain bucket. No command exists yet: see docs/spec.md.

  nix-cache help       print this
  nix-cache version    print the version
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run is the program given its arguments and its two streams, and returns its exit status.
func run(args []string, out, errw io.Writer) int {
	if len(args) == 1 {
		switch args[0] {
		case "help", "-h", "--help":
			return say(out, usage, 0)
		case "version", "--version":
			return say(out, version+"\n", 0)
		}
	}
	return say(errw, usage, 2)
}

// say writes text to w and returns status, or 1 when the write fails.
func say(w io.Writer, text string, status int) int {
	if _, err := fmt.Fprint(w, text); err != nil {
		return 1
	}
	return status
}
