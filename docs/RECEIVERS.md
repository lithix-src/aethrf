# Use several radios

One station can use up to 8 radios at the same time, each with its own antenna. Back to the [README](../README.md).

The first one is a HackRF. The others can be HackRFs or [RTL-SDRs](#rtl-sdr), also one [on another computer](#on-another-computer). [Other kinds](#other-kinds-of-radio) are planned. Two real
HackRFs and a real RTL-SDR have **not been tried** yet. All of this is tested with made-up radios.

## Add a radio

1. Let the station make one reading with its first HackRF alone. That one is `main`, the **main radio**, and needs no setup.
2. Plug in the next one. On Windows, [hand it over to WSL](WINDOWS_WSL.md#more-than-one-hackrf) too.
3. Open **Settings, Radios**. The page lists what is plugged in. Give the new one a name, such as where its antenna is, and
   press **Add this radio**.

Nothing is used before you add it, so a radio that you plug in for another program is left alone. An owner, or a login with
[`manage`](specs/AUTH_MATRIX.md#managing-clients), can add and remove radios. One on another computer only an owner can add. No agent can.

With one radio the page looks as before. With more, these things are new:

| Where | What |
| --- | --- |
| Station | What each radio does, and **Radio**, which chooses the one that the charts show and that the buttons use |
| New observation, Live, Tune | The same choice. **Any that is free** is the usual one |
| Queue | Every observation that runs, each with its own stop |
| Records | The name of the radio, and a filter for it |
| History | One radio at a time, because two antennas do not receive alike |

Your browser shows one live view, and [other broadcasts beside it](SEVERAL_BROADCASTS.md), also from another radio. One that nobody
watches [ends by itself](UI.md#go-live).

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

## RTL-SDR

An RTL-SDR is a small receiver on a USB stick, made for television, that costs much less than a HackRF. Beside the HackRF it can take over
what has to go on for long, such as listening or reading aircraft. [Add it](#add-a-radio) like any other radio.

| | HackRF One | RTL-SDR |
| --- | --- | --- |
| Receives | 1 MHz to 6 GHz | About 24 to 1766 MHz, less with some tuners |
| Sees at once | 20 MHz in a scan | 2 MHz, so it scans 100 MHz in about a second |
| Scans, FM and weather radio, [station text](STATION_TEXT.md), aircraft, ships, sensors, [pictures from the space station](PICTURES.md) | Yes | Yes |
| [Television](TELEVISION.md) | Yes | Never: a channel is 6 MHz wide |
| The reception check, which looks at the whole spectrum | Yes | No: it needs more than an RTL-SDR reaches |
| Gain | LNA, VGA and an amplifier | One. It takes its step closest to LNA plus VGA of the recipe. The record says which |
| Lost samples | Counted | Unknown when USB lost them |

- **What it cannot receive, it is never given.** A scan without a named radio goes to one that reaches the whole range. Naming the RTL-SDR
  for something outside of its range is refused at once.
- **Its levels are not those of a HackRF.** Changes and usual levels compare only scans of the same board.
- **Give it a serial number of its own.** Many are sold with `00000001`. If two radios have the same one, the station uses neither. With
  only one of them plugged in, `rtl_eeprom -s 00000002` from the package `rtl-sdr` changes it. Plug it in again afterwards.
- **Its clock is less exact.** A cheap one can show a signal at 1 GHz some 100 kHz beside its place. Messages and pictures can then be missed.
- The supply for an antenna amplifier stays off, unless a recipe turns it on. Not every RTL-SDR has one.
- If Linux has given it to its television driver, the station takes it over for as long as it works. If the station says that another
  program uses it, block that driver: put `blacklist dvb_usb_rtl28xxu` into `/etc/modprobe.d/rtl-sdr.conf` and plug the radio in again.

The container has everything it needs. Without Docker, build its program once:

```sh
sudo apt install gcc libc6-dev libfftw3-dev librtlsdr-dev      # the last one also lets the group plugdev use the radio
gcc -std=c17 -D_DEFAULT_SOURCE -O2 -o aetherrf-rtl tools/aetherrf-rtl/*.c -lrtlsdr -lfftw3f -lpthread -lm
sudo install -m 755 aetherrf-rtl /usr/local/bin/
```

`task image:rtl` tests that program without a radio. [How it works](specs/HARDWARE_ADAPTER.md#rtl-sdr).

## On another computer

An antenna is best where the computer is not. An RTL-SDR can hang on another computer there, such as a Raspberry Pi in the attic, and the
station uses it over your home network. This was tested with a made-up `rtl_tcp`, and **never with a real one**.

1. On the other computer, install the package `rtl-sdr`, and start its server. Without `-a`, only programs on that computer reach it:

   ```sh
   sudo apt install rtl-sdr
   rtl_tcp
   ```

2. Copy the program `aetherrf` there. `task code:build-pi` makes the one for a Raspberry Pi 4 or 5, `bin/aetherrf-linux-arm64`. Start it beside
   `rtl_tcp` with the address of that computer. It needs no station and no configuration there, and shows a **key**:

   ```sh
   ./aetherrf-linux-arm64 share-radio --listen 192.168.1.20:1234
   ```

3. Let the station reach your network, if it runs in Docker: the [network has to be on](CLIENTS.md#1-open-the-port). If you open the page
   in your browser, it already is.
4. Sign in as an owner, open **Settings, Radios, On another computer**, and enter `192.168.1.20:1234`, the key and a name.

Both programs have to run while the station uses the radio. `share-radio` makes its key once and keeps it in
`~/.config/aetherrf/share-radio.key`. `--show-key` prints it again. To make a new one, delete that file, start it again, and enter the new key at the
radio under **Settings, Radios, Enter a new key**.

Nothing connects until you use the radio. Then it does what an [RTL-SDR](#rtl-sdr) here does, in the same queue. Over the API an owner adds it with
`"kind":"rtl_tcp"` and `"address"` in place of `"serial"`:

```sh
curl -s -X PUT -H "Authorization: Bearer $OWNER_SECRET" "$AETHERRF/v1/admin/receivers/roof" \
  -d '{"kind":"rtl_tcp","address":"192.168.1.20:1234","key":"'"$RADIO_KEY"'","name":"On the roof"}'
```

No answer has the key, only `protected`. A request without `key` keeps the one that there is.

- **With a key, only your station can use the radio.** All is encrypted on the way. The station recognizes the other computer by the key before it
  sends anything, and never goes on without protection: `source_not_trusted` says that something else answers there.
- **Without a key it also works**, with `rtl_tcp -a 192.168.1.20` there and no `share-radio`. But `rtl_tcp` has no login and no encryption, so everybody
  in your network can use that radio while it runs. The page says **Not protected**. To change that, start both programs as above, with the same
  address, and use **Protect this link** at the radio. Its ID and records stay.
- Never open the port to the internet. The station refuses addresses that are not private, also if a name leads to one, and so does `share-radio`.
- **Nobody can check which radio it is.** It does not say its serial, so its records have none. If you connect another one there, add it
  under a new name.
- **It needs about 5 MB each second.** Use a cable if you can. If the samples come more than 2 seconds late, the observation ends and says so.
- It scans more slowly than one here: about 6 seconds for 100 MHz.
- The station keeps the key in `radio-keys.json` beside the journal, and in no journal, log or event.
- It serves one program at a time. If another one has it, the station says that it is in use.
- Give that computer a fixed address in your router. Names ending in `.local` often do not work in a container.
- The supply for an antenna amplifier stays off, also if a recipe asks for it.
- The address is shown only to owners and logins with `audit`, and is never part of a search on the internet.

[How it works](plans/WP14_NETWORK.md).

## Restart a HackRF

If all of FM and television is only noise, though it worked before, the HackRF itself may be stuck. That happened to a real one twice on
one day. Restarting it does what unplugging does:

1. Open **Settings, Radios** and press **Restart HackRF**. What waits for this radio goes on afterwards. While the radio works, or during an
   emergency stop, the button is off.
2. After some seconds the page says whether it is back. Then play a station that you know.
3. If it is still noise, check the antenna and its connector.

On Windows the HackRF leaves WSL for a moment. The [window with `--auto-attach`](WINDOWS_WSL.md#each-time) has to be open, so that it comes
back by itself. If it does not, the page says which command to run.

Owners and logins with `manage` can do it, and no agent. Over the API, for the radio `main`:

```sh
curl -s -X POST -H "Authorization: Bearer $MANAGER_SECRET" "$AETHERRF/v1/admin/receivers/main/restart"
```

The answer comes within 15 seconds: `{"came_back":true}`, or `false` with a `reason` and what to do. An RTL-SDR cannot be restarted this way.
All of this was tested with a made-up radio, and **never with a real one**. [How it works](plans/RESTART_RADIO.md).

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

For an RTL-SDR, `kind` is `rtlsdr`. Everyone who may `observe` sees the radios, each with `from_hz` and `to_hz`, its range:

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
| RTL-SDR | Works beside a HackRF, here or on another computer, with made-up samples. As the only radio of a station: planned |
| Airspy One, Airspy HF+ | Planned |
| SDRplay | Not planned: its driver is closed and we found no permission to pass it on |

[The plan](plans/WP14.md) has the reasons and sources. Whatever a radio can do, the station only receives.
