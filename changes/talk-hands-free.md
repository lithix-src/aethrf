# Talk without a hand

## Added

- **Hands free**: say “Okay radio” or “Computer” and what you want, or just speak. Settings, **Voice** has it for each microphone, with how loud a voice
  has to be. The microphone opens on a press and stays open until the next one. See [Without a hand](../docs/VOICE.md#without-a-hand).
- What people say to each other near a microphone that waits for the wake word is in no answer and no log.
- If an agent arranges the first page and asks for it with `speak_summary`, the station reads its own summary of the view aloud.
- `wake` for `POST /v1/voice/transcriptions`, `wake_words` in `GET /v1/voice`, `say` in a view, and `GET /v1/dashboard/speech`.

## Fixed

- The speech program wrote nothing at all when a voice began after about half a second of hiss. It now gets the voice alone then. `task voice:on` builds
  the new program.

## Handoff

Lint, all Go tests, those with the race detector and the browser tests passed on Linux x86-64. In Chromium, with made-up voices and the real speech
programs, a sentence between people was ignored, “Okay radio” with a question behind it was answered, and so was a question after “Okay radio” alone.
The model was scripted, and no radio was connected. No earlier test changed.

### Not verified

- A person in a real room: how often it misses the wake word, and how often it reacts by mistake.
- Whether the browser keeps the radio that plays out of the microphone on a phone, a laptop or with loudspeakers.
- A phone with the page open for hours, and what that takes of its battery.
