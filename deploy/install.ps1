# The Windows part of the installation. Start install.cmd, which runs this. It prepares WSL, Docker
# and the HackRF, and then runs install.sh in WSL. It asks before it changes anything.
# Plain ASCII, because Windows PowerShell 5.1 reads this file in the old code page. See docs/INSTALL.md.
param([switch]$Yes, [switch]$NoUpdate, [switch]$Check, [string]$StationName)

$ErrorActionPreference = 'Stop'
$HackRF = '1d50:6089'
$env:WSL_UTF8 = '1' # Otherwise wsl.exe answers in UTF-16.

class InstallHalt : System.Exception { InstallHalt([string]$text) : base($text) {} }

function Say([string]$text) { Write-Host $text }
function Step([string]$text) { Write-Host ''; Write-Host "== $text" }
function Halt([string[]]$lines) { throw [InstallHalt]::new($lines -join "`n") }

# Only an explicit yes counts: everything that is asked here installs or shares something.
# With -Check nobody is asked, and the answer is no.
function Ask([string]$question) {
    if ($Check) { Say "Without -Check this would ask: $question"; return $false }
    if ($Yes) { return $true }
    Write-Host ''
    return (Read-Host "$question [y/N]") -match '^\s*y(es)?\s*$'
}

# Programs report progress on their error output, which 5.1 would turn into errors.
function Get-Output([string]$program, [string[]]$arguments) {
    $before = $ErrorActionPreference
    $ErrorActionPreference = 'Continue'
    try {
        $text = & $program @arguments 2>$null
        return @{ Ok = ($LASTEXITCODE -eq 0); Lines = @($text | ForEach-Object { "$_".Trim() } | Where-Object { $_ }) }
    } finally { $ErrorActionPreference = $before }
}

function Test-Program([string]$name) { return [bool](Get-Command $name -CommandType Application -ErrorAction SilentlyContinue) }

# Windows asks for permission in a window of its own.
function Invoke-AsAdministrator([string]$program, [string]$arguments) {
    try {
        return (Start-Process -FilePath $program -ArgumentList $arguments -Verb RunAs -Wait -PassThru).ExitCode
    } catch { Halt 'Windows did not get the permission of an administrator, so nothing was changed.' }
}

function Open-Window([string]$program, [string]$arguments) {
    Start-Process -FilePath $program -ArgumentList $arguments -WindowStyle Minimized
}

# What was installed lately is on the path of new programs only, and a window that WSL opened often has an
# old one. So the folders are read again, and that of usbipd-win is added.
function Update-Path {
    $folders = @($env:Path, [Environment]::GetEnvironmentVariable('Path', 'Machine'), [Environment]::GetEnvironmentVariable('Path', 'User'))
    if ($env:ProgramFiles) { $folders += Join-Path $env:ProgramFiles 'usbipd-win' }
    $env:Path = ($folders | Where-Object { $_ }) -join [IO.Path]::PathSeparator
}

function Install-WithWinget([string]$id, [string]$name, [string]$page) {
    if (-not (Test-Program 'winget.exe')) { Halt "Install $name from $page and run this again." }
    & winget.exe install --exact --id $id
    if ($LASTEXITCODE -ne 0) { Halt "$name was not installed. You can get it from $page. Then run this again." }
    Update-Path
}

# The distribution that holds this folder, or else the one that WSL starts normally.
function Get-Distribution([string]$folder) {
    $missing = 'The station runs in WSL 2, the Linux part of Windows, and this PC has no Linux in it yet.'
    $list = @()
    if (Test-Program 'wsl.exe') {
        foreach ($line in (Get-Output 'wsl.exe' @('--list', '--verbose')).Lines) {
            # "* Ubuntu   Running   2". The words are translated, the star and the number are not.
            if ($line -match '^(\*?)\s*(\S+)\s.*\s([12])$' -and $Matches[2] -notmatch '^(rancher-desktop|docker-desktop)') {
                $list += @{ Name = $Matches[2]; Normal = ($Matches[1] -eq '*'); Version = $Matches[3] }
            }
        }
    }
    if ($list.Count -eq 0) {
        Say $missing
        if (-not (Ask 'Install WSL with Ubuntu? Windows asks for an administrator, and has to restart afterwards.')) { Halt 'Nothing was installed.' }
        if ((Invoke-AsAdministrator 'wsl.exe' '--install') -ne 0) { Halt 'WSL was not installed. See https://learn.microsoft.com/windows/wsl/install' }
        Halt @('Restart Windows now. Then open "Ubuntu" from the Start menu once, choose a user name and a password there,',
            'and start install.cmd again.')
    }
    $chosen = $null
    if ($folder -match '^\\\\wsl(\.localhost|\$)\\([^\\]+)') {
        $chosen = $list | Where-Object { $_.Name -eq $Matches[2] } | Select-Object -First 1
    }
    if (-not $chosen) { $chosen = $list | Where-Object { $_.Normal } | Select-Object -First 1 }
    if (-not $chosen) { $chosen = $list[0] }
    if ($chosen.Version -ne '2') { Halt "$($chosen.Name) uses WSL 1, which has no USB. Change it with: wsl --set-version $($chosen.Name) 2" }
    return $chosen.Name
}

function Confirm-Docker([string]$distribution) {
    $ask = @('-d', $distribution, '--', 'docker', 'info')
    if ((Get-Output 'wsl.exe' $ask).Ok) { return }
    $settings = @('In its Preferences,',
        '- under Container Engine choose "dockerd (moby)",',
        "- under WSL, Integrations turn on `"$distribution`".",
        'When it is ready, start install.cmd again.')
    if (Test-Program 'rdctl.exe') { Halt (@('Rancher Desktop is installed, but Docker does not answer in WSL. Start Rancher Desktop.') + $settings) }
    # Docker inside of WSL may be there and only need sudo or a start: install.sh sees to it.
    if ((Get-Output 'wsl.exe' @('-d', $distribution, '--', 'sh', '-c', 'command -v dockerd')).Ok) { return }
    Say 'The station runs in Docker, which is missing. Rancher Desktop is a free program that brings it.'
    if (-not (Ask 'Install Rancher Desktop?')) { Halt 'Nothing was installed. Other ways: docs/WINDOWS_WSL.md' }
    Install-WithWinget 'SUSE.RancherDesktop' 'Rancher Desktop' 'https://rancherdesktop.io'
    Halt (@('Rancher Desktop is installed. Start it from the Start menu. It needs no Kubernetes.') + $settings)
}

function Find-HackRF {
    $state = Get-Output 'usbipd.exe' @('state')
    if (-not $state.Ok) { Halt 'usbipd does not answer. Restart Windows, and run this again.' }
    $devices = @((($state.Lines -join "`n") | ConvertFrom-Json).Devices)
    return $devices | Where-Object { $_.BusId -and $_.InstanceId -match 'VID_1D50&PID_6089' } | Select-Object -First 1
}

# Gives the HackRF to WSL. The station also runs without it, so a no here does not end anything.
function Connect-HackRF {
    Step $(if ($Check) { 'Looking for the HackRF' } else { 'Handing the HackRF to WSL' })
    if (-not (Test-Program 'usbipd.exe')) {
        Say 'Windows owns the USB ports. The free program usbipd-win can hand the HackRF to WSL. It also adds a'
        Say 'rule to the Windows firewall, for its own service.'
        if (-not (Ask 'Install usbipd-win?')) { if (-not $Check) { Say 'Then the station starts without the HackRF.' }; return }
        Install-WithWinget 'dorssel.usbipd-win' 'usbipd-win' 'https://github.com/dorssel/usbipd-win/releases'
        if (-not (Test-Program 'usbipd.exe')) { Halt 'usbipd-win is installed. Start install.cmd again, so that Windows finds it.' }
    }
    $version = (Get-Output 'usbipd.exe' @('--version')).Lines | Select-Object -First 1
    if ("$version" -match '^(\d+)\.' -and [int]$Matches[1] -lt 5) {
        Halt "usbipd-win $version is too old. Update it with: winget upgrade --exact --id dorssel.usbipd-win"
    }
    $device = Find-HackRF
    if (-not $device) {
        Say 'Windows does not see a HackRF. Is it plugged in? Many USB cables only charge. With a PortaPack, choose'
        Say 'HackRF in its menu. The station starts without it. Run this again once it is there.'
        return
    }
    if ($device.ClientIPAddress) { Say 'WSL has the HackRF already.'; return }
    if ($Check) { Say 'WSL does not have the HackRF. Without -Check this would hand it over.'; return }
    if (-not $device.PersistedGuid) {
        Say 'The HackRF has to be shared once, which needs an administrator. Windows remembers it.'
        if (-not (Ask 'Share it with WSL?')) { Say 'Then the station starts without the HackRF.'; return }
        if ((Invoke-AsAdministrator 'usbipd.exe' "bind --hardware-id $HackRF") -ne 0) { Halt 'Windows could not share the HackRF. See docs/WINDOWS_WSL.md' }
    }
    Open-Window 'usbipd.exe' "attach --wsl --hardware-id $HackRF --auto-attach"
    foreach ($i in 1..15) {
        Start-Sleep -Seconds 1
        $device = Find-HackRF
        if ($device -and $device.ClientIPAddress) {
            Say 'WSL has the HackRF. Keep the small usbipd window open: it does this again after a replug.'
            return
        }
    }
    Say 'WSL has not got the HackRF yet. The usbipd window says why. The station starts without it.'
}

function Install-Station([string]$distribution, [string]$folder) {
    # wsl takes a folder of Windows, or one of its own that starts with a slash.
    if ($folder -match '^\\\\wsl(\.localhost|\$)\\[^\\]+(\\.*)$') { $folder = $Matches[2] -replace '\\', '/' }
    $arguments = @('-d', $distribution, '--cd', $folder, '--', 'bash', './install.sh')
    if ($Check) { $arguments += '--check' }
    if ($Yes) { $arguments += '--yes' }
    if ($NoUpdate) { $arguments += '--no-update' }
    if ($StationName) { $arguments += @("--name", $StationName) }
    & wsl.exe @arguments
    $script:Code = $LASTEXITCODE
}

# What this prints goes straight to the window. If something collected it, the questions of
# install.sh and the progress of winget would show too late.
function Main {
    $script:Code = 1
    try {
        Update-Path
        $folder = Split-Path -Parent $PSScriptRoot
        if ($Check) { Say 'This only looks whether everything is ready. It changes nothing.' }
        else { Say 'This installs the AetherRF station on this PC, or updates it. It asks before it changes anything.' }
        $distribution = Get-Distribution $folder
        Say "The station belongs into WSL, into $distribution."
        Confirm-Docker $distribution
        Connect-HackRF
        Install-Station $distribution $folder
    } catch [InstallHalt] {
        Write-Host ''
        Write-Host $_.Exception.Message
    }
}

# A test loads this file with a dot, and calls the parts itself.
if ($MyInvocation.InvocationName -ne '.') { Main; exit $script:Code }
