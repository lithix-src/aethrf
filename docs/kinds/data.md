# Kinds: sensors, phones and Wi-Fi

Back to [all kinds](../KINDS.md) or the [README](../../README.md). This page is
written by `task docs:bands` from `internal/library/kinds/table`, the same files that `GET /v1/kinds` and the
snapshot use. Do not edit it here.

## Wireless sensors and remotes

ID: `sensors-and-remotes`. Look with `find-devices-433`. 2 minutes on each frequency.

1. Messages that were read. A burst lasts a fraction of a second.
2. Regular pauses, such as every 50 seconds. That is a sensor.
3. A few bursts close together, once. That is a remote that someone pressed.

| Reading | How it looks |
| --- | --- |
| Good | A sensor whose checksum was right, heard at least twice. |
| Weak | Heard once, or without a checksum. |
| False | A line that stays on. In the United States a remote has to stop within 5 seconds. |
| Nothing | If no sensor or remote was heard, none that this antenna can hear sent on this frequency in that time. It says nothing about the other five frequencies. |

**Confused with:**

- Amateur radio near 433.9 MHz: It lasts for seconds to minutes.
- A remote that a neighbor pressed: The station cannot tell whose it is. Never guess.

**Next:** Read the messages on the frequency. For a remote, ask its owner to press it meanwhile.

**Would need new processing:** Devices whose protocol the decoder does not know stay unseen.

**Where the limits come from:**

- A remote stops within 5 seconds, and a sensor pauses for at least 30 times as long as it sends ([source](https://www.law.cornell.edu/cfr/text/47/15.231)).
- 600 kHz as measured here: our judgement.

## Phone network

ID: `mobile-phone`. Look with `find-phones-850`. One scan.

1. A flat block with steep sides, 5, 10, 15 or 20 MHz wide, or wider above 2.5 GHz.
2. Towers never pause. Phones are weak and flicker.
3. Several blocks side by side, one for each company.

| Reading | How it looks |
| --- | --- |
| Good | The whole block stands out, by 10 dB or more. |
| Weak | A few single peaks in place of a block. |
| False | A thin line. Phone networks send none. |
| Nothing | Finding no mobile phone network is unusual in a town. It then points to an antenna that does not suit this range. |

**Confused with:**

- Television: Its blocks are 6 MHz wide with a pilot at the lower edge, and end at 608 MHz.

**Next:** Compare its level over days. Its content is encrypted, and the station never reads it.

**Where the limits come from:**

- Blocks of 1.4, 3, 5, 10, 15 or 20 MHz in 4G ([source](https://itecspec.com/spec/3gpp-36-101-5-6-channel-bandwidth)).
- Everything else: our judgement.

## Wi-Fi and Bluetooth

ID: `wifi-bluetooth`. Look with `find-wifi-24`. Live for 30 seconds.

1. Blocks 20 MHz wide or more that flicker. They are Wi-Fi.
2. Dots 1 or 2 MHz wide that are somewhere else each time. They are Bluetooth.
3. How busy the band is, more than any single peak.

| Reading | How it looks |
| --- | --- |
| Good | The same block in most looks. |
| Weak | Single peaks, never twice in the same place. |
| False | A steady thin line, or a hump that drifts and ends after minutes. A microwave oven does that. |
| Nothing | Finding no Wi-Fi or Bluetooth does not mean that no device is near. They send in short bursts, and a sweep can miss them. |

**Confused with:**

- Video links and cordless phones: They stay in one place and do not flicker.

**Next:** Look at the level over a day to see when the band is busy. Its content is never read.

**Would need new processing:** Which networks there are. The station does not read them.

**Where the limits come from:**

- Bluetooth has channels 1 or 2 MHz wide, and the older kind hops 1600 times a second ([source](https://classes.engineering.wustl.edu/~jain/cse574-24/ftp/j_11blez.pdf)).
- Everything else: our judgement.
