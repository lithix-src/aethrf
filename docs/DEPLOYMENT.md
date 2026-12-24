# Deployment

Docker is all you need. There is no other service to install or keep running. Back to
the [README](../README.md). On Windows, read [Windows and WSL](WINDOWS_WSL.md) first.

## Start it

```sh
task up
```

or, without [Task](TASKS.md):

```sh
docker compose up -d --build
```

Either way the station starts again after a crash and after a reboot, as long as Docker
itself starts at boot (`sudo systemctl enable docker`).

`task up` also creates `config/station.yaml`, your own copy of the
[example configuration](../deploy/aetherrf.example.yaml), and `.env`, which tells Compose
to use it. Edit the copy, then run `task station:restart`. Settings are described in
[Configuration](CONFIGURATION.md).

## Look at it

```sh
task status                  # or: docker compose exec station aetherrf status
task station:logs            # or: docker compose logs -f station
```

The container has no network, so the API is reached from inside it. Work package 2 adds
an authenticated network port.

## Where it runs

| Host | Supported | What it needs |
| --- | --- | --- |
| Linux PC or Raspberry Pi 4/5 | Yes, and the target for an always-on station | Docker Engine |
| Windows with WSL 2 | Yes, for development and trying it out | Docker, and [usbipd](WINDOWS_WSL.md) to hand over the HackRF |
| macOS | Not planned: Docker there has no direct USB access | |

Windows is not recommended for a permanent station. The HackRF must be attached to WSL
again after each Windows restart, and WSL can stop when nothing is using it.

The image builds natively on x86-64 and ARM64. The ARM64 image has not been run yet.

## How the container reaches the HackRF

| Setting in `compose.yaml` | Why |
| --- | --- |
| `/dev/bus/usb` mounted as a directory | The HackRF gets a new device file on every replug. Passing one file would lose it |
| `device_cgroup_rules: c 189:* rmw` | Allows USB devices, and no other kind, without `privileged` |
| Runs as root inside the container | Root owns the USB files, so the host needs no udev rule |
| `cap_drop: ALL`, `no-new-privileges`, `read_only` | Takes away what root could otherwise do |
| `network_mode: none` | The station needs no network, and this proves it |

The image holds `hackrf_sweep` and `hackrf_info` only. `hackrf_transfer`, which can
transmit, and `hackrf_spiflash`, which can replace firmware, are left out on purpose.
`task image:check` verifies that.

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

The pause appears in the timeline as `station_offline`, like any other.

## Upgrade

```sh
task station:backup
git pull
task up
```

The journal is upgraded when the station starts. An older version refuses to open an
upgraded journal, so keep the backup until you are happy.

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

This way the host does need the HackRF tools and udev rule: `sudo apt install hackrf`.
