# Journey's Edge — keep the Windows taskbar hidden (YASB replaces it).
#   .\hide-taskbar.ps1 -Register     build TaskbarHider.exe, start it now and at every login
#   .\hide-taskbar.ps1 -Unregister   stop it, remove the login task, bring the taskbar back
# The Win key still opens Start.

param([switch]$Register, [switch]$Unregister)

$Dir      = Join-Path $HOME ".config\journeys-edge"
$Exe      = Join-Path $Dir "TaskbarHider.exe"
$Src      = Join-Path $Dir "TaskbarHider.cs"
$TaskName = "Journey's Edge Hide Taskbar"

if ($Unregister) {
    Unregister-ScheduledTask -TaskName $TaskName -Confirm:$false -ErrorAction SilentlyContinue
    if (Test-Path $Exe) { & $Exe --stop }
    Write-Host "Stopped the taskbar hider and removed '$TaskName'. Taskbar is back."
    return
}

if ($Register) {
    $csc = Join-Path $env:WINDIR "Microsoft.NET\Framework64\v4.0.30319\csc.exe"
    if (-not (Test-Path $csc)) { throw "C# compiler not found at $csc" }
    if (Test-Path $Exe) { & $Exe --stop; Start-Sleep -Milliseconds 300 }
    & $csc /nologo /target:winexe /optimize+ "/out:$Exe" $Src
    if ($LASTEXITCODE -ne 0) { throw "Build failed." }

    $action   = New-ScheduledTaskAction -Execute $Exe
    $trigger  = New-ScheduledTaskTrigger -AtLogOn -User $env:USERNAME
    $settings = New-ScheduledTaskSettingsSet -AllowStartIfOnBatteries -DontStopIfGoingOnBatteries `
        -ExecutionTimeLimit ([TimeSpan]::Zero) -MultipleInstances IgnoreNew
    Register-ScheduledTask -TaskName $TaskName -Action $action -Trigger $trigger -Settings $settings `
        -Description "Keeps the Windows taskbar hidden for the YASB bar." -Force | Out-Null

    Start-Process $Exe
    Write-Host "Built $Exe, registered '$TaskName', and started it. Taskbar hidden."
    return
}

Write-Host "Use -Register or -Unregister."
