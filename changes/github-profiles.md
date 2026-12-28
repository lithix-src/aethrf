# A GitHub login for each account

## Added

- **`task gh:login`, `gh:status`, `gh:list`, `gh:run` and `gh:pr-create`**, for those who work on the code: the GitHub CLI with a
  profile for each account, so that agents with different accounts on one computer do not change each other's login. See
  [Use GitHub with several accounts](../docs/workflows/GITHUB.md).

## Handoff

`task check` passed on Linux x86-64, 2026-12-28.

`tests/gh` runs the script against a stand-in for `gh`. No earlier test changed. The station itself did not change, and no radio was
connected.

With Task 3.55.0 and GitHub CLI 2.89.0, `task gh:list` and `task gh:status` named `~/.config/gh-profiles/aethrf` in an empty home
folder and created nothing there, also not `~/.config/gh`. That versions before 2.75 mix up logins in the keyring was read in the source
of `gh`, not tried.

### Not verified

- Signing in for real, and a pull request made with a profile: no account was signed in where this was built.
- macOS, and a computer with a keyring.
