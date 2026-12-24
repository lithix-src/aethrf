# Windows and WSL

How to use a HackRF that is plugged into a Windows PC. Back to the [README](../README.md).

The station runs in Docker inside WSL 2. Windows owns the USB port, so
[usbipd-win](https://github.com/dorssel/usbipd-win) hands the HackRF over to WSL.
AetherRF has no native Windows version.

## Set up once

1. **WSL 2**, in an administrator PowerShell: `wsl --install`, or `wsl --update` if you
   have it. Windows 11 is best; Windows 10 works with WSL from the Microsoft Store.
2. **usbipd-win 5 or newer**, which is required:

   ```powershell
   winget install --interactive --exact dorssel.usbipd-win
   ```

3. **Docker inside WSL.** Docker Engine in your WSL distribution is the setup this project
   is designed for. Docker Desktop with its WSL 2 engine should also work, because all WSL
   distributions share one Linux kernel, but nobody has tested it with AetherRF yet.
4. **Share the HackRF**, in an administrator PowerShell. Windows remembers this.

   ```powershell
   usbipd bind --hardware-id 1d50:6089
   ```

## Each time

Attach the HackRF after every Windows restart, WSL restart or replug. This command keeps
running and does it again by itself while its window stays open. It needs no
administrator rights, but a WSL window must be open.

```powershell
usbipd attach --wsl --hardware-id 1d50:6089 --auto-attach
```

Then, in WSL, from the repository:

```sh
task usb:check      # the container should find the HackRF
task up
```

From WSL, [Task](TASKS.md) can also run the Windows side: `task usb:list`,
`task usb:attach` and `task usb:detach`. `task usb:share` needs an administrator window.

While WSL has the HackRF, Windows programs cannot use it. `usbipd detach --hardware-id
1d50:6089` gives it back.

## What usbipd tells you

| `usbipd list` shows | Meaning | Do this |
| --- | --- | --- |
| no `1d50:6089` | Windows does not see it | Try another cable. Many USB cables only charge |
| `Not shared` | Never shared | `usbipd bind`, as administrator |
| `Shared` | Shared, but WSL does not have it | `usbipd attach` |
| `Attached` | WSL has it | Nothing |

| Message | Meaning |
| --- | --- |
| `Device with busid '…' was already shared` | Fine. The bind step is done |
| `Device with busid '…' is already attached to a client` | Fine. WSL has it already |

## Update old firmware

`hackrf_info` works with any firmware, but sweeping does not. The host library requires
USB API 1.04 to start a sweep, and boards from before firmware **2021.03.1** have less.
For example, firmware 2018.01.1 reports `API:1.02`.

1. Download the [HackRF release](https://github.com/greatscottgadgets/hackrf/releases)
   that matches your installed tools, and unpack it.
2. Stop the station (`task down`). In the release's `firmware-bin` folder, on Linux or in
   WSL with the `hackrf` package installed, run:

   ```sh
   hackrf_spiflash -w hackrf_one_usb.bin
   ```

3. Unplug the board, plug it in again, and attach it to WSL again.
4. `task usb:check` should show the new version.

Do not disconnect the board during step 2. If it ever stops responding, the
[HackRF manual](https://hackrf.readthedocs.io/en/latest/updating_firmware.html) explains
the recovery with its DFU button. In that mode the board appears as `1fc9:000c`.

## Troubleshooting

| Problem | Likely cause |
| --- | --- |
| `task` answers `No matches.` | That is Taskwarrior, another program named `task`. See [Tasks](TASKS.md#no-matches-or-another-surprise) |
| `No HackRF boards found` in the container | Not attached. Check `usbipd list` on Windows |
| Found before, gone now | Replugged, reset or restarted. Attach it again, or use `--auto-attach` |
| HackRF with a PortaPack is not found | Choose **HackRF** in the PortaPack's main menu |
| Works with `sudo`, not without, when you run the tools in WSL yourself | See below. The container is not affected |
| Station stops when you close the last WSL window | WSL shut down. Keep a window open, or use a Linux host |

**Running HackRF tools in WSL as yourself.** Ubuntu's `hackrf` package installs the
needed udev rule. Add yourself to its group with `sudo usermod -aG plugdev $USER`, open a
new WSL window, and attach the HackRF again. The rule only acts when the device appears.

**Windows drivers.** You need none for WSL. If you also use the HackRF in Windows
programs, its firmware tells Windows to load the WinUSB driver by itself. Use
[Zadig](https://zadig.akeo.ie/) only if Device Manager shows the wrong driver.
