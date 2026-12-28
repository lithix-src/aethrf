# The snapshot: a record, judged

What is on the air here, what is strongest, and what deserves another look? The snapshot answers that in one short
object. The station measures, judges and ranks, and a person, a program or a small model only has to explain it. Reading
it never uses the receiver. Back to the [README](../README.md).

| You want | Go to |
| --- | --- |
| Read one as an agent | [As an agent](#as-an-agent) |
| Read one from a program | [Over the API](#over-the-api) |
| Know what to check in FM radio, radar or any other kind | [Kinds of signals](KINDS.md) |
| Know how it is measured and ranked | [How it judges](#how-it-judges) |

Built, and tested with made-up signals in noise like that of a receiver. **Not tried with a radio yet.** It is made
from stored records. The [local agent](DISCUSS.md#what-is-on-the-air-now) also makes one from a live view that is open, where it sees
what comes and goes.

## What it says, in this order

| Field | Says |
| --- | --- |
| `summary` | How many signals stood out, in which range, and the strongest one |
| `empty_means` | What it means here if something is missing. It never holds for other frequencies |
| `warnings` | For example that strong signals fill the range, so weaker ones can go unseen |
| `looked` | Range, time, and how many looks were compared. A scan is one look, whatever its number of sweeps |
| `found`, `by_receiver` | Signals in all, and lines that the receiver made itself. Those are left out everywhere else |
| `messages` | For aircraft, ships and sensors: how many were read, and whether that is a good reading |
| `kinds` | How many of each kind, so that nothing is hidden |
| `signals` | The 8 strongest above the noise, each measured and compared with its kind |
| `look_closer` | At most 5 places that are worth more time, with a recipe that is ready to use |
| `check` | What to look at in the kinds that were found, and what each is confused with |
| `cannot_tell` | What does not follow from any of it |

And for each signal:

| Field | Says |
| --- | --- |
| `width_hz`, `width_is` | How wide. `at_most`: narrower than the bins can show. `cut`: it touches a neighbor, or the end of the range |
| `shape` | `thin` (up to 3 bins), `hill`, or `block` (flat, and at least 1 MHz wide) |
| `pattern`, `seen_in`, `longest_seconds`, `repeats_every_seconds` | From look to look. In one scan `pattern` is `unknown`, because nobody can tell |
| `earlier` | In how many earlier scans, made alike, it was there |
| `fits` | Whether width, shape, pattern and place are those of its [kind](KINDS.md): `yes`, `partly`, `no` or `unknown` |
| `reading`, `because` | `good`, `weak` or `doubtful`, and what speaks against it |

`type` still comes from the frequency alone. `fits: yes` makes it more likely, and proves nothing.

## As an agent

The tool is `aetherrf_read_snapshot`. It needs `observe`:

<!-- login, sets TOKEN -->
```sh
task access:enroll -- --name scout --kind standalone --level operate --profiles finder
export AETHERRF=http://127.0.0.1:8437
export TOKEN=...             # the secret it printed
```

**1. Scan**, or take a record that is new enough. `reception-check` looks at everything once:

<!-- sample, prints "stood out" -->
```sh
tool() {  # tool NAME ARGUMENTS
  curl -s $AETHERRF/mcp -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
    -H "Accept: application/json, text/event-stream" \
    -d "{\"jsonrpc\":\"2.0\",\"id\":1,\"method\":\"tools/call\",\"params\":{\"name\":\"$1\",\"arguments\":$2}}" | jq .result.structuredContent
}
JOB=$(tool aetherrf_submit_scan '{"profile_id":"find-fm-radio","idempotency_key":"snapshot-1","start_within_seconds":300}' | jq -r .job.job_id)
until tool aetherrf_read_jobs "{\"job_id\":\"$JOB\",\"wait_seconds\":20}" |
  jq -e '.jobs[0].state | IN("queued", "running", "stopping") | not' > /dev/null; do :; done
OBS=$(tool aetherrf_read_jobs "{\"job_id\":\"$JOB\"}" | jq -r '.jobs[0].observation_id')
tool aetherrf_read_snapshot "{\"observation_id\":\"$OBS\"}" | jq '.snapshot | {summary, empty_means, signals: .signals[:2], look_closer}'
```

**2. Not sure what matters in a kind?** Read it in full:

<!-- sample, prints "confused_with" -->
```sh
tool aetherrf_read_library '{"kind_id":"fm-radio"}' | jq '.kind | {look_for, good, weak, false, confused_with, next}'
```

**3. Go on with `look_closer`**, one place after the other, as [the general scan](FINDER.md#look-closer-anywhere) does.

Rules:

- Begin with `summary`, and keep its range when nothing was found. Never turn “nothing stood out from 118 to 137 MHz” into “no signals”.
- Pass on `because` when a reading is `weak` or `doubtful`. Do not name a `doubtful` signal as if it were sure.
- Do not compare levels or widths yourself. They were compared already.

## Over the API

`GET /v1/observations/{id}/snapshot`, `GET /v1/kinds` with `q` for words or a frequency, and `GET /v1/kinds/{id}`.

<!-- sample, prints "weather-radio" -->
```sh
AUTH="Authorization: Bearer $TOKEN"
curl -s -H "$AUTH" "$AETHERRF/v1/observations/$OBS/snapshot" | jq '{summary, kinds}'
curl -s -H "$AUTH" -G "$AETHERRF/v1/kinds" --data-urlencode "q=162.55 MHz" | jq .kinds
curl -s -H "$AUTH" "$AETHERRF/v1/kinds/weather-radio" | jq '{expect, limits}'
```

After the spectrum of a record expired, the answer is `410 spectrum_expired`. For a record of messages, the messages are
still judged.

## How it judges

All of these numbers are our judgement, unless a source is named. They are constants in `internal/snapshot`.

| Question | Rule |
| --- | --- |
| Where does a signal end? | Where it falls to a third of its height above the noise, in dB, or to 2 dB under the limit from which a signal counts, if that is higher. One missing bin does not end it. Half way to the next signal, it does |
| Is it `steady`? | In 9 of 10 looks. It takes at least 10 looks over 3 seconds |
| Was it there in a look? | At half its usual height, and at least 5 dB above the noise. The ITU asks for [3 to 5 dB](https://itu.int/dms_pub/itu-r/opb/rep/R-REP-SM.2256-1-2016-PDF-E.pdf) |
| Does it repeat? | It came at least 4 times, and the times between differ by about 15 percent at most |
| Is it `weak`? | Under 15 dB above the noise |
| Does it fit? | `yes`: everything that could be checked fits. `partly`: one thing does not. `no`: two do not, or the width is off by more than 3 times |
| Is it `doubtful`? | It does not fit; or it is thin and at a multiple of 10 MHz; or beside a signal 25 dB stronger; or at 2 or 3 times the frequency of one 30 dB stronger |
| Is a reading of aircraft good? | From 2 messages for each aircraft and second. One sends [up to 6.2](https://arxiv.org/pdf/1809.09026) |

**What is strongest** goes by the level above the noise, because a receiver is not equally sensitive everywhere.

**What to look at closer** goes by how much a look can teach, and not by strength:

1. Signals without a name, the strongest first. After three of them the others have to wait.
2. Kinds whose messages the station can read. One reading says more than any spectrum.
3. Signals that do not look like their kind.
4. Doubtful ones without a name.

What is as it should be, such as an FM station that looks like one, is counted and needs no second look.

## What would need new processing

- **On and off within one scan.** A scan keeps only the mean of its sweeps. Only a live look shows it today.
- **Short bursts.** A sweep looks at each frequency for well under a millisecond, and then not again until the next sweep. Most
  bursts of sensors, ships, aircraft and radar fall in between.
- **Modulation**: telling voice from data, AM from FM, or one digital system from another. It takes the signal itself, and the
  station keeps only levels.
- **Small drifts**, such as the 3 kHz of a passing satellite. The narrowest bin is 10 kHz.

Each [kind](KINDS.md) names what is missing for it.
