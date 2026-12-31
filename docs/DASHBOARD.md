# Arrange the dashboard

The first page can change its shape: up to eight panels, dragged to where you want them, or arranged by the [local agent](DISCUSS.md), or by an agent such as
Mycelis. Back to the [README](../README.md).

| | State |
| --- | --- |
| Views over the API and as the tool `aetherrf_set_dashboard_view` | **Built** |
| The page shows them, and one click brings the usual page back | **Built.** Tested in a browser with made-up signals |
| A usual page of panels, and [dragging, sizing and adding](#change-it-by-hand) them by hand | **Built.** Tested in a browser with made-up signals, with a mouse, a made-up finger and the keyboard |
| The local agent arranges them when you ask | **Built.** Tested with a scripted model |
| Asking for it [by voice](VOICE.md), and hearing the summary | **Built.** Tested in a browser with a made-up voice |

**An agent points, and the page draws.** It names panels and what they are about. It cannot send a value, a text, a color or code,
so it can choose an unhelpful view and never show a signal that is not there. Arranging never starts the receiver and plays nothing.

## What never moves

The strip on top with who has the receiver and **Emergency stop**, the **Receiver** card with the radio, its next sweep, what plays, and
whether the local agent may scan, and [the chat](DISCUSS.md). No panel and no layout has a name for them, so no agent can hide or change them. On a
phone the strip stays on top, and the card is below the panels. A person can [fold the chat away](DISCUSS.md#on-the-page), which leaves its room
to the panels, and [the menu and the column beside the chat](UI.md#find-your-way-around). That holds for their own browser, and an agent cannot do it.
The strip on top cannot be folded.

## The usual page

First comes the chat, and beside it what is detected now: [what arrives here](REFRESH.md), and the five strongest signals with a link to
[all of them](UI.md#see-what-arrives-here). Below the chat are the panels. While nobody arranged them, the station chooses three by fixed
rules from its records, without a model, and the page adds what changed in the band of the first one:

1. The newest scan of the first schedule, with its waterfall. You can choose another recipe above it.
2. The [situation](#the-situation) in short. Only what needs you is explained there, as in every narrow one. Pull it wider for all of it.
3. What is worth a look now: the map if aircraft or ships said where they are in the last hour, else a player for the strongest
   station that can be played, else the waterfall.

## Change it by hand

Every panel has a button **Edit** at its top right.

| To | With a mouse | With a finger | With the keyboard |
| --- | --- | --- | --- |
| Move a panel | Drag it by its top. The others make room | Drag it by **Edit** | Tab to **Edit**, then the arrows |
| Size it | Pull its right or lower edge, or the corner | On a wide screen the same, or press **Edit** | **Shift** and an arrow on **Edit** |
| Add one | **Add a panel**, then drag one from the list to its place, or press it and it goes to the end | The same | Tab to one in the list, then Enter |
| Remove it | Press **Edit**, then **Remove this panel** | The same | **Delete** on **Edit** |
| Turn it into another kind | Press **Edit**, then **Panel**: a waterfall, a map, a player and so on | The same | The same |
| Choose what it shows | Press **Edit**, then **Shows**: a band, a station, a kind of traffic, or **Another frequency** | The same | The same |

- Up to eight panels fit, in any order and size. They line up on a grid by themselves, and each takes the first place where it fits.
- Near the top or bottom of the screen the page moves along. **Escape** puts a panel back while you hold it.
- What you let go of shows on every open first page. **Previous view** takes one step back, and **Reset view** brings the
  [usual page](#the-usual-page) back.
- A player goes on while panels move. While you hold one, nobody else's change takes it out of your hand.
- The spectrum with its waterfall is a panel too. You can still pick a frequency in it.
- A phone shows the panels below one another, so it has their order and not their size.

A login needs `arrange` for it, like for everything that changes the page.

## Use it with words

Ask the local agent, such as “Put the planes next to the FM band” or “Show me the situation board”. Or press **Situation board** on the
first page. A line above the panels says who arranged them and when:

- **Previous view** goes back one step, and **Reset view** brings the usual page back. “Previous view” and “reset the view” do the
  same in the chat, also without a model that understands it.
- All open first pages follow, also on your phone. If you chose something on a page in the last 30 seconds, it keeps what you see
  and offers the new view with **Show it**. After that it follows.
- A login that may not arrange can still leave the view on its own page, with **Leave it on this page**.
- **Listen live** in a tuner starts the receiver. Nothing in a view does that by itself.

## The panels

| Panel | Pointers | Shows |
| --- | --- | --- |
| `spectrum_focus` | `frequency_hz`, or `from_hz` with `to_hz`, or `observation_id`. `baseline_id` | The newest scan there, or that record, with the usual level behind it, or the baseline. The difference at the marked frequency |
| `waterfall_slice` | The same without `baseline_id`. `hours`, or `from` with `to` | Up to 48 scans in that time, with every gap and fault named |
| `live_tuner` | `frequency_hz` | The [player](VISUALS.md) for FM radio, NOAA weather radio or television, how it is received, and its [text](STATION_TEXT.md) or [warnings](WEATHER_ALERTS.md) |
| `geo_map` | `kind`, `hours` or `observation_id` | [Aircraft and ships](MAP.md) at their last positions, and [us](PLACE.md) for logins that may know |
| `band_context` | `frequency_hz`, or `from_hz` with `to_hz`, or `observation_id` | What changed, and what lives there |
| `situation_board` | None | [The situation](#the-situation) |

- A pointer that a panel does not take is refused with `400`, and so is a panel that cannot fit, such as a tuner for aircraft. The
  answer says why, and nothing changes.
- A panel without data is shown and says why it is empty. “Nobody has looked” is not “nothing was there”.
- Without `observation_id` a panel follows new records. With it, it stays at that one.

| `layout` | Panels | |
| --- | --- | --- |
| `single` | 1 | |
| `side_by_side`, `stacked` | 2 | Next to each other, or below one another |
| `main_left`, `columns` | 3 | A large one and two to its right, or three alike |
| `free` | 1 to 8 | Each with a `width` of 3 to 12 of 12 columns, normally 6, and a `height` of 2 to 12 rows of about 75 pixels, normally 5 |

Without `layout` it is the first one for that number, or `free` if a panel has a size. More than three panels need `free`. In it each
panel goes to the first place where it fits, from the left and from the top: [a sample](#panels-of-any-size). A narrow screen puts the panels below one another.

## As an agent

It needs the scope `arrange`, which no level has, because a view changes what other people see. An owner names it, and a broker can put
it into a grant. The samples need one login that may arrange:

<!-- login, sets TOKEN -->
```sh
task access:enroll -- --name arranges --kind standalone --scopes observe,arrange --profiles fm_baseline
export AETHERRF=http://127.0.0.1:8437
export TOKEN=...             # the secret it printed
```

<!-- sample, prints "side_by_side" -->
```sh
tool() {  # tool NAME ARGUMENTS
  curl -s $AETHERRF/mcp -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
    -H "Accept: application/json, text/event-stream" \
    -d "{\"jsonrpc\":\"2.0\",\"id\":1,\"method\":\"tools/call\",\"params\":{\"name\":\"$1\",\"arguments\":$2}}" | jq .result.structuredContent
}
tool aetherrf_set_dashboard_view '{"panels":[{"panel":"spectrum_focus","frequency_hz":98500000},{"panel":"geo_map","kind":"aircraft"}]}' |
  jq '{layout: .view.layout, summary: .view.summary, panels: .view.panels, can_go_back}'
```

`ready` and `missing` say for each panel whether there is something to see. Tell the person what is empty and why. Back again:

<!-- sample, prints "can_go_back" -->
```sh
tool aetherrf_set_dashboard_view '{"action":"previous"}' | jq '{view, can_go_back}'
```

`{"action":"reset"}` brings the usual page back from anywhere.

### Panels of any size

A wide spectrum, and two small ones below it:

<!-- sample, prints "free" -->
```sh
tool aetherrf_set_dashboard_view '{"layout":"free","panels":[
  {"panel":"spectrum_focus","width":12,"height":6},
  {"panel":"situation_board","width":4,"height":5},
  {"panel":"geo_map","width":8,"height":5}]}' | jq '.view | {layout, panels: [.panels[] | {panel, width, height}]}'
```

## Over the API

<!-- sample, prints "situation_board" -->
```sh
AUTH="Authorization: Bearer $TOKEN"
curl -s -X PUT -H "$AUTH" -H "Content-Type: application/json" $AETHERRF/v1/dashboard/view \
  -d '{"layout":"stacked","panels":[{"panel":"situation_board"},{"panel":"waterfall_slice","from_hz":88000000,"to_hz":108000000,"hours":6}],"speak_summary":true}' |
  jq '.view | {id, by, summary, speak_summary, panels: [.panels[].panel]}'
```

| Operation | Does | Needs |
| --- | --- | --- |
| `GET /v1/dashboard` | What is shown. `view` is absent for the usual page, and `usual` has the panels of that one, with `why` for the last | `observe` |
| `PUT /v1/dashboard/view` | Shows a view. The one that is shown already stays, with its `id` | `arrange` |
| `POST /v1/dashboard/back` | One step back. `409` if the usual page is shown | `arrange` |
| `DELETE /v1/dashboard/view` | The usual page, and no more steps back | `arrange` |
| `GET /v1/dashboard/changes` | Every view, step back and reset, newest first | `observe` |
| `GET /v1/situation` | The situation | `observe` |

`dashboard_view_id` in `GET /v1/station` changes with the view, so ask only there. A view survives a restart.

`summary` is what the station says about the view, in its own words. `speak_summary` asks for it to be spoken once, where someone
turned speech on. A program that speaks takes `summary` and never a text from an agent.

## What is kept

The journal keeps each change with exactly what was asked for, when, and by whom, in a table of its own. It is no evidence, no record
refers to it, and it goes when the [events](specs/CONTRACT.md#events-and-cursors) of its time go. Each change is also the event
`dashboard.changed`. For the local agent, `run_id` is the discussion. Whoever has `observe` sees the changes, and only owners, `audit` and
the login itself see who it was:

<!-- sample, prints "reset" -->
```sh
curl -s -X DELETE -H "$AUTH" $AETHERRF/v1/dashboard/view | jq '{view, can_go_back}'
curl -s -H "$AUTH" "$AETHERRF/v1/dashboard/changes?limit=3" | jq '.changes[] | {at, action, by, view_id, request}'
```

## The situation

Five lines that need little attention, in the same words on the page, over the API and in `summary`:

<!-- sample, prints "usual_signals" -->
```sh
curl -s -H "$AUTH" $AETHERRF/v1/situation | jq '{summary, items: [.items[] | {topic, state, title}]}'
```

| `topic` | Says |
| --- | --- |
| `warnings` | What [weather radio](WEATHER_ALERTS.md) sent in the last 24 hours. A test is no warning |
| `usual_signals` | Whether the signals that are always there still are, from the newest scan that can be [compared](specs/CONTRACT.md#changes) |
| `movement` | How many aircraft and ships were heard in the last hour |
| `receiver` | The radio and its USB connection |
| `outages` | When the station was off in the last 24 hours, and whether it was shut down or lost power. It cannot measure its power supply |

`state` is `good`, `attention` or `unknown`. Nobody looked is `unknown`, and never `good`.

Why it is built this way: [the plan](plans/WP19.md).
