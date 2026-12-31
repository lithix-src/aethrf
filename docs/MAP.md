# See aircraft and ships on a map

The **Map** screen shows where the aircraft and ships were that the station heard. It has shown
real aircraft, and **not yet a real ship**. Back to the [README](../README.md).

It draws what [aircraft](DECODERS.md) and [ships](SHIPS.md) say about themselves. The map is part of
the station: no internet, no account, and no map service that learns where you are looking.

## Use it

1. Open **Map**. It shows the last hour, from records.
2. If it is empty, it says why. Press **Read aircraft live** or **Read ships live** at the top. These two buttons
   use the receiver, and nothing else on the screen does. While one works, **Stop** is in the same place.
3. Watch the map and the list beside it. Whoever is new comes in at the top. Click a marker or a row to see who it is, how old
   the position is, and its record. The list goes on meanwhile.
4. Press **Stop**. The session becomes a record, and its positions stay on the map.

To keep the map filled without you, open the kind under **Find** and choose how often under **Read the
messages regularly**. A record with positions has a button of its own, **Show on the map**.

| Do this | To |
| --- | --- |
| Drag, or the arrow keys | Move the map |
| Wheel, two fingers, a double click, `+` and `-` | Zoom |
| **Show all** | See every marker again |
| **Show**, **Period** | Choose a kind, and how far to look back: 15 minutes to 7 days |

### Where you are

The line above the map has **Show where I am**. Then you are the blue dot, and the line says how far you are from the station and in
which direction. The first time it asks where the station is. See [You and the station](PLACE.md#you-and-the-station).

### Beside the map

On a computer the map and the panel beside it fill the window, and only the panel scrolls. On a phone the panel is below the map. It has
one tab for each part. A number says how much is in it, and a question mark that something there needs your answer.

| Tab | Holds |
| --- | --- |
| **Heard** | Everyone on the map: height or cargo, speed, how long ago, and how far from [us](PLACE.md) if that is known. The others keep their places when someone new comes in, or comes back. On a phone it starts with 6. **Everything they said, as a table** has every value |
| **Us** | [Where we are](PLACE.md), and what is near. Only for logins that may know it |
| **People** | [Others who share where they are](PEOPLE.md) |
| **Sources** | [What phones and other programs found](MESH.md) |
| **Key** | What the markers mean, and from which records all this is |

The address remembers the open tab: `#/map?panel=sources` leads to one, with `heard`, `us`, `people`, `sources` or `key`. A record's own map
has only **Heard** and **Key**.

## What you see

| On the map | It means |
| --- | --- |
| A filled marker | The position is new: at most 1 minute old for aircraft, and 10 minutes for ships |
| An outline | It is older. The sender has probably moved, and the map does not guess where to |
| The way it points | Where it was going. For ships, where the bow points, if they send that |
| A dot | It did not say in which direction it goes |
| A diamond | A buoy, a station on land or an emergency beacon |
| A name is missing | Another one is in the way. Zoom in, or click the marker |

Each sender is there once, at its last position in the period. Coasts and towns are exact to about a
kilometer, and there are no streets. Do not navigate with it.

If you [share where you are](PLACE.md), it is on the map too, with how far away everything is. So are [people who share it](PEOPLE.md) from a link that you sent. Squares are places where
a phone or [another source](MESH.md) found something. Such a source says only in which square of about 1 km it was, so closer in the whole
square is drawn, with its name, and no point in it.

### If there is nothing on it

| It says | It means |
| --- | --- |
| Nobody has looked | No record of this kind in the period, so nobody knows |
| None was heard | The station looked and heard none. Not the same as nothing there: [what to try](DECODERS.md#if-nothing-is-heard) |
| None said where it was | Some were heard, but no position arrived whole. Read for longer |

Below the list it says how many were heard without a position. Sensors and remotes never
send one, so they are never here.

In simulation the made-up traffic is in the open Pacific, near 0° N, 160° W, and marked as such.

## Over the API

`GET /v1/positions` answers the same question for a program. It needs `observe` and never uses the
receiver. `AETHERRF` is the [network address](CLIENTS.md#1-open-the-port), and `TOKEN` the secret of a
login that [may read messages](DECODERS.md#allow-it). First, something to show:

<!-- sample, prints "succeeded" -->
```sh
AUTH="Authorization: Bearer $TOKEN"
JOB=$(curl -s -H "$AUTH" -H "Idempotency-Key: map-0001" "$AETHERRF/v1/jobs" \
  -d '{"profile_id":"find-aircraft-messages","start_within_seconds":60}' | jq -r .id)
until curl -s -H "$AUTH" "$AETHERRF/v1/jobs/$JOB" |
  jq -e '.state | IN("queued", "running", "stopping") | not' > /dev/null; do sleep 1; done
curl -s -H "$AUTH" "$AETHERRF/v1/jobs/$JOB" | jq -r .state
```

Where was everyone in the last hour, newest first?

<!-- sample, prints "SIM10" -->
```sh
curl -s -H "$AUTH" "$AETHERRF/v1/positions" |
  jq -c '.positions[] | (.aircraft // .ship) as $s | [.kind, ($s.callsign // $s.name), $s.latitude, $s.longitude, $s.position_at, .observation_id]'
```

And if the list is empty, or shorter than expected? `looked` says whether anyone looked:

<!-- sample, prints "with_position" -->
```sh
curl -s -H "$AUTH" "$AETHERRF/v1/positions?kind=aircraft&limit=100" | jq '{from, to, looked, omitted}'
```

| Parameter | Default | |
| --- | --- | --- |
| `from`, `to` | The last hour | At most 7 days apart |
| `kind` | Both | `aircraft` or `ships` |
| `limit` | 500 | 1 to 1000 senders. `omitted` says how many more there are |

A live session is not in it until it has ended. Its own positions come with
[`GET /v1/jobs/{id}/live`](CLIENTS.md#5-go-live-listen-and-record).

Use it for GeoJSON, which most map programs open:

<!-- sample, prints "FeatureCollection" -->
```sh
curl -s -H "$AUTH" "$AETHERRF/v1/positions" | jq '{type: "FeatureCollection", features: [.positions[] | (.aircraft // .ship) as $s |
  {type: "Feature", geometry: {type: "Point", coordinates: [$s.longitude, $s.latitude]}, properties: $s}]}' > positions.geojson
jq -r .type positions.geojson
```

**Agents** need no tool of their own: `aetherrf_read_observations` returns the positions in a record.
The [rules for answering](DECODERS.md#as-an-agent) hold here too. A position is where someone **was**.

## Not there yet

Paths over time, and streets. Why it was built this
way: [the plan](plans/WP10.md). How it works inside: [Architecture](ARCHITECTURE.md#the-map).

The coasts, borders, towns, ports and airports are from [Natural Earth](https://www.naturalearthdata.com),
version 5.1.2, in the public domain. Borders are drawn as they are there, and are no statement by AetherRF.
