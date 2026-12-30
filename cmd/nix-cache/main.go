// Command nix-cache keeps a Nix binary cache on a plain bucket: it sweeps what no kept root
// reaches, and will push closures with the roots that keep them (docs/spec.md).
package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"time"
)

// version is set by the package's build.
var version = "dev"

const usage = `usage: nix-cache <command>

A Nix binary cache on a plain bucket: see docs/spec.md.

  nix-cache sweep [--dry-run] [--retention 30d] [--grace 7d] <cache>
                       delete what no kept root reaches from a cache:
                       a directory, or its file:// URL
  nix-cache help       print this
  nix-cache version    print the version

sweep:
  --dry-run            delete nothing, report what a sweep would delete
  --retention <age>    how long a roots file is kept once its ref has a newer one
  --grace <age>        the age under which nothing is deleted

An age is a number of days (30d) or a Go duration (36h).
`

func main() {
	dir, err := os.Getwd()
	if err != nil {
		os.Exit(fail(os.Stderr, err, 1))
	}
	os.Exit(run(context.Background(), os.Args[1:], dir, time.Now, os.Stdout, os.Stderr))
}

// run is the program given its arguments, its working directory, its clock and its two streams,
// and returns its exit status.
func run(ctx context.Context, args []string, dir string, clock func() time.Time, out, errw io.Writer) int {
	if len(args) > 0 && args[0] == "sweep" {
		return runSweep(ctx, args[1:], dir, clock, out, errw)
	}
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

// fail reports err on w and returns status.
func fail(w io.Writer, err error, status int) int {
	return say(w, fmt.Sprintf("nix-cache: %v\n", err), status)
}
