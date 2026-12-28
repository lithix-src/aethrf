@echo off
rem Installs the station on this Windows PC, or updates it: double-click this file.
rem Run it again after Windows restarted, to hand over the HackRF. See docs/INSTALL.md.
if not exist "%~dp0deploy\install.ps1" (
  echo Unpack the whole ZIP first, and start install.cmd in the unpacked folder.
  pause
  exit /b 1
)
powershell.exe -NoProfile -ExecutionPolicy Bypass -File "%~dp0deploy\install.ps1" %*
set code=%errorlevel%
echo.
pause
exit /b %code%
