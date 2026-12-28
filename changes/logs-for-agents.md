# Logs that agents can read

## Added

- **Why something failed**: agents have the tool `aetherrf_read_logs`, and so has the local agent. It gives each problem once for each
  radio, port and model, with what it means and what to do. Over the API it is `GET /v1/logs/problems` and `GET /v1/logs`. See
  [Find out why something failed](../docs/LOGS.md).
- `task station:problems` prints the same on the computer, or the container's state if the station does not answer.
- The scan library has the method `why-something-failed`.
- More is logged: failed and expired scans, that the receiver works again, refused logins, refused tools, answers that the model did
  not give, crashes and power cuts.

## Changed

- Every line of the log has the same form, with a `part`, a stable `code` and fixed names for its details. A program that
  searches Docker's log for the old texts has to search for the codes.
- The log is also kept next to the journal, at most 2 MB, so it survives `task down` and updates.
- Secrets, serial numbers of boards, places and names of home directories are taken out of it. `task status` still shows the serial numbers.

## Handoff

The linter and all tests with the race detector passed on Linux x86-64, and so did the 151 browser tests. With the built program and
simulated data, a killed run was named as `crashed` at the next start, and a wrong configuration and a second station each printed one
line in the new form. No radio was connected.

One earlier test changed: `TestO_TheOfficialClientWorks` counts 23 reading and scanning tools instead of 22.
`TestWhatCanBeReadBelongsToAnOutput` lists the log among what is no output, which that test asks for.

### Not verified

- The container and `task station:problems` in it, which was only checked with a dry run.
- Whether a real model, such as qwen3.5:9b, picks the tool by itself and explains the log well. The model in the tests is scripted.
- How long 2 MB last on a busy station. Days to weeks is an estimate.

### Open edges

- Taking out secrets works by pattern, so a text of another program in an unknown form can get through.
- There is no screen for the log on the page.
