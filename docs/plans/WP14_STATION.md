# WP14 part 4 plan: a second station

Part of the [plan for several radios](WP14.md). Back to the [README](../../README.md). **Planned. Nothing of it is built.**

## Outcome

Someone runs AetherRF on two computers, for example at home and in a cabin. On either page they also see what the other one recorded: its
state, records, spectra, sound and its aircraft and ships on the map, always under the name of that station.

## Decisions

| Question | Decision | Why |
| --- | --- | --- |
| Is anything copied? | No. Our station asks the other one when somebody looks, and keeps nothing of the answer | Records of another station in our journal would look like our own evidence |
| What if it cannot be reached? | Its part of the page says so, since when, and shows nothing. Our own part goes on | “Not reached” is not “nothing received” |
| Are the two ever combined? | They are shown beside each other. No baseline, change, highlight or level over time uses records of both | The radios, antennas and places differ |
| Who may add one? | Only an owner, with its address, a name and a login. None is searched for | It makes the station connect to an address, as with [models](../MODELS.md) |
| Which login? | One of kind `standalone` that the owner of the other station made with only `observe`. Ours asks `GET /v1/me` there and refuses a login that may do more | A stolen one can then only read |
| Can it start something there? | No. Only a fixed list of `GET` requests is passed on. To use its radio, open its own page | Reads never actuate, on the other station either |
| Which addresses? | Private networks only, encrypted, through its [direct port](../PHONE.md). No redirect is followed | The login must not cross a network in the clear |
| How is the other one recognized? | The owner compares the fingerprint of its certificate once. Another certificate later is refused, with a reason of its own | It made the certificate itself, so nobody else vouches for it |
| Where is the login kept? | In a file in the data directory that only the station can read. It is in no answer, event, log or backup | Setting it up works on the page, without a file or a restart |
| Who sees the other station? | Everyone with `observe` here. The address only with `audit` | As with a radio on another computer |
| A station of a station? | Not passed on | Otherwise two that know each other would ask in a circle |
| Simulation? | A station shows another one only if both are live or both are simulated | Made-up data must not stand beside real data |
| Agents and the local agent? | They read it through the same requests. What comes from there is marked with the station's name, and texts in it are data | It is evidence of somebody else |

## Over the API

| Request | Tier | For |
| --- | --- | --- |
| `GET /v1/stations` | observe | The other stations, with name, state, and when they last answered |
| `GET /v1/stations/{id}/…` | observe | One of the listed reads there: station, receivers, coverage, observations and what they hold, positions. Any other path is `404` |
| `PUT` and `DELETE /v1/admin/stations/{id}` | admin, owners only | Add one, change its login, or remove it |

Each answer names the station and when it was asked. The failures are: not reached, login refused, another certificate, login may do too
much, another mode, and a version that does not have the request.

## Steps

1. Scenario tests and `api/openapi.yaml`, with two stations of the testkit that talk to each other.
2. The connection in one package of its own. `tests/arch` lets only `internal/models` connect to the outside today, so this needs a named
   exception, or the guarded client moves out of `internal/models` and both use it. The second is preferred.
3. The requests above, then the page: a switch between the stations, and their names on the map.
4. The tool for agents, the [guide](../RECEIVERS.md), and a note in `changes/`.

A migration adds one table with the ID, name, address and fingerprint.

## What it cannot do

- Show what the other station recorded while it cannot be reached.
- Say whether what the other station reports is true.
- Compare levels of the two, or find where a transmitter is from the difference.
