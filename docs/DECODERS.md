# Read messages

Some signals carry messages for everyone, and the station can say what is in them. Back to the
[README](../README.md).

| Messages of | State |
| --- | --- |
| Aircraft, 1090 MHz (ADS-B) | Built. Tested with made-up signals, **not yet with a radio** |
| Small aircraft, 978 MHz (UAT) | Not built. The [finder](FINDER.md) shows the signal |
| [Ships](SHIPS.md), boats and buoys, 161.975 and 162.025 MHz (AIS) | Built. Tested with made-up signals, **not yet with a radio** |
| Wireless sensors, such as weather stations | Planned next: every kind that can be decoded, also tire pressure, door, alarm and meter sensors. Some have fixed IDs that can show when someone's car or home is active |
| Car keys and garage remotes | Planned with the sensors: that one was received, its kind, the button where it can be read, and whether its code is fixed or changes. The code itself [only for remotes registered as your own](#car-keys-and-remotes) |

Phones, pagers, two-way radio and every other private message are never read.

## How everything that is read is shown

Each kind has its own name, badge and columns, so that a ship is never mistaken for an aircraft.
The parts around them are always the same, on the page, in the API and for agents:

| Question | On the page | In the API |
| --- | --- | --- |
| What is it? | The badge, such as **Ships**, in every list and record | `decoded.kind` |
| Which ones? | One row for each sender | `/v1/observations/{id}/aircraft` or `/ships` |
| What does each value mean? | **What the values mean, and how sure they are**, under each table | The field's description in the [contract](../api/schemas/decoded.yaml) |
| When was it received? | “Received between …”, and the last time for each sender and position | `first_heard_at`, `last_heard_at`, `position_at` |
| How sure is it? | Only whole messages count, and only senders with two or more are listed | `messages`, `decoded.heard_once` |
| What was not said? | “Not received” | The field is absent |

In **Records**, choose one kind under Contents to see only its records, with the newest reading
above them.

## See which aircraft are near

1. Open **Find**, search for `aircraft` and open **Aircraft positions, 1090 MHz**.
2. Press **Read aircraft for 30 s**, or **Read aircraft live** to watch until you stop.
3. Open the record. It stays, and **Records** finds it again under Contents, “Aircraft that
   were read”.

To collect data over time, choose how often under **Read the messages regularly**.

| You see | It means |
| --- | --- |
| Flight | What the crew entered, often the flight number. Below it the transmitter's address |
| Height | By air pressure, as pilots use it. Not the height above the ground |
| Speed | Over the ground, in knots, and the direction of movement |
| Position | Where it was at the time below it. It has moved since |
| Not received | It did not say so, or the message was damaged. Never a zero |

### If nothing is heard

It does not mean that nothing flies there. In this order:

1. Put the antenna at a window or outside. Aircraft are heard only in a straight line of sight,
   and walls take most of the signal.
2. Push a telescopic antenna together completely. At 1090 MHz a shorter one fits better.
3. Look at **Lost samples** in the record. If samples were lost, the computer or the USB
   connection is too slow, and messages were missed.
4. Try other gains. The recipe's 40 dB and 40 dB are a starting point that nobody has measured
   yet. A strong transmitter close by can need less: [save a recipe](#settings-of-your-own).

## What the station promises

- **Only what is broadcast to everyone** is read. An aircraft's answers to a radar are not, and
  neither are a ship's messages to one receiver.
- **Nothing is repaired or estimated.** A message with a wrong checksum is thrown away. A
  position needs two matching messages within 10 seconds.
- **One message is not enough.** Noise can look like a message by chance. A sender is listed
  after two, and single ones are only counted.
- **It repeats what was sent.** An aircraft can be wrong about itself, and the station cannot
  check it. It looks up no owner or operator.
- **It cannot be pointed elsewhere.** The frequency is fixed, for the owner too.
- **Nothing is transmitted**, and the radio samples are never stored.
- **Made-up aircraft say so.** In simulation they are called `SIM…`, their addresses belong to
  no aircraft, and every record starts with “Made up”.

A record keeps the last value of each kind for every aircraft, and not its path. It is kept as
long as [observations](CONFIGURATION.md#retention) are, which is longer than their spectrum.

## Car keys and remotes

Planned, not built. The fixed code of a remote opens the door that it belongs to, every time. So:

- **Any remote:** that one was received and when, its kind, the button where it can be read, how
  strong it was, and whether its code is fixed or changes. The code itself is never shown, stored,
  logged or handed out, and neither is anything it could be rebuilt from.
- **Your own remote:** its fixed code can be shown after an owner registered it. You press it
  several times within a short time, the page shows what it heard, and you confirm that it is
  yours. Nothing has to be typed in, nothing is registered by itself, and neither agents nor other
  logins can do it.

The station cannot transmit, so it cannot open anything, also not with a registered code.

## Allow it

You are the owner on the page that `task ui` opens, so everything works there. A login for a
program or an agent needs the recipes of the finder, which no permission level includes. Without
them a reading is refused with `403`. This login may read messages once and live:

```sh
task access:enroll -- --name reader --kind standalone --scopes observe,submit,cancel,live --profiles finder
```

It cannot be added to a login that exists. Enroll a new one with every recipe that it needs,
such as `--profiles fm_baseline,listen,finder`, and revoke the old one.

## Over the API

`AETHERRF` is the [network address](CLIENTS.md#1-open-the-port) and `TOKEN` the secret of
[such a login](#allow-it).

<!-- sample, prints "Aircraft messages on 1090 MHz" -->
```sh
AUTH="Authorization: Bearer $TOKEN"

# 1. Read for 30 seconds. This uses the receiver.
JOB=$(curl -s -H "$AUTH" -H "Idempotency-Key: planes-1" "$AETHERRF/v1/jobs" \
  -d '{"profile_id":"find-aircraft-messages","start_within_seconds":60}' | jq -r .id)

# 2. Wait for the end, whatever it is.
until curl -s -H "$AUTH" "$AETHERRF/v1/jobs/$JOB" |
  jq -e '.state | IN("queued", "running", "stopping") | not' > /dev/null; do sleep 1; done
OBS=$(curl -s -H "$AUTH" "$AETHERRF/v1/jobs/$JOB" | jq -r .observation_id)

# 3. What is it, and how much was read? Uses no receiver.
curl -s -H "$AUTH" "$AETHERRF/v1/observations/$OBS" | jq '{description, decoded, holds, playback, dropouts}'
```

Then the aircraft, last heard first:

<!-- sample, prints "SIM10" -->
```sh
curl -s -H "$AUTH" "$AETHERRF/v1/observations/$OBS/aircraft" |
  jq -c '.aircraft[] | {address, callsign, altitude_ft, latitude, longitude, position_at, messages}'
```

A field that was not received is absent. `decoded.count` is how many are listed, and
`heard_once` how many sent a single message. An observation that was not made to read messages
has no `decoded`, and its `/aircraft` is `404`.

All records with aircraft in them:

<!-- sample, prints "aircraft" -->
```sh
curl -s -H "$AUTH" "$AETHERRF/v1/observations?holds=aircraft&limit=10" |
  jq -r '.observations[] | "\(.ended_at)  \(.decoded.count) aircraft  \(.id)"'
```

**Live:** add `"live": true`, which needs the scope `live`, and read `GET /v1/jobs/{id}/live` as
for [every live session](CLIENTS.md#5-go-live-listen-and-record). About once a second it has a
line of the type `aircraft`, with those heard in the last minute.

## As an agent

The same with [tools](specs/MCP.md#tools). `aetherrf_find_signals` with
`{"entry_id":"aircraft-positions"}` names the recipe as `decoder_profile_id`, and says in
`decoder_usable` whether you may use it. `aetherrf_submit_scan` reads once.
`aetherrf_read_observations` returns the aircraft with `observation_id`, and finds records with
`{"holds":"aircraft"}`:

<!-- sample, prints "SIM10" -->
```sh
tool() {  # tool NAME ARGUMENTS
  curl -s $AETHERRF/mcp -H "$AUTH" -H "Content-Type: application/json" -H "Accept: application/json, text/event-stream" \
    -d "{\"jsonrpc\":\"2.0\",\"id\":1,\"method\":\"tools/call\",\"params\":{\"name\":\"$1\",\"arguments\":$2}}" | jq .result.structuredContent
}
tool aetherrf_find_signals '{"entry_id":"aircraft-positions"}' | jq '.entries[0] | {decoder_profile_id, decoder_usable, reception}'
tool aetherrf_read_observations "{\"observation_id\":\"$OBS\"}" | jq '.observations[0] | {summary, decoded, aircraft: .aircraft[:2]}'
```

When you answer a person:

1. Give the time of the record. A position is where the aircraft **was**.
2. “None was heard” is not “none is there”.
3. Say that it is what the aircraft reports about itself. Do not guess who is on board, or why
   it flies there.
4. Read the records first. If one is recent enough, no scan is needed.

## Settings of your own

A recipe in the [configuration](CONFIGURATION.md#aircraft-messages), or over the API with
`manage`, can read for 5 to 300 seconds and with other gains. The amplifier and the antenna
power stay off unless you turn them on.

<!-- sample, prints "aviation_adsb" -->
```sh
curl -s -X PUT -H "Authorization: Bearer $MANAGER_SECRET" "$AETHERRF/v1/admin/profiles/planes_two_minutes" -d '{
  "title": "Aircraft, two minutes", "class": "aviation_adsb", "max_duration_seconds": 150,
  "aviation_adsb": {"seconds": 120, "gains": {"lna_gain_db": 32, "vga_gain_db": 30, "amp_enabled": false, "bias_tee_enabled": false}}}'
```

How it works inside: [Architecture](ARCHITECTURE.md#messages). Why it was built this way, and its
sources: [the plan](plans/WP9.md). The rules for programs: [the contract](specs/CONTRACT.md#messages).
