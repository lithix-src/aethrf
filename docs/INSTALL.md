# Install

One script installs the station on your computer, and updates it later. Back to the [README](../README.md).
It asks before it changes anything, and you can run it again at any time.

## What you need

- A PC or a Raspberry Pi 4/5 that is on while the station should observe. For a permanent station, prefer
  [Linux](DEPLOYMENT.md#where-it-runs). It has to be 64-bit.
- A HackRF One and an antenna. The station also starts without them, and says that they are missing.
- Internet during the installation and for updates.
- About 6 GB of free space for the first build. There is no ready image: your computer builds it.

## Get the files

On Linux, one file is enough. The script asks, and then gets the rest into `~/aetherrf`:

```sh
curl -fsSLO https://raw.githubusercontent.com/lithix-src/aethrf/main/install.sh
bash install.sh
```

On Windows, download [the newest ZIP](https://github.com/lithix-src/aethrf/archive/refs/heads/main.zip) and unpack all of it into
a folder that stays. Its version is shown as `dev`, and you update with a new ZIP.

On both you can also use `git clone https://github.com/lithix-src/aethrf`. The script then fetches newer versions by itself, as it
does for `~/aetherrf` if Git is installed. All of these have the newest state of `main`.
[Releases](RELEASES.md#run-a-certain-version) says how to run a certain version.

## Linux

If you have the files already, in their folder:

```sh
./install.sh --check         # only looks: Docker, space, the port, the radio, your settings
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
`install.cmd -Check` only looks what is ready, and asks, installs and hands over nothing. In a folder inside of WSL, type
`cmd.exe /c "$(wslpath -w install.cmd)" -Check` there.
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
3. has the new version read your settings. If there is a mistake, it says [where and what](CONFIGURATION.md#when-there-is-a-mistake), and
   your station goes on as before,
4. starts the new version with your settings, and removes what the old one left in Docker, [and nothing else](DEPLOYMENT.md#disk-space).

It does not copy the records, because copies take space. There may be no way back to an older version then. With
`AETHERRF_COPY_RECORDS=true` in `.env` it [copies them](DEPLOYMENT.md#data) to `backups/` first, which pauses observing for a moment.

If you have [Task](TASKS.md), `task update` does the same for a clone, without questions.

With a new ZIP, unpack it into a new folder and run the script there. It takes over the settings of your station. The
[changelog](../CHANGELOG.md) says what is new. Copies stay until you delete them, and hold your logins.
[Restore one](DEPLOYMENT.md#restore-a-backup) to go back.

## What it does with your computer

| It never | Instead |
| --- | --- |
| Replaces settings or records of a station that is there | If it cannot find the settings, it stops and says so |
| Opens the station to your network or the internet | The port is open to this computer only. You can [open a way in for your phone](PHONE.md) yourself, and an update leaves it as it is |
| Adds you to the group `docker` without asking | It uses `sudo`. The group makes every program that you run as strong as root |
| Runs another script from the internet | It installs signed packages of your system, or programs with `winget` |

It writes `.env`, `config/station.yaml` and, if you want copies, `backups/` in its folder. Docker keeps the image, and the records in the volume
`aetherrf_journal`. Edit `config/station.yaml` to change [what your station watches and may do](CONFIGURATION.md), then run the script again.

## Without questions

For scripts of your own:

```sh
./install.sh --yes
```

This agrees to what is needed, and still opens no closed port and adds nobody to a group. It prints a link only at the
first installation. `--no-update` does not look for a newer version, and `--name garden` names a new station, which its records
carry. On Windows: `install.cmd -Yes -NoUpdate -StationName garden`.
It ends with an exit code other than 0 if the station does not run. A HackRF that is missing is no such reason.

## Remove it

```sh
docker compose down
```

Add `--volumes` to also **delete all records**, for good. Docker, WSL and the other programs stay.

## What was tried

`install.sh` installed, updated, moved and restored a real station on Linux x86-64 with Docker, without a radio, as root and
through `sudo`. Started alone it got the rest from GitHub, and mistakes in the settings left the station running. A first
installation took between 2 and 3 minutes there. The installation of Docker, and all of the Windows part, ran only against stand-ins for those programs.
On a real Windows PC with WSL and Rancher Desktop only `install.cmd -Check` has run, on 2026-12-30. **Nobody has installed with `install.cmd` there yet.** [The plan](plans/INSTALL.md) says why it works this way.
Developers use [Task](TASKS.md) instead, which does the same with `task up`.
