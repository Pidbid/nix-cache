package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/firefly-engineering/nix-cache/internal/storage"
	"github.com/firefly-engineering/nix-cache/internal/sweep"
)

const day = 24 * time.Hour

// runSweep is `nix-cache sweep`. The report goes to out, the same from a dry run as from a real
// one, and all else to errw.
func runSweep(ctx context.Context, args []string, dir string, clock func() time.Time, out, errw io.Writer) int {
	opts := sweep.Options{Retention: 30 * day, Grace: 7 * day}
	flags := flag.NewFlagSet("sweep", flag.ContinueOnError)
	flags.SetOutput(io.Discard) // fail says it
	flags.BoolVar(&opts.DryRun, "dry-run", false, "")
	flags.Func("retention", "", ageInto(&opts.Retention))
	flags.Func("grace", "", ageInto(&opts.Grace))
	if err := flags.Parse(args); errors.Is(err, flag.ErrHelp) {
		return say(out, usage, 0)
	} else if err != nil {
		return fail(errw, err, 2)
	}
	if flags.NArg() != 1 {
		return fail(errw, errors.New("sweep takes one cache, after the flags"), 2)
	}
	cacheDir, err := resolveCacheDir(flags.Arg(0), dir)
	if err != nil {
		return fail(errw, err, 2)
	}

	cache, err := storage.OpenDir(cacheDir)
	if err != nil {
		return fail(errw, err, 1)
	}
	defer cache.Close() //nolint:errcheck // nothing is written through the handle itself

	if opts.DryRun && say(errw, "dry run: nothing is deleted\n", 0) != 0 {
		return 1
	}
	report, err := sweep.Sweep(ctx, cache, clock, opts)
	if err != nil {
		// What a sweep deleted before it failed is worth knowing; one that failed earlier did nothing.
		if len(report.Deleted) > 0 {
			say(out, render(report), 0)
		}
		return fail(errw, err, 1)
	}
	return say(out, render(report), 0)
}

// render lays a report out: a line per object and per missing reference, then the totals.
func render(r sweep.Report) string {
	var b strings.Builder
	for _, d := range r.Deleted {
		fmt.Fprintf(&b, "delete\t%d\t%s", d.Size, d.Key)
		if d.StorePath != "" {
			fmt.Fprintf(&b, "\t%s", d.StorePath)
		}
		b.WriteByte('\n')
	}
	for _, m := range r.Missing {
		fmt.Fprintf(&b, "missing\t%s\tnamed by %s\n", m.Path, m.Referrer)
	}
	fmt.Fprintf(&b, "roots kept: %d, in %d roots files\n", r.Roots, r.RootsFiles)
	fmt.Fprintf(&b, "paths marked: %d\n", r.Marked)
	fmt.Fprintf(&b, "objects deleted: %d, %d bytes\n", len(r.Deleted), r.Bytes())
	fmt.Fprintf(&b, "missing references: %d\n", len(r.Missing))
	return b.String()
}

// resolveCacheDir returns the directory a cache argument names, relative to dir.
func resolveCacheDir(arg, dir string) (string, error) {
	if strings.Contains(arg, "://") {
		u, err := url.Parse(arg)
		if err != nil {
			return "", err
		}
		if u.Scheme != "file" || u.Host != "" || u.Path == "" || u.RawQuery != "" || u.Fragment != "" {
			return "", fmt.Errorf("not a directory or a file:///<directory> URL: %s", arg)
		}
		return u.Path, nil
	}
	if filepath.IsAbs(arg) {
		return arg, nil
	}
	return filepath.Join(dir, arg), nil
}

// ageInto returns a flag's parser that sets age.
func ageInto(age *time.Duration) func(string) error {
	return func(text string) error {
		parsed, err := parseAge(text)
		if err != nil {
			return err
		}
		*age = parsed
		return nil
	}
}

// parseAge reads a number of days, as 30d, or a Go duration.
func parseAge(text string) (time.Duration, error) {
	if days, ok := strings.CutSuffix(text, "d"); ok {
		n, err := strconv.ParseInt(days, 10, 64)
		if err != nil || n < 0 || n > int64(math.MaxInt64/day) {
			return 0, errors.New("not a number of days")
		}
		return time.Duration(n) * day, nil
	}
	age, err := time.ParseDuration(text)
	if err == nil && age < 0 {
		err = errors.New("an age is not negative")
	}
	return age, err
}
