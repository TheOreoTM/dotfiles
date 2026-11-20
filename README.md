# dotfiles

Shell, prompt, git and editor config.

```sh
git clone https://github.com/TheOreoTM/dotfiles ~/dotfiles
cd ~/dotfiles
./install.sh --dry-run   # preview
./install.sh             # symlink; existing files go to ~/.dotfiles-backup/<timestamp>/
```

| Repo path | Linked to |
|---|---|
| `zsh/zshrc`, `zsh/fzf.zsh` | `~/.zshrc`, `~/.fzf.zsh` |
| `bash/bashrc`, `bash/profile`, `bash/fzf.bash` | `~/.bashrc`, `~/.profile`, `~/.fzf.bash` |
| `git/gitconfig`, `git/ignore` | `~/.gitconfig`, `~/.config/git/ignore` |
| `starship/starship.toml` | `~/.config/starship.toml` |
| `gh/config.yml` | `~/.config/gh/config.yml` |
| `htop/htoprc` | `~/.config/htop/htoprc` |
| `vscode/keybindings.json` | `~/.config/Code/User/keybindings.json` |
| `yarn/yarnrc.yml` | `~/.yarnrc.yml` |

Private or machine-specific aliases and env vars go in `~/.zshrc.local`, which `.zshrc` sources and git doesn't track.

## Windows side (Journey's Edge rice)

Windows apps can't follow symlinks into WSL, so these are copied, not linked. From PowerShell:

```powershell
# YASB bar
New-Item -ItemType Directory -Force "$HOME\.config\yasb" | Out-Null
Copy-Item "\\wsl.localhost\Ubuntu\home\oreo\dotfiles\windows\yasb\*" "$HOME\.config\yasb\" -Force
# Flow Launcher theme
Copy-Item "\\wsl.localhost\Ubuntu\home\oreo\dotfiles\windows\flow-launcher\*.xaml" "$env:APPDATA\FlowLauncher\Themes\" -Force
# Hide the Windows taskbar: see windows/windhawk/README.md (auto-hide + Taskbar Styler + taskbar height 2)
# VS Code theme, then pick "Journey's Edge" with Ctrl+K Ctrl+T
code --install-extension "\\wsl.localhost\Ubuntu\home\oreo\dotfiles\windows\vscode-theme\journeys-edge-theme.vsix" --force
# Starship prompt for PowerShell
Copy-Item "\\wsl.localhost\Ubuntu\home\oreo\dotfiles\starship\starship.toml" "$HOME\.config\starship.toml" -Force
```

## Launch hotkeys (PowerToys Keyboard Manager → Remap a shortcut → Run Program, "If running: Start another", window: Normal)

| keys | app | arguments |
|---|---|---|
| Ctrl+Alt+T | `%LOCALAPPDATA%\Microsoft\WindowsApps\wt.exe` | |
| Ctrl+Alt+C | `%LOCALAPPDATA%\Microsoft\WindowsApps\wt.exe` | `-p "Claude Code"` (Terminal profile running `wsl.exe -d Ubuntu --cd ~ -- env JE_CCODE=1 zsh -i` → `ccode` picker) |
| Ctrl+Alt+V | `%LOCALAPPDATA%\Programs\Microsoft VS Code\Code.exe` | |
| Ctrl+Alt+A | `%LOCALAPPDATA%\Microsoft\WindowsApps\claude-desktop.exe` (Store install; never use the versioned `Program Files\WindowsApps\Claude_5.x…` path) | |
| Ctrl+Alt+Z | `C:\Program Files\Zen Browser\zen.exe` | |
| Ctrl+Alt+D | `%LOCALAPPDATA%\Discord\Update.exe` | `--processStart Discord.exe` |

Tray apps (Discord, Claude): use "If running: Start another" — "Show window" does nothing when the window is closed to the tray, and these apps hand a second launch to the running copy anyway.

Windows won't put a new window over a full-screen app, so over a game/F11 window they open behind. Don't set PowerToys' window option to Maximized for wt.exe: it opens invisible windows that pile up and keep WSL awake.

## edge — the dotfiles CLI

`edge` (Go + Charm, source in `tools/edge`) does the day-to-day: run `edge` for a menu, or

| command | what it does |
|---|---|
| `edge status` | unsaved changes, unpushed commits, Windows copies that are out of date |
| `edge save` | pick changes, scan for secrets, commit and push (`-a` all, `-m "msg"`, `-n` no push) |
| `edge pull` | pull, link anything new, reload zsh, offer a Windows sync, rebuild itself if its code changed |
| `edge sync` | copy Windows-side configs (YASB, Flow, Starship, Zen, Spicetify, VS Code) and apply them (`-n` dry run) |
| `edge update` | apt, starship, spicetify (+ re-apply theme), winget, edge itself |
| `edge doctor` | tools, links, Windows copies, wallpapers, boot-unsafe Windhawk rules |
| `edge atlas` | `git pull` the dotfiles on the server (`edge atlas ssh` to log in; host from `EDGE_ATLAS`, default `atlas`) |
| `edge link` | create missing symlinks from the `LINKS` list in install.sh |

Build / install: `go build -C ~/dotfiles/tools/edge -o ~/.local/bin/edge .` (after that, `edge update` → edge rebuilds it).
`dotsave` is now an alias for `edge save`.

See [`packages.txt`](packages.txt) for tools to install on a new machine.
