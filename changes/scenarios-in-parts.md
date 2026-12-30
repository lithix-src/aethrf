# Run the scenarios in parts

## Changed

- `task check` and `task code:race` run the scenario tests in eight parts, four at a time, still with the race detector. One after the other
  they had come close to the 10 minutes that Go gives a package. The run fails if a scenario did not end exactly once.
- `task code:race` takes no options for `go test` any more. For those there is [`task code:test`](../docs/TASKS.md).

## Handoff

On Linux x86-64 with 4 processors, 2026-12-28: lint with 0 issues, and all tests with the race detector in 5 min 51 s, of which the
scenarios took 190 s. All 299 scenario tests ended, as many as there are in the code. `tests/race` runs the script on a small repository
and checks that a broken test, one that ends the program early, and a broken package outside of the scenarios each fail the run.
No earlier test changed. The page tests were not run, because nothing of the page changed.

### Not verified

- macOS, and a computer with 2 processors. Task itself was not installed: the script was started as the task does.
