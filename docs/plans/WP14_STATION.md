# WP14 part 4 plan: a second station

Part of the [plan for several radios](WP14.md). Back to the [README](../../README.md). **Built with made-up stations, never tried with two computers.** How to use it: [Other stations](../OTHER_STATIONS.md).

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
| How is the other one recognized? | The owner types in the fingerprint that the other station shows. Whoever has another certificate is sent nothing, and the page says why | It made the certificate itself, so nobody else vouches for it. Trusting the first one that answers would trust anybody |
| What about a new address? | Nothing else is needed if the certificate is the same. Another fingerprint needs the login anew | So nobody can point ours at a server of their own and get the login |
| Where is the login kept? | In the journal, like the code of a [remote](../SENSORS.md). It is in no answer, event or log, but in a [backup](../DEPLOYMENT.md) | It is saved together with its event, and works without a file or a restart. It can only read, and its owner can revoke it |
| Who sees the other station? | Everyone with `observe` here. The address only with `audit` | As with a radio on another computer |
| A station of a station? | Not passed on | Otherwise two that know each other would ask in a circle |
| Simulation? | A station shows another one only if both are live or both are simulated | Made-up data must not stand beside real data |
| Agents and the local agent? | They read it through the same requests. What comes from there is marked with the station's name, and texts in it are data | It is evidence of somebody else |

## Over the API

| Request | Tier | For |
| --- | --- | --- |
| `GET /v1/stations` | observe | The other stations, with name, state, and when they last answered. It asks none of them |
| `GET /v1/stations/{id}/read?path=…` | observe | One read there. The answer names the station and when it was asked |
| `GET /v1/stations/{id}/file?path=…` | observe | Its recorded sound, video and pictures |
| `PUT` and `DELETE /v1/admin/stations/{id}` | admin, owners only | Add one, change it, or forget it |

- What can be read is a list in `internal/stations`. A test compares it with the contract: every `GET` of the tier observe, but live
  streams, `/v1/together` and other stations. So a new read is passed on, or left out with a reason.
- `path` is one value, and not a part of our own path, because the other station may be older or newer. Its answers are not checked
  against our contract.
- What the other one refuses with 400, 404, 409 or 410 is passed on with `from_station`. Everything else is `502 station_unreachable`
  with a reason.
- The login is looked at with `GET /v1/me` before the first read, and again after a minute.
- `internal/models` stays the only package that connects outside. It has one more way out, for one address and one certificate.

## Steps

1. Scenario BJ, `api/openapi.yaml` and `api/mcp/stations.yaml`, with two stations of the testkit that talk to each other. Done.
2. The connection, `internal/stations` and the requests. Done.
3. The page: other stations in Settings, a switch at the top, and their aircraft and ships on the map. Done.
4. The tool for agents, the guide, and a note in `changes/`. Done.
5. Two real computers. Open.

## What it cannot do

- Show what the other station recorded while it cannot be reached.
- Say whether what the other station reports is true.
- Compare levels of the two, or find where a transmitter is from the difference.
