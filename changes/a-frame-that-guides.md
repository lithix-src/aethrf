# A frame that guides

## Changed

- Every page has a [new look](../docs/UI.md#find-your-way-around). On a computer the menu is a column on the left, in the groups **Now**,
  **Kept** and **Set up**. On a phone **Menu** shows the same groups.
- Every block says in a word what it is about, and its edge has a color that means the same everywhere: teal was measured, blue was
  received, lime is yours to start or choose, amber needs you.

## Handoff

The linter, the check of the configuration, the tests of the documents and the architecture, and 216 tests of the page passed on Linux
x86-64. No Go code changed, so the tests with the race detector did not run again. No radio was connected.

- New test: `tests/ui/specs/frame.spec.js`. No earlier test changed.

### Not verified

- A real phone. The tests use a browser that behaves like one.
