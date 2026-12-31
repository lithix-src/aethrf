# WP14 part 3 plan: receivers in the home network

Part of the [plan for several radios](WP14.md). Back to the [README](../../README.md). Proven by
[scenario BC](../specs/SCENARIOS_MORE.md#bc-a-receiver-on-another-computer). How to use it: [Radios](../RECEIVERS.md#on-another-computer).

## Outcome

An RTL-SDR hangs on another computer, for example on a Raspberry Pi near the antenna, which runs `rtl_tcp`. An owner adds its
address. It then does what an RTL-SDR on this computer does: scans, FM and weather radio, aircraft, ships, sensors and pictures.

## Decisions

| Question | Decision | Why |
| --- | --- | --- |
| Which protocol? | `rtl_tcp`, of the package `rtl-sdr` | It is what people already run, and nothing has to be written for the other computer |
| Who may add one? | Only an owner. `manage` is not enough | It makes the station connect to an address, as with [models](../MODELS.md) |
| Which addresses? | Only of private networks and of this computer. A name is looked up each time, and the address that was checked is the one that is used | `rtl_tcp` has no login and no encryption, so it does not belong on the internet |
| When does the station connect? | When it observes with this radio, and only then. Adding it connects to nothing | A listing never uses a radio, and `rtl_tcp` serves one program at a time |
| Which program receives? | `aetherrf-rtl`, with `-t` in place of the serial | Samples from places that nobody may listen to still never reach the station: a scan hands out only power |
| Which radio is it? | Nobody can say: the greeting has the kind of tuner and no serial. Records have no `hardware_serial`, and `receiver_kind` is `rtl_tcp` | An address is not a serial, and must not look like one |
| May an ID get another address? | No, as with a serial | Records under it must stay comparable |
| Who sees the address? | Those who may `audit`. It is in no event, no fault and no record | It says something about the owner's network |
| The supply for an antenna amplifier? | Always off, also if a recipe asks for it. The record says off | If the connection breaks, nobody could switch it off again |
| The gain? | The step closest to LNA plus VGA, from the list of the tuner that the greeting names. It is sent, and not read back | The protocol has no answers |
| How does it look up a name? | In `internal/receiver/hackrf/remote.go`. The [rule](../../tests/arch/arch_test.go) that only `internal/models` has a way out has this one exception | Finding an address sends no evidence, and connects nowhere |

## Samples that are too old

`rtl_tcp` sends without a pause and does not say when a sample was received. After tuning, samples of the old frequency are still
on the way. The radio has a test mode, in which it counts instead of receiving. The program asks for it, and looks where in the stream the
numbers begin. So it knows how long a command and its effect are on the way. From then on the place of a sample in the stream says when it
was received, because 2.4 million of them are one second. It uses only what was received after the radio was tuned, with a reserve, and
repeats the test every 20 seconds.

That takes about a tenth of a second for each step of 2 MHz, so a scan of 100 MHz takes about 6 seconds, and one from 24 to 1766 MHz about 1.5
minutes. What is on the way for longer, for example in a server between the two, makes it slower and never wrong.

If the network is slower than the radio, samples come later and later. More than 2 seconds late ends the observation, with the
reason `network_too_slow`.

## With a key

Since WP23 a link can be [protected](WP23_SECURE.md#a-radio-on-another-computer). The station then connects itself and passes the connection on as `-t fd:3`. All of
the above stays as it is, because the bytes inside are those of `rtl_tcp`.

## Faults

All are `receiver_unavailable`: that nothing answers says nothing about the radio.

| Reason | When |
| --- | --- |
| `source_unreachable` | The name leads nowhere, nothing answers, what answers is not `rtl_tcp` or ignores its commands, or the connection ended |
| `address_not_private` | The name leads to an address on the internet. Nothing was sent there |
| `source_not_trusted` | Only with a key: another computer answers, or one that does not protect the link or does not take the key. No secret and no command was sent to a stranger |
| `device_busy` | Something accepts the connection and says nothing. `rtl_tcp` does so while it serves another program |
| `network_too_slow` | The samples came more than 2 seconds late |

## What it cannot do

- Notice that somebody plugged another radio in there. Records under this ID may then not be comparable.
- Know which samples were lost. The record says that it is unknown.
- Everything that [an RTL-SDR cannot do](WP14_RTLSDR.md#what-it-cannot-do).

## Schema

None. The table `receivers` keeps the address in the place of a serial.
