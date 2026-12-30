# Choose how much the station may do

A large computer can let the model read more, look more often and write longer answers. A small one works better if it
asks for less. So the numbers that decide this are **limits** that you can change. Whoever changes nothing keeps the
usual values. Built, and tested with a scripted model and radio. **Not tried yet** on a small computer, or with a model that
really gets a large context. Back to the [README](../README.md).

## On the page

1. Sign in as the owner, and open **Settings**, **Limits**.
2. Choose a size. **The station suggests** says which one seems to fit, and why. It never changes one by itself.
3. Change single limits if you like. Each has a sentence that says what it does, its usual value and what is allowed.
   **Back to** gives one back to the size.
4. Press **Save**. It counts for the next answer and the next scan. What already runs keeps the limits it began with.

| Size | For |
| --- | --- |
| Small | A computer without a graphics card that can run models. The model does less and gets **more** time |
| Normal | The usual values, for a model of about 9 billion parameters on a graphics card with 12 GB |
| Large | A graphics card with 16 GB or more |

After you chose a larger context, test the model under Settings, Models. If a part of it is no longer on the graphics
card, answers become slow, and Normal is the better choice. [Tokens and context](MODELS.md#tokens-and-context) explains both words.

Everyone who can sign in sees the limits. Only an owner can change them, because they protect the owner's computer and
radio from the logins that they bind. A login that may manage the station cannot raise its own.

## All limits

Seconds in the configuration file can also be written as `10m` or `2h`.

### Of the local agent

| Name | What it limits | Small | Normal | Large | Allowed |
| --- | --- | --- | --- | --- | --- |
| `scans_per_question` | Scans that the model starts by itself for one question, if you [let it scan](DISCUSS.md#let-it-scan) | 2 | 3 | 5 | 1 to 10 |
| `looks_per_question` | Looks and listens of the station itself for a question about [now](DISCUSS.md#what-is-on-the-air-now) | 4 | 4 | 4 | 1 to 4 |
| `scan_wait_seconds` | How long an answer waits for a scan, with its time in the queue | 600 | 600 | 600 | 60 to 3,600 |
| `lookups_per_answer` | How often the model looks something up for one answer | 6 | 10 | 20 | 2 to 40 |
| `tokens_per_reply` | How much the model writes at once, with what it thinks | 2,000 | 3,000 | 6,000 | 500 to 16,000 |
| `context_tokens` | How much text the model keeps in mind at once. The station asks Ollama for this much. Other servers have a setting of their own | 12,288 | 16,384 | 32,768 | 12,288 to 131,072 |
| `questions_per_discussion` | Questions before a new discussion has to begin | 10 | 20 | 40 | 1 to 100 |
| `reply_seconds` | The wait for one reply of the model. The `timeout` of a [connection in the file](CONFIGURATION.md#models-of-your-own) comes before it | 600 | 120 | 120 | 10 to 1,800 |
| `answer_seconds` | A whole answer, with its lookups and scans | 3,600 | 1,800 | 1,800 | 60 to 7,200 |

How much of a record the model gets follows from `context_tokens`, so there is no limit of its own for it.

### Of the station

| Name | What it limits | Small | Normal | Large | Allowed |
| --- | --- | --- | --- | --- | --- |
| `live_session_seconds` | How long a [live view](UI.md#go-live) may hold a radio | 3,600 | 3,600 | 3,600 | 60 to 86,400 |
| `live_unattended_seconds` | How long it goes on after its last page is gone | 20 | 20 | 20 | 5 to 3,600 |
| `recording_seconds` | Sound that one live session records. Ten minutes take about 40 MB, and stay in memory until it ends | 300 | 600 | 1,800 | 10 to 1,800 |
| `video_recording_seconds` | [Television](TELEVISION.md) that one live session records. Five minutes take up to 200 MB, and stay in memory until it ends | 120 | 300 | 600 | 10 to 600 |
| `decoders_at_once` | Broadcasts and readings at the same time. Each of [several broadcasts on one radio](SEVERAL_BROADCASTS.md) counts. The others wait their turn. Scans do not count | 1 | 8 | 8 | 1 to 8 |
| `jobs_waiting_each` | Scans of one login that wait in the queue | 16 | 16 | 16 | 1 to 64 |
| `jobs_waiting` | Scans that wait in the queue altogether | 64 | 64 | 64 | 1 to 256 |

Three pairs have to fit together: `tokens_per_reply` is at most a third of `context_tokens`, `answer_seconds` is at least
`reply_seconds`, and `jobs_waiting` at least `jobs_waiting_each`. Anything else is refused, and nothing changes.

## In the configuration file

```yaml
limits:
  size: large
  scans_per_question: 8     # differs from the size
  live_session_seconds: 2h
```

For a station that nobody sets up by hand, `AETHERRF_LIMITS_SIZE=small` in `.env` is enough. What an owner saves on the
page counts until the limits in the file or the variable change: the latest change wins.
`live.max_session` and `live.unattended` are older names of two of these limits and still work. Use one name for each.

## When an answer meets a limit

The answer says so below its text: which limit, what was left out because of it, and where to change it. A program finds
the same in `limits_reached`, and it is absent if nothing was cut short. So a short answer is not mistaken for a bad model.

## From a program

Which limits are in force? Every login with `observe` may ask. Agents have the tool `aetherrf_read_limits` for it:

<!-- sample, prints "scans_per_question" -->
```sh
AUTH="Authorization: Bearer $TOKEN"
curl -s -H "$AUTH" $AETHERRF/v1/limits | jq '{size, limits: [.limits[] | {name, value, default, unit, about}]}'
```

An owner's login changes them. The request replaces everything that was chosen before, so send all limits that differ from
the size. This chooses Large with fewer scans:

<!-- sample, prints "in force: 4" -->
```sh
OWNER="Authorization: Bearer $OWNER_SECRET"
curl -s -X PUT -H "$OWNER" $AETHERRF/v1/admin/limits -d '{"size":"large","own":{"scans_per_question":4}}' |
  jq -r '.limits[] | select(.name == "scans_per_question") | "in force: \(.value)"'
```

A value that is not allowed is refused with `400 invalid_parameter`, whose `detail` says what is allowed. Nothing changes:

<!-- sample, prints "Refused" -->
```sh
curl -s --fail -X PUT -H "$OWNER" $AETHERRF/v1/admin/limits -d '{"size":"large","own":{"scans_per_question":99}}' > /dev/null ||
  echo "Refused, and nothing changed"     # scans_per_question is 99 and must be 1 to 10
```

What does the station suggest, and from what? This is only for owners and logins with `audit`:

<!-- sample, prints "reasons" -->
```sh
curl -s -H "$OWNER" $AETHERRF/v1/limits | jq .suggestion
```

And back to the usual values:

<!-- sample, prints "normal" -->
```sh
curl -s -X PUT -H "$OWNER" $AETHERRF/v1/admin/limits -d '{"size":"normal"}' | jq -r .size
```

Each change is an event, `limits.changed`, that says who made it.

## What is not a limit here

- Receive only, which signals can be played, what a login may do, and the emergency stop. No size changes them.
- The ranges and gains of [recipes](CONFIGURATION.md#profiles), and how long records are [kept](CONFIGURATION.md#retention). They
  have settings of their own.

Why it is built this way: [the plan](plans/WP17.md).
