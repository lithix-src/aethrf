# Deployment

Docker is all you need: Docker Engine, or Rancher Desktop on Windows. There is no other service to install or keep running. Back to
the [README](../README.md). On Windows, read [Windows and WSL](WINDOWS_WSL.md) first.

The [install script](INSTALL.md) does the first start and updates for you. This page explains what it sets up, and how to do
it yourself.

## Start it

```sh
task up
```

or, without [Task](TASKS.md):

```sh
docker compose up -d --build
```

`task up` also [removes what earlier versions left in Docker](#disk-space). Either way the station starts again after a crash and after a reboot, as long as Docker
itself starts at boot (`sudo systemctl enable docker`).

`task up` also creates `config/station.yaml`, your own copy of the
[example configuration](../deploy/aetherrf.example.yaml), and `.env`, which tells Compose
to use it. Edit the copy, then run `task up` again. Settings are described in
[Configuration](CONFIGURATION.md).

The file is copied into the image, which `task up` rebuilds in seconds. It is not mounted,
because Rancher Desktop loses files mounted from WSL when it restarts a container. The
image therefore holds your configuration: do not publish it. Logins are not in it, because
the journal keeps them.

## Try it without a radio

```sh
task demo                    # prints a link to its web page on port 8438
task demo:down               # stops it and deletes its data
```

This is a second station in [simulation mode](CONFIGURATION.md#simulation). It has its own
name, port and journal and cannot reach USB.

## Look at it

```sh
task status                  # or: docker compose exec station aetherrf status
task station:problems        # what went wrong lately, and what to do
task station:logs            # or: docker compose logs -f station
```

These commands ask the station from inside its container, so they need no login.
`task ui` prints a link to the [web page](UI.md), which shows the same and more.

## The network port

The web page and other programs need this line in `.env`. `task up` writes it when it
creates the file. An older `.env` has it commented out: change that and run `task up`. To
close the port, comment it out again.

```sh
COMPOSE_FILE=compose.yaml:compose.network.yaml
```

The page and the API are then on `http://127.0.0.1:8437`, for programs on the same computer, and each
one needs a login: see [Connecting clients](CLIENTS.md). To reach it from another
machine, keep it that way and use an SSH tunnel, or [turn on a way in for your own devices](PHONE.md), which
`compose.phone.yaml` does with a certificate of the station's own. To publish the port with a certificate of yours instead,
write your own Compose file next to this one that mounts a certificate, publishes
`8437:8437`, and sets `AETHERRF_LISTEN: 0.0.0.0:8437`. The station refuses to start on
such an address without [TLS](CONFIGURATION.md#network). Do this on a Linux host: with
Rancher Desktop a mounted certificate is lost at the next restart.

With the port open the container is on Docker's bridge network. Other containers there
can reach it too, and it could reach the internet. The station itself connects to nothing, except to
[a model of your own](MODELS.md) and other services if you set them up, and to GitHub for the voices when you [turn voice on](VOICE.md#turn-it-on).

A second container, `speech`, [hears and speaks](VOICE.md) once you turn that on in the page. Until then it sleeps. It has no network and no radio, and comes from the
same image. The volume `speech` has the socket file that the two share, and `voices` what the station downloads for it.

## Stop the radio in a hurry

```sh
task station:hold            # stops the receiver and holds everything, also after a restart
task station:release
```

## Where it runs

| Host | Supported | What it needs |
| --- | --- | --- |
| Linux PC or Raspberry Pi 4/5 | Yes, and the target for an always-on station | Docker Engine |
| Windows with WSL 2 | Yes, tried with Rancher Desktop | Rancher Desktop or Docker Engine, and [usbipd](WINDOWS_WSL.md) to hand over the HackRF |
| macOS | Not planned: Docker there has no direct USB access | |

Windows is not recommended for a permanent station. The HackRF must be attached to WSL
again after each Windows restart, and WSL can stop when nothing is using it.

The image builds natively on x86-64 and ARM64. The ARM64 image has not been run yet.

## How the container reaches the HackRF

| Setting in `compose.yaml` | Why |
| --- | --- |
| The volume `usb`, which is the host's `/dev/bus/usb` directory | A radio gets a new device file on every replug. Passing one file would lose it. It is a volume so that Rancher Desktop can restart the container |
| `device_cgroup_rules: c 189:* rmw` | Allows USB devices, and no other kind, without `privileged` |
| Runs as root inside the container | Root owns the USB files, so the host needs no udev rule |
| `cap_drop: ALL`, `no-new-privileges`, `read_only` | Takes away what root could otherwise do |
| `network_mode: none` | The station itself needs no network. `compose.network.yaml` changes it for the web page and the API |

The image holds six programs besides the station. `hackrf_info` and `hackrf_sweep` find the board and
sweep. [`aetherrf-rx`](../tools/aetherrf-rx/aetherrf-rx.c), which is compiled in the build, receives
public broadcasts and the messages of aircraft, ships and sensors, and cannot transmit. [`aetherrf-rtl`](RECEIVERS.md#rtl-sdr) is ours too, and works with an RTL-SDR, here or on another computer. `rtl_433`
[reads sensors](SENSORS.md) from what it is given, and opens no radio. `ffmpeg` makes the video of
[television](TELEVISION.md) from what it is given. It is a small one without network and devices, which the build
[makes](../tools/ffmpeg/build.sh) from the source of Ubuntu, and has the GPL: if you pass the image on, so do its terms. [`aetherrf-speech`](../tools/aetherrf-speech/main.go) hears and speaks in its own container. `hackrf_transfer`, which can
transmit, and `hackrf_spiflash`, which can replace firmware, are left out on purpose.
`task image:check` verifies that.

If no USB device was ever connected, that directory does not exist and the engine refuses to
start the container. `task up` and `task usb:check` create it.

Check the connection, with the station stopped:

```sh
task usb:check
```

It runs `hackrf_info` inside the container and prints the board and its firmware.
**Firmware older than 2021.03.1 cannot sweep**: see
[updating the firmware](WINDOWS_WSL.md#update-old-firmware), which applies to Linux too.

## Data

Observations live in the Docker volume `aetherrf_journal`. `task down` and new images
leave it alone. `docker compose down --volumes` **deletes it**.

```sh
task station:backup          # copies it to backups/, with a short pause in observing
```

Nothing makes a copy by itself, because copies take as much space as the records and stay until you delete
them. With this line in `.env`, `task update` and `task station:renew` make one before they start another version:

```sh
AETHERRF_COPY_RECORDS=true
```

Turn it on once other people rely on the station. It also works for one update: `AETHERRF_COPY_RECORDS=true task update`.
To see and delete old copies, use `du -sh backups/*` and `rm -r backups/20261226-120000`.

The pause appears in the timeline as `station_offline`, like any other.

### Restore a backup

This replaces everything recorded since that backup, logins included. If you may want that later,
back it up too. The second line removes what a crash can leave of the journal that you replace.
The station has to exist, so run `task up` first if you removed it.

```sh
docker compose stop station
docker compose run --rm --no-deps --entrypoint sh station -c 'rm -f /var/lib/aetherrf/*/journal.db-*'
docker compose cp backups/20261226-120000/. station:/var/lib/aetherrf    # the backup you want
git switch --detach v0.1.0-beta.2    # only to go back to an older version: the one that made the backup
task up
```

`task status` should then say `journal.state: ok`.

## Upgrade

Read “Upgrading” in the [changelog](../CHANGELOG.md) first, and in the [notes](../changes/README.md) if
you run `main`. Then:

```sh
task update
```

It does these steps, and stops at the first one that fails:

1. Get the newest `main`. If you changed files of AetherRF, or have commits that this could lose, it says so and
   changes nothing. Your settings in `config/` and `.env` are not part of that. If you were on a branch or a
   version, it switches to `main`, and the branch stays. It prints what the new notes say about upgrading.
2. Build it, while your station goes on observing. In a folder without the settings of your station, such as a
   second clone, it stops instead of using the example.
3. Copy the records to `backups/`, only if [you asked for that](#data) and this is another version. If the copy
   fails, the old station goes on.
4. Start the new version with your settings, and [clean up](#disk-space).

If a step fails after the first, the folder already has the new files. Run `task update` again to go on. To run a released version instead, see
[Releases](RELEASES.md#run-a-certain-version). The journal is upgraded when the station starts. An
older version refuses to open an upgraded journal, so **without a copy there is no way back** after such an update.
With one, [restore it](#restore-a-backup).

## Disk space

Every build leaves about 300 MB of build cache, and on some engines the image before it. `task up` and
`task demo` remove that as soon as the new station answers. If it does not start, everything is still there.

| Removed | Kept |
| --- | --- |
| Images of AetherRF without a name, which a newer build replaced | Images with a name, such as a version that you tagged or downloaded, and images in use |
| Build cache of AetherRF that a newer build replaced | The cache of the newest build, so the next one is quick |
| | Downloaded base images such as `golang:1.27.5-trixie`, and everything of other projects |
| | Volumes: your records, and `backups/` |

To keep the image of a version, give it a name before you update:

```sh
docker tag aetherrf:local aetherrf:v0.1.0-beta.2
```

`task update` does all of this too. If you start the station without Task, clean up yourself. `DOCKER` is for a user who may
not use Docker directly:

```sh
sh tools/image-clean/clean.sh                         # the same as: task image:clean
DOCKER="sudo docker" sh tools/image-clean/clean.sh
```

Docker does not record which project its build cache belongs to. The [script](../tools/image-clean/clean.sh)
recognizes ours by the files that a step names, and leaves what it cannot tell. That includes the base image
of an earlier version, and small copies of the source folder. `docker system df` shows what is left.
**`docker builder prune --all` removes the cache of all projects**, and their next build takes longer.

## Without Docker

`task code:build` or `task code:build-pi` makes a single static binary with no
dependencies. To run it under systemd:

```sh
sudo useradd --system --shell /usr/sbin/nologin --groups plugdev aetherrf
sudo install -m 755 bin/aetherrf /usr/local/bin/aetherrf
sudo install -D -m 644 deploy/aetherrf.example.yaml /etc/aetherrf/aetherrf.yaml
sudo install -m 644 deploy/aetherrf.service /etc/systemd/system/
sudo systemctl daemon-reload && sudo systemctl enable --now aetherrf
```

This way the host does need the HackRF tools and udev rule: `sudo apt install hackrf`. Edit
`/etc/aetherrf/aetherrf.yaml`, then:

```sh
aetherrf check-config --config /etc/aetherrf/aetherrf.yaml
sudo systemctl restart aetherrf
sudo aetherrf status         # receiver.state should become "ok"
sudo aetherrf sign-in        # the link to the web page, once the port is open
```

**To open the port** with `network.listen`, also allow it in the service, which blocks every network
connection otherwise. Run `sudo systemctl edit aetherrf`, add these lines, and restart it:

```ini
[Service]
RestrictAddressFamilies=AF_INET AF_INET6
```

This setup has not been tried on a real machine yet.
