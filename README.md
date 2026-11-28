# imectl

Reads and switches the IME mode. Shows it in the tmux status bar, and switches to alphanumeric input while the tmux prefix (Ctrl+b) is active and restores it afterwards.

## Build

```sh
make build
```

## Run

```sh
./bin/imectl            # print the mode once: ja, en or ? (same as `get`; `get -s` prints あ, A or ?)
./bin/imectl set en     # alphanumeric input
./bin/imectl set ja     # native (Japanese) input
./bin/imectl prefix CLIENT  # alphanumeric until the tmux client leaves the prefix table, then restore
./bin/imectl watch      # keep tmux @imectl updated
```

## tmux

```tmux
run-shell -b '/path/to/imectl watch'
set -g prefix None
bind C-b send-keys C-b
bind -n C-b run-shell -b '/path/to/imectl prefix "#{client_name}"' \; switch-client -T prefix
set -g status-right '#{@imectl}'
```

On Linux and macOS, `imectl prefix` hands the work to the running `imectl watch` over a Unix socket (`$XDG_RUNTIME_DIR/imectl-prefix[-socket].sock`, or a private `imectl-<uid>` directory under the temporary directory). The watcher keeps one `tmux -C` connection and asks it for the client's key table while the prefix is active, so no tmux process starts per poll. Without a watcher or a control connection, `imectl prefix` polls `tmux list-clients` itself.

## Layout

- `internal/inputmode`: reads, switches and watches the IME mode, one implementation per platform.
- `internal/tmuxctl`: runs tmux commands, per call (`Client`) or over one control-mode connection (`Pool`), and parses `list-clients`.
- `internal/daemon`: the watcher that keeps tmux `@imectl` updated, the prefix session, and the socket between them (Linux and macOS).
- `internal/cli`: the command line.

## Platforms

- Windows (`get` and `set` only; no tmux support)
- macOS
- Linux (fcitx5; needs fcitx5-remote and dbus-monitor)

tmux support needs tmux 3.2 or later.
