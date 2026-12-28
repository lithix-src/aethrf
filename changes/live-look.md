# The local agent looks at what is on the air

## Added

- **Ask what is on the air, and the station looks first.** It uses the live view if one is open. Otherwise it makes the scan
  that fits the question, and after a scan of everything up to two closer looks. The [visual that fits](../docs/VISUALS.md) appears above the chat, and the model explains what was found and what
  is worth doing next. Each answer says whether it comes from the live view, a new scan or older records. See
  [What is on the air now](../docs/DISCUSS.md#what-is-on-the-air-now).
- A switch under Settings, **Models**: **Look at what is on the air**.
- `look` in a question over the API, `looked` in its answer, and `agent_looks_live` in the settings of the page. A question about
  a record with `look` also starts with its [snapshot](../docs/SNAPSHOT.md).

## Changed

- **Let it start scans itself** starts ticked. A browser in which you chose otherwise keeps your choice, and the switch turns the default off
  for everyone else.

## Upgrading

Nothing to do. Programs that ask over the API scan no more than before: `look` and `operate` are off unless they send them.

## Handoff

TODO
