# Architecture

One process, one journal, one receiver. Back to the [README](../README.md).

## Packages

| Package | Responsibility | Must not |
| --- | --- | --- |
| `cmd/aetherrf` | Parse arguments, pick a receiver, start the daemon | Hold logic |
| `internal/daemon` | Owner socket, start and stop order | Know about schedules |
| `internal/station` | Schedule, clock checks, recovery, judging evidence | Speak SQL or HTTP |
| `internal/receiver` | The only path to hardware, and the only package that may start a process | Invent data |
| `internal/journal` | All SQL. One writer, and a separate read-only `Reader` | Decide policy |
| `internal/api` | The HTTP contract over `Reader` and a status snapshot | Import the receiver or station |
| `internal/coverage` | Turn overlapping facts into one timeline; pure | Do I/O |
| `internal/profile` | Typed profiles and HackRF limits | |
| `internal/evidence` | What a receiver may report: evidence or a fault | |
| `internal/config` | Strict configuration | |
| `internal/testkit` | A scripted receiver and a test station with a fake clock | Reach the binary |

`tests/arch` enforces the boundaries that matter most.

## One goroutine decides

`station.Run` is a loop in a single goroutine. It owns the schedule and makes every
journal write. The receiver runs in a second goroutine and returns its result on a
channel. So there is never more than one observation at a time, and two writes never race.

## The life of an observation

1. A duty is due and the receiver is free. The earliest due duty wins, then config order.
2. The job is written as `running` **before** the receiver starts. A crash from here on
   leaves a visible interrupted job.
3. The receiver works under the profile's `max_duration`.
4. The station checks the evidence: right mode, a hardware serial, times that fit inside
   the attempt, possible gains. Evidence that cannot be true is rejected, not repaired.
5. Observation, spectrum, coverage, job and event are written in one transaction.

## Accounting for time

The journal stores what was observed and what is known to be missing. `idle` and
`no_record` are derived when someone asks, from what is absent.

- Each write stamps the session with a proof of life, at least once per heartbeat.
- At startup, the time since the last proof of life becomes an offline gap.
- If the wall clock moves more than real time did, the host slept or the clock was set.
  That is a gap too, although the process never stopped.
- If the wall clock goes back, a new session begins. A Raspberry Pi has no battery clock,
  so this happens in practice.

## Durability

SQLite in WAL mode with `synchronous=FULL`: an event that a client has read cannot
disappear in a power cut. That is what makes event cursors safe. The database itself
rejects simulated rows in a live journal and any edit to evidence, through triggers.

```
<data_dir>/station.lock             one station per data directory
<data_dir>/live/journal.db          real observations
<data_dir>/simulation/journal.db    simulated ones
```

## Changing the schema

Add the next numbered file in `internal/journal/migrations`. Never edit one that has been
merged. A station refuses to open a journal that is newer than itself.

Related: the [contract](specs/CONTRACT.md), the [hardware adapter](specs/HARDWARE_ADAPTER.md)
and the [scenarios](specs/SCENARIOS.md).
