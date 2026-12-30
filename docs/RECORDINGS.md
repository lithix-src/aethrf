# Recordings: find, play and delete

What you record of FM stations, weather radio and television stays on your station. This page says where it is, and
how it goes. Back to the [README](../README.md).

Everything here is built. It was tested with made-up broadcasts, and not yet with a radio.

## Record and find it

1. While you [listen](UI.md) or [watch](TELEVISION.md) live, press **Record**, and later **Stop recording**.
2. Press **Stop, save and open it**. That ends the live session and opens its record, with the player.

If you go on instead, the recording is saved when the session ends: when you press **Stop**, change the station, or close the page.
Until then it has no record. You can record several parts in one session. They are all in the same record.

Later, open **Records** and choose **Sound you can play** or **Television you can watch** under Contents. The player there has
**Save**, which gives you a file.

## Delete one

Open its record and press **Delete** beside **Save**. Only an owner sees it, and it asks once.

- The sound or the video is gone for good. Copies that you saved, and [backups](DEPLOYMENT.md), are not touched.
- The record stays, with the signal strength and the text that came with it. It says that an owner deleted the recording.
- Without that, a recording goes when it is too old or when all of them take too much space:
  [how long data is kept](CONFIGURATION.md#retention). The record then says that instead.
- Pictures of the space station, and whole records, cannot be deleted one by one. They go with age.

## Over the API

Reading needs `observe`. Deleting needs an owner's login:

| What | Request |
| --- | --- |
| All recordings, newest first | `GET /v1/observations?holds=audio`, or `holds=video` |
| The file | `GET /v1/recordings/{recording_id}/audio`, or `GET /v1/videos/{video_id}/file` |
| Delete it | `DELETE /v1/admin/recordings/{recording_id}`, or `DELETE /v1/admin/videos/{video_id}` |

The samples need two logins, one that records and one of an owner:

<!-- login, sets TOKEN -->
```sh
task access:enroll -- --name records-stations --kind standalone --scopes observe,submit --profiles listen
export AETHERRF=http://127.0.0.1:8437
export TOKEN=...             # the secret it printed
```

<!-- login, sets OWNER_SECRET -->
```sh
task access:enroll -- --name my-laptop --kind owner
export OWNER_SECRET=...
```

Record ten seconds of a station:

<!-- sample, prints "available" -->
```sh
AUTH="Authorization: Bearer $TOKEN"
JOB=$(curl -s -H "$AUTH" -H "Idempotency-Key: keep-$(date +%s)" -H "Content-Type: application/json" $AETHERRF/v1/jobs \
  -d '{"profile_id":"listen","start_within_seconds":60,"tune":{"frequency_hz":98100000,"seconds":10}}' | jq -r .id)
until curl -s -H "$AUTH" $AETHERRF/v1/jobs/$JOB | grep -q '"observation_id"'; do sleep 1; done
curl -s -H "$AUTH" "$AETHERRF/v1/observations?holds=audio&limit=1" | jq '.observations[0].recordings[] | {id, seconds, state}'
```

Delete the newest one, and read its record again:

<!-- sample, prints "audio_deleted" -->
```sh
OWNER="Authorization: Bearer $OWNER_SECRET"
NEWEST=$(curl -s -H "$AUTH" "$AETHERRF/v1/observations?holds=audio&limit=1" | jq '.observations[0] | {id, rec: .recordings[0].id}')
curl -s -X DELETE -H "$OWNER" $AETHERRF/v1/admin/recordings/$(echo "$NEWEST" | jq -r .rec)
curl -s -H "$AUTH" $AETHERRF/v1/observations/$(echo "$NEWEST" | jq -r .id) | jq '{state: .recordings[0].state, playback: .playback.reason}'
```

The answer is `204`, also when it was gone already. Afterwards:

| Where | What it says |
| --- | --- |
| `recordings[].state`, `videos[].state` | `deleted`. `expired` means that it was too old, or that space was short |
| `playback.reason` | `audio_deleted` or `video_deleted`, once nothing playable is left |
| The file | `410` with the same code |
| `GET /v1/events` | `recording.deleted`, with `kind`, the ID and who did it |

A service that keeps a copy should delete it when it reads that event. Agents have [no tool for this](specs/MCP.md#not-tools-on-purpose).
