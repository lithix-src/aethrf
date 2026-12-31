# Talk with the station

Ask the [local agent](DISCUSS.md) with your voice, and hear a short answer, on a phone or a computer. The page shows the whole answer
with its sources meanwhile. Everything happens on the station's computer, without the internet. The radio never sends. Back to the
[README](../README.md).

| What | State |
| --- | --- |
| Press to talk, spoken answers, choice of microphone, speaker and voice, quiet for what plays | **Built.** Tested in a browser with a made-up voice and the real speech programs. Speaking to it from a real phone **worked**, as the owner reported on 2026-12-31. **Not tried yet** with a Bluetooth headset |
| [Hands free](#without-a-hand): after a wake word, or as soon as someone speaks. The summary of a [view](DASHBOARD.md) read aloud | **Built.** Tested in the same way. How often it reacts by mistake in a real room is not known |
| A handheld or another radio as the microphone, through a sound card | [Planned](plans/WP20.md#target-and-state), part 3 |
| Sending the answer over a radio of your own, after a setup with your registration | Planned, part 4. Off until you set it up, and never with the HackRF |

## Turn it on

You need a [model](MODELS.md) that answers questions. Then, on any device where you are signed in as the owner, also on your phone:

1. Open **Settings**, **Voice**, and press **Turn voice on**.
2. The first time, the station downloads the voices: about 530 MB, once. The page shows how far it is. You can leave the page meanwhile.
3. After up to a minute of loading, press **Talk** under **Try it**, and say something. The station writes down what it understood.

| While voice is | It needs |
| --- | --- |
| Off | About 45 MB more in the image, and 3 MB of memory |
| On | About 570 MB on the disk, up to 1.5 GB of memory, and 2 processors while someone speaks or is spoken to. 1.1 GB have to be free during the download |

- **If the download breaks off**, it goes on where it was, also after a restart. If it does not work at all, the page says why and offers **Try again**.
- **Turn voice off** is in the same place, and gives the memory back at once. The voices stay on the disk until you press **Delete the voices**.
- **It comes from GitHub**: the station needs `github.com` and `release-assets.githubusercontent.com` for this, and tells them nothing but which file it wants. Every
  file is checked before it is used, and a wrong one is thrown away. After that, nothing here needs the internet.
- **Only an owner** can do this. Everyone else sees whether it is on.

In a terminal, `task voice:on`, `task voice:off` and `task voice:status` do the same, and `task voice:logs` shows the log of the part that hears and
speaks, which never has what was said. That part is a second container from the same image. It starts with the station and sleeps until you turn voice on. It has
no network: the station puts the voices into a volume that it can only read, and they share one socket file. Without Docker, [the settings](CONFIGURATION.md#station)
`speech.socket` and `speech.directory` say where those are.

## Talk

On the first page and on every record, **Talk** is next to the question.

- **Hold it**, speak, and let go. Or **tap it**, speak, and tap **Done**. On a computer the key **F8** does the same.
- Wait for “Listening”. A Bluetooth headset can take a second.
- You hear a short answer, a few sentences. **Hear it** below an answer plays it again.
- **Talk again at any time.** The station then stops speaking at once, and an answer that is not done is stopped.
- One question may take 30 seconds.

| Say | What happens |
| --- | --- |
| “Play ninety point three” | The station says that it plays it, and it plays. The model is not asked, so this is quick |
| “What is on the air right now?” | It [looks first](DISCUSS.md#what-is-on-the-air-now), as for a typed question |
| “Stop” | What plays on this page stops |
| “Show me the planes live” | The map opens on the page |

What you said is a question like any other: it uses your login, the same limits, and the box **Let it start scans itself**. A voice can
change no schedule, login or setting, because a question cannot. If the station misunderstood you, the words are there to read.
**Let me check the words before they are asked** puts them into the box first.

**What plays meanwhile** on this page is silent while you talk. While the station speaks, live radio goes to the background, and television
and recordings are silent. Then all of it is as before. Receiving and recording do not notice.

## The name of your agent

The station's agent is called **Maxwell**, until you choose another name in Settings, **Voice**. The page calls it by that name, and so can you: “Maxwell,
play ninety point three”, also after “hey” or “okay”, typed or spoken. The name is the same for everybody who uses the station. An owner can change
it, and a login with `manage`.

**Save and try it** makes the station say a new name to itself with several voices, with and without noise, and says how often it understood it. That takes up to
20 seconds, and nobody hears it. It warns if a name is often missed, or if it is an everyday word such as “Mary” or “Play”. Real people speak
differently, so say it yourself too: with a wake word and **Listen** under **Try it**, the page counts how often it was understood.

- Choose a name of two or three syllables that nobody in the house has. It may have up to 3 words of English letters.
- How it is spelled does not matter much: “Mark coney” counts as “Marconi”.
- These were tried 72 times each, as `Maxwell, what is on the air?`, with made-up voices, a third of them with noise and a third as over a radio:

| Name | Understood | Set off by other talk that sounds close |
| --- | --- | --- |
| Maxwell | 69 | by none of 20 sentences |
| Atlas | 67 | by none |
| Galileo | 62 | by none |
| Marconi | 50 | by “Marco knew about it already” |

## Without a hand

Settings, **Voice**, **It starts** says how the chosen microphone works. Each microphone keeps its own way.

| It starts | Good for |
| --- | --- |
| When I press the button or the key | Everywhere. This is how it is at first |
| When I say a wake word: [the name of your agent](#the-name-of-your-agent), “Okay radio” or “Computer” | A desk, a kitchen, a boat. “Maxwell, what is on the air?” Or say the wake word alone, wait for the tone, and ask within 8 seconds |
| As soon as I speak | A headset, or a quiet room with nobody else. Every voice that is loud enough counts as a question |

Then **Talk** is called **Listen**. Press it once, and the microphone stays open until you press **Stop** or leave the page. The card
**Receiver** says so as long as it is. On a phone, the page has to stay open and the screen on.

- **With a wake word** it also hears you while the radio plays or the station speaks, so “Maxwell, stop” works. Only the word that you chose counts, not all three. Every sentence near the
  microphone goes to the station to look for the word. If it does not begin with it, it is forgotten at once: neither the page nor the log
  learns that anything was said.
- **Without one** it does not listen while this page plays or speaks, because it would take the radio for you.
- **Voices that count** says how much louder than the room a voice has to be. Choose **Only loud** if it reacts to others, and **Also quiet** if it
  misses you. What goes on for more than 30 seconds, such as a television, is left out.

**What an agent shows** can be heard too: if it arranges the first page and [asks for that](DASHBOARD.md), the station reads its own summary of
the view once, on pages that are open, in sight and were clicked before. A switch in the same place turns that off.

## On a phone

A browser gives the microphone only to a page that is encrypted, or that comes from the same computer. So how you open the station decides:

| You open the station | Can you talk? |
| --- | --- |
| [Over Tailscale](PHONE.md#tailscale), with an address that begins with `https://` and ends with `.ts.net` | **Yes. The best way for a phone**: its certificate is one that every browser knows |
| [Over home Wi-Fi or the VPN of your router](PHONE.md#home-wi-fi-or-a-vpn-of-your-router), with `https://` and port 8443 | **Probably.** The station made that certificate itself, so the browser warns once. After you went on, Chromium gave the microphone in our test. A real phone was not tried, and may ask for the microphone every time |
| On the station's own computer, `http://127.0.0.1:8437` | Yes |
| With `http://` and any other address | No. The page says so when you press **Talk** |

If the phone does not give the microphone over home Wi-Fi:

1. Look whether the address begins with `https://`. `task phone:link` prints the right one.
2. Allow the microphone for the page: in Chrome, tap the sign left of the address, then **Permissions**. On an iPhone, tap the button beside the
   address, then the settings for this website.
3. If it still refuses, turn on [Tailscale](PHONE.md#tailscale) and open that address. It also works at home, and both ways can be on together.

## Microphone, speaker and voice

Settings, **Voice**. Each browser remembers its own choice, so the phone and the computer can differ.

- **Microphone**: built in, wired, Bluetooth, or a sound card. If the chosen one is not connected, the usual one is used and the page says so.
- **Speaker for the voice**: another one than for the broadcasts, if you like. Some browsers, such as those on an iPhone, do not offer the choice.
- **Bluetooth**: most headsets sound worse while their microphone is open. Choose the microphone of the computer or phone, and use the
  headset only to listen, if that disturbs you.
- **Voice, speed and pitch**: under [How it sounds](#how-it-sounds).

It understands and speaks English only.

## How it sounds

Settings, **Voice**, **How it sounds**, also on a phone. There are 28 natural voices, American and British, female and male, and **Quick** for a slow computer.

1. Choose a **Voice**, a **Speed** and a **Pitch**, and press **Hear this voice**. The station says who it is with exactly these. Try as many as you like.
2. That is it for this device: it keeps its own choice, also after an update.
3. **Use it for everyone** makes it the usual voice of the station, for every device that has no choice of its own. Only an owner, or a login with `manage`, sees that.
4. **Back to the usual voice** forgets the choice of this device.

- The speed goes from 70 to 130 percent, and the pitch from 85 to 115. Beyond that, our own test misheard figures such as 90.3. A deep voice that should also be quick
  stays a little slower for the same reason.
- The British voices sound British, and pronounce most words as the American ones do, because all of them share one list of words.
- What a quick or a slow computer needs for a sentence is about the same for every voice but **Quick**.

## What happens to your voice

- The microphone opens only when you press, and the browser shows that it is open. It closes when you are done, or on the next press if it [listens all the time](#without-a-hand).
- The sound goes to the station over the same connection as the page. It becomes words there and is forgotten: it is in no file, record or log.
- The words are kept as a question, [as long as others](DISCUSS.md#who-may-ask-and-what-is-kept), apart from the evidence. The model that
  the owner chose gets them, and an internet search only if the owner turned that on.
- The [log](LOGS.md) says that someone spoke and for how long, never what.
- The station speaks only sentences of its answers, summaries of its views, and who it is. Nobody can have it speak a text of their own.

## When it does not work

| The page says | Do this |
| --- | --- |
| Nothing: there is no **Talk** | [Turn it on](#turn-it-on). Another login than an owner's needs the scope `discuss` |
| The download did not work | Read what the page says about it, and press **Try again**. A firewall or a full disk are the usual reasons |
| This station was started without its speech program | Run `task up` in its folder: an older start did not have it yet |
| Only over an encrypted connection | Use the [encrypted way in](PHONE.md), not `http://` with the address of the computer |
| The browser does not let this page use the microphone | Allow it in the browser's settings for this page |
| The microphone gave only silence | Unmute it, or choose another one under Settings, Voice |
| No words were understood | Come closer, and wait for “Listening” |
| Not ready | It starts for some seconds. If it stays, read `task voice:logs` |
| The answer comes late | Choose the voice **Quick**. The model takes most of the time: see [limits](LIMITS.md) |

## Over the API

A program with a microphone of its own can do the same. A login needs `observe` and `discuss`:

<!-- login, sets TOKEN -->
```sh
task access:enroll -- --name my-voice --kind standalone --scopes observe,discuss --profiles fm_baseline
export AETHERRF=http://127.0.0.1:8437
export TOKEN=...      # the secret it printed
```

Can this station hear and speak? `off` is normal, `downloading` and `starting` pass, and `unavailable` has a `detail`:

<!-- sample, prints "ready" -->
```sh
AUTH="Authorization: Bearer $TOKEN"
curl -s -H "$AUTH" $AETHERRF/v1/voice | jq '{state, longest_seconds, languages, voices: [.voices[].id]}'
```

The sound is a WAV file: 16 bits, one channel, 16,000 samples a second. `ffmpeg -i note.m4a -ar 16000 -ac 1 voice.wav` makes one from most
files. Here it is a second of silence, for which a real station answers with an empty `text`:

<!-- sample, prints "text" -->
```sh
python3 -c "import wave; w = wave.open('voice.wav', 'wb'); w.setparams((1, 2, 16000, 0, 'NONE', '')); w.writeframes(bytes(32000))"
curl -s -H "$AUTH" -H "Content-Type: audio/wav" --data-binary @voice.wav $AETHERRF/v1/voice/transcriptions | jq .
```

The words go nowhere by themselves. Ask them with `"spoken": true`, and [wait for the answer](DISCUSS.md#over-the-api). It then has `say`,
the sentences to be heard:

<!-- sample, prints "answered" -->
```sh
ID=$(curl -s -H "$AUTH" $AETHERRF/v1/discussions -d '{"question":"What stands out?","spoken":true}' | jq -r .id)
while ANSWER=$(curl -s -H "$AUTH" $AETHERRF/v1/discussions/$ID); [ "$(jq -r .state <<<"$ANSWER")" = answering ]; do sleep 1; done
jq '.turns[-1] | {state, say}' <<<"$ANSWER"
```

Each sentence is a WAV file of its own, so that the first one can play while the next is made. `voice` is one of `GET /v1/voice`:

<!-- sample, prints "RIFF" -->
```sh
curl -s -H "$AUTH" "$AETHERRF/v1/discussions/$ID/questions/1/speech?sentence=1" -o answer.wav
head -c 4 answer.wav
```

`speed` and `pitch`, in percent, may be added. Whatever is left out is as the station usually sounds, which `usual` in `GET /v1/voice` says. To hear a voice before
choosing it, let the station say who it is:

<!-- sample, prints "RIFF" -->
```sh
curl -s -H "$AUTH" "$AETHERRF/v1/voice/sample?speed=90&pitch=110" -o sample.wav
head -c 4 sample.wav
```

If it cannot, the answer is `409` with a `reason`:

| `reason` | Meaning |
| --- | --- |
| `voice_off` | Nobody turned speech on |
| `voice_unavailable` | Its voices are not complete, or its program does not answer or took too long |
| `voice_busy` | It works for someone else. Try again in some seconds |

`by_station` in an answer says that the station wrote it by itself, such as for “play 90.3”.

A program that listens all the time adds `?wake=name` to a transcription. It then gets only what follows the wake word. If the sound does not begin
with it, `woken` is false and `text` is empty, whatever was said. `wake_words` in `GET /v1/voice` lists them:

<!-- sample, prints "woken" -->
```sh
curl -s -H "$AUTH" $AETHERRF/v1/voice | jq -c .wake_words
curl -s -H "$AUTH" -H "Content-Type: audio/wav" --data-binary @voice.wav "$AETHERRF/v1/voice/transcriptions?wake=name" | jq -c .
```

An owner, or a login with `manage`, changes the name and has another one tried first:

<!-- login, sets OWNER_SECRET -->
```sh
task access:enroll -- --name me --kind owner   # prints the secret once
export OWNER_SECRET=<secret from the enroll step>
```

<!-- sample, prints "agent_name" -->
```sh
OWNER="Authorization: Bearer $OWNER_SECRET"
curl -s -H "$OWNER" -d '{"name":"Atlas"}' $AETHERRF/v1/admin/agent-name/check | jq -c .
curl -s -X PUT -H "$OWNER" -d '{"advanced_rf_controls":false,"agent_name":"Atlas"}' $AETHERRF/v1/admin/ui-settings | jq -c .
```

`agent_voice` in the same request chooses how the station sounds for everyone. If it is left out, that stays as it is:

<!-- sample, prints "agent_voice" -->
```sh
VOICE=$(curl -s -H "$OWNER" $AETHERRF/v1/voice | jq -r '.voices[-1].id')
curl -s -X PUT -H "$OWNER" -d "{\"advanced_rf_controls\":false,\"agent_voice\":{\"voice\":\"$VOICE\",\"speed\":90,\"pitch\":110}}" \
  $AETHERRF/v1/admin/ui-settings | jq -c .
```

The same login turns speech on and off. `download` says how far it is, and `state` becomes `ready`. If `can_switch` is absent, as in a station without the
speech program, the answer is `409` with the reason `voice_not_installed`:

<!-- sample, prints "state" -->
```sh
curl -s -X PUT -H "$OWNER" -d '{"on":true}' $AETHERRF/v1/admin/voice | jq '{state, can_switch, download}'
curl -s -H "$OWNER" $AETHERRF/v1/voice | jq '{state, download}'
```

`{"on":false,"delete_download":true}` turns it off and frees the disk.

A view whose `speak_summary` is true has `say` too, and `GET /v1/dashboard/speech?view=ID&sentence=1` is the sound of it, as long as that
view is shown.

## What it is made of

[`tools/aetherrf-speech`](../tools/aetherrf-speech/main.go) runs these with [sherpa-onnx](https://github.com/k2-fsa/sherpa-onnx). The programs
are built into the image. The station downloads the models and the list when you turn voice on, each with its checksum, and does not distribute them.

| Part | Does | License |
| --- | --- | --- |
| Moonshine Base, English | Hears | MIT |
| Kokoro 1.0, with its own list of words | Speaks, 28 voices in English | Apache 2.0 |
| Piper's voice “ljspeech” | Speaks quickly | Its recordings are in the public domain |
| sherpa-onnx 2.0 | Runs the models | Apache 2.0 |
| ONNX Runtime | Does its arithmetic | MIT |
| [A list](https://github.com/k2-fsa/sherpa-onnx/releases/download/tts-models/lexicon-en-us.txt) of English words and their sounds | Pronounces for “ljspeech” | It states none. [See below](#the-list-of-words) |

### The list of words

Words that a list does not have are taken apart or spelled. The list of “ljspeech”, the voice **Quick**, says that it was made from CMUDict, which has a BSD license, and from `en_list`. We take that for the dictionary of
[espeak-ng](https://github.com/espeak-ng/espeak-ng), which has the GPL, version 3 or later. That may be used together with the AGPL 3.0 of
the station. Nothing of espeak-ng itself is in the image or unpacked. If you pass the volume `voices` on, treat the list as under the GPL.

Measured with 2 threads of a 2.3 GHz server processor: a short question was understood in 0.2 s, and the first sentence of the answer was
heard 0.8 s after the text was there. Longer sentences take about 0.6 s for each second of speech.
