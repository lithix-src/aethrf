# Keep an answer with its record, and approve what it recommends

## Added

- **Keep with this record** below an answer of the local agent stores it next to the record, under **What agents made of it**, marked
  “Not evidence”. Everyone who may read the record can read it there. See [Keep what someone made of a record](../docs/INTERPRETATIONS.md).
- **Approve this scan** starts a scan that a kept text recommends, exactly as recommended. Nothing starts before that.
- Agents and other logins with `submit` can keep a text of their own, over the API and with the tool `aetherrf_add_interpretation`.
  `aetherrf_read_interpretations` reads them.
- `interpretation_id` in a request for a scan, and `follow_up_depth` of a job.
- `policy.follow_up_depth`, 3 if you do not set it: how many scans in a row can lead to one another. Only owners may go on after that.

## Changed

- A job that names a `parent_job_id` can now be `declined` with `follow_up_too_deep`.

## Upgrading

- The journal is upgraded at the first start. An older version cannot open it afterwards, so make a [backup](../docs/DEPLOYMENT.md#data) first
  if you may want to go back.

## Handoff

Checked on 2026-12-30 in a cloud container, without a radio, after main with two television channels and distant receivers was
merged in: lint, all packages and scenarios with the race detector, the document samples, the example configuration and all 178 page
tests. All passed, but `TestTogether_TheRadioMovesForASecondChannel` only when it ran by itself. Beside the other suites its
computer was too slow for two channels with the race detector. This change does not touch that package.

One earlier test changed: `TestO_TheOfficialClientWorks` counts the tools of a login, now 26 instead of 24, because there are two more.

### Not verified

- What a real model recommends, and a follow-up with a radio.
- An agent that keeps texts by itself, other than the scripted one.
