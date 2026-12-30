# Install

One script installs the station on your computer, and updates it later. Back to the [README](../README.md).
It asks before it changes anything, and you can run it again at any time.

## What you need

- A PC or a Raspberry Pi 4/5 that is on while the station should observe. For a permanent station, prefer
  [Linux](DEPLOYMENT.md#where-it-runs). It has to be 64-bit.
- A HackRF One and an antenna. The station also starts without them, and says that they are missing.
- Internet during the installation and for updates.
- The files of AetherRF, in a folder that stays. There is no ready image: your computer builds it.

## Get the files

| You have | Do |
| --- | --- |
| Git | `git clone https://github.com/lithix-src/aethrf`. The script can then fetch newer versions by itself |
| No Git | Download [the newest ZIP](https://github.com/lithix-src/aethrf/archive/refs/heads/main.zip) and unpack all of it. Its version is shown as `dev`, and you update with a new ZIP |

Both have the newest state of `main`. [Releases](RELEASES.md#run-a-certain-version) says how to run a certain version.

## Linux

In the folder of AetherRF:

```sh
./install.sh
```

If Docker is missing, it offers your system's own packages, on systems with `apt`. On others it shows where to get
Docker. Start it without `sudo`: it asks for your password if it needs it.

## Windows

Double-click `install.cmd` in the folder of AetherRF. Windows may warn about a file from the internet: choose More info,
Run anyway, if you trust who gave it to you. The script then goes through these, and asks before each one that it installs:

| Part | Why | Afterwards |
| --- | --- | --- |
| WSL 2 with Ubuntu | The station needs Linux | Restart Windows, open Ubuntu once to choose a user name, and start `install.cmd` again |
| [Rancher Desktop](https://rancherdesktop.io), if there is no Docker | It runs the station | In its Preferences choose the engine **dockerd (moby)** and, under WSL, Integrations, your distribution. Start `install.cmd` again |
| [usbipd-win](https://github.com/dorssel/usbipd-win) | It hands the HackRF to WSL | Keep its small window open |

**After Windows restarted**, start `install.cmd` again. It hands over the HackRF and starts the station.
[Windows and WSL](WINDOWS_WSL.md) has every step by hand, and what to do when one fails.

## At the end

You get a link that signs you in to the [web page](UI.md) as the owner. Treat it like a password. The page can be opened on
this computer only, until you [open it for your phone](PHONE.md). If the station runs on a computer without a screen, the script prints a command that brings the page to
yours.

It also says whether the HackRF works. If not, the station keeps trying, and
[this table](workflows/OPERATE.md#when-something-is-wrong) says what to do.

Next: [use the station](workflows/USE.md).

## Update

Run the same script again. It

1. offers the newest version, if the folder is a clone on `main` without changes,
2. builds it, while your station goes on observing,
3. offers to copy your records to `backups/`, which pauses observing for a moment,
4. starts the new version with your settings, and removes what the old one left in Docker, [and nothing else](DEPLOYMENT.md#disk-space).

If you have [Task](TASKS.md), `task update` does the same for a clone, without questions and [without a copy](DEPLOYMENT.md#data).

With a new ZIP, unpack it into a new folder and run the script there. It takes over the settings of your station. The
[changelog](../CHANGELOG.md) says what is new. Copies stay until you delete them, and hold your logins.
[Restore one](DEPLOYMENT.md#restore-a-backup) to go back.

## What it does with your computer

| It never | Instead |
| --- | --- |
| Replaces settings or records of a station that is there | If it cannot find the settings, it stops and says so |
| Opens the station to your network or the internet | The port is open to this computer only. You can [open a way in for your phone](PHONE.md) yourself, and an update leaves it as it is |
| Adds you to the group `docker` without asking | It uses `sudo`. The group makes every program that you run as strong as root |
| Runs a script from the internet | It installs signed packages of your system, or programs with `winget` |

It writes `.env`, `config/station.yaml` and `backups/` in its folder. Docker keeps the image, and the records in the volume
`aetherrf_journal`. Edit `config/station.yaml` to change [what is watched](CONFIGURATION.md), then run the script again.

## Without questions

For scripts of your own:

```sh
./install.sh --yes
```

This agrees to what is needed, and still opens no closed port and adds nobody to a group. It prints a link only at the
first installation. `--no-update` does not look for a newer version. On Windows: `install.cmd -Yes -NoUpdate`.
It ends with an exit code other than 0 if the station does not run. A HackRF that is missing is no such reason.

## Remove it

```sh
docker compose down
```

Add `--volumes` to also **delete all records**, for good. Docker, WSL and the other programs stay.

## What was tried

`install.sh` installed, updated, moved and restored a real station on Linux x86-64 with Docker, without a radio, as root and
through `sudo`. The installation of Docker, and all of the Windows part, ran only against stand-ins for those programs.
**Nobody has run `install.cmd` on a real Windows yet.** [The plan](plans/INSTALL.md) says why it works this way.
Developers use [Task](TASKS.md) instead, which does the same with `task up`.
