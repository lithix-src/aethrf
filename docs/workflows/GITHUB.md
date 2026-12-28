# Use GitHub with several accounts

For people and coding agents that work on this repository on a computer where other projects use other GitHub
accounts. Back to the [README](../../README.md). The way of a change is in [Develop](DEVELOP.md).

The GitHub CLI, `gh`, normally keeps one active login for the whole computer, in `~/.config/gh`. `gh auth switch`
changes it for every program at once, also in the middle of another agent's work. The `gh:` tasks give each account a
profile instead: a folder of its own, which only the one command that runs gets to see.

**The rule:** in this repository use `task gh:run -- …` and `task gh:pr-create -- …`. Never bare `gh`, and never
`gh auth switch`.

A cloud session, such as Claude Code on the web, is the exception. It has its own GitHub access, no other account beside it and no
profile, so it uses the access that it was given.

## Set up, once

You need [Task](../TASKS.md#install-it) and the [GitHub CLI](https://cli.github.com), version 2.75 or newer. `apt` on Ubuntu may
have an older one.

```sh
task gh:login     # asks its questions, then opens the browser
task gh:status    # says which profile, which folder and which account
task gh:list      # every profile on this computer
```

Options after `--` go on to `gh auth login`, for example `task gh:login -- --web`.

- Sign in with an account that may write to the repository. Any other can approve a pull request there, and not merge it.
- One profile holds one account. Signing in with a second one keeps both, and the last is used. `task gh:status` points that out.
  `task gh:run -- auth logout --hostname github.com --user NAME` removes one from the profile.
- The task leaves SSH keys alone: see [A key for this repository](#a-key-for-this-repository). `task gh:login -- --skip-ssh-key=false` has
  `gh` offer to upload one.
- After an interrupted login, ask `task gh:status`. `gh` stores the login before it uploads a key, so an error such as `key is already in
  use` comes after a login that works. If nobody is signed in, run `task gh:login` again. Nothing has to be cleaned up.

## Use it

```sh
task gh:run -- pr list --state open
task gh:run -- pr view 12 --comments
task gh:pr-create -- --base main --title "Read the tide" --body-file pr.md
```

- `gh:pr-create` refuses to run without options, and on `main` unless `--head` names a branch.
- The commands run in the main folder of the repository, so a path such as `pr.md` starts there.
- Task reads `{{` itself. For such output use `--jq` instead of `--template`, and put a text that contains it into a file for `--body-file`.
- If the command fails, Task ends with 201. `task -x gh:run -- …` passes on the exit code of `gh`.

## Choose a profile

| Setting | Default | Holds |
| --- | --- | --- |
| `GH_PROFILE` | `aethrf` | Name of the profile: 1 to 64 letters, digits, `.`, `_` and `-`, starting with a letter or digit |
| `GH_PROFILES_DIR` | `~/.config/gh-profiles` | Folder of all profiles, as an absolute path |

Both can be in the environment, or behind the task, which wins:

```sh
task gh:status GH_PROFILE=mycelis
GH_PROFILE=mycelis task gh:status
```

Other repositories can share the folder. A program that follows the same convention sets
`GH_CONFIG_DIR=~/.config/gh-profiles/NAME` for each `gh` that it starts.

## What keeps them apart

- Each `gh` gets `GH_CONFIG_DIR` for itself alone. `~/.config/gh` is neither read nor changed.
- `GH_TOKEN` and `GITHUB_TOKEN` would win over any profile, so the tasks leave them out.
- Without a login in the profile, nothing runs. It never falls back to another account.
- `gh` keeps the token in the keyring of the computer, or in the profile's folder if there is none. Before 2.75 it read from the keyring
  whatever login came last, of any profile. The tasks refuse such a version, unless the token is in the profile's folder.
- Never copy a profile's folder into a repository. It may hold the token.

## A key for this repository

The profile is for `gh`. `git push`, also the one that `gh:pr-create` offers, uses SSH, and by default the same key for every
repository. If this one has its own key, say so in your copy. The settings stay in `.git/config` and are never committed:

```sh
git remote -v                                       # has to start with git@github.com: or the key is not used
git remote set-url origin git@github.com:lithix-src/aethrf.git     # only if it starts with https://
git config --local core.sshCommand "ssh -i ~/.ssh/YOUR-KEY -o IdentitiesOnly=yes"
git push --dry-run origin HEAD:refs/heads/try-my-key               # changes nothing, and fails if the key may not write
git config --local --unset core.sshCommand          # takes it back
```

GitHub takes each key once: for one account, or as a deploy key of one repository. `key is already in use` means that it belongs to
another account or to a repository. A deploy key with write access is enough for `git push` here, and does not have to be uploaded again.
