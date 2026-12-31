# Releases

How versions are numbered, what each delivery level promises, and how to publish one. Back to
the [README](../README.md). What changed in each: [Changelog](../CHANGELOG.md).

## Which version am I running?

It is at the bottom of every page and under Settings. Also:

```sh
task status                                # the field "version"
curl -s http://127.0.0.1:8437/v1/health    # needs no login
docker image inspect aetherrf:local --format '{{index .Config.Labels "org.opencontainers.image.version"}}'
```

| It says | It is |
| --- | --- |
| `v0.1.0-beta.1` | Exactly that release |
| `v0.1.0-beta.1-3-gabc1234` | 3 commits after it, at commit `abc1234` |
| an ending of `-dirty` | Built with uncommitted changes |
| `abc1234` | A copy without any release in its history |
| `dev` | Built from a ZIP, or without [Task](TASKS.md) and the [install script](INSTALL.md), so nobody told it |

The git tag is the only place where the version is set. The build reads it.

## Delivery levels

| Level | Looks like | Promises |
| --- | --- | --- |
| Development | no tag | `main` passes `task check` |
| Beta | `v0.1.0-beta.1` | Also passes `task ui:test`. Something important is not proven with a radio yet, and the changelog says what |
| Release candidate | `v0.1.0-rc.1` | Everything in it was tried with a HackRF, and the [handoff](../HANDOFF.md) says how. Only fixes follow |
| Release | `v0.1.0` | A release candidate that ran for a week without a new serious fault |

`v1.0.0` is the first version in which every [scenario](specs/SCENARIOS.md) is proven with a
radio, wherever a radio takes part.

## Numbers

`vMAJOR.MINOR.PATCH`, after [Semantic Versioning](https://semver.org).

| Part | Goes up when |
| --- | --- |
| MAJOR | An API client or a configuration file that worked has to change. Before 1.0, MINOR goes up instead |
| MINOR | There is something new, or the journal gets a new format |
| PATCH | Only faults were fixed. Going back to an earlier PATCH is always possible |

`info.version` in `api/openapi.yaml` is the version that the contract belongs to, without
`-beta` or `-rc`. A test compares it with the changelog.

## Publish one

1. On a new branch from the newest `main`, join the [notes](../changes/README.md) of the pull requests:

   ```sh
   task release:join -- v0.2.0-beta.1
   ```

   It moves them into the changelog and into `docs/handoff/v0.2.0-beta.1.md`, lists that page in the
   [handoff](../HANDOFF.md#notes-of-each-version), and sets `info.version` in the contract.
2. Read the result. No file may have more than 400 lines, so after many changes move the whole lists to pages by subject, as
   [`v0.2.0-beta.1`](changelog/v0.2.0-beta.1-receive.md) did in `docs/changelog/` and `docs/handoff/`, and keep a short list in the changelog.
   Better make a version before that many changes. Put a few lines under the version's heading that say what is proven with a radio and
   what is not. Join lines about the same thing. “Upgrading” says if the journal format changed. Bring the
   rest of the handoff up to date. Open a pull request with it.
   People who are not developers may use the version now, so decide about copies of the records before an
   update. They are [off](DEPLOYMENT.md#data) since 2026-12-30, while there is one station. Before the station is
   shared, turn them on again: change the default in `tools/update/back-up.sh` and `install.sh`, their tests and `deploy/env.example`.
3. Merge it. Then, on the newest `main`:

   ```sh
   git switch main && git pull --ff-only
   task ui:test
   task release:check -- v0.2.0-beta.1    # changes nothing
   task release:tag -- v0.2.0-beta.1      # asks first, then publishes the tag
   ```

Pushing a tag needs write access. A deploy key is read-only unless “Allow write access” was
ticked when it was added to the repository on GitHub, and a key that lacks it has to be added
again. `release:tag` tries this before the tests. If the tag was made and only the push failed,
run `git push origin v0.2.0-beta.1`.

## A version never changes

A published tag is never moved, deleted or used again. A mistake gets the next number. So a version always means the same code, for
everybody who has it.

`release:tag` refuses a version that exists. That GitHub refuses to change one, too, is a setting of the repository. An administrator turns
it on once:

```sh
task gh:status           # the account has to be an administrator of the repository
task release:protect
```

It makes the rule “Version tags never change” for every tag that begins with `v`, without an exception for anybody, and turns on
immutable releases, which lock a release page and its files in the same way. New versions can still be published.
Look at it, or take it back, under Settings, Rules, Rulesets.

## Run a certain version

```sh
git fetch --tags
git switch --detach v0.1.0-beta.2      # the version you want; "git tag" lists them
AETHERRF_COPY_RECORDS=true task station:renew    # copies the records to backups/, then starts it
```

A version from before `task station:renew` needs `task station:backup` before the switch and `task up` after it.
`task update` goes back to the newest `main`.

Going back works as long as the journal format is the same. An older version refuses to open
a newer journal and leaves it as it is. Then
[restore a backup](DEPLOYMENT.md#restore-a-backup) that you made with the older version. Without one, stay on the newer version.

## Branches

- `main` is the only branch that stays. Everything arrives through a pull request, with a merge commit.
- A branch holds one piece of work and is deleted when that is merged. GitHub does it at the moment of the merge: “Automatically
  delete head branches” is on, under Settings, General.
- GitHub does that once. A push to the same name later makes the branch anew, and nothing deletes it until it is merged too. So do not
  push to a branch after its merge, except to begin the next piece of work from the newest `main`.
- Versions are tags. There are no release branches, and no branch is kept to remember an old state:
  [run that version](#run-a-certain-version).

Now and then, look at what is left:

```sh
task branch:list      # changes nothing
task branch:clean     # asks first
```

`branch:clean` deletes a branch, on GitHub and in your copy, only if `main` has every one of its commits, so nothing is lost.
It leaves the branch that you are on, and work that you never pushed. GitHub refuses if somebody pushed to the
branch in the meantime. A branch with commits that `main` does not have is work that waits, or was given up: ask who made it.
So merge without squashing: after a squash, `main` has a new commit instead of those of the branch, and the branch looks unmerged.
