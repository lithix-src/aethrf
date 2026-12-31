# Choose a voice

## Added

- **Choose how the station sounds**, under Settings, Voice, also on a phone: 28 natural voices instead of 11, American and British, female and male, with their speed and
  pitch. **Hear this voice** plays one before you decide. Each device keeps its own choice, and an owner can make one the usual voice for everyone. See
  [Talk with the station](../docs/VOICE.md#how-it-sounds).
- Programs have `GET /v1/voice/sample`, `speed` and `pitch` for everything that is spoken, `usual` and the `group` of each voice in `GET /v1/voice`, and `agent_voice` in
  `PUT /v1/admin/ui-settings`. The configuration file has `ui.agent_voice`.

## Changed

- The voices are those of Kokoro 1.0. The usual one is now “Heart”. The list of words without a stated license is needed only by the voice “Quick”.
- The station tries a name of its agent with voices of every group, instead of the first ones in the list.

## Upgrading

- `task update` is enough. If voice is on, the station downloads the new voices by itself, about 350 MB once, and voice is off until that is done. The page shows how far it
  is. The old ones are deleted then.
- A device that had chosen a voice may have to choose again: the voice “a mix of Bella and Sarah” is gone, and all others are still there.

## Handoff

All tests with the race detector and lint passed on Linux x86-64. 250 of 251 browser tests passed while the race run used the same computer. The other one
(`recall.spec.js`, its station refused the first connection) passed 3 times of 3 afterwards. No radio was connected.

The real speech program said “Hello, I am Maxwell. 90.3 megahertz is on the air.” with each of the 28 voices, and the model that hears wrote 90.3 for every one. With 5 of
them the slowest and quickest, deepest and highest settings were tried too. One figure of those 20 was misheard, with the voice “Puck” at its deepest and quickest. The
download was unpacked from the real archive over an older version, whose files were gone afterwards.

### Not verified

- How a person likes the voices. They were judged by whether the station understood them itself, which a person does better.
- The new voices on a real phone, on Rancher Desktop and on ARM64.
