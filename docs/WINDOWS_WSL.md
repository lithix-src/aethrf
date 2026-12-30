# Windows and WSL

How to use a HackRF that is plugged into a Windows PC. Back to the [README](../README.md).

The station runs in a container inside WSL 2, with Rancher Desktop or Docker Engine. Windows owns the USB port, so
[usbipd-win](https://github.com/dorssel/usbipd-win) hands the HackRF over to WSL.
AetherRF has no native Windows version.

`install.cmd` does [all of this for you](INSTALL.md#windows), except for the settings of Rancher Desktop. By hand:

## Set up once

1. **WSL 2**, in an administrator PowerShell: `wsl --install`, or `wsl --update` if you
   have it. Windows 11 is best; Windows 10 works with WSL from the Microsoft Store.
2. **usbipd-win 5 or newer**, which is required:

   ```powershell
   winget install --interactive --exact dorssel.usbipd-win
   ```

3. **A container engine**, one of:
   - **Rancher Desktop.** In its Preferences, choose the container engine
     **dockerd (moby)**, because `containerd` does not provide the `docker` command. Under
     WSL, Integrations, turn on your distribution. `docker info` must then work in it.
   - **Docker Engine** installed in your WSL distribution.
   - Docker Desktop should work too, but this project does not look after it.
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
task down           # only if the station is running
task usb:check      # the container should find the HackRF
task up
task status         # "receiver" should say "state": "ok" after the first scan
```

After a Windows or WSL restart, attach first and then run `task up`. The station does start
by itself with the engine, but not if WSL has no USB directory yet. A replug while the
station runs needs no restart: once WSL has the board again, the next scan finds it. [Restart HackRF](RECEIVERS.md#restart-a-hackrf) on the page counts as a replug, so
keep the PowerShell window open for it.

From WSL, [Task](TASKS.md) can also run the Windows side: `task usb:list`,
`task usb:attach` and `task usb:detach`. `task usb:share` needs an administrator window.

While WSL has the HackRF, Windows programs cannot use it. `usbipd detach --hardware-id
1d50:6089` gives it back.

To use the station from your phone: [Tailscale, or port 8443 and a firewall rule](PHONE.md).

### More than one HackRF

`--hardware-id` stands for only one of several equal boards. Give each its port instead: `usbipd list` shows it as `BUSID`, such
as `1-6`. Share each port once, as administrator, and keep one window open for each:

```powershell
usbipd bind --busid 1-6
usbipd attach --wsl --busid 1-6 --auto-attach
```

From WSL that is `task usb:share -- 1-6` and `task usb:attach -- 1-6`. Then [add the radio](RECEIVERS.md#add-a-radio) to the station.
An [RTL-SDR](RECEIVERS.md#rtl-sdr) is shared the same way. It is `0bda:2838` or `0bda:2832` in the list, and Windows needs no driver for it.
**Nobody has tried two HackRFs, or an RTL-SDR, in WSL yet.**

### How this works, and what is tested

All WSL distributions share one Linux kernel. So a HackRF that is attached to one of them
is also in `/dev/bus/usb` of the distribution where Rancher Desktop runs its engine, and the
container gets it from there.

On 2026-12-24 a station on Windows with WSL 2 and Rancher Desktop recorded a real sweep this
way, and on 2026-12-26 its owner reported that listening works. **Not tried yet:** a replug while the station runs, a restart of Windows or Rancher
Desktop, and Docker Engine inside WSL. What this page says about those follows from the
documentation and source code of WSL and Rancher Desktop.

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
| `No container engine answers` | The engine is not running, is `containerd`, or its WSL integration is off. See [step 3](#set-up-once) |
| `No HackRF boards found` in the container | Not attached. Check `usbipd list` on Windows |
| `task status` says `device_busy` | Another program has the board, such as `hackrf_info` in WSL or an SDR program |
| `task status` says `firmware_too_old` | [Update the firmware](#update-old-firmware) |
| `task status` says `device_identity_mismatch` | It is not the board this station started with. An owner can [accept it](specs/HARDWARE_ADAPTER.md#device-identity) |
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
