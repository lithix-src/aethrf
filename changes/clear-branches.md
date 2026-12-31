# Clear merged branches, and lock versions

## Added

- **`task branch:list` and `task branch:clean`**, for those who work on the code: see which branches are fully in `main`, and delete
  those on GitHub and in your copy. See [Branches](../docs/RELEASES.md#branches).
- **`task release:protect`**: GitHub refuses to move or delete a published version. An administrator runs it once. See
  [A version never changes](../docs/RELEASES.md#a-version-never-changes).

## Handoff

`task check` passed on Linux x86-64, 2026-12-31.

`tests/branches` runs the script in copies of a made-up repository, and `tests/gh` the locking against a stand-in for `gh`. No earlier test
changed. The station did not change, and no radio was connected.

`task branch:list` listed the 10 branches that the repository had, compared with a check by hand. 8 of them had no work that `main` lacks. 7 of those were from
before GitHub deleted merged branches by itself, and one was pushed again after its merge, with nothing but a merge. The owner deleted all 8.

### Not verified

- `task release:protect` against GitHub: where this was built, nobody could change settings. Until somebody runs it, the tags are not locked.
