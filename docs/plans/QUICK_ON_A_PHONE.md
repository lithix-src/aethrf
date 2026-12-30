# The page on a phone: plan

The owner opened the station on a phone through Tailscale and asked for a page that loads quickly there (2026-12-30). Back to the
[speed plan](SPEED.md) and the [README](../../README.md). For the owner: [Use the station from a phone](../PHONE.md).

## What was measured

A browser that behaves like a phone, with a processor 4 times slower, HTTP/2 in front of the station as Tailscale has it, and a
made-up past of 200 scans. “Slow” is 150 ms for each question and 1.6 Mbit/s, like a weak mobile connection. “Good” is 40 ms and 20 Mbit/s.
Each number is the middle one of three.

| What | Before | Now |
| --- | --- | --- |
| Slow, first visit: all of the first screen is there | 6.3 s | 3.4 s |
| Slow, every later visit | 5.2 s | 2.0 s |
| Slow, every later visit: something is on the screen | 2.5 s | 0.5 s |
| Good, first visit | 2.1 s | 1.5 s |
| Good, every later visit | 1.7 s | 1.5 s |
| Good, every later visit: something is on the screen | 0.8 s | 0.4 s |
| Sent for the first visit | 569 kB | 365 kB |
| Sent for a later one | 273 kB | 65 kB |
| Questions for a later visit | 126 | 24 |
| An open page while nothing goes on, for each minute | 300 questions, 97 kB | 126 questions, 30 kB |

No real phone was measured. On a good connection what is left is mostly the browser's own work of building the page.

Where the time went, in this order:

1. **Questions one after the other.** The browser learned about the files of the page in 8 steps, because each names the next. The page
   asked the station in 7 more steps. Each step costs a whole trip to the station and back.
2. **Answers of the station were not packed.** Only the files of the page were.
3. **Every file was asked for again on each visit**, only to hear that it is the same.
4. **Nothing was on the screen** until most of that was over.

## Decisions

| Question | Decision | Why |
| --- | --- | --- |
| How does a browser keep files, and an update still show at once? | The page itself is asked for every time. It names its files under an address with their version, `/assets/v-…/`, and those are kept for a year | Another version is another address, so nothing old is ever used. The addresses without a version still work, and are asked for each time |
| A page that is open while the station is updated? | When it needs a file of a version that is gone, it loads anew, once | Old and new files never mix |
| Fonts? | Under a version of their own, `?v=…` | They are half of what the page weighs and do not change with it |
| The steps? | The station reads which file names which, and the page lists all that the first screen needs | They come in one step. The list cannot go out of date, because nobody writes it |
| One large file instead? | No | It needs a build tool. HTTP/2 brings many small ones in one step |
| Answers? | Packed with gzip, from 1 kB on, if whoever asks can unpack it | In Go's own library. Programs that do not ask for it get what they always got |
| Questions of the page? | All that do not need an earlier answer are asked together | |
| A page that stays open on a phone? | It asks every 3 seconds instead of every second while no radio works and the screen is one for fingers | Each question wakes the radio of the phone. While something runs it stays at one second |
| A copy in the phone that opens without the station? | No | It would show a station that does not answer as if it did |

## What it does not solve

A phone that comes through the [direct port](../PHONE.md#home-wi-fi-or-a-vpn-of-your-router) does not trust the certificate, and
browsers keep no files from such an address. The page then loads everything at each visit, in fewer steps. With Tailscale it keeps them.
