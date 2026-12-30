# Find usbipd from WSL

## Fixed

- `install.cmd` and `task usb:attach`, `usb:list`, `usb:share` and `usb:detach` find usbipd-win also when WSL started them. Until now
  they could say that it was missing although it was installed. See [Windows and WSL](../docs/WINDOWS_WSL.md).
- `install.cmd -Check` no longer says that the station starts without the HackRF.

## Handoff

`install.cmd -Check` ran for the first time on a real Windows PC, with WSL 2, Rancher Desktop and a HackRF One that the running
station used, on 2026-12-30. It found everything but usbipd-win, which was installed.
Lint, `task install:check`, `task config:check`, the samples in the documents and the new tests in `tests/usb` passed on Linux x86-64.

### Not verified

- The fix itself on Windows. That the path was old is the likely reason, and was not proven.
- Installing with `install.cmd` on a real Windows. So far it only looked.
