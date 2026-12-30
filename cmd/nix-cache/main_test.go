package main

import (
	"bytes"
	"testing"
)

func TestRun(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name     string
		args     []string
		status   int
		out, err string
	}{
		{"no argument is a usage error", nil, 2, "", usage},
		{"an unknown command is a usage error", []string{"sweep"}, 2, "", usage},
		{"help prints the usage", []string{"help"}, 0, usage, ""},
		{"version prints the version", []string{"version"}, 0, version + "\n", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var out, errw bytes.Buffer
			if got := run(tc.args, &out, &errw); got != tc.status {
				t.Errorf("status = %d, want %d", got, tc.status)
			}
			if out.String() != tc.out {
				t.Errorf("stdout = %q, want %q", out.String(), tc.out)
			}
			if errw.String() != tc.err {
				t.Errorf("stderr = %q, want %q", errw.String(), tc.err)
			}
		})
	}
}
