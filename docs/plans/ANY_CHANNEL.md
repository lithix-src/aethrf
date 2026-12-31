# Plan: any channel by hand, and who detected it

Back to the [README](../../README.md). Continues [the short list of channels](CHANNELS.md), and proven by
[scenario CD](../specs/SCENARIOS_REFRESH.md#cd-any-channel-by-hand-and-who-detected-it). How to use it: [Channels](../CHANNELS.md).

The owner on 2026-12-31: “it seems only specific channels show up in the listen and watch section, giving no way to give a manual value. also,
the list there should also be updated with what the phone, or device, itself can detect and not just the station”.

## What there was, and what becomes of it

| Before | Now |
| --- | --- |
| Two fields for any other channel or frequency, below the lists on **Live**, easily missed. The one for television disappeared if no radio could show it | One field on top of each list. It takes a channel, a frequency, what a television shows, or a name, and always answers |
| The panel **Player** took only a frequency in MHz | The same words |
| At most 8 of a type, and the rest behind “All, to keep or name” | A button **… more** beside them |
| A client had to know the bands to turn “25” or “9.1” into a job | `q` of `GET /v1/channels` does, and says why something cannot be played |
| Only what the station found, or somebody keeps | Also what [other sources](../MESH.md) found, with who said so |

## Decisions

| Question | Decision | Why |
| --- | --- | --- |
| A new operation? | No. `q` and `detected_by` in the list that the page, the app and agents read already | They know it, and it has everything that the answer needs |
| What can be played? | The same as before: television, FM and weather radio. `internal/bands` alone decides | A field by hand changes what is offered, not what is allowed |
| Is “25” a channel or 25 MHz? | A channel, up to 36. With a unit it is a frequency | Nothing at 25 MHz can be played |
| Is “9.1” a frequency? | What a television shows. From 54 on only if a channel in the list sent it | Below 54 MHz there is no television, and nothing that can be played |
| A phone found a channel, the station did not | It is in the list, as `gone` or `not_checked`, with the phone in `detected_by`. It can be tried | It is somewhere else. A difference is no mistake |
| Can the phone play it? | No. `played_by` names the radios of the station, and nothing else | Android gives its tuners only to programs of the maker. The station has no way to get sound from a source |
| Which word of a source counts? | Its newest about the channel, wherever it was | The list says what is, and [the map](../MESH.md) says where |
| Cell towers, Wi-Fi and Bluetooth | On the page below the lists, from `GET /v1/mesh`, and not in `/v1/channels` | They are counts and no channels |
| Places | Never in the list | Only `locate` sees them |

## Not in this part

- Sound or a picture from a receiver that is a source. A radio on another computer that should play is
  [a radio of the station](../RECEIVERS.md#on-another-computer).
- The screens of the Android app, which belong to its own project.
