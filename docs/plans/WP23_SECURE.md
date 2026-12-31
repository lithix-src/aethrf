# WP23 part 2 plan: links that nobody else can use

Part of the [mesh of sources](WP23.md). Back to the [README](../../README.md). Proven by
[scenario BX](../specs/SCENARIOS_MESH.md#bx-links-that-nobody-else-can-use). How to use it: [Other sources](../MESH.md#add-a-device).
Asked for by the owner on 2026-12-31: “we need to make sure our mesh network talks to itself securely”.

## What was found

From reading the code of every link, on 2026-12-31. Nobody attacked a running station.

| Link | Encrypted | Who is it? | Before | Now |
| --- | --- | --- | --- | --- |
| [A phone's page](../PHONE.md) | Yes, by Tailscale or the station's own port | A login of its own | The code to scan was the login of an owner, and stayed valid | The code works once |
| A program or [device that reports](../MESH.md#from-a-program) | Yes, over the same two ways. Port 8437 is only for programs on the station's computer | A login with `report` | Its reports stayed after it was revoked, and one could take all places | They go with it. A login that only reports is one source, and its reports are limited |
| [An app of our own](WP23.md#parts) | Yes, the same two calls | The same | There was no way to hand it a login safely | A code that works once, with the fingerprint of the station's certificate |
| [Links for other people](../PEOPLE.md#the-public-port) | Yes, from phone to the station's computer | A link that works on one phone | Safe | The same |
| [Another station](WP14.md) | Yes, and only to the certificate with the right fingerprint | A login that can only read | Built on another branch | The same |
| [A radio on another computer](../RECEIVERS.md#on-another-computer) | Now | By a key that has the public key of that computer and a secret | Open to everyone in the home network: `rtl_tcp` has neither encryption nor a login | `aetherrf share-radio` stands in front of it. Without a key it works as before, and the page says that it is not protected |

## Decisions

| Question | Decision | Why |
| --- | --- | --- |
| How does a device get its login? | An owner makes a code. It works once, for 15 minutes, and does only one thing: set the secret of the device | A code is on a screen, where others see it or take a picture |
| Who makes the secret? | The device. It sends only the SHA-256, which is all that the station keeps anyway | The same request can be sent again if the answer was lost, and the secret is on one device only |
| What if somebody else is quicker? | Then the device gets `410 code_used`, and tells its owner to revoke the login | It cannot be prevented, but it cannot go unnoticed either |
| How does a device know the station? | The code has the fingerprint of the certificate if the station made it itself. The device refuses any other | A person can compare it in a browser. A device has to be told |
| What may such a device do? | `report`, and nothing else. An owner can choose that it may also view, or control. Never what only an owner may | A lost one is worth little |
| One login for each device, or one for reports and one for its screens? | One | Both would lie in the same place, so a thief gets both, and an owner had to end two |
| What about the app that exists? | It keeps working: `task phone:app` prints a login that is no owner's, in the form that it takes. It ends when the app knows one-time codes | It read the owner's login from `task phone:link`, which is a one-time code now |
| May a device end its login? | Yes, only its own | Whoever leaves should leave nothing behind |
| Does the owner's phone get less? | No. It is there to control the station. Its code works once now, and its login is ended as before | The owner asked for a phone that can do all |
| What about reports sent again by somebody? | Nobody can record them on the way, because all is encrypted. Sending the same one again changes nothing | The newest finding of a kind in a place is kept once, and nothing older than 24 hours is taken |
| What about wrong reports? | The station cannot check what a device says. Each finding names its source, never becomes a record, and starts nothing | It can be seen and removed, and does no harm to the evidence |
| Is there a limit? | 60 reports a minute for each login, and 1000 at once, which is more than a phone collects in a day without a network. The other logins are not slowed | One broken device must not fill the disk or the queue |

## Schema

Migration `0022_one_time_codes.sql`: `clients` gets the hash of the code and when it ends.

## A radio on another computer

Built as a change of its own. Proven by [scenario BZ](../specs/SCENARIOS_MESH.md#bz-a-radio-on-another-computer-that-only-this-station-can-use).

| Question | Decision | Why |
| --- | --- | --- |
| What protects it? | `aetherrf share-radio`, beside `rtl_tcp` there. It takes TLS 1.3 from outside, and `rtl_tcp` is reached only on that computer | The station's one program does both sides, and nothing else has to be installed |
| What does the owner carry over? | One key of 90 characters: the public key of that computer, and a secret | The station recognizes the other side before it says anything, and the other side then recognizes the station |
| Why no certificate with a date? | The certificate only carries the public key. It never expires | A radio in the attic must not stop one day because of a date |
| What does share-radio say first? | One line in the clear, and the station sends nothing before it has read that | `rtl_tcp` takes whatever comes for commands, and one of them turns on the supply for an antenna amplifier |
| How does `aetherrf-rtl` get at it? | The station makes the connection, and gives the program one end of a pair of sockets | No encryption is needed in the C program, and there is no local port that somebody else could use |
| What passes? | Frequency, rate, gain, test mode, and switching the automatic gain and the supply off. Anything else ends the link | Not even a stolen key can put a voltage on the antenna |
| What if there is no protection where a key is known? | The observation fails with `source_not_trusted` | It must not go on in the clear without anybody noticing |
| Does it still work without a key? | Yes, and the page says that it is not protected | It may be on a computer where `aetherrf` cannot run |
| Where is the key? | In `radio-keys.json` beside the journal, readable only for the station. The schema stays | Copies of the journal are given away |
| May `internal/radiolink` connect? | Yes, `tests/arch` names it as one more exception. It sends the secret and commands for the radio, and no evidence | As with looking up the name of such a radio |

## Later

- Tell devices beforehand which certificate the station will have next, so that phones on its own port do not have to join again. Wish of the app's project.
