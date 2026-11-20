#!/usr/bin/env bash
# Symlink dotfiles into place. Existing files are backed up, not overwritten.
# Usage: ./install.sh [--dry-run]
set -euo pipefail

DOTFILES="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
BACKUP_DIR="$HOME/.dotfiles-backup/$(date +%Y%m%d-%H%M%S)"
DRY_RUN=0
[[ "${1:-}" == "--dry-run" ]] && DRY_RUN=1

# repo path -> target path
LINKS=(
  "zsh/zshrc|$HOME/.zshrc"
  "zsh/fzf.zsh|$HOME/.fzf.zsh"
  "bash/bashrc|$HOME/.bashrc"
  "bash/profile|$HOME/.profile"
  "bash/fzf.bash|$HOME/.fzf.bash"
  "git/gitconfig|$HOME/.gitconfig"
  "git/ignore|$HOME/.config/git/ignore"
  "starship/starship.toml|$HOME/.config/starship.toml"
  "fastfetch/config.jsonc|$HOME/.config/fastfetch/config.jsonc"
  "fastfetch/logo.txt|$HOME/.config/fastfetch/logo.txt"
  "btop/journeys-edge.theme|$HOME/.config/btop/themes/journeys-edge.theme"
  "gh/config.yml|$HOME/.config/gh/config.yml"
  "htop/htoprc|$HOME/.config/htop/htoprc"
  "vscode/keybindings.json|$HOME/.config/Code/User/keybindings.json"
  "yarn/yarnrc.yml|$HOME/.yarnrc.yml"
)

run() {
  if (( DRY_RUN )); then echo "  [dry-run] $*"; else "$@"; fi
}

for entry in "${LINKS[@]}"; do
  src="$DOTFILES/${entry%%|*}"
  dst="${entry##*|}"

  if [[ -L "$dst" && "$(readlink "$dst")" == "$src" ]]; then
    echo "ok       $dst"
    continue
  fi

  run mkdir -p "$(dirname "$dst")"

  if [[ -e "$dst" || -L "$dst" ]]; then
    rel="${dst#"$HOME"/}"
    run mkdir -p "$BACKUP_DIR/$(dirname "$rel")"
    run mv "$dst" "$BACKUP_DIR/$rel"
    echo "backup   $dst -> $BACKUP_DIR/$rel"
  fi

  run ln -s "$src" "$dst"
  echo "link     $dst -> $src"
done

if [[ ! -f "$HOME/.zshrc.local" ]]; then
  echo
  echo "Note: put machine-specific or private aliases/env in ~/.zshrc.local (untracked)."
fi
