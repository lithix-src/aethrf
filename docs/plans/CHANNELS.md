# Plan: one short list of channels that stays current

Back to the [README](../../README.md). Part of [work package 15](WP15.md), and proven by
[scenario BP](../specs/SCENARIOS_REFRESH.md#bp-a-short-list-of-channels-that-stays-current).

The owner on 2026-12-30: “there are a lot of preselectable channel buttons. we need to clean that up in the interface, and those buttons
need to be for either known channels, or detected. this list should also remain refreshed since this could be on a node on the move or
that has various input sources stronger and more wide”.

## What was there, and what becomes of it

| Before | Now |
| --- | --- |
| Up to 12 television channels from two weeks, chosen by the page | At most 8, from the newest three looks at each channel, chosen by the station |
| Up to 14 FM stations of the last scan, by frequency | The same rules as for television, the most useful first |
| All seven weather channels, whether they arrive or not | Only those that arrive or are kept |
| Nothing says how old a list is | When the station last looked, a button to look now, and one to look regularly |
| The page had its own rules, and agents had none | `GET /v1/channels` for the page, services and agents |
| A field for any other channel or frequency | **Stays** |
| The buttons over a live view of a television band, from what it measures at that moment | **Stay** |

## Decisions

| Question | Decision | Why |
| --- | --- | --- |
| What is detected? | What stood out in one of the newest three scans that cover the channel, or was received since | One weak scan must not take away a channel that works. Three in a row without it must |
| What is a television channel in a scan? | A block that fills most of its 6 MHz, and not one line | A line is no station |
| Which scans count? | Those of the last 7 days since the antenna was changed, with bins that are narrow enough: 200 kHz for television, 100 kHz for FM, 25 kHz for weather radio | A coarse look at everything would make weak stations disappear |
| What if nobody looks any more? | After a day the channels are `old`, still offered, and the page says how old | Empty would say “nothing there”. Saying nothing would hide that the station may have moved |
| What if a channel is there and cannot be read? | It is named apart and not offered, for 6 hours after the last try | A button that leads to nothing is worse than none. Later the place or the weather may be better |
| What is known? | What someone keeps, with a name if they like. It stays in the list, whatever scans say, and its state is honest | The station may come back to where it arrives |
| Who may keep one? | Owners, and logins with `manage` | It changes the list for everyone |
| Order | What arrives now, then what one or two scans missed, then the rest. Kept ones first in each, then those that were received, then the strongest | The first button should be the one that works |
| Who renews the list? | Any scan does. The page can look now, and can set up a schedule. The example configuration has one for television | Reads never use the receiver, so a list cannot renew itself without a schedule |
| What about someone who is watching? | A scheduled look waits until they stop, and the button is off meanwhile | One radio does one thing at a time |
| Several radios? | A channel is as good as at the best of them | One may have the better antenna |

## Not in this part

- The local agent choosing a station from this list when asked for “something good”. It can read the list.
- A list for each place that the station has been to. It knows no place.
