# Sign in to GitHub without uploading a key

## Fixed

- `task gh:login` no longer offers to upload an SSH key, and so no longer fails with `key is already in use` after a login that
  worked. See [A key for this repository](../docs/workflows/GITHUB.md#a-key-for-this-repository).

## Added

- `task gh:status` says when a profile holds more than one account, and how to remove one.

## Handoff

On Linux x86-64 with four cores, 2026-12-28, `task check` ended with one failure: `internal/receiver/hackrf`, which this change does not touch,
ran over the 10 minutes that Go gives a package while others ran beside it. Run alone, with the race detector and the same limit, all 42 of its
tests passed in 6 minutes. Everything else passed in `task check`.

`tests/gh` has new tests, against a stand-in for `gh`. No earlier test changed. The station did not change, and no radio was connected.

The first real sign-in, on WSL without a keyring, worked up to the key, which showed the failure. That `gh` stores the login before it uploads
a key was read in its source. On the same computer, `task gh:status` then showed the login, and `git push --dry-run` passed with a key set
for the repository. With `gh` 2.89.0 and made-up tokens, `auth logout` removed one of two accounts and kept the other.

### Not verified

- Signing in for real with this change.
