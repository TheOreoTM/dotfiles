# Setup fzf
# ---------
if [[ ! "$PATH" == */home/oreo/.fzf/bin* ]]; then
  PATH="${PATH:+${PATH}:}/home/oreo/.fzf/bin"
fi

eval "$(fzf --bash)"
