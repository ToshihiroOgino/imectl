#!/bin/sh
dir=$(CDPATH='' cd -- "$(dirname -- "$0")" && pwd)

if ! bin=$("$dir/scripts/install.sh"); then
	tmux display-message "imectl: failed to install"
	exit 0
fi
"$bin" get >/dev/null 2>&1 || exit 0

if [ "$(tmux show-option -gqv @imectl-watching)" != "$bin" ]; then
	tmux set-option -g @imectl-watching "$bin"
	tmux run-shell -b "'$bin' watch"
fi

saved=$(tmux show-option -gqv @imectl-prefix)
key=$(tmux show-option -gv prefix)
if [ "$key" = None ]; then
	key=$saved
elif [ -n "$saved" ] && [ "$saved" != "$key" ]; then
	tmux unbind-key -n "$saved"
	tmux unbind-key "$saved"
fi
[ -n "$key" ] || exit 0

tmux set-option -g @imectl-prefix "$key"
tmux set-option -g prefix None
tmux bind-key "$key" send-keys "$key"
tmux bind-key -n "$key" run-shell -b "'$bin' prefix \"#{client_name}\"" '\;' switch-client -T prefix
