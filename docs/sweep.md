# Scheduled sweep

`.github/workflows/sweep.yml` runs `nix-cache sweep` every Sunday and supports a manual dispatch.
It writes the command report to the GitHub Actions job summary.

## Safety switches

- `NIX_CACHE_SWEEP_URL` is an Actions secret containing the complete S3 cache URL required by the
  binary. The value is never stored in this repository.
- `SWEEP_DELETES` is a repository variable. Unless it is exactly `true`, the workflow always adds
  `--dry-run`.
- A manual run defaults to dry-run. Set the `dry_run` input to `false` only after reviewing a
  scheduled dry-run report and the bucket's soft-delete/versioning policy.

To undo a mistaken deletion, restore the affected objects through the storage provider's soft-delete
or version history, then leave `SWEEP_DELETES` unset until a new dry-run has been reviewed.
