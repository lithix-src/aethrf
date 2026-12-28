# WP5 plan, part 6: services keep up with the outputs

Back to the [README](../../README.md). Builds on the [visuals](WP13.md) and on [asking from a service](WP5-SERVICE.md). The
user's document is [Outputs for services](../OUTPUTS.md). Proven by
[scenario BA](../specs/SCENARIOS_MORE.md#ba-a-service-keeps-up-with-the-outputs). Asked for by the owner on 2026-12-28:
documentation and agents' access stay up to date, so that services such as Mycelis keep up with the ways in which the
station shows its results.

## Outcome

A service finds out by itself which forms of output a station has, how to get and show each, whether the station can make new
ones now, and what is new since it last looked. Nobody has to send it a new text. Someone who adds an output cannot forget to
tell services about it, because the tests fail.

## What was there, and what was missing

| There | Missing |
| --- | --- |
| `GET /v1/visuals` picks the visuals that fit one signal | A list of all, with texts, lists and events, and where the data of each is |
| `version` of the station, and `tools/list` | What is new for someone who shows results |
| Samples in several documents | One guide with each output |
| A test that documents name every operation and tool | A test that services hear of a new output |

## Decisions

| Question | Decision | Why |
| --- | --- | --- |
| Where is the list? | `internal/outputs`, one entry for each output. The API, the tool, the guide's table and the tests come from it | One place to change |
| What is an output? | A form in which a person can take in what the station has. Settings, jobs and tables of knowledge are not | A service needs renderers for the first only |
| How does a service see that something is new? | `revision`, a number that also stands in the station's status, and `changes` after a number | A version of the program changes for many reasons, and a comparison of texts needs a program of its own |
| Can someone forget to raise it? | A test compares the list with a stored copy, and fails if it differs and the number does not | The number is worth nothing if it is not reliable |
| What about a radio that is unplugged? | `available` with a reason, from the classes of all radios. It does not change `revision` | What the program can do and what this station can do now are two facts |
| How does a service show an output that it has no renderer for? | It links to the entry's `page`. The station draws it | New outputs are useful from the first day |
| Names and forms as closed lists in the contract? | No, open text | A closed list breaks clients that check answers as soon as there is something new |
| Does the station call the service? | No | It connects to nothing that the owner did not set up. Reading a number is cheap |
| Is the text for agents that build a client part of the repository? | Yes, [the brief](../workflows/SERVICE_BRIEF.md), and a test checks every path and tool in it | A copy elsewhere goes out of date |

## The tests that keep it complete

`tests/docs/outputs_test.go` fails if

- an operation that needs `observe`, a tool that needs it, a value of `holds`, a line of the live stream or a visual belongs to no
  output, and is not on the short list of those that are none, each with its reason;
- an output names an operation, a media type or a tool that the contract does not have;
- the guide has no section with a working sample for an output, or the section leaves out one of its paths.

## Not in this part

- Television, texts of FM stations and more sound. Whoever builds them adds their entries.
- Anything in Mycelis itself.

## Part 2: from the list to something new

Asked for by the owner on 2026-12-28: thorough documents and API updates, so that Mycelis can work with the station later. Proven by
[scenario BE](../specs/SCENARIOS_MORE.md#be-a-service-starts-what-it-shows). User's document: [Start from a
service](../START_FROM_A_SERVICE.md).

What came since the list was built was followed from the side of a service: live look, actions of the local agent, station text, television,
pictures from space, a second kind of radio, limits and the log.

| Step | Found | Change |
| --- | --- | --- |
| Find it | Works: all are in the list, the status or a tool | |
| Start it | The list said which class makes an output, and not with which recipe, on which frequencies, or whether this login may | `start` in `GET /v1/outputs` and `aetherrf_list_outputs` |
| Start it as a broker | The samples used a login that scans by itself, which a broker never does | A document that goes through a grant |
| Ask for it in words | The local agent told a broker that its login may not scan or go live, also when a grant from it may | It counts what a broker may pass on |
| Get and show it | Works, with a sample for each | |
| Find out why not | The log and the limits were in no guide for services | Both are in the guide and in the brief |
| Keep the brief true | It had an old list of outputs, by hand | A test compares it with `internal/outputs` |

| Question | Decision | Why |
| --- | --- | --- |
| Recipes at each output, or once? | Once, by class | The same class makes up to five outputs |
| Does a broker get actions? | Yes, if it has `submit` and `live` | It may give both to any agent. The station still starts nothing |
| May a broker now go live itself? | No | A broker never uses the receiver. It could always follow, record in and end the sessions of its grants |
| Live sessions as a tool? | No, as before | A tool call has no open stream. The program that runs the agent holds it |
