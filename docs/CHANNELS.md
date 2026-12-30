# The channels that arrive here

A short list of television channels, FM stations and weather channels that you can watch or hear where the station is now. The page
makes its buttons from it, and services and agents get the same list. Built, and tested with made-up signals.
Back to the [README](../README.md).

## On the page

Open **Live**. Each button is a channel that arrives here, or one that someone keeps. The most useful comes first.

| You see | It means |
| --- | --- |
| A normal button | It was in the newest look |
| A dimmed button | The newest look missed it, or nobody looked for a day |
| A star | Someone keeps it in the list |
| **All … and settings** | The rest of the list, with how each one arrives |
| “On the air, but could not be received” | A try in the last 6 hours failed. You can still enter it |

Beside **Look now** it says when the station last looked.

- **Look now** scans the bands once, which takes some seconds. While something plays on the only radio it is off, so that nothing is interrupted.
- **Look every 30 minutes**, under **All … and settings**, adds that to the schedule. Use it if the station moves. A look that is due while someone watches waits until they stop. For FM, the usual
  schedule does this already.
- **Any other channel** goes into the field beside **Watch** or **Listen**.

You can also ask the local agent for a station [by its name](ON_THE_PAGE.md#connect-to-a-station). It takes the names from this list only.

If the station moves, or you change the antenna, look once: new channels are there at once. One that does not arrive any more goes after
three looks without it. To start afresh at once, name the new antenna on **Find**.

### Keep a channel

Open **All … and settings** and press the star of a channel. It then stays in the list, also where it does not arrive, and says so. Owners and logins with
`manage` can do that, and everyone sees it.

## How it is chosen

| Rule | Why |
| --- | --- |
| A channel stays if one of the newest **three** scans that cover it shows it | One weak scan must not take away a channel that works |
| Watching or listening counts like a scan. What arrived then comes before what is only strong | A strong channel is not always a readable one |
| A television channel has to fill most of its 6 MHz | A single line in it is no station |
| Only scans with narrow bins count: 200 kHz for television, 100 kHz for FM, 25 kHz for weather radio | The reception check looks at everything, and is too coarse for weak stations |
| Records from before another antenna was named, and those older than 7 days, do not count | They are about something else |
| With [several radios](RECEIVERS.md), the best of them decides | One may have the better antenna |

An empty list never means that nothing is there. `summary` says whether anybody looked.

## Over the API

`GET /v1/channels` needs `observe`, and never uses the receiver. `type` asks for one type, and `limit` for more than 8 of each.

<!-- sample, prints "Nobody has looked" -->
```sh
AUTH="Authorization: Bearer $TOKEN"
curl -s -H "$AUTH" "$AETHERRF/v1/channels" |
  jq '.kinds[] | {title, summary, looked_at, looks_every_seconds, look_with, channels: [.channels[] | {title, name, state, frequency_hz}]}'
```

| Field | Use |
| --- | --- |
| `channels[].frequency_hz` | `tune.frequency_hz` of a job, to [play or record it](START_FROM_A_SERVICE.md) |
| `channels[].state` | `here`, `missed` or `old`, and for kept ones also `gone`, `not_checked` or `unreadable` |
| `channels[].name`, `sent_name` | The name that someone gave it, or else what the station calls itself. `sent_name` is always the latter |
| `channels[].programs` | Of television, what the channel sent when somebody last watched it: `number` for `tune.program`, and what a television shows, such as 9.1 |
| `look_with` | A job with each of these recipes renews the list |
| `looks_every_seconds` | How often a schedule does that. Without it the list becomes old |
| `can_play` | Whether a radio of the station can receive this type now |

Look for television once, and see what arrives:

<!-- sample, prints "Channel" -->
```sh
JOB=$(curl -s -H "$AUTH" -H "Idempotency-Key: channels-$(date +%s)" -H "Content-Type: application/json" $AETHERRF/v1/jobs \
  -d '{"profile_id":"find-television-uhf","start_within_seconds":60}' | jq -r .id)
until curl -s -H "$AUTH" $AETHERRF/v1/jobs/$JOB | jq -e '.state == "succeeded"' > /dev/null; do sleep 1; done
curl -s -H "$AUTH" "$AETHERRF/v1/channels?type=tv_broadcast" | jq -r '.kinds[0] | .summary, .channels[].title'
```

An agent uses `aetherrf_list_channels`, with the same answer. The [local agent](DISCUSS.md) reads it for “which channels do we get?”.

`PUT /v1/admin/channels/{frequency_hz}` keeps a channel, with a `name` if you like, and `DELETE` forgets it. Both need `manage`:

```sh
curl -s -X PUT -H "Authorization: Bearer $MANAGER_SECRET" -H "Content-Type: application/json" \
  $AETHERRF/v1/admin/channels/539000000 -d '{"name":"Local news"}'
```

Why it is like this: [the plan](plans/CHANNELS.md).
