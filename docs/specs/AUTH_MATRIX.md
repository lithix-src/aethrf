# Authority matrix

Implemented in `internal/authority`. How to use it: [Connecting clients](../CLIENTS.md).

## Actors

| Actor | Credential | Notes |
| --- | --- | --- |
| Owner | Unix socket access, or an owner credential over TCP | Always works, whatever else is offline |
| Broker | Enrolled client credential of kind `broker` | Any agent system. Mycelis is one, and none is required |
| Agent | Bearer grant minted by a broker | Short-lived, cannot mint |
| Standalone client | Enrolled client credential with its own policy | Isolated from every broker's runs |

Anyone who can open the socket is the owner. It is created `0660` for the service
user and group `aetherrf`. Add a person to that group only to make them an owner.

An owner credential is a client of kind `owner`. It has no scopes or profiles, because
nothing limits it. Only the local socket can enroll one, so a stolen owner credential
cannot create another.

A broker's scopes are its own right to `observe` and the most it can put in a grant. A
broker never submits jobs itself.

## Root

An owner can decide that nobody has an owner's rights over the network by a login alone ([how](../ROOT.md)). Until then nothing here applies.

| Who | Without root | With root |
| --- | --- | --- |
| The local socket | It always has root | Everything |
| A login of kind `owner` | Everything but what is for owners only, which answers `403 root_needed`. Also the emergency stop, but not its release | Everything |
| A standalone client with a key for root | What its scopes allow, and the emergency stop | Everything, as itself |
| A standalone client without one | What its scopes allow. With a code it can prove root too | Everything, as itself |
| Brokers, agents, MCP, the local agent | What they may | Never |

Changing how root is proven takes root itself, also while it is off: so a login that somebody copied cannot set it up. Enrolling
another `owner` stays with the socket.

## Managing clients

An owner can trust an enrolled client, for example an agent system such as Soma, with two
more scopes. Both are off unless the owner names them at enrollment, end when the client
is revoked, and work for any client.

| Scope | Allows |
| --- | --- |
| `audit` | Read everything: with `observe`, every caller's jobs, events and log entries with who did what. Also clients, grants, retention, connections and configuration. Never a secret |
| `manage` | Change standing duties, recipes, hardware defaults, the expected HackRF, more radios, the antennas and the page's settings. Review highlights, choose and test models |

- Neither can be put in a grant, so a managing client cannot pass them to its agents.
- `audit` shows other callers' jobs and grants. It does not allow cancelling or revoking them.
- `manage` is a lot of trust. A duty may use any profile, whatever the client's own list
  says.
- Only an owner changes how long records are kept, in either direction: a shorter limit deletes
  evidence for good, and a longer one can fill the disk. `audit` can read them.
- Only an owner changes the [limits](../LIMITS.md) of the station and the local agent. They bind the logins, so a login with `manage`
  could otherwise raise its own. Everyone with `observe` can read them.
- Enrolling and revoking clients, agent access, speech, the address of a model or of a radio on another computer, registered remotes and their codes, [links for other people](../PEOPLE.md), and the
  emergency stop, stay with owners. So no client can raise its own permissions or anyone else's.
- Each change is an event that names the client.

## The finder

The finder's recipes, `find-…`, `reception-check` and `look-closer`, are not part of any list until an owner
puts them there. `finder` among a client's or a grant's profiles stands for all of them. A
broker can pass on `finder`, or a single one of them. Owners may always use them.
That includes `find-aircraft-messages`, `find-ship-messages` and `find-devices-…`, which [read
messages](../DECODERS.md): whoever may use `finder` may use them, and whoever has `observe` may read what was found.
`find-pictures-437` and `find-pictures-145` receive [pictures of the space station](../PICTURES.md), and never sound.
`look-closer` measures how strong any range is, and nothing else. No other recipe takes a range from a caller.

## The local agent

When someone [lets the model scan](../DISCUSS.md#let-it-scan), the station mints a grant for it in their name: `observe` and
`submit`, their recipes, 7 jobs and 30 minutes (3 for the model, 4 for the station's own look), with `agent_id: local-agent` and the discussion as `run_id`. Nobody gets its
token. Everything on this page about grants holds for it. So a broker with `discuss` and `submit` can let the model scan
too: it may give the same grant to any agent.

[Playing and going live](../DISCUSS.md#play-watch-stop-open) for someone needs no grant: the station only answers with an `action`, and the page of that
person requests it with their login. So it works only for who holds `submit` and `live`, and the model itself never holds the receiver live. A
page tells the station what it shows only for the answer, and nobody else sees it. A
broker with both gets the `action` too, and [an agent with its grant](../START_FROM_A_SERVICE.md#5-let-the-local-agent-find-out-what-to-start) carries it out.

It [asks a phone](../PHONE_REQUESTS.md#with-the-local-agent) for something only while it answers an owner, and never where that phone is.

It [arranges the dashboard](../DASHBOARD.md) for whoever asks, only if they may do it themselves. The change names it and the discussion.

## Permission levels

A level is a name for a set of scopes, so that an owner can choose with one click or one
word. The station stores the scopes, and any other combination can still be chosen.

| Level | Scopes |
| --- | --- |
| `read` | `observe` |
| `operate` | `read` plus `submit`, `cancel` |
| `manage` | `operate` plus `audit`, `manage` |
| `full` | `manage` plus `override_rf_params`: everything but `live`, `arrange`, `locate` and `report` |

`full` is less than an owner: enrollment, permissions, retention and the emergency stop
stay out of it. Enrolling with a level and no profile list gives every profile the station has at that
moment. `GET /v1/capabilities` lists the levels for user interfaces.

No level includes `live`, `arrange`, `locate`, `report` or `discuss`. `report` lets a login [be another source](../MESH.md), and starts nothing. `locate` tells [where people are](../PLACE.md). `arrange` changes what the [first page](../DASHBOARD.md) shows on every screen that has
it open. It uses no receiver and reads nothing. `discuss` lets a login [ask the owner's model](../DISCUSS.md), which works on the
owner's computer and gets only what that login may read. A live session holds the receiver for longer than any scan, so an
owner names these scopes separately.

## Operations

| Operation | Tier | Owner | Broker | Agent | Standalone |
| --- | --- | --- | --- | --- | --- |
| Health | public | yes | yes | yes | yes |
| Station, its radios, limits, capabilities, whether it can speak, outputs, duties, profiles, [what fits together](../SEVERAL_BROADCASTS.md), who am I | observe | yes | `observe` | `observe` | `observe` |
| Coverage, observations, spectra and their outlines, the strongest signals, [channels](../CHANNELS.md), [how current everything is, and what is new](../REFRESH.md), frequencies and their levels, processing, the scan library, [the log](../LOGS.md#who-sees-what), kinds of signals, snapshots, visuals, sound, television, pictures, aircraft, ships, their positions, sensors and remotes, bands, finder, diffs, changes, highlights, interpretations, estimates, events | observe | yes | `observe` | `observe` | `observe` |
| Read and watch jobs | observe | all | own grants, or all with `audit` | own run | own, or all with `audit` |
| The [dashboard](../DASHBOARD.md), who changed it, [what the page can do](../ON_THE_PAGE.md), and the situation | observe | yes | `observe` | `observe` | `observe` |
| Arrange the dashboard, go back, reset it | operate | yes | `arrange` | `arrange` | `arrange` |
| [Where we are](../PLACE.md), and what is around | operate | yes | `locate` | `locate` | `locate` |
| See [other people](../PEOPLE.md) and where they share that they are. Numbers only as an owner | operate | yes | `locate` | `locate` | `locate` |
| Add and remove people, make and end their links | admin | yes | no | no | no |
| Say or forget where we are | operate | yes | no | no | `locate` |
| Read what [other sources](../MESH.md) found | observe | yes | `observe` | `observe` | `observe` |
| Say what [device](../DEVICES.md) one is, and learn what is asked of it | operate | over the network | no | no | `report` |
| See the owner's own [devices](../DEVICES.md) | admin | yes | `audit` | no | `audit` |
| Ask a device to report less | admin | yes | `manage` | no | `manage` |
| Ask [a phone](../PHONE_REQUESTS.md) to look again, to show something or to ask its person, and see what became of it | operate | yes, without root too | no | no | no |
| Learn what a phone is asked for, answer, and keep its last place, which this does not read | operate | over the network | no | no | own, `report` |
| Trust a phone, look for it, and see its exact place | admin | yes | no | no | no |
| See their places | observe | yes | `locate` | `locate` | `locate` |
| Take part, report, and leave | operate | any | no | own, `report` | own, `report` |
| Swap a [one-time code](../CLIENTS.md#a-code-that-works-once) for a secret | operate | the code only | the code only | no | the code only |
| End one's own login | operate | over the network | yes | no | yes |
| Submit job | operate | yes | no | `submit` | `submit` |
| Start a [refresh](../REFRESH.md), or join it | operate | yes | no | `submit` | `submit` |
| Stop a refresh | operate | any | no | own grant, `submit` | own, `submit` |
| Submit with RF overrides | operate | yes | no | `submit` + `override_rf_params` | `submit` + `override_rf_params` |
| Have a radio tuned anew with [`make_room`](../SEVERAL_BROADCASTS.md#two-television-channels) | operate | own only | no | own grant, `submit` | own, `submit` |
| Go live | operate | yes | no | `submit` + `live` | `submit` + `live` |
| [Ask a model](../DISCUSS.md), read, stop and delete discussions | operate | all | own, `observe` + `discuss` | no | own, `observe` + `discuss` |
| Send a call of a [tool server](../TOOL_SERVERS.md#after-a-click-or-by-itself) that the model proposed | operate | all | own, if the server is open to everyone | no | own, if the server is open to everyone |
| [Speak a question, and hear its answer, the summary of a view, or how a voice sounds](../VOICE.md) | operate | yes | `observe` + `discuss` | no | `observe` + `discuss` |
| [Let the model scan](../DISCUSS.md#let-it-scan) for a question | operate | yes | `observe` + `discuss` + `submit` | no | `observe` + `discuss` + `submit` |
| Keep a text of one's own as an [interpretation](../INTERPRETATIONS.md) | operate | yes | no | `submit` | `submit` |
| Keep an answer of the model, from an own discussion | operate | yes | `observe` + `discuss` | no | `observe` + `discuss` |
| Remove an interpretation | operate | any | own | own | own |
| Finish a live session, switch its recording | operate | any | own grants, `live` | own, `live` | own, `live` |
| Cancel job | operate | any | own grants | own, `cancel` | own, `cancel` |
| Mint or revoke grant | operate | yes | own grants | no | no |
| Read a grant | operate | any | own, or any with `audit` | no | no |
| Read retention, configuration, hardware defaults, clients, grants and the radios that are plugged in | admin | yes | `audit` | no | `audit` |
| Change duties, recipes, hardware defaults, the expected HackRF, [more radios](../RECEIVERS.md), the antennas, page settings with the [name](../VOICE.md#the-name-of-your-agent) and [voice](../VOICE.md#how-it-sounds) of the agent, reviews | admin | yes | `manage` | no | `manage` |
| Keep a [channel](../CHANNELS.md#keep-a-channel) in the list, or forget it | admin | yes | `manage` | no | `manage` |
| Choose how often the station refreshes by itself, and say that it moved | admin | yes | `manage` | no | `manage` |
| [Restart a HackRF](../RECEIVERS.md#restart-a-hackrf) | admin | yes | `manage` | no | `manage` |
| Add a [radio on another computer](../RECEIVERS.md#on-another-computer), or change it | admin | yes | no | no | no |
| See the address of one | observe | yes | `audit` | no | `audit` |
| Change retention, or the [limits](../LIMITS.md), and [delete a recording](../RECORDINGS.md#delete-one) | admin | yes | no | no | no |
| Search for, register, list or remove a [remote of the owner](../SENSORS.md#register-a-remote-of-your-own), and see its code | admin | yes | no | no | no |
| Connect [tool servers](../TOOL_SERVERS.md), choose their tools, and forget them | admin | yes | no | no | no |
| See them, without tokens | admin | yes | `audit` | no | `audit` |
| Choose where the model [may search](../DISCUSS.md#let-it-search-the-internet) on the internet | admin | yes | no | no | no |
| See [connections](../MODELS.md) to models, and where they may search | admin | yes | `audit` | no | `audit` |
| [Search for a model server](../MODELS.md#2-tell-the-station), set or forget its address | admin | yes | no | no | no |
| Ask a server for its models, choose one, test a connection | admin | yes | `manage` | no | `manage` |
| Enroll or revoke a client | admin | yes | no | no | no |
| Enroll an owner credential | admin | socket only | no | no | no |
| Turn agent access (MCP) on or off, and [speech](../VOICE.md#turn-it-on) | admin | yes | no | no | no |
| Emergency stop | admin | yes, without root too | no | no | with a key for root |
| Release it | admin | yes | no | no | no |
| See whether root is on, prove it, lock it | operate | yes | no | no | yes |
| See its keys and sessions | admin | yes | `audit` | no | `audit` |
| Change how root is proven, turn it on or off | admin | with root | no | no | no |

The [MCP tools](MCP.md#tools) are these operations under other names. They add no rights.

Tiers do not imply each other. `submit` does not grant `observe`.

"Own" for an agent's `cancel` means jobs of its own grant. For reading it means its whole
run. Standing-duty jobs are visible to the owner only; their evidence is visible to every
observer.

## Grant

`agent_id`, `team_id`, `run_id`, `scopes`, `profiles`, `ttl_seconds`, `max_jobs`.

- Scopes: `observe`, `submit`, `cancel`, `override_rf_params`, `live`, `arrange`, `locate`, `report`. `audit`, `manage` and
  `discuss` are refused, also when an owner mints.
- A broker can mint only scopes and profiles its own enrollment allows.
- Attribution on jobs and events comes from the grant, never from the request body.
- The station stores a hash of the token. The token is returned once.
- If the station's clock goes back, `expires_at` moves back with it. A clock step can
  shorten a grant and never lengthens it.

```
active -> expired     (ttl_seconds passed)
active -> exhausted   (max_jobs used; reads still work)
active -> revoked     (broker or owner)
```

## Revocation

In one step the station: refuses new calls with `401`, cancels the grant's queued
jobs, and moves its running job to `stopping`. Output that arrives after that point is
discarded at the process boundary, and the job ends `cancelled` with no observation.

Revoking a client does the same for the client and for every grant it minted, and deletes what they [reported](../MESH.md) as sources.

A login made with `one_time` begins with a code. It works for 15 minutes and does one thing: it sets the secret that the device made. Until then the
login can do nothing, and if nobody uses the code it is revoked. A login with `report` and without `observe` is one device, and can be one source.

Expiry answers `401` to every call and cancels queued jobs. A running job may finish within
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
