# Authority matrix

Implemented in WP2. WP1 ships only the owner's local socket.

## Actors

| Actor | Credential | Notes |
| --- | --- | --- |
| Owner | Unix socket access, or an owner credential over TCP | Works with Mycelis offline |
| Broker | Enrolled client credential with `mint_grants` | Mycelis is one broker |
| Agent | Bearer grant minted by a broker | Short-lived, cannot mint |
| Standalone client | Enrolled client credential with its own policy | Isolated from Mycelis runs |

Anyone who can open the socket is the owner. It is created `0660` for the service
user and group `aetherrf`. Add a person to that group only to make them an owner.

## Operations

| Operation | Tier | Owner | Broker | Agent | Standalone |
| --- | --- | --- | --- | --- | --- |
| Health | public | yes | yes | yes | yes |
| Station, capabilities, duties, profiles | observe | yes | `observe` | `observe` | `observe` |
| Coverage, observations, events | observe | yes | `observe` | `observe` | `observe` |
| Read jobs | observe | all | own grants | own run | own |
| Submit job | operate | yes | no | `submit` | `submit` |
| Submit with RF overrides | operate | yes | no | `submit` + `override_rf_params` | `submit` + `override_rf_params` |
| Cancel job | operate | any | own grants | own, `cancel` | own, `cancel` |
| Mint or revoke grant | operate | yes | own grants | no | no |
| Duties, retention, hardware defaults, clients | admin | yes | no | no | no |
| Emergency stop and release | admin | yes | no | no | no |

Tiers do not imply each other. `submit` does not grant `observe`.

## Grant

`agent_id`, `team_id`, `run_id`, `scopes`, `profiles`, `ttl_seconds`, `max_jobs`.

- Scopes: `observe`, `submit`, `cancel`, `override_rf_params`. No admin scope exists,
  so no grant can carry one.
- A broker can mint only scopes and profiles its own enrollment allows.
- Attribution on jobs and events comes from the grant, never from the request body.
- The station stores a hash of the token. The token is returned once.

```
active -> expired     (ttl_seconds passed)
active -> exhausted   (max_jobs used; reads still work)
active -> revoked     (broker or owner)
```

## Revocation

In one step the station: refuses new calls with `401`, cancels the grant's queued
jobs, and moves its running job to `stopping`. Output that arrives after that point is
discarded at the process boundary, and the job ends `cancelled` with no observation.

Expiry stops new submissions and cancels queued jobs. A running job may finish within
its own bounded duration.

## RF overrides

`policy.allow_manual_overrides` is enforced on the server.

| Actor | Policy off | Policy on |
| --- | --- | --- |
| Owner | allowed | allowed |
| Agent, standalone | 403 | needs `override_rf_params` |

`ui.advanced_rf_controls` only shows or hides controls. It authorizes nothing. An
override makes a one-off job, tagged `config_source: manual_override`. It never
changes a standing duty.
