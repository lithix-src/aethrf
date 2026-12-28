# The scan library

How is a task done well with this station? The library answers with a **method**: what to read first, which recipe to
use, how long to listen, when everything was read, and what a weak or empty result means. It is made for agents and
models, and people can read it too. Reading it never uses the receiver. Back to the [README](../README.md).

| You want | Go to |
| --- | --- |
| All built-in methods | [Methods](METHODS.md) |
| Have an agent use them | [As an agent](#as-an-agent) |
| Use them from a program | [Over the API](#over-the-api) |
| Know what to check in one kind of signal | [Kinds of signals](KINDS.md), and `kind_id` in the same tool |
| Have a record judged | [The snapshot](SNAPSHOT.md) |
| Add what you know about your place | [Add a method of your own](#add-a-method-of-your-own) |

Built, and every step of every built-in method is run in the tests with a scripted radio. What was tried with a real one is
in each method, under `tried`. The [page](UI.md) does not show the library yet.

## What is in a method

| Field | Says |
| --- | --- |
| `use_when` | For which questions it is |
| `needs`, `time` | What the antenna and the place have to offer, and how long and how often to listen |
| `recipes` | What it scans with. Gains, seconds and range are those that this station has **now** |
| `steps` | In order: what to do, the tool, its ready `arguments`, and in `fill_in` where every other value comes from |
| `complete_when` | When everything that can be read has been read |
| `results` | What you may see, what it means, and what to do then. Weak and empty results are among them |
| `cannot_tell` | What does not follow, so never claim it |
| `tried` | `yes`, `partly` or `no`, and what exactly was tried with a radio. At `no` the settings are a starting point |

[Finder](FINDER.md) or library? The finder knows **signals**: where they are and how they look. The library knows
**tasks**, and uses the finder's recipes. [Lookups](LOOKUP.md) explain a frequency, and how a value came about.

## As an agent

The tool is `aetherrf_read_library`. It needs `observe`. `TOKEN` is the secret of a login with `submit` and the recipes of
the [finder](FINDER.md#allow-it), if the agent is to scan as well:

<!-- login, sets TOKEN -->
```sh
task access:enroll -- --name scout --kind standalone --level operate --profiles finder
export AETHERRF=http://127.0.0.1:8437
export TOKEN=...             # the secret it printed
```

**1. Ask with words of the task**, or with a frequency and its unit. The best match comes first:

<!-- sample, prints "read-aircraft" -->
```sh
tool() {  # tool NAME ARGUMENTS
  curl -s $AETHERRF/mcp -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
    -H "Accept: application/json, text/event-stream" \
    -d "{\"jsonrpc\":\"2.0\",\"id\":1,\"method\":\"tools/call\",\"params\":{\"name\":\"$1\",\"arguments\":$2}}" | jq .result.structuredContent
}
tool aetherrf_read_library '{"query":"which planes are flying here?"}' | jq '.methods[0]'
```

**2. Read that one method.** It is short enough for a model with 16,000 tokens:

<!-- sample, prints "complete_when" -->
```sh
METHOD=$(tool aetherrf_read_library '{"method_id":"read-aircraft"}' | jq .method)
echo "$METHOD" | jq '{steps: [.steps[] | {do, tool, arguments, fill_in, usable}], complete_when, tried}'
```

**3. Follow the steps**, and stop as soon as the question is answered. This one scans, with the arguments as they are:

<!-- sample, prints "SIM10" -->
```sh
JOB=$(tool aetherrf_submit_scan "$(echo "$METHOD" | jq -c '.steps[1].arguments')" | jq -r .job.job_id)
until tool aetherrf_read_jobs "{\"job_id\":\"$JOB\",\"wait_seconds\":20}" |
  jq -e '.jobs[0].state | IN("queued", "running", "stopping") | not' > /dev/null; do :; done
OBS=$(tool aetherrf_read_jobs "{\"job_id\":\"$JOB\"}" | jq -r '.jobs[0].observation_id')
tool aetherrf_read_observations "{\"observation_id\":\"$OBS\"}" | jq '.observations[0] | {decoded, aircraft: .aircraft[:2]}'
```

**4. Find what you see under `results`**, and check `complete_when` before you answer.

Rules:

- `usable: false` means that your login may not do this step. Propose it to a person, with the recipe and the reason.
- Each reading of a method has a new `idempotency_key` for each scan. No reply to a scan? Repeat the call with the same
  key. For another scan, read the method again or choose a key of your own.
- If `tried.with_radio` is `no`, say that the settings are only a starting point.
- An empty list means that no method fits. Do not force one. `aetherrf_find_signals` may know the kind of signal.

## Over the API

`GET /v1/library`, with `q` for a search, and `GET /v1/library/{id}`. Both need `observe`.

<!-- sample, prints "explain-a-drop" -->
```sh
AUTH="Authorization: Bearer $TOKEN"
curl -s -H "$AUTH" -G "$AETHERRF/v1/library" --data-urlencode "q=why did it become weaker" | jq '.methods[0]'
curl -s -H "$AUTH" "$AETHERRF/v1/library/read-ships" | jq '{recipes, results, tried}'
```

Steps name the tools of agents. The [MCP contract](specs/MCP.md#tools) has the operation behind each one. A scan also needs
your own `Idempotency-Key`.

## Add a method of your own

You know things that nobody else does: which channel the harbor uses, or when the neighbor's sensor sends. Put them under
`scan_library` in `config/station.yaml`, then run `task up`. The form is that of the
[built-in files](../internal/library/methods/1-messages.yaml):

```yaml
scan_library:
  - id: our-weather-station
    title: Read our weather station
    use_when: Someone asks for the temperature or the wind in our garden.
    words: garden temperature wind outside
    needs: Nothing. It is 10 meters from the antenna.
    time: 2 minutes, because it sends every 50 seconds.
    recipes: [find-devices-433]
    steps:
      - do: Take the newest reading, if it is at most 30 minutes old.
        tool: aetherrf_read_observations
        arguments: { holds: devices, limit: 3 }
      - do: Otherwise read once.
        tool: aetherrf_submit_scan
        arguments: { profile_id: find-devices-433 }
      - do: Read the record. Ours is the sensor on channel A.
        tool: aetherrf_read_observations
        fill_in: { observation_id: observation_id of the finished job }
    complete_when: Temperature and wind are both there.
    results:
      - see: No sensor on channel A
        means: Its battery may be empty.
        then: Say so, and give the time of the last reading that has it.
    cannot_tell: The rain. It has no sensor for that.
```

- `task config:check` names every mistake: a tool, argument or recipe that does not exist, a value that a step needs and
  nobody fills in, or a method that is too long. The station does not start with one.
- With the `id` of a built-in method yours **replaces** it, for example to say which gains work with your antenna.
- `signals` lists IDs from [the finder](SIGNALS.md), so that a frequency leads to your method too. `see_also`,
  `processing` and `tried` are optional. Without `tried` it says that you noted nothing.
- Every agent with `observe` can read it, and follows it. So write nothing private in it.
- A method allows nothing. Each step still needs the [permission](specs/AUTH_MATRIX.md) of whoever does it.

All settings: [Configuration](CONFIGURATION.md#scan-library). Why it was built this way: [the plan](plans/WP5-LIBRARY.md).
