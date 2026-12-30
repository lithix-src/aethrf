# Plan: installing with one script, and one settings file

Back to the [README](../../README.md). How to use it: [Install](../INSTALL.md). Proven by
[scenario AF](#af-installing-with-one-script), one of the [acceptance scenarios](../specs/SCENARIOS.md).

## Outcome

Someone who is no developer runs one file, on Linux or on Windows, and ends at the web page of their own
station. The same file, run again, updates it. What the station does is in one short settings file, which says at a
mistake where it is and what is right.

## Decisions

| Question | Decision | Why |
| --- | --- | --- |
| How many scripts? | `install.sh` for Linux and WSL. `install.cmd` for Windows starts `deploy/install.ps1`, which prepares Windows and then runs `install.sh` in WSL | The station is installed in one place only, so the two cannot drift apart |
| Does it need Task? | No. It uses Docker Compose directly | One thing less to install. `task` keeps working afterwards |
| What does it do without asking? | Look | Everything that installs, changes or shares something is named first, and Enter or a closed input never agrees to a program or a permission |
| Which Docker on Linux? | The packages of the distribution, with `apt`. Elsewhere it links to Docker's guide | Signed, and no script from the internet runs as root |
| Which on Windows? | Whatever answers in WSL, or else Rancher Desktop | The only one that was tried with a HackRF |
| The `docker` group? | Offered, never assumed. Without it the script uses `sudo` | Membership is as good as root |
| An existing station? | Its records and settings are never replaced. If its settings are not in this folder, they are taken over, or the script stops and says what to do | A second folder with the example settings would otherwise silently change what is watched and how long records are kept |
| Where do the files come from? | `install.sh` alone is enough: without the rest beside it, it gets AetherRF into `~/aetherrf`, with `git` or as an archive. On Windows the ZIP stays the way, because a browser unpacks it without any program | One file to begin with. It is still a file that people can read first, not a line that runs what it downloads |
| What does it find out before it changes anything? | Docker, the port, the space on the disk, and the settings. `--check` does only that | A station that cannot start should not take the place of one that runs |
| Order of an update | Build, check the settings with the new program, start | A build or a mistake in the settings changes nothing, and the pause is short |
| Copies of the records? | Only with `AETHERRF_COPY_RECORDS=true` in `.env`, as for `task update` | The owner wants none for now, on 2026-12-30: they take space. Before, this script asked |
| The station's name? | `--name garden`. Otherwise the example's | Nothing breaks if two stations have the same one, so it is no question |
| The network port? | As in `deploy/env.example`: this computer only, and each request needs a login. A station whose port is closed keeps it closed unless its owner agrees | Nothing opens by surprise |
| Sign-in link | Made at the first installation, and later only on request | Each one is another login of an owner |

## Not in this part

- A line that downloads and runs in one go. People should be able to see what they start.
- A ready image. It would hold programs under the GPL, such as `rtl_433`, whose terms then apply to whoever publishes it.
- A native Windows station, and macOS.
- Starting by itself after a Windows restart. Run `install.cmd` again: it attaches the HackRF and starts the station.

## The settings file

| Question | Decision | Why |
| --- | --- | --- |
| How many files? | One for what the station is and does: `config/station.yaml`. `.env` has what Docker needs, such as ports, and what is secret. What an owner sets on the page is kept with the records | [One table](../CONFIGURATION.md#where-a-setting-lives) says where to look for each |
| What must be in it? | `station_id` and `mode`. Everything else has a default, also the two paths, which only confused people | The starting file is about what someone wants to change |
| Room for what comes? | One section for each subject, all optional. The starting file has the optional ones as comments, and a test checks that each works once its `#` is gone | A new part adds its section and nothing else moves |
| Voice, tool servers, radios? | Their own parts decide. The name of the station's agent will be `ui.agent_name`, which the page can change too. Tools of the owner, further radios, other stations, and the setup for sending over a radio of the owner's own stay on the page | Another station comes with a login and a tool with a token, a radio is recognized by its serial number, and sending has to be confirmed by a person |
| Does the format have a number? | `version: 1`, which may be left out. A higher one is refused with the advice to update | A file from a newer AetherRF should not end in a list of unknown settings |
| Mistakes? | All at once, each with its line, the setting, and what it is probably meant to be. If a variable in `.env` is the cause, its name | People fix the file by looking at one line |
| Files that exist? | Mean the same as before | Nobody has to change anything |

## AF. Installing with one script

**Given** someone with a computer and a HackRF, who is no developer.
**When** they run the install script, run it again later, or run it from another folder.
**Then**
- it says what is missing, and installs or shares nothing that they did not agree to;
- it ends with a link to the page of their own station, which only this computer can open;
- it needs nothing but itself: started alone, it gets the rest, after a question;
- before anything changes it looks for what would stop it, such as a port in use, and `--check` does only that;
- run again, it updates: a build that fails, or a mistake in the settings, leaves the old station running, and says what to
  correct and where. The records are copied first if the owner asked for that;
- records and settings of an earlier station are never replaced, also not from another folder. If the settings cannot be
  found, it stops and says what to do;
- it says whether the HackRF works, and if not, what to do about it.
