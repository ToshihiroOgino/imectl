#!/bin/sh
dir=$(CDPATH='' cd -- "$(dirname -- "$0")" && pwd)
tmux run-shell -b "'$dir/scripts/tmux.sh'"
