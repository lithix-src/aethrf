# Runs the parts of deploy/install.ps1 against stand-ins for wsl, usbipd and winget. It needs no
# Windows: `task install:check` runs it in a container. See scenario AF.
. "$PSScriptRoot/../../deploy/install.ps1"

$script:Failed = 0
$script:Folder = 'C:\Users\ann\Downloads\aetherrf'
$Ready = '{"Devices":[{"BusId":"1-6","ClientIPAddress":null,"InstanceId":"USB\\VID_1D50&PID_6089\\0","PersistedGuid":"a"},{"BusId":"1-2","InstanceId":"USB\\VID_046D&PID_C52B\\1"}]}'
$Attached = $Ready -replace '"ClientIPAddress":null', '"ClientIPAddress":"172.20.0.2"'
$NotShared = $Ready -replace '"PersistedGuid":"a"', '"PersistedGuid":null'
$Unplugged = $Ready -replace '"BusId":"1-6"', '"BusId":null'

function Write-Host { $script:Out += "$args`n" }
function Start-Sleep { }
function Read-Host { $script:Out += "$args`n"; $answer, $script:Answers = $script:Answers; return $answer }
function Test-Program([string]$name) { return $script:Programs -contains $name }
function Invoke-AsAdministrator([string]$program, [string]$arguments) {
    $script:Log += "admin $program $arguments`n"
    if ($arguments -like 'bind*') { $script:State = $Ready }
    return 0
}
function Open-Window([string]$program, [string]$arguments) {
    $script:Log += "window $program $arguments`n"
    if ($script:Attaches) { $script:State = $Attached }
}
function wsl.exe {
    $script:Log += "wsl $args`n"
    $global:LASTEXITCODE = 0
    switch -Wildcard ("$args") {
        '--list*' { $script:List }
        '*docker info' { if (-not $script:Docker) { $global:LASTEXITCODE = 1 } }
        '*command -v dockerd' { $global:LASTEXITCODE = 1 }
        '*install.sh*' { $global:LASTEXITCODE = $script:Result }
    }
}
function usbipd.exe {
    $global:LASTEXITCODE = 0
    if ("$args" -eq '--version') { $script:Version } else { $script:State }
}
function winget.exe {
    $script:Log += "winget $args`n"
    $global:LASTEXITCODE = 0
    if ("$args" -like '*usbipd*') { $script:Programs += 'usbipd.exe' }
}

# Case NAME CHANGES ANSWERS: a PC that has everything, changed, and what its user types.
function Case([string]$name, [scriptblock]$changes, [string[]]$answers) {
    $script:Name = $name; $script:Out = ''; $script:Log = ''; $script:Answers = $answers
    $script:Programs = @('wsl.exe', 'winget.exe', 'usbipd.exe', 'rdctl.exe')
    $script:List = @('  NAME              STATE     VERSION', '* Ubuntu            Running   2', '  rancher-desktop   Running   2', '  Debian            Stopped   2')
    $script:State = $Ready; $script:Version = '5.3.0+54.Branch.master'; $script:Docker = $true; $script:Attaches = $true; $script:Result = 0
    $script:Yes = $false; $script:NoUpdate = $false; $script:StationName = ''; $script:Check = $false; $script:Folder = 'C:\Users\ann\Downloads\aetherrf'
    . $changes
    Main
}
function Check([bool]$ok, [string]$what) {
    if (-not $ok) { $script:Failed++; [Console]::WriteLine("FAILED $($script:Name): $what`n$($script:Out)`n$($script:Log)") }
}
function Wants([string]$text, [string]$part) { Check $text.Contains($part) "misses: $part" }
function Never([string]$text, [string]$part) { Check (-not $text.Contains($part)) "has: $part" }
function Split-Path { return $script:Folder }

Case 'everything is there' {} @()
Wants $Log 'window usbipd.exe attach --wsl --hardware-id 1d50:6089 --auto-attach'
Wants $Log 'wsl -d Ubuntu --cd C:\Users\ann\Downloads\aetherrf -- bash ./install.sh'
Never $Log 'admin'; Never $Log 'winget'
Check ($Code -eq 0) 'it failed'

Case 'attached already' { $script:State = $Attached } @()
Never $Log 'window'; Wants $Log 'install.sh'

Case 'the station fails' { $script:Result = 7 } @()
Check ($Code -eq 7) "the code is $Code"

Case 'in WSL' { $script:Folder = '\\wsl.localhost\Debian\home\ann\my station' } @()
Wants $Log 'wsl -d Debian --cd /home/ann/my station -- bash ./install.sh'

Case 'no WSL, no' { $script:Programs = @() } @('')
Never $Log 'admin'; Check ($Code -ne 0) 'it went on'
Case 'no WSL, yes' { $script:Programs = @() } @('y')
Wants $Log 'admin wsl.exe --install'; Wants $Out 'Restart Windows'; Never $Log 'install.sh'

Case 'only the engine in WSL' { $script:List = @('* rancher-desktop   Running   2') } @('')
Wants $Out 'Install WSL with Ubuntu?'

Case 'WSL 1' { $script:List = @('* Ubuntu   Running   1') } @()
Wants $Out 'wsl --set-version Ubuntu 2'; Never $Log 'install.sh'

Case 'Docker does not answer' { $script:Docker = $false } @()
Wants $Out 'dockerd (moby)'; Never $Log 'winget'; Never $Log 'install.sh'

Case 'no Docker, no' { $script:Docker = $false; $script:Programs = @('wsl.exe', 'winget.exe') } @('')
Never $Log 'winget'
Case 'no Docker, yes' { $script:Docker = $false; $script:Programs = @('wsl.exe', 'winget.exe') } @('y')
Wants $Log 'winget install --exact --id SUSE.RancherDesktop'; Wants $Out 'dockerd (moby)'

Case 'no usbipd, no' { $script:Programs = @('wsl.exe', 'winget.exe') } @('')
Never $Log 'winget'; Wants $Log 'install.sh'
Case 'no usbipd, yes' { $script:Programs = @('wsl.exe', 'winget.exe') } @('y')
Wants $Log 'winget install --exact --id dorssel.usbipd-win'; Wants $Log 'window'; Wants $Log 'install.sh'

Case 'old usbipd' { $script:Version = '4.4.0' } @()
Wants $Out 'too old'; Never $Log 'window'

Case 'not shared, no' { $script:State = $NotShared } @('')
Never $Log 'admin'; Never $Log 'window'; Wants $Log 'install.sh'
Case 'not shared, yes' { $script:State = $NotShared } @('y')
Wants $Log 'admin usbipd.exe bind --hardware-id 1d50:6089'; Wants $Log 'window'

Case 'unplugged' { $script:State = $Unplugged } @()
Wants $Out 'does not see a HackRF'; Never $Log 'window'; Wants $Log 'install.sh'

Case 'does not attach' { $script:Attaches = $false } @()
Wants $Out 'has not got the HackRF yet'; Wants $Log 'install.sh'

Case 'without questions' { $script:Yes = $true; $script:State = $NotShared } @()
Wants $Log 'install.sh --yes'; Never $Out '[y/N]'

Case 'a name' { $script:StationName = 'garden' } @()
Wants $Log 'install.sh --name garden'

# Looking changes nothing: nothing is asked, installed, shared or attached.
function Looked {
    Never $Log 'admin'; Never $Log 'winget'; Never $Log 'window'; Never $Out '[y/N]'
    Check ($Log -notmatch 'install\.sh(?! --check)') 'it installs'
}
Case 'look' { $script:Check = $true; $script:State = $Attached } @()
Looked; Wants $Log 'install.sh --check'; Check ($Code -eq 0) 'it failed'
Case 'look, and it finds something' { $script:Check = $true; $script:Result = 1 } @()
Looked; Wants $Out 'WSL does not have the HackRF'; Check ($Code -eq 1) "the code is $Code"
Case 'look, not shared' { $script:Check = $true; $script:Yes = $true; $script:State = $NotShared } @('y')
Looked; Wants $Log 'install.sh --check'
Case 'look, no usbipd' { $script:Check = $true; $script:Programs = @('wsl.exe', 'winget.exe') } @('y')
Looked; Wants $Log 'install.sh --check'; Never $Out 'starts without the HackRF'
Case 'look, no Docker' { $script:Check = $true; $script:Docker = $false; $script:Programs = @('wsl.exe', 'winget.exe') } @('y')
Looked; Check ($Code -ne 0) 'it says all is well'
Case 'look, no WSL' { $script:Check = $true; $script:Programs = @() } @('y')
Looked; Check ($Code -ne 0) 'it says all is well'

Never $Out 'starts without the HackRF'

# A window that WSL opened often has an old path, without the folder of usbipd-win.
$env:ProgramFiles = Join-Path ([IO.Path]::GetTempPath()) 'Program Files'
$folder = Join-Path $env:ProgramFiles 'usbipd-win'
Case 'an old path' { $env:Path = 'old' } @()
Check (($env:Path -split [IO.Path]::PathSeparator) -contains $folder) "the path is $env:Path"

if ($Failed) { exit 1 }
[Console]::WriteLine('All cases passed.')
