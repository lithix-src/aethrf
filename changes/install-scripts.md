# Install with one script

## Added

- **Install with one script**, `install.sh` on Linux and `install.cmd` on Windows. It says what is missing, asks before it
  installs or shares anything, and ends at the link to your station's page. Run again, it updates the station and keeps its
  records and settings. Task is not needed. See [Install](../docs/INSTALL.md).
- `task install:check` checks these scripts, with nothing but Docker.

## Handoff

The scripts do what `task up` does, with Docker Compose alone. A change to `station:up` or `station:renew` belongs in
`install.sh` too. It copies the records with `tar` and not with `tools/update/back-up.sh`, so that the copy belongs to the user
also when Docker runs through `sudo`.

On Linux x86-64, 2026-12-28: `task check` and `task install:check` passed. No earlier test was changed.

With a real Docker Engine 29.10 and Compose 5.8, no radio connected: a first installation ended at a sign-in link; a second
run copied the records and kept settings and logins; the copy was restored as the deployment guide says; a second folder
took over the settings; records without their settings stopped it; and a user outside of the group `docker` did it all
through `sudo`. The build used a changed Dockerfile there, only because that computer reaches the internet through a proxy.

### Not verified

- `install.cmd` and `deploy/install.ps1` on a real Windows. They ran in PowerShell 7 on Linux with stand-ins for wsl, usbipd
  and winget, and not in the Windows PowerShell 5.1 that they will meet.
- The installation of Docker with `apt`. On Ubuntu 24.04 the packages that it would choose were looked up, and exist.
  Debian and Raspberry Pi OS could not be looked at.
- ARM64, and any run with a HackRF.
