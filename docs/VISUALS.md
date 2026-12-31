# Show a signal

An agent, or the station's own model, can put a picture of a signal in front of you: a map for what says where it is, and
charts, a timeline or sound for the rest. You can use it: move it, choose a time or a frequency, open the record behind it.
You can [ask for one by its name](ON_THE_PAGE.md#see-a-signal). To arrange several on the first page, see [Arrange the dashboard](DASHBOARD.md). Back to the [README](../README.md).

| | State |
| --- | --- |
| Which visual fits which signal, over the API and as an agent's tool | **Built** |
| The [local agent](DISCUSS.md) puts one into the chat, under its answer | **Built.** Tested with a scripted model. A real one [showed the map](ASK_SAMPLES.md#what-was-recorded) when asked for it, with simulated data |
| Another agent gives you a link to one | **Built.** Tested with a scripted agent |
| The model sees the picture too | **Not built.** It reads the same data as text |
| A picture inside of another agent's own window | **Not built.** The link opens the station's page |

**The station draws, and the agent only points.** It names a visual and what it is about. It cannot add a value, a position,
words or code to it, so a wrong model can choose an unhelpful picture and never one of a signal that is not there. Choosing,
opening and using a visual never starts the receiver. Only buttons that say so do, such as **Listen** and **Read live**.

## The visuals

| Name | Shows | What you can do |
| --- | --- | --- |
| `map` | Where aircraft and ships said they were | Move and zoom it, choose one, open its record |
| `spectrum` | How strong each frequency was in one scan | Click a peak, follow it over time, listen where that is allowed |
| `waterfall` | Up to 48 scans of one recipe, one row each | Click a place for its time and level |
| `level` | How strong one frequency was over time, with jumps and gaps | Choose a period |
| `activity` | In which scans one frequency was on, off, or not watched | Choose a period, click a strip for its scan |
| `messages` | Who was heard in a record, from the first to the last message, and what each one said | Read each sender |
| `sound` | A player for a public broadcast: its newest recording, or live while your page listens to it | Play, pause, move in it, save it, or press **Listen live** |
| `video` | A player for [television](TELEVISION.md): its newest recording, or live while your page watches it | The same, with the picture on the whole screen |
| `pictures` | [Pictures from the space station](PICTURES.md): the newest ones, or the one that arrives now, line by line | Save them |

- Each says **Live**, **Recorded** with its time, or **Simulated**. A map and a spectrum follow the live session that your page
  is watching. Without a fixed record, all follow new records.
- The buttons above a visual lead to the others that fit the same signal.
- **On** means at least 8 dB above the noise of that scan. A scan looks for a moment, so **off** does not prove silence. What
  happened within one scan is not kept, so it is not shown.
- The code of a [remote](SENSORS.md#what-is-never-shown) is in none of them.

## Which visual fits

Analog broadcasts start with their shape and sound, what sends its position with a map, other messages with who sent them, and
bursts that nobody can read with when they were on. The order is a judgement. The nature is how a kind normally sends, and
nobody measured it.

<!-- table from internal/visual: written by `task docs:bands` -->
| Kind of signal | Normally | Visuals, best first |
| --- | --- | --- |
| FM radio station | analog | `spectrum`, `sound`, `waterfall`, `level`, `activity` |
| Weather radio | analog | `spectrum`, `sound`, `waterfall`, `level`, `activity` |
| Television | digital | `video`, `spectrum`, `level`, `waterfall`, `activity` |
| Aircraft voice | analog | `activity`, `waterfall`, `spectrum`, `level` |
| Aircraft navigation beacon | mixed | `spectrum`, `level`, `waterfall`, `activity` |
| Aircraft position | digital | `map`, `messages`, `activity`, `spectrum`, `waterfall`, `level` |
| Ship position | digital | `map`, `messages`, `activity`, `spectrum`, `waterfall`, `level` |
| Marine voice | analog | `activity`, `waterfall`, `spectrum`, `level` |
| Amateur radio | mixed | `activity`, `waterfall`, `spectrum`, `level` |
| Two-way radio | mixed | `activity`, `waterfall`, `spectrum`, `level` |
| Mobile phone network | digital | `spectrum`, `level`, `waterfall`, `activity` |
| Wireless sensor or remote | digital | `messages`, `activity`, `waterfall`, `spectrum`, `level` |
| Wi-Fi or Bluetooth | digital | `waterfall`, `activity`, `spectrum`, `level` |
| Satellite | mixed | `activity`, `waterfall`, `spectrum`, `level` |
| Satellite navigation | digital | `spectrum`, `level`, `waterfall`, `activity` |
| AM or shortwave radio station | analog | `spectrum`, `level`, `waterfall`, `activity` |
| Time signal | analog | `spectrum`, `level`, `waterfall`, `activity` |
| Radar | analog | `activity`, `waterfall`, `spectrum`, `level` |
| Unknown signal | unknown | `spectrum`, `waterfall`, `activity`, `level` |
| [Pictures from the space station](PICTURES.md) | analog | `pictures`, `activity`, `waterfall`, `spectrum`, `level` |
<!-- end of the table -->

`map`, `messages` and `sound` fit only the frequencies where the station can [read messages](DECODERS.md) or
[play a broadcast](BANDS.md). One that does not fit is refused, with the reason and with what fits.

## On the page

Ask the local agent something that is easier seen than read, such as “Show me the planes” or “Was 433.92 MHz busy today?”. The
visual opens in the chat, under the answer. You can use it there, close it, and open it again with **Show it here**. **Larger, on the
page** draws it below the chat too.

The model chooses it. If it forgets, the station does it for a question that asks to see something, such as “show me the ships” or “show me
98.5”, and only from what is recorded.

## As an agent

The tool is `aetherrf_show_visual`. It needs `observe`. Create a login once. It is enough for all samples here:

<!-- login, sets TOKEN -->
```sh
task access:enroll -- --name shows-signals --kind standalone --scopes observe --profiles fm_baseline
export AETHERRF=http://127.0.0.1:8437
export TOKEN=...             # the secret it printed
```

Give a frequency or a record, and the station picks what fits:

<!-- sample, prints "/#/look?" -->
```sh
tool() {  # tool NAME ARGUMENTS
  curl -s $AETHERRF/mcp -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
    -H "Accept: application/json, text/event-stream" \
    -d "{\"jsonrpc\":\"2.0\",\"id\":1,\"method\":\"tools/call\",\"params\":{\"name\":\"$1\",\"arguments\":$2}}" | jq .result.structuredContent
}
tool aetherrf_show_visual '{"frequency_hz":98500000}' | jq '{visual, ready, shows, read, also_fits, link}'
```

- **Give the person the `link`.** It opens that visual alone, after they sign in with their own login. It has the address at
  which you reach the station. If theirs differs, for example on a phone, put `page` after their address.
- You do not see the picture. Say what the data says, from the other tools, and tell the person how to `read` it.
- If `ready` is false, there is nothing to see, and `missing` says why. “Nobody has looked” is not “nothing was there”.
- For all aircraft and ships of the last 24 hours, give `{"visual":"map"}` alone, and `hours` for another period.

A visual that does not fit says why:

<!-- sample, prints "What fits: spectrum" -->
```sh
curl -s $AETHERRF/mcp -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" -H "Accept: application/json, text/event-stream" \
  -d '{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"aetherrf_show_visual","arguments":{"visual":"map","frequency_hz":98500000}}}' \
  | jq -r '.result.content[0].text | fromjson | .error.detail'
```

## Over the API

`GET /v1/visuals` lists what fits, best first, for a frequency, a record, or without either for the newest record:

<!-- sample, prints "waterfall" -->
```sh
AUTH="Authorization: Bearer $TOKEN"
curl -s -H "$AUTH" "$AETHERRF/v1/visuals?frequency_hz=98500000" | jq '.visuals[] | {visual, nature, ready, missing, page}'
```

With a record, and only one visual:

<!-- sample, prints "#/look?observation_id=obs_" -->
```sh
OBS=$(curl -s -H "$AUTH" "$AETHERRF/v1/observations?limit=1" | jq -r '.observations[0].id')
curl -s -H "$AUTH" "$AETHERRF/v1/visuals?observation_id=$OBS&visual=spectrum" | jq -r '.visuals[0].page'
```

| Parameter | Means |
| --- | --- |
| `visual` | Only this one. `400` if it does not fit |
| `observation_id` | A record. A level and on and off then end with it |
| `frequency_hz` | A frequency, 1 MHz to 6 GHz. With a record, one that it covers |
| `kind` | `aircraft`, `ships` or `devices`, for a map or messages without a record |
| `hours` | How far back a map, a level and on and off go: 1 to 168, normally 24 |

The answer has no measured values. For a program that draws for itself, [Outputs for services](OUTPUTS.md) says how for each visual. It gets them from [positions](MAP.md), [levels and
outlines](LOOKUP.md), and [records and spectra](CLIENTS.md). In a [discussion](DISCUSS.md#over-the-api), `show` in an answer is
the visual that the model chose, and `shows` in a source is what that source is about.

Why it is built this way: [the plan](plans/WP13.md).
