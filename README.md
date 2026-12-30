# nix-cache

A Nix binary cache for firefly-engineering on a plain bucket: push from CI, public reads,
stateless garbage collection.

Read [`docs/spec.md`](docs/spec.md): the initial scope, and what is still to decide.

## Development

`direnv allow` or `nix develop`, then `just check`. [`AGENTS.md`](AGENTS.md) has the conventions.
