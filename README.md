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
# Hide the Windows taskbar (YASB replaces it); -Show / -Unregister to undo
New-Item -ItemType Directory -Force "$HOME\.config\journeys-edge" | Out-Null
Copy-Item "\\wsl.localhost\Ubuntu\home\oreo\dotfiles\windows\hide-taskbar.ps1" "$HOME\.config\journeys-edge\" -Force
powershell -ExecutionPolicy Bypass -File "$HOME\.config\journeys-edge\hide-taskbar.ps1" -Register
# VS Code theme (unpacked extension), then pick "Journey's Edge" in Ctrl+K Ctrl+T
Copy-Item "\\wsl.localhost\Ubuntu\home\oreo\dotfiles\windows\vscode-theme" "$HOME\.vscode\extensions\theoreotm.journeys-edge-theme-0.1.0" -Recurse -Force
# Starship prompt for PowerShell
Copy-Item "\\wsl.localhost\Ubuntu\home\oreo\dotfiles\starship\starship.toml" "$HOME\.config\starship.toml" -Force
```

## Saving changes

Run `dotsave` (alias for `scripts/dotsave`) to pick changed files with fzf, check them for secrets, commit and push. `dotsave -a` takes everything, `-m "msg"` sets the message, `-n` skips the push.

See [`packages.txt`](packages.txt) for tools to install on a new machine.
