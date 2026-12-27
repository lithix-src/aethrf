# Read sensors and remotes

Thermometers, tires, door sensors and utility meters send what they measure, and car keys, garage
remotes and doorbells send when someone presses them. The station can list both. Built, and tested
with recordings of real devices and made-up signals, but **not yet with a radio**. Back to
[Read messages](DECODERS.md) or the [README](../README.md).

## See what is near

1. Open **Find** and search for `sensors`, `remotes`, `garage` or `meters`, or a frequency.
2. Press **Read sensors and remotes for 2 min**, or **Read sensors and remotes live** to watch
   until you stop.
3. Open the record. It stays, and **Records** finds it again under Contents.

One frequency at a time is read. Try the one that is printed on the device:

| Frequency | What is usually there | In the finder |
| --- | --- | --- |
| 315 MHz | Car keys, garage doors and tires in North America | Car keys and garage doors, 315 MHz |
| 319.5 MHz | Alarm systems by GE and Interlogix | Alarm sensors, 319.5 MHz |
| 345 MHz | Alarm systems by Honeywell and 2GIG | Alarm sensors, 345 MHz |
| 390 MHz | Many older garage doors | Garage doors, 390 MHz |
| 433.92 MHz | Weather stations, outlets, gates, and tires and keys from Europe and Asia | [The entry for 433 MHz](SIGNALS.md) |
| 915 MHz | Weather stations, and electricity, gas and water meters | [The entry for meters](SIGNALS.md) |

### Three groups

What comes in is sorted, because a temperature and the press of a car key have nothing in common:

| Group | What is shown | Listed after |
| --- | --- | --- |
| **Sensors** | Kind, the last value of each measurement with its unit, what it reports (such as `open` or a low battery), its number | One message with a right checksum, or two without |
| **Remotes** | Kind, the button if the message names it, how often it was pressed, how strong it was, and whether its code is fixed or changes. [Never the code](#what-is-never-shown) | One press |
| **Not recognized** | That something was sent, how often and how strong. The decoder's best guess of a name | Two messages |

Many cheap remotes and sensors use the same simple format, so the station cannot tell them apart.
It says so instead of guessing, and treats them like remotes.

### If nothing is heard

It does not mean that nothing is there. In this order:

1. Read live for some minutes. Many sensors send once a minute, some once an hour, and a tire
   often only while the car moves.
2. Press a remote of your own, a few meters from the antenna. If that is not heard, try another
   frequency.
3. Stay a few meters away. A transmitter that touches the antenna can be too strong.
4. Look at **Lost samples** in the record. If samples were lost, messages were missed.
5. Try other gains. The recipe's 24 dB and 24 dB are a starting point that nobody has measured yet.

Some devices change frequency all the time, use LoRa, or encrypt everything. They are not read.

## What is never shown

The fixed code of a remote opens what the remote belongs to, every time. A record of it would be a
copy of someone's key. So:

- The code of a remote that is not registered here is **never shown, stored, logged or given to
  an agent**, also not to an owner, and neither is anything from which it could be rebuilt.
  `withheld` says that one was received and left out.
- The same holds for what **could be** a remote: everything that was not recognized, sensors of alarm
  systems whose remotes use the same messages, and sensors without a checksum. Their number is
  left out, and what they measure is shown.
- A code that changes with every press is never shown, for a remote of your own either.
- PINs that someone types on a keypad are thrown away.

Other records do not reveal a code either: radio samples are never stored, sound is never made of
these frequencies, and a spectrum says how strong a frequency was at one moment, or on average over
100 ms or more. A code has dozens of bits, of about a millisecond each.

The number of a sensor is shown. It stays the same for years, and can tell when someone's car or
home is active. The owner of this station decided that on 2026-12-26. It stays on the station's
own disk, as long as [observations](CONFIGURATION.md#retention) are kept.

## Register a remote of your own

Then the station calls it by the name that you give it, and can show you its fixed code. Nothing has
to be typed in but the name:

1. Open **Settings**, **My remotes**, or press **Register my remote** at an entry of the finder.
2. Choose the frequency. If you do not know it, look on the back or below the battery.
3. Press **Start listening**, and then your remote **3 times within 20 seconds**, always the same
   button, about 3 seconds apart. The page counts with you.
4. The page shows what it heard. Is it the one that you pressed? Give it a name, and press **It is
   mine, register it**.
5. **Show the code** shows it, if it is a fixed one. Only here.

| The page says | It means |
| --- | --- |
| More than one remote was pressed | Another one was heard at least twice meanwhile. The station does not choose. Wait and try again |
| This remote cannot be registered | It sends no number of its own, so it cannot be told from others of its kind |
| No remote was heard three times | Go closer, press for about a second each time, or try another frequency |
| Changes with every press | Good: nobody can use a copy. The station only recognizes it |

**Hearing a remote never registers it.** What was found is kept in memory only, and forgotten after
5 minutes unless you confirm it. Register only what belongs to you.

**Only an owner can do this**, and see a code: no agent, and no other login, whatever its
[level](specs/AUTH_MATRIX.md#permission-levels). The station cannot transmit, so it can open nothing.

**Remove** forgets the remote and its code. Old records keep its name. A
[backup](DEPLOYMENT.md) of the station contains the codes that were registered when it was made, so keep
it like a key.

A fixed code can be copied by anyone who receives it once. If that worries you about your garage,
ask for an opener with a rolling code.

## Over the API

`AETHERRF` is the [network address](CLIENTS.md#1-open-the-port) and `TOKEN` the secret of a login
that [may read messages](DECODERS.md#allow-it). A reading of the usual 2 minutes is requested like
[one of aircraft](DECODERS.md#over-the-api). The recipes are `find-devices-315`, `-319`, `-345`,
`-390`, `-433` and `-915`.

This sample reads for as long as you like instead. It needs the scope `live`:

<!-- sample, prints "Messages of sensors and remotes on 433.92 MHz" -->
```sh
AUTH="Authorization: Bearer $TOKEN"

# 1. Start. This uses the receiver until you finish it.
JOB=$(curl -s -H "$AUTH" -H "Idempotency-Key: sensors-live-1" "$AETHERRF/v1/jobs" \
  -d '{"profile_id":"find-devices-433","start_within_seconds":60,"live":true}' | jq -r .id)

# 2. Wait for its turn, then watch. Each line of the type "devices" lists those of the last 10 minutes.
until curl -s -H "$AUTH" "$AETHERRF/v1/jobs/$JOB" | jq -e '.state == "running"' > /dev/null; do sleep 0.5; done
curl -s -N --max-time 9 -H "$AUTH" "$AETHERRF/v1/jobs/$JOB/live" |
  jq -c 'select(.type == "devices") | [.devices[] | {group, kind, button}]' || true

# 3. Finish, and wait until the record is written.
curl -s -X POST -H "$AUTH" "$AETHERRF/v1/jobs/$JOB/finish" > /dev/null
until curl -s -H "$AUTH" "$AETHERRF/v1/jobs/$JOB" |
  jq -e '.state | IN("queued", "running", "stopping") | not' > /dev/null; do sleep 1; done
OBS=$(curl -s -H "$AUTH" "$AETHERRF/v1/jobs/$JOB" | jq -r .observation_id)

# 4. What is it, and how many of each group? Uses no receiver.
curl -s -H "$AUTH" "$AETHERRF/v1/observations/$OBS" | jq '{description, groups: .decoded.groups, holds}'
```

What the sensors measured:

<!-- sample, prints "temperature" -->
```sh
curl -s -H "$AUTH" "$AETHERRF/v1/observations/$OBS/devices" |
  jq -c '.devices[] | select(.group == "sensor") | {kind, model, id, values, states, last_heard_at}'
```

And which remotes were pressed. There is no code, whoever asks:

<!-- sample, prints "withheld" -->
```sh
curl -s -H "$AUTH" "$AETHERRF/v1/observations/$OBS/devices" |
  jq -c '.devices[] | select(.group == "remote") | {kind, model, button, code_type, withheld, name, messages}'
```

`GET /v1/observations?holds=devices` finds all records with some in them.

### Register one from a program

For a program that an owner runs. `OWNER_SECRET` is the secret of a login of the kind `owner`, from
`task access:enroll -- --name me --kind owner`. Every other login gets `403`:

<!-- sample, prints "My gate" -->
```sh
OWN="Authorization: Bearer $OWNER_SECRET"
DEVICES="$AETHERRF/v1/admin/devices"

# 1. Start listening, then press the remote 3 times.
curl -s -H "$OWN" "$DEVICES/discovery" -d '{"frequency_hz":433920000}' > /dev/null

# 2. Wait until it was heard, or the search is over, and look at what was heard.
until curl -s -H "$OWN" "$DEVICES/discovery" | jq -e '.state | IN("waiting", "listening") | not' > /dev/null; do sleep 1; done
curl -s -H "$OWN" "$DEVICES/discovery" | jq '{id, state, candidate}'

# 3. Confirm that it is yours.
ID=$(curl -s -H "$OWN" "$DEVICES/discovery" | jq -r .id)
curl -s -H "$OWN" "$DEVICES" -d "{\"discovery_id\":\"$ID\",\"name\":\"My gate\"}" | jq '{id, name, code_type, code_kept}'

# 4. All registered ones, without their codes. The code of one is $DEVICES/{id}/code.
curl -s -H "$OWN" "$DEVICES" | jq -r '.devices[] | "\(.id)  \(.name)"'
```

`DELETE` on `/discovery` stops the search, and on a device forgets it. What each state means:
[the contract](specs/CONTRACT.md#remotes-of-the-owner).

## As an agent

The [tools](specs/MCP.md#tools) are those for [aircraft](DECODERS.md#as-an-agent). The finder's
entries are `sensors-433`, `remotes-315`, `garage-390`, `alarms-319`, `alarms-345` and `meters`, and
the filter is `{"holds":"devices"}`:

<!-- sample, prints "temperature" -->
```sh
tool() {  # tool NAME ARGUMENTS
  curl -s $AETHERRF/mcp -H "$AUTH" -H "Content-Type: application/json" -H "Accept: application/json, text/event-stream" \
    -d "{\"jsonrpc\":\"2.0\",\"id\":1,\"method\":\"tools/call\",\"params\":{\"name\":\"$1\",\"arguments\":$2}}" | jq .result.structuredContent
}
tool aetherrf_find_signals '{"entry_id":"sensors-433"}' | jq '.entries[0] | {decoder_profile_id, decoder_usable}'
tool aetherrf_read_observations "{\"observation_id\":\"$OBS\"}" | jq '.observations[0] | {summary, decoded, devices: .devices[:2]}'
```

When you answer a person, follow the [rules for aircraft](DECODERS.md#as-an-agent), and:

1. Say what a sensor **reports**, with its time. It may be a neighbor's.
2. Do not conclude who is at home or when from tires, doors, keys or meters.
3. There is no tool to register a remote or to see a code. An owner does that on the page.
4. `model` is the decoder's name for a kind of message, and not proof of a brand.

## Settings of your own

A recipe of the class `ism_sensors` in the [configuration](CONFIGURATION.md#sensors-and-remotes), or
over the API with `manage`, reads for 5 to 600 seconds and with other gains, on one of the six
frequencies:

<!-- sample, prints "ism_sensors" -->
```sh
curl -s -X PUT -H "Authorization: Bearer $MANAGER_SECRET" "$AETHERRF/v1/admin/profiles/garden_sensors" -d '{
  "title": "Garden sensors", "class": "ism_sensors", "max_duration_seconds": 630,
  "ism_sensors": {"frequency_hz": 433920000, "seconds": 600, "gains": {"lna_gain_db": 24, "vga_gain_db": 24, "amp_enabled": false, "bias_tee_enabled": false}}}'
```

How it works inside: [Architecture](ARCHITECTURE.md#messages). Why it was built this way, and its
sources: [the plan](plans/WP9.md#sensors-and-remotes-part-3).
