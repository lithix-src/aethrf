# Notes on what is not released yet

Every pull request adds one file here, and writes in neither the [changelog](../CHANGELOG.md) nor the
[handoff](../HANDOFF.md). So two pull requests never change the same lines. When a
[version is made](../docs/RELEASES.md#publish-one), the notes are joined into both and deleted. Back to
the [README](../README.md).

The other files in this folder are therefore what `main` has and the newest version does not.
`task release:notes` prints them as one changelog, with what to do when upgrading.

## Write one

Name the file after the change, such as `changes/read-aircraft.md`:

```markdown
# Read aircraft

## Added

- **Read aircraft**: which aircraft are near, and how high. See
  [Read messages](../docs/DECODERS.md).

## Upgrading

- The journal gets a new format at the first start. An older version cannot open it afterwards.

## Handoff

`task check` and `task ui:test` passed on Linux x86-64. No radio was connected.

### Not verified

- How many aircraft are missed with a radio.
```

| Section | Holds | Goes to |
| --- | --- | --- |
| `Added`, `Changed`, `Fixed` | A list of what a user or client can notice. Leave out what does not apply | The changelog |
| `Upgrading` | A list of what someone has to know or do when they update | The changelog |
| `Handoff` | Always there: what was run and passed, which earlier tests changed and why, what was not verified, open edge cases. With headings of its own, from `###` | `docs/handoff/VERSION.md` |

- A link starts with `../` or is a web address, because the text moves. Links to other notes break,
  so they are refused.
- `tools/notes` checks every note in `task check`, and says what is wrong with it.
- To correct a note that is merged but not released, change that file.
- Say “with a radio” only if one was connected.
