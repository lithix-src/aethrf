# Plan: installing with one script

Back to the [README](../../README.md). How to use it: [Install](../INSTALL.md). Proven by
[scenario AF](#af-installing-with-one-script), one of the [acceptance scenarios](../specs/SCENARIOS.md).

## Outcome

Someone who is no developer runs one file, on Linux or on Windows, and ends at the web page of their own
station. The same file, run again, updates it.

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
| Order of an update | Build, stop, copy the records, start | A build that fails changes nothing, and the pause is short |
| The network port? | As in `deploy/env.example`: this computer only, and each request needs a login. A station whose port is closed keeps it closed unless its owner agrees | Nothing opens by surprise |
| Sign-in link | Made at the first installation, and later only on request | Each one is another login of an owner |

## Not in this part

- One command that downloads and runs everything. People should see what they start, so they get the files first.
- A ready image. It would hold programs under the GPL, such as `rtl_433`, whose terms then apply to whoever publishes it.
- A native Windows station, and macOS.
- Starting by itself after a Windows restart. Run `install.cmd` again: it attaches the HackRF and starts the station.

## AF. Installing with one script

**Given** someone with a computer and a HackRF, who is no developer.
**When** they run the install script, run it again later, or run it from another folder.
**Then**
- it says what is missing, and installs or shares nothing that they did not agree to;
- it ends with a link to the page of their own station, which only this computer can open;
- run again, it updates: the records are copied first, and a build that fails leaves the old station running;
- records and settings of an earlier station are never replaced, also not from another folder. If the settings cannot be
  found, it stops and says what to do;
- it says whether the HackRF works, and if not, what to do about it.
