# Logs that agents can read

## Added

- **Why something failed**: agents have the tool `aetherrf_read_logs`, and so has the local agent. It gives each problem once, with
  what it means and what to do. Over the API it is `GET /v1/logs/problems` and `GET /v1/logs`. See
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

Checks pending.
