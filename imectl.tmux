#!/bin/sh
dir=$(CDPATH='' cd -- "$(dirname -- "$0")" && pwd)
if "$dir/scripts/install.sh" --cached >/dev/null; then
	"$dir/scripts/tmux.sh"
else
	tmux run-shell -b "'$dir/scripts/tmux.sh'"
fi
