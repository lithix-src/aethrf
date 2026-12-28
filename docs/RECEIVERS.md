# Use several radios

One station can use up to 8 radios at the same time, each with its own antenna. Back to the [README](../README.md).

**Today every one of them has to be a HackRF.** RTL-SDR is next and Airspy is planned: see [other kinds](#other-kinds-of-radio). Two real
HackRFs have **not been tried** yet. All of this is tested with made-up radios.

## Add a radio

1. Let the station make one reading with its first HackRF alone. That one is `main`, the **main radio**, and needs no setup.
2. Plug in the next one. On Windows, [hand it over to WSL](WINDOWS_WSL.md#more-than-one-hackrf) too.
3. Open **Settings, Radios**. The page lists what is plugged in. Give the new one a name, such as where its antenna is, and
   press **Add this radio**.

Nothing is used before you add it, so a radio that you plug in for another program is left alone. An owner, or a login with
[`manage`](specs/AUTH_MATRIX.md#managing-clients), can add and remove radios. No agent can.

With one radio the page looks as before. With more, these things are new:

| Where | What |
| --- | --- |
| Station | What each radio does, and **Radio**, which chooses the one that the charts show and that the buttons use |
| New observation, Live, Tune | The same choice. **Any that is free** is the usual one |
| Queue | Every observation that runs, each with its own stop |
| Records | The name of the radio, and a filter for it |
| History | One radio at a time, because two antennas do not receive alike |

Your browser watches one live view at a time. A second one, that nobody watches, [ends by itself](UI.md#go-live).

## Which radio does a scan

| It is | It uses |
| --- | --- |
| A scan that names a radio | That one, and waits for it |
| Any other scan | The first free one that can do it: the main radio, then the others in the order in which you added them |
| A standing duty | Always the same: the one that it names, or the main radio. So its readings can be compared |

There is one queue. Whoever has waited longest goes first, and somebody who waits for a busy radio holds up nobody else. The
emergency stop stops all radios.

## What each radio has of its own

- **Records.** Each says which radio made it, for good. Comparisons with “what is usual” use only scans of the same board.
- **Antenna.** Changing it starts the [reception results](FINDER.md) of that radio afresh, and of no other. The finder counts what any
  of them received. Its advice about antennas is about the main radio.
- **Faults and gaps.** If one is unplugged, the others go on. The page names the one with the problem, and its
  [timeline](specs/CONTRACT.md#coverage) shows the gap.
- **Its ID**, such as `attic`. It stays with this one board: another board needs another ID, so that old records never seem to come
  from it. A radio that you remove keeps its records and can be added again under its ID.

To replace the main radio by another board, [accept the new one](specs/HARDWARE_ADAPTER.md#device-identity) instead.

## USB, computer and power

- **Give each HackRF a USB controller of its own.** One that scans sends about 40 MB a second, which is nearly all that one USB 2.0
  connection carries. Two on one hub will probably lose samples. `lsusb -t` on Linux shows what shares a controller.
- Through usbipd and WSL nobody that we know of has measured two at once. If one of them keeps failing, try them one at a time.
- A HackRF takes up to half an ampere. Use a hub with its own power supply for several.
- [Reading messages](DECODERS.md) and listening need one processor core for each radio, roughly.

## Over the API

`AETHERRF` is the [network address](CLIENTS.md#1-open-the-port), `TOKEN` the secret of a login that may scan, and
`MANAGER_SECRET` that of one with the level `manage`. A station in simulation has one made-up radio more, so you can try this without
hardware.

Everyone who may `observe` sees the radios:

<!-- sample, prints "main" -->
```sh
curl -s -H "Authorization: Bearer $TOKEN" "$AETHERRF/v1/receivers" \
  | jq -r '.receivers[] | [.id, .name, .model, .state, .antenna.name] | @tsv'
```

See what is plugged in, and add one:

<!-- sample, prints "In the attic" -->
```sh
MANAGE="Authorization: Bearer $MANAGER_SECRET"
SERIAL=$(curl -s -H "$MANAGE" "$AETHERRF/v1/admin/receivers/connected" \
  | jq -r '[.connected[] | select(.usable and .receiver_id == null)][0].serial')

curl -s -X PUT -H "$MANAGE" "$AETHERRF/v1/admin/receivers/attic" \
  -d "{\"kind\":\"hackrf\",\"serial\":\"$SERIAL\",\"name\":\"In the attic\",\"antenna\":{\"name\":\"Discone\"}}" | jq -r .name
```

Scan with it, and read what it recorded. Leave `receiver_id` out to take any that is free:

<!-- sample, prints "attic" -->
```sh
AUTH="Authorization: Bearer $TOKEN"
JOB=$(curl -s -H "$AUTH" -H "Idempotency-Key: attic-scan-1" "$AETHERRF/v1/jobs" \
  -d '{"profile_id":"find-fm-radio","receiver_id":"attic","start_within_seconds":60}' | jq -r .id)

until curl -s -H "$AUTH" "$AETHERRF/v1/jobs/$JOB" | jq -e .observation_id > /dev/null; do sleep 1; done
curl -s -H "$AUTH" "$AETHERRF/v1/observations?receiver_id=attic&limit=1" | jq -r '.observations[0].receiver_id'
```

`receiver_id` also filters [coverage](specs/CONTRACT.md#coverage), spectra and the finder. A duty keeps its radio if you name one:

<!-- sample, prints "attic" -->
```sh
curl -s -X PUT -H "$MANAGE" "$AETHERRF/v1/admin/duties/attic-fm" \
  -d '{"profile_id":"fm_baseline","cadence_seconds":3600,"receiver_id":"attic"}' | jq -r .receiver_id
```

A radio cannot be removed while a duty or a waiting scan names it, or while it works. A new duty scans at
once, so this waits until that is over:

<!-- sample, prints "removed" -->
```sh
curl -s -X DELETE -H "$MANAGE" "$AETHERRF/v1/admin/duties/attic-fm"
until [ "$(curl -s -o /dev/null -w '%{http_code}' -X DELETE -H "$MANAGE" "$AETHERRF/v1/admin/receivers/attic")" = 204 ]; do sleep 1; done
echo removed
```

Duties in the configuration file cannot name a radio. They use the main one.

## As an agent

`aetherrf_get_status` lists `receivers` if there is more than one, with the antenna of each and whether it is `free`.
`aetherrf_submit_scan`, `aetherrf_estimate_scan`, `aetherrf_read_observations`, `aetherrf_read_coverage` and `aetherrf_set_duty` take a
`receiver_id`. [The MCP contract](specs/MCP.md#tools) has the details.

## Other kinds of radio

**Settings, Radios** also names other receivers that it recognizes, and says why it cannot use them.

| Receiver | State |
| --- | --- |
| HackRF One | Works |
| HackRF Pro | Not tried. It has the USB number of a HackRF One, so the station treats it as one |
| RTL-SDR | **Planned next** |
| Airspy One, Airspy HF+ | Planned |
| SDRplay | Not planned: its driver is closed and we found no permission to pass it on |

[The plan](plans/WP14.md) has the reasons and sources. Whatever a radio can do, the station only receives.
