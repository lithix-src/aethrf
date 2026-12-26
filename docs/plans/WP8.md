# WP8 plan: hear a signal from where it is shown

Back to the [README](../../README.md). Builds on [WP6](WP6.md) and [WP7](WP7.md). Asked for by
the owner on 2026-12-26: “we also need ability to play the audible of a signal”.

## What was missing

The station could play FM and NOAA weather radio, but the way there was hard to see:

- the finder offered it only after a separate scan, and its list not at all;
- the list of records had no button, and neither had the single signals in a record;
- a configuration from before listening existed led to a disabled button and a detour;
- the button could be grey, and only a tooltip said why;
- a signal that cannot be played got a general sentence, not the reason.

## Decisions

| Question | Decision | Why |
| --- | --- | --- |
| Where can a signal be played? | Wherever it is shown: finder list and entry, record list, each signal in a record, the station's chart, live | Nobody should have to know another screen first |
| What does the button do? | It listens now, as a live session, and opens the Live screen | A scan holds no sound, so there is nothing older to play. The button says “Listen” and the text says “now” |
| Nothing found yet in the finder? | One button looks for the strongest station, then plays it | Both steps are what the person asked for with that click |
| No listening recipe? | The first click adds it, if the login may. The page says so beforehand | It uses no receiver and can be deleted |
| The station cannot listen right now? | The button stays usable. A click says why and what to do | The owner met a grey button and could not tell what was missing |
| The last scan failed? | Listen and Go live try again | Otherwise a HackRF that is back would stay blocked until the next duty |
| Cannot be played? | Each type says why, in the band table: `sound` in `GET /v1/bands` | Page, API and [document](../BANDS.md) give the same reason |
| Which signals can be played? | As before: FM and NOAA weather radio | More is a separate decision, below |

## Not in this package

AM, shortwave and time signals are public broadcasts too. They need an AM decoder, a wider
limit in `internal/bands`, in the adapter and in `aetherrf-rx`, and new tests for that limit.
They also need another antenna: the ANT500 is made for 75 MHz and up, and a HackRF gets weaker
towards 1 MHz. Digital television and satellite radio would need whole decoders of their own.
Calls between people, encrypted signals and pagers are never played.

## Edge cases

1. The look finds no station: it says so, and nothing plays.
2. The person leaves the page while it looks: the scan is kept, and nothing starts to play.
3. Someone else uses the receiver: the button waits its turn, like every request.
4. The browser allows sound only after a click: the click that started it all counts.
5. A login that may not go live learns that, and which login it takes.
