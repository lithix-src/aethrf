# Talk with the station

## Added

- **Talk with the station**: hold **Talk** next to the question, or the key F8, say what you want, and hear a short answer while the page
  shows the whole one. On a phone and on a computer, without the internet. It is off until you turn it on. See
  [Talk with the station](../docs/VOICE.md).
- Settings, **Voice**: the microphone, the speaker, the voice and the key, for each device, and a test of them.
- What plays on the page is silent while you talk, and in the background or silent while the station speaks.
- `GET /v1/voice`, `POST /v1/voice/transcriptions`, `spoken` in a question, `say` in its answer, and the sound of each sentence, for
  [programs with a microphone](../docs/VOICE.md#over-the-api).
- A spoken “play 90.3” or “stop” is answered by the station itself, at once, without the model.

## Upgrading

- Nothing changes until you turn speech on. It then needs about 1.3 GB on the disk and up to 1.5 GB of memory.

## Handoff

The lint, all Go tests, those with the race detector and the browser tests passed on Linux x86-64. The image of the speech program was built and ran without a
network. In Chromium, a question that a made-up voice spoke was understood, and its answer was spoken, with the real speech programs and a
scripted model. No radio was connected. No earlier test changed, except that the test of every screen's width also opens Settings, Voice.

### Not verified

- A person's voice, an accent, noise, or a radio as the microphone.
- A real phone, and whether it gives the microphone to a page with the station's own certificate.
- Bluetooth headsets, sound cards, and switching between them while the page is open.
- Safari and Firefox.
- The container for speech with Rancher Desktop on Windows.
- A real model that is told to be brief.

### Open

- Hands free, radios as microphones, and sending over a radio of the owner's own are planned in [WP20](../docs/plans/WP20.md).
