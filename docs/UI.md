# The web page

What the station measured, where it was blind, and one safe way to look again. Back to the
[README](../README.md). It is served by the station itself: no second service, no account,
no internet.

## Open it

No radio at hand? `task demo` starts a simulated station and prints its link.

```sh
task up          # start the station
task ui          # print a link, and open that link in a browser on this computer
```

Without Task: `docker compose exec station aetherrf sign-in`. Without Docker:
`aetherrf sign-in`.

The link signs you in as the owner, so treat it like a password. Its secret comes after the
`#`, which browsers do not send, and the page removes it from the address at once. Each link
is a login of its own. End one under Settings, Access & agents.

`task ui` needs the network port. If it says that the port is closed, add this line to
`.env`, which older copies do not have, and run `task up`:

```sh
COMPOSE_FILE=compose.yaml:compose.network.yaml
```

Without Docker, set `network.listen: 127.0.0.1:8437`
([Configuration](CONFIGURATION.md#network)). From another computer, use an SSH tunnel:
[Connecting clients](CLIENTS.md#1-open-the-port).

## The screens

| Screen | Answers |
| --- | --- |
| Station | What did the last sweep show? What changed from the usual level? |
| History | How did one frequency behave? When was nobody watching, and why? |
| Queue | Who has the receiver, who is next, what ran lately? |
| Records | One observation, its settings, who asked for it, and a comparison. Export as JSON |
| Recipes | What can this station look at, how often, and what does it cost? |
| Settings | Local setup, how long data is kept, logins, agent grants, RF engineer mode |
| Station health | Behind the status at the top right: what is broken and how to fix it |

The bar under the menu is on every screen. It says who has the receiver and holds **Stop
observation** and **Emergency stop**.

## What it promises

- **Looking never scans.** Only four buttons use the radio: Start scan, Run one-off scan,
  Check receiver, and accepting a new receiver, which then checks it. A second click or a
  lost reply does not scan twice.
- **Blind time is marked, never filled in.** Solid cyan is observed, amber stripes a
  hardware fault, slate dashes the station being off, purple stripes simulation. Lines break
  at gaps.
- **Stopped means stopped.** “Stop requested” becomes “Stopped at a safe boundary” only when
  the station reports it. The partial reading is discarded. Standing duties stay.
- **It says when it does not know.** If the station stops answering, a banner gives the age
  of what you see.

### What “typical” means

The median level of up to 200 earlier sweeps with the same range, bins and gains. The
typical range holds 8 of 10 of them. It takes 12 sweeps to have one. In History they come
from before the period shown, or, on a young station, from its first half. A level counts as
risen when it and every sweep since lie above that range. Levels are relative dB, not
calibrated, and never say who transmitted.

## RF engineer mode

Off by default. Settings, **Advanced RF controls** adds **Tune** to the Station screen: LNA
and VGA gain, front-end amp, antenna power and bin width, for one scan.

- It never changes a recipe or a standing duty. The result is marked `manual_override`.
- The amp starts off and warns about overload. Antenna power needs a separate confirmation.
- The switch only shows the controls. Other logins also need `override_rf_params` and
  [`policy.allow_manual_overrides`](CONFIGURATION.md#policy). The owner may always.
- Sample rate and filter are shown but fixed: a HackRF sweep has only 20 MS/s and 15 MHz.
- The page says “applied”, not “confirmed”: a HackRF cannot report its gains.
- **Save as custom recipe** keeps a setting for later, under a name of its own.

## Agents

The page is complete without any. Under Access & agents you can add a login for an agent
system or a program with one of four [levels](specs/AUTH_MATRIX.md#permission-levels), and
see and revoke what agents hold. Work by an agent carries its agent and run in the bar, the
queue and the record.

## Not there yet

| Missing | Why |
| --- | --- |
| Connections from the station to agent systems and models | [Work package 5](specs/CONNECTIONS.md). The switch is shown, off and disabled |
| Agent comments beside the evidence, and approving an agent's scan | Work package 5 |
| Decoding ships, aircraft or sensors | No adapter yet. The AIS and 433 MHz recipes show activity only |
| Choosing the number of sweeps for one scan | The API has no such setting. Each recipe fixes it |
| Keeping the first sweeps of a stopped scan | A stopped job stores nothing ([contract](specs/CONTRACT.md#jobs)) |
| Recording which antenna was used | Not in the evidence |
| Seeing power as it is measured | A finished sweep appears within a second or two |

## Test it

```sh
task ui:test                       # needs Go and Node.js; downloads a browser once
task ui:test -- specs/agents.spec.js
task ui:shots                      # a picture of every screen
```

Each test starts a whole station with a scripted receiver and a made-up past
(`tests/ui/station`). Its data was never measured, and its serial number ends in `testonly`.
How the page is built: [Architecture](ARCHITECTURE.md#the-web-page).
