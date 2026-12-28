# The finder

Pick what you want to receive, and the station knows where to look. For people and for
programs. Back to the [README](../README.md). The full list is in
[What you can look for](SIGNALS.md).

## On the page

### Find something

1. Open **Find**. Search by name, such as “ships”, or by frequency, such as `1090`,
   `162.55` or `2.4 GHz`. A number without a unit is MHz. Or choose a group.
2. What was received within the last hour comes first. Then come the easy ones, and last
   those that need another antenna.
3. Open one. It says what the signal looks like, when it is on the air, what it takes to
   receive it, and what you get.
4. Use the button that suits it:

| Button | Does | Best for |
| --- | --- | --- |
| Listen | Plays the strongest station that was received. If none is known, it looks for one first | FM radio and NOAA weather radio |
| Read aircraft | Lists which aircraft are near, and what they say: [Read messages](DECODERS.md) | Aircraft positions on 1090 MHz |
| Read ships | Lists which ships are near, and what they say: [Read ship messages](SHIPS.md) | Ship positions (AIS) |
| Read sensors and remotes | Lists what is near, what the sensors measure, and which remotes were pressed: [Read sensors and remotes](SENSORS.md) | Sensors, car keys, garage doors, meters |
| Go live, or See the signal live | Shows how strong everything in the band is, until you stop | Signals that come and go: aircraft, sensors, ships |
| Scan once | One measurement of a few seconds, which is kept | Signals that are always there |
| Find a channel and watch it | Scans a television band once, and shows the strongest channel | Seeing [television](TELEVISION.md) with one click |
| Scan it regularly | Makes a standing duty | Learning what is usual, so that [changes](UI.md#what-changed-and-what-it-means) are found |
| Past records | Shows what was stored in this range | Looking back. Uses no receiver |

All but the last use the receiver. Searching and reading never do.

### Check what you can receive

Press **Check what I can receive** on the Find screen. The station steps once across
everything from 1 MHz to 6 GHz, in well under a minute, and then marks each kind:

| Mark | Means |
| --- | --- |
| Active now | Something stood out in this range in the newest look, at most an hour ago |
| Received earlier | It stood out in an older look, up to 7 days back. Look again |
| Nothing received | Someone looked and nothing stood out **with this setup**. It can still be there |
| Not checked | Nobody has looked with this antenna in the last 7 days |

Read the result with care:

- The check looks at each frequency for a tiny part of its time. Sensors, aircraft and ships
  send short bursts that it often misses. Go live to be sure.
- Something in a range is likely that kind of signal, and not proof. A strong transmitter
  close by can show up in other bands.
- If nothing stands out at all, not even FM radio, check that the antenna is connected.

### Look closer, anywhere

The finder lists what people know. Your air may hold more. **Look closer, anywhere** on the Find screen goes on from the
last check:

1. It lists the strongest signals that have no name in the station's table. **Look closer** measures 5 MHz on either side
   of one, with bins about ten times as fine as those of the check.
2. Or give any range, in whole MHz and at most 200 MHz wide, and press **Look at this range**.

You get a record with the shape of what is there. It stays “Unknown” if nobody has a name for it: the station never
guesses. A look takes a few seconds, waits its turn, and is not repeated. To watch a range, [save a recipe](#add-your-own).

An agent can do the same by itself, and decide where to look: ask it for a general scan, or to survey everything. It
follows the method [`survey-the-air`](methods/signals.md).

### Say which antenna you have

The station assumes the ANT500, the telescopic antenna that most HackRFs come with. Its
maker made it for [75 MHz to 1 GHz](https://greatscottgadgets.com/ant500/). Stronger signals outside of that
range can still arrive. Under **Antenna**, press **Change** if yours is another one. **A HackRF
cannot recognize its antenna**, so the station never claims to have found one out.

| Kind | It is | The finder then says |
| --- | --- | --- |
| Telescopic | A rod that can be pulled out, such as the ANT500 | How far to pull it out: about a quarter of the wavelength |
| Short and coiled | A short one of fixed length with a coil in it, also called helical, base-loaded or rubber duck | That there is nothing to adjust, and that it is best near one frequency |
| Another kind | Anything else, such as a discone | Only whether it is made for the range |

**You do not know which range it is made for?** Leave the range empty. Its maker may have printed
it on the antenna or its base. Do not work it out from the length: the coil makes an antenna act longer
than it is. The finder then says “not known” for every kind of signal, and sorts by how easy each
is to receive. The [reception check](#check-what-you-can-receive) shows what the antenna really picks up.

With another name, everything counts as not checked. With the same name you describe the same
antenna better, for example once you found its marking, and what it received stays.

Antenna power (bias-tee) is off in everything the finder does. An antenna or amplifier that
needs it takes a separate, confirmed choice in [RF engineer mode](UI.md#rf-engineer-mode).
Never switch it on for an antenna that is not made for it.

### Add your own

Save a recipe with the range you want: **Tune** in RF engineer mode, or
[over the API](#add-a-kind-of-your-own). It then appears in the finder under “Your own”.

## What it does not do

- **Read every message.** Aircraft on 1090 MHz, ships, sensors and remotes can be [read](DECODERS.md). Other
  signals, such as aircraft on 978 MHz, show as a spectrum, and each entry says so.
- **Play anything but public broadcasts.** Phones, pagers and two-way radio are named, and
  their strength is shown. Their content is never played or decoded.
- **Know every country.** The table is for the United States. It is one table in
  `internal/finder` and one in `internal/bands`, so another region can replace them.
- **Find GPS or the hydrogen line with a simple antenna.** They are listed because people ask,
  with what it would take.

## Over the API

`AETHERRF` is the [network address](CLIENTS.md#1-open-the-port), `TOKEN` the credential of a
program, and `MANAGER_SECRET` that of a client with `manage`. Reading needs `observe`, and
starting something needs `submit`. An agent on [MCP](workflows/AGENTS.md#find-a-kind-of-signal)
does the same with tools: `aetherrf_find_signals` to search, `aetherrf_submit_scan` to look, and
`aetherrf_set_antenna`, with `manage`, to name the antenna.

### Allow it

An existing login gains nothing by an upgrade. The word `finder` in its list of recipes
allows all of the finder's recipes. A single one can be named too.

<!-- login, sets TOKEN -->
```sh
task access:enroll -- --name scout --kind standalone --scopes observe,submit,cancel,live --profiles finder
export AETHERRF=http://127.0.0.1:8437
export TOKEN=...             # the secret it printed
```

To watch regularly, name the antenna or add a kind, a program needs `manage`:

<!-- login, sets MANAGER_SECRET -->
```sh
task access:enroll -- --name helper --kind standalone --level manage
export MANAGER_SECRET=...    # the secret it printed
```

A broker that has `finder` can put it, or one recipe such as `find-weather-radio`, in a
[grant](CLIENTS.md#3-mint-a-grant-brokers-only). The scope `live` is only for going live. Without
it, `--level operate` is enough.

### Workflow: is there anything to hear?

<!-- sample, prints "succeeded" -->
```sh
AUTH="Authorization: Bearer $TOKEN"

# 1. Which antenna, and was there a check? Uses no receiver.
curl -s -H "$AUTH" "$AETHERRF/v1/finder" | jq '{antenna, check}'

# 2. No check, or an old one: ask for one. This uses the receiver.
JOB=$(curl -s -H "$AUTH" -H "Idempotency-Key: check-2026-12-25" "$AETHERRF/v1/jobs" \
  -d '{"profile_id":"reception-check","start_within_seconds":600}' | jq -r .id)

# 3. Wait for it. Stop also if it failed, expired or was cancelled.
until curl -s -H "$AUTH" "$AETHERRF/v1/jobs/$JOB" | \
  jq -e '.state | IN("queued", "running", "stopping") | not' > /dev/null; do sleep 2; done
curl -s -H "$AUTH" "$AETHERRF/v1/jobs/$JOB" | jq -r .state

# 4. What is active now, and what suits it?
curl -s -H "$AUTH" "$AETHERRF/v1/finder" |
  jq '.entries[] | select(.rank=="active_now") | {id, title, view, recipe: .recipe.id}'
```

### Workflow: look at one kind

<!-- sample, prints "find-aircraft-positions" -->
```sh
# Find it by words or by frequency.
curl -s -H "$AUTH" "$AETHERRF/v1/finder?q=1090" | jq '.entries[] | {id, look, when, output, reception}'

# Scan it once. The recipe is "find-" and the entry's ID.
curl -s -H "$AUTH" -H "Idempotency-Key: planes-0001" "$AETHERRF/v1/jobs" \
  -d '{"profile_id":"find-aircraft-positions","start_within_seconds":60}'

# Or watch it: add "live": true, then read GET /v1/jobs/{id}/live, and finish it.
curl -s -H "$AUTH" -H "Idempotency-Key: planes-0002" "$AETHERRF/v1/jobs" \
  -d '{"profile_id":"find-aircraft-positions","start_within_seconds":60,"live":true}'

# What was recorded in a range? Uses no receiver.
curl -s -H "$AUTH" "$AETHERRF/v1/observations?signal_from_hz=1085000000&signal_to_hz=1095000000&limit=5"
```

`view` says what to open: `player` ([listen](CLIENTS.md#5-go-live-listen-and-record)
with a listening recipe and `tune`), `spectrum`, `messages`, or [`pictures`](PICTURES.md). If the station can read them, the entry has a
`decoder`: a recipe that reads them, such as `find-aircraft-messages` or `find-ship-messages`. Three of them have a shorter
twin for a quick look around, such as `find-ship-short`, which misses more. [Read messages](DECODERS.md)
shows the rest.

### Workflow: a general scan

First the check, as [above](#workflow-is-there-anything-to-hear). It covers everything, and its record names every signal
`unknown` that the table has no entry for. Then look closer where you choose. `look-closer` is the one recipe that takes a
`range`, and it needs one: whole MHz, 1 to 200 MHz wide. The station chooses bins and sweeps from the width, so two looks
at the same range can be compared.

<!-- sample, prints "380000000" -->
```sh
# 1. What did the last check find that has no name?
CHECK=$(curl -s -H "$AUTH" "$AETHERRF/v1/finder" | jq -r .check.observation_id)
curl -s -H "$AUTH" "$AETHERRF/v1/observations/$CHECK" |
  jq '[.signals[] | select(.type=="unknown")] | sort_by(-.above_noise_db) | .[:5]'

# 2. What would a closer look cost? Uses no receiver.
curl -s -H "$AUTH" "$AETHERRF/v1/profiles/look-closer/estimate?from_hz=380000000&to_hz=390000000" | jq '{duration_ms, next_duty}'

# 3. Look closer. The job and its record name the range.
curl -s -H "$AUTH" -H "Idempotency-Key: closer-0001" "$AETHERRF/v1/jobs" \
  -d '{"profile_id":"look-closer","start_within_seconds":60,"range":{"from_hz":380000000,"to_hz":390000000}}' | jq .range
```

Every look counts against the `max_jobs` of a grant, like any scan. Set that number to limit how far an agent goes. A
duty and a live session cannot use `look-closer`.

### Workflow: watch it from now on

Needs `manage`. The shortest cadence is 120 seconds.

<!-- sample, prints "find-weather-radio" -->
```sh
curl -s -X PUT -H "Authorization: Bearer $MANAGER_SECRET" "$AETHERRF/v1/admin/duties/weather" \
  -d '{"profile_id":"find-weather-radio","cadence_seconds":900}'
```

After 12 scans, `GET /v1/observations/{id}/changes` says
[what changed](CLIENTS.md#6-ask-what-changed).

### Name the antenna

Needs `manage`. Ask the person who can see it. Never guess it from what was received.

<!-- sample, prints "Discone on the roof" -->
```sh
curl -s -X PUT -H "Authorization: Bearer $MANAGER_SECRET" "$AETHERRF/v1/admin/antenna" \
  -d '{"name":"Discone on the roof","from_hz":25000000,"to_hz":1300000000}'
```

If the person does not know the range, leave it out, and say the `kind` if they can: `telescopic`,
`coiled` or `other`. Then `antenna` of every entry is `unknown`. `antenna_advice` says what that means.

<!-- sample, prints "coiled" -->
```sh
curl -s -X PUT -H "Authorization: Bearer $MANAGER_SECRET" "$AETHERRF/v1/admin/antenna" \
  -d '{"name":"Short coiled antenna","kind":"coiled"}'
```

### Add a kind of your own

Needs `manage`. `find-…`, `finder`, `look-closer` and `reception-check` are reserved.

<!-- sample, prints "repeater_downtown" -->
```sh
curl -s -X PUT -H "Authorization: Bearer $MANAGER_SECRET" "$AETHERRF/v1/admin/profiles/repeater_downtown" -d '{
  "title": "Repeater downtown", "class": "spectrum_sweep", "max_duration_seconds": 30,
  "spectrum_sweep": {"start_hz": 146000000, "stop_hz": 148000000, "bin_width_hz": 10000, "sweeps": 20,
    "gains": {"lna_gain_db": 16, "vga_gain_db": 20, "amp_enabled": false, "bias_tee_enabled": false}}}'
```

### Rules for programs

For whole tasks, step by step, see [the scan library](LIBRARY.md).

1. Read before you scan. If `reception.looked_at` is recent enough for the question, answer
   from the records.
2. Say what was received, with `observation_id` as the evidence. `nothing` means “nothing
   received with this setup”, and never “nothing is there”.
3. A kind comes from the frequency. Say “probably”, and never who transmitted.
4. One check is enough for a while: it holds the receiver, and standing duties wait.
5. Branch on `state`, `rank` and `view`. Show `detail` and `output` to people as they are.
