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
| **All …** | The rest of the list, with how each one arrives |
| “On the air, but could not be received” | A try in the last 6 hours failed. You can still enter it |

Below the list it says when the station last looked. [**Refresh**](REFRESH.md), at the top of the page, looks again at television, radio and everything else, and
the station does that by itself every 30 minutes while the radio is free. **… more** shows the rest of a type.

### Type any other channel

The field on top of each list takes what no list has. The panel **Player** of the first page takes the same words under **Another frequency**.

| You type | It plays |
| --- | --- |
| `25`, `channel 7` | That television channel on the air, 2 to 36 |
| `9.1` | What a television shows, if the station read that channel in the last 7 days. Before that it asks for the channel on the air |
| `98.5`, `162.55 MHz`, `fm 98,5` | FM radio or NOAA weather radio at that frequency |
| A name from the list | That station, if only one has it |

It tries what you type, and does not know whether something is on the air there. Everything else says why it cannot be played: only these public
broadcasts can become sound or picture, whoever asks.

### What your phone and other devices detect

A channel that comes in at [another source](MESH.md), such as your phone, is in the list too, with the name of that source. **All …** says for each
channel who found it, and when. Press it to try it with the station's radio, which may not receive it: the two are in different places.

- Only a radio of the station plays anything here. A phone has no receiver for television or radio that a program may use, so its person says
  what [comes in](MESH.md#take-part-with-a-phone).
- **What your devices detect**, below the lists, has the rest: how many cell towers, Wi-Fi networks and Bluetooth devices. Those are counts, and nothing of
  them can be played or read.

You can also ask the local agent for a station [by its name](ON_THE_PAGE.md#connect-to-a-station). It takes the names from this list only.

A new channel is there after one look. One that does not arrive any more goes after three looks without it. If the station
moved, [say so](REFRESH.md#if-the-station-moves), and the list starts afresh at once. Naming a new antenna on **Find** does the same.

### Keep a channel

Open **All …, to keep or name** and press the star of a channel. It then stays in the list, also where it does not arrive, and says so. Owners and logins with
`manage` can do that, and everyone sees it.

## How it is chosen

| Rule | Why |
| --- | --- |
| A channel stays if one of the newest **three** scans that cover it shows it | One weak scan must not take away a channel that works |
| Watching or listening counts like a scan. What arrived then comes before what is only strong | A strong channel is not always a readable one |
| A television channel has to fill most of its 6 MHz | A single line in it is no station |
| Only scans with narrow bins count: 200 kHz for television, 100 kHz for FM, 25 kHz for weather radio | The reception check looks at everything, and is too coarse for weak stations |
| Records from before another antenna was named or the station moved, and those older than 7 days, do not count | They are about something else |
| With [several radios](RECEIVERS.md), the best of them decides | One may have the better antenna |

An empty list never means that nothing is there. `summary` says whether anybody looked.

## Over the API

`GET /v1/channels` needs `observe`, and never uses the receiver. `type` asks for one type, and `limit` for more than 8 of each,
up to 50. `more` says how many were left out.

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
| `look_with` | A job with each of these recipes renews the list. [A refresh](REFRESH.md#over-the-api) does all of them |
| `looks_every_seconds` | How often a schedule or the station itself does that. Without it the list becomes old |
| `can_play`, `played_by` | Whether a radio of the station can play this type now, and which ones |
| `channels[].detected_by` | The station first, then each source that said something in the last 7 days. `state` is `found`, `nothing` or `not_looked`, and `basis: person` means that someone said so |
| `asked` | What `q` means, see below |

A channel that only a source found has the state `gone` or `not_checked`, which is about the station, and is there whatever `limit` says.

Give `q` what a person typed or said, and use `asked` as it is. It starts nothing:

<!-- sample, prints "98500000" -->
```sh
curl -s -G -H "$AUTH" "$AETHERRF/v1/channels" --data-urlencode "q=98.5" |
  jq '.asked | {title, possible, action, detail, profile_id, tune: {frequency_hz}}'
```

If `possible` is true, send `profile_id` and `tune` to `POST /v1/jobs`, with `live: true` to [follow it](START_FROM_A_SERVICE.md). If it is false,
show `detail`: `action` is there if only a radio is missing, and absent if this is never played. A `program` belongs into `tune.program`.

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

Why it is like this: [the plan](plans/CHANNELS.md), and [that of the field and the sources](plans/ANY_CHANNEL.md).
