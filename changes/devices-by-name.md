# Devices by name

## Added

- **Your agent knows your devices by name.** Ask “Is Nimbus connected?” or “What does my phone see around it?”, and it answers from what that
  phone or computer reported last, with the time. “Our network” and “our mesh” mean the station with everything that belongs to it. See [Ask about a device](../docs/MESH.md#ask-about-a-device).
- `GET /v1/mesh` and `aetherrf_read_mesh` have `newest` for each source: what it found last of each kind, also in words and without a place.
  `source_id` asks for one source alone.

## Changed

- “Play 98.5 on” another device opens nothing on the page where you ask. The agent says that this does not work yet.

## Fixed

- Names of the agent's own tools, such as `[do_on_page]`, no longer appear in answers.

## Handoff

- No migration, no new setting and no new permission. `internal/discuss/devices.go` finds the device that a question means and reads it before the
  model answers. “Ask it to look again” is sent to a phone that offers that,
  as in `changes/ask-a-phone.md`, by the station itself, because small models do not take that step reliably.
- Scenario CG is in `tests/scenario/cg_devices_test.go`. No earlier test was changed.
- The model that a chosen connection leads to gets the names of the devices with each question, and no place.
- qwen3.5:9b was asked five times on a computer without a graphics card, in a simulation with a made-up phone and receiver: what a name means, to play
  a station on the phone, to look again, how “our network” is, and what the phone picks up around 433 MHz. All answers were right, after 5 to 10 minutes each.

### Not verified

- With a real phone, a radio, or the model on a computer with a graphics card.
- Names that speech recognition hears differently from how they are written.
