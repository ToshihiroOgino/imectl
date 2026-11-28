# imectl

Reads and switches the IME mode. Shows it in the tmux status bar, and switches to alphanumeric input while the tmux prefix is active and restores it afterwards.

The plugins download the binary of the release named in `version.txt` into `$XDG_DATA_HOME/imectl` (default `~/.local/share/imectl`) and verify its checksum. Set `IMECTL_BIN` to use another binary.

## tmux

Needs tmux 3.2 or later, curl and [TPM](https://github.com/tmux-plugins/tpm).

```tmux
set -g @plugin 'ToshihiroOgino/imectl'
set -ag status-right ' #{@imectl}'
```

Put it after the other plugins. Press `prefix + I` to install and `prefix + U` to update. A new watcher takes over after the tmux server restarts.

The plugin keeps your `prefix` key: it switches to alphanumeric input while the prefix is active and restores the mode afterwards. `#{@imectl}` shows `あ`, `A` or `?`.

The plugin sets `prefix` to `None`, so `#{client_prefix}` stays 0; use `#{==:#{client_key_table},prefix}` instead. `prefix2` is left as it is and does not switch the IME.

## Neovim

Switches to alphanumeric input outside Insert mode.

With `vim.pack` (Neovim 0.12 or later):

```lua
vim.pack.add({ "https://github.com/ToshihiroOgino/imectl" })
require("imectl").setup({ restore = false })
```

Update with `:lua vim.pack.update({ "imectl" })`, confirm with `:write`, then restart.

With [lazy.nvim](https://github.com/folke/lazy.nvim) (Neovim 0.10 or later):

```lua
{ "ToshihiroOgino/imectl", opts = { restore = false } }
```

| Option | Default | Description |
| --- | --- | --- |
| `restore` | `false` | Restore the previous mode on entering Insert mode. `vim.b.imectl_restore` overrides it per buffer. |

## Platforms

- Windows (`get` and `set` only; no tmux support)
- macOS
- Linux (fcitx5; needs fcitx5-remote and dbus-monitor)

## Development

### Build

```sh
make build
```

### Run

```sh
./bin/imectl            # print the mode once: ja, en or ? (same as `get`; `get -s` prints あ, A or ?)
./bin/imectl set en     # alphanumeric input
./bin/imectl set ja     # native (Japanese) input
./bin/imectl prefix CLIENT  # alphanumeric until the tmux client leaves the prefix table, then restore
./bin/imectl watch      # keep tmux @imectl updated
```

On Linux and macOS, `imectl prefix` hands the work to the running `imectl watch` over a Unix socket (`$XDG_RUNTIME_DIR/imectl-prefix-<server pid>.sock`, or a private `imectl-<uid>` directory under the temporary directory when it is unusable). The watcher keeps one `tmux -C` connection and asks it for the client's key table while the prefix is active, so no tmux process starts per poll. Without a watcher or a control connection, `imectl prefix` polls `tmux list-clients` itself.

### Layout

- `internal/inputmode`: reads, switches and watches the IME mode, one implementation per platform.
- `internal/tmuxctl`: runs tmux commands, per call (`Client`) or over one control-mode connection (`Pool`), and parses `list-clients`.
- `internal/daemon`: the watcher that keeps tmux `@imectl` updated, the prefix session, and the socket between them (Linux and macOS).
- `internal/cli`: the command line.
