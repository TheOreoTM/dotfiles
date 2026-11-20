# Journey's Edge launch hotkeys (Windows built-in Start-menu shortcut keys).
# PowerToys "Run program" opens apps behind the current window (Windows focus rules);
# shortcut keys are handled by Explorer, so the app comes to the front.
# Run from PowerShell:  powershell -ExecutionPolicy Bypass -File \\wsl.localhost\Ubuntu\home\oreo\dotfiles\windows\hotkeys.ps1
# Undo: delete the "Journey's Edge" folder in Start menu > Programs.
$dir = "$env:APPDATA\Microsoft\Windows\Start Menu\Programs\Journey's Edge"
New-Item -ItemType Directory -Force $dir | Out-Null
$sh = New-Object -ComObject WScript.Shell
$wt = "$env:LOCALAPPDATA\Microsoft\WindowsApps\wt.exe"
function New-Hotkey($name, $target, $arguments, $key) {
  $s = $sh.CreateShortcut("$dir\$name.lnk")
  $s.TargetPath = $target; $s.Arguments = $arguments; $s.Hotkey = $key; $s.Save()
}
New-Hotkey "Terminal"    $wt '' "Ctrl+Alt+T"
New-Hotkey "Claude Code" $wt '-p "Claude Code"' "Ctrl+Alt+C"   # needs the "Claude Code" Terminal profile
New-Hotkey "VS Code"     "$env:LOCALAPPDATA\Programs\Microsoft VS Code\Code.exe" '' "Ctrl+Alt+V"
Write-Host "Hotkeys: Ctrl+Alt+T terminal, Ctrl+Alt+C Claude Code, Ctrl+Alt+V VS Code"
