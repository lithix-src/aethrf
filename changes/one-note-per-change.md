# One note for each pull request

## Handoff

Only for whoever changes the code: `tools/notes`, `task release:notes` and `task release:join`.

On Linux x86-64, 2026-12-27: all Go tests with the race detector, the document samples, lint (0 issues) and
the example configuration passed. After that run only the wording of one error in `tools/notes` changed, and
its tests, `tests/arch` and lint ran again. The page tests did not run, because neither the page nor the API
changed. A version was made in a copy of the repository, and its links worked. No tag was made.

### Changes to tests

`TestDocsAreLinked` follows the changelog's link to the notes into each note in `changes/`. So their links
are checked too, and no list of notes has to be kept. Nothing else in it changed.

### Open edge cases

- Work that began before this was merged can still conflict once, in the old `Unreleased` section.
- Two notes about the same thing are not merged into one line. Whoever makes the version reads the result.
