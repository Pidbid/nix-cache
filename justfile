# nix-cache: run `just` for the recipe list.

default:
    @just --list

build:
    go build -o bin/nix-cache ./cmd/nix-cache

# -trimpath and -buildvcs=false keep test results cached across jj workspaces.
test:
    gotestsum -- -race -trimpath -buildvcs=false ./...

fmt:
    gofmt -s -w .
    treefmt

# `treefmt` is the flake's formatter, on the dev shell's PATH: `nix fmt` without nix.
fmt-check:
    test -z "$(gofmt -s -l .)"
    treefmt --ci

lint:
    golangci-lint run ./...

# CLAUDE.md stays a symlink to AGENTS.md, so agent instructions have one source.
agents-check:
    #!/usr/bin/env bash
    set -euo pipefail
    if [ ! -L CLAUDE.md ] || [ "$(readlink CLAUDE.md)" != "AGENTS.md" ] || [ ! -f AGENTS.md ]; then
        echo "CLAUDE.md must be a symlink to AGENTS.md" >&2
        exit 1
    fi

# Every x86_64 Linux job takes its runner from the CI_RUNNER variable (AGENTS.md).
runner-check:
    #!/usr/bin/env bash
    set -euo pipefail
    bad=$(grep -n 'runs-on:' .github/workflows/*.yml | grep -vF "runs-on: \${{{{ vars.CI_RUNNER || 'ubuntu-latest' }}" || true)
    if [ -n "$bad" ]; then
        echo "a job names a runner outside the CI_RUNNER expression:" >&2
        echo "$bad" >&2
        exit 1
    fi

# What CI runs, minus `nix flake check`.
check: fmt-check lint agents-check runner-check test

flake-check:
    nix flake check --quiet
