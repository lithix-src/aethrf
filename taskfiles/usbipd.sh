#!/usr/bin/env bash
# Runs usbipd of Windows from WSL. WSL often has an older path of Windows, without the folder of
# usbipd-win, so this also looks where its installer puts it. See docs/WINDOWS_WSL.md.
set -u

program=$(command -v usbipd.exe)
if [ -z "$program" ]; then
  folder=$(wslpath -u 'C:\Program Files\usbipd-win' 2>/dev/null)
  if [ -n "$folder" ] && [ -x "$folder/usbipd.exe" ]; then program=$folder/usbipd.exe; fi
fi
if [ -z "$program" ]; then
  echo "usbipd was not found. It is needed only on Windows; see docs/WINDOWS_WSL.md." >&2
  exit 1
fi
exec "$program" "$@"
