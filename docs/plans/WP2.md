# WP2 plan: auth, grants and contention

Back to the [README](../../README.md). Builds on [WP1](WP1.md).

## Outcome

Brokers, agents and standalone clients can log in, read what they may read, and request
bounded observations. The station decides who goes next, never runs a request twice, and
stops a caller's work the moment its permission is withdrawn.

## Scope

In: credentials, enrollment, grants, `POST /v1/jobs`, idempotency, the queue,
cancellation, revocation, emergency stop, API-managed duties, retention changes, an
optional network port, and commands to manage access from the station.

Out: any receiver (WP3), observation diffs (WP3), the UI (WP4), the follow-up depth limit
and NATS (WP5). WP2 stores `parent_job_id` and checks that the caller can see the parent.

Until WP3 the shipped binary has no receiver adapter, so it declines every submission with
reason `adapter_unavailable`. The tests use the scripted receiver from WP1.

## The network port

**Closed unless configured.** Reasons: the station must work alone, and an open port that
nobody asked for is a risk without a benefit.

- `network.listen` opens it. Every call but `/v1/health` needs a bearer credential.
- Loopback may use plain HTTP. Any other address needs a TLS certificate, or an explicit
  `allow_plaintext: true` for a port that something else protects. Otherwise the config is
  refused: a bearer credential on a plain network belongs to whoever is listening.
- In Docker, `compose.network.yaml` is an opt-in file that publishes the port on the
  host's loopback only. The default container keeps `network_mode: none`.
- If the port cannot open, the station logs it, retries, and keeps observing.
- The owner's Unix socket always works, whatever happens to the network.

## Decisions

| Question | Decision | Why |
| --- | --- | --- |
| How does an owner log in over TCP? | A client of kind `owner`, enrolled only on the local socket | A stolen owner credential cannot make more of itself |
| Who goes first? | Whoever has waited longest, by due time or request time. Ties go to duties, then to request order | Deterministic, and neither side can starve the other |
| What does `start_within_seconds: 0` mean? | Now or not at all: `declined` with `receiver_busy` | The caller learns at once |
| Is a declined request kept? | Yes, as a `declined` job bound to its key. It uses no budget | A retry gets the same answer, and the owner can see refusals |
| What do observers learn about others' jobs? | Evidence and station events, without attribution. `job.*` events are left out | Scenario I isolation |
| What if the clock goes back? | Grant expiry and start deadlines move back with it | A clock step must never lengthen a permission |
| What if the journal fails during an emergency stop? | The receiver stops anyway and the call reports `500` | Safety does not wait for a disk |

## Files

| Path | Purpose |
| --- | --- |
| `internal/authority` | Pure: who may do what, credentials, refusals |
| `internal/journal/migrations/0002_access.sql` | Clients, grants, idempotency keys, job and event attribution |
| `internal/journal/{access,grants,queue,policy}.go` | Their SQL |
| `internal/station/{command,submit,queue,stop,admin}.go` | Commands into the one goroutine, admission, order, stopping |
| `internal/api/{auth,body,work,admin}.go` | Bearer check and the new operations |
| `internal/daemon/network.go` | The optional port |
| `cmd/aetherrf` | `enroll`, `clients`, `revoke-client`, `hold`, `release` |
| `taskfiles/access.yml`, `compose.network.yaml` | The same for a container |
| `docs/CLIENTS.md` | How to connect a program to the station |

## Edge cases

1. Reply lost, then retry, also after a restart: the original job, one receiver call.
2. Same key with other parameters, or for another operation: `409`.
3. Two principals use the same key: they do not affect each other.
4. The last job of a budget is retried: the original, not `429`.
5. Grant revoked while its job runs and the receiver returns evidence anyway: discarded.
6. Receiver ignores the stop: fault `unresponsive`, job `cancelled`, nothing else starts
   until it returns.
7. Grant expires with one running and one queued job: the first finishes, the second is
   `cancelled`.
8. Client revoked: its grants, their queued jobs and their running job go with it.
9. Power lost while `stopping`: `interrupted`. Queued jobs survive a restart and still
   expire on time.
10. Emergency stop survives a restart. Released duties run once and report missed slots
    with reason `emergency_stop`.
11. Profile removed from the config while a job waits for it: `cancelled`, `profile_unavailable`.
12. API duty whose profile left the config: retired at startup with an event.
13. Caller disconnects after the station accepted its request: the job stands.
14. Permission withdrawn between the bearer check and the decision: checked again there.
15. Other people's jobs and grants answer `404`, so their IDs cannot be probed.
16. Someone fills the queue: 16 waiting jobs per caller, 64 in total, then `queue_full`.

## Verification

```sh
task check
task code:test -- -run 'TestC_|TestD_|TestE_|TestF_|TestI_' ./tests/scenario
docker compose -f compose.yaml -f compose.network.yaml config
```
