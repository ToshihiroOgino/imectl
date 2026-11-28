#!/bin/sh
if ! bin=$("$(dirname -- "$0")/install.sh"); then
	tmux display-message "imectl: failed to install"
	exit 0
fi
"$bin" get >/dev/null 2>&1 || exit 0

tmux run-shell -b "'$bin' watch"

saved=$(tmux show-option -gqv @imectl-prefix)
key=$(tmux show-option -gv prefix)
if [ "$key" = None ]; then
	key=$saved
elif [ -n "$saved" ] && [ "$saved" != "$key" ]; then
	for table in root prefix copy-mode copy-mode-vi; do
		tmux unbind-key -T "$table" "$saved"
	done
fi
[ -n "$key" ] || exit 0

tmux set-option -g @imectl-prefix "$key"
tmux set-option -g prefix None
tmux bind-key "$key" send-keys "$key"
for table in root copy-mode copy-mode-vi; do
	tmux bind-key -T "$table" "$key" run-shell -b "'$bin' prefix \"#{client_name}\"" '\;' switch-client -T prefix
done
