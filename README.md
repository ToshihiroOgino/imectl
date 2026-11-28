# imectl

IME の入力モードを読み取り、切り替えるツールです。tmux のステータスバーに状態を表示し、tmux の prefix 入力中は英数に切り替えて、終わったら元に戻します。

プラグインは `version.txt` に書かれた版のバイナリを Releases から取得し、チェックサムを検証して `$XDG_DATA_HOME/imectl` (未設定なら `~/.local/share/imectl`) に置きます。別のバイナリを使う場合は `IMECTL_BIN` を指定してください。

## tmux

tmux 3.2 以上、curl、[TPM](https://github.com/tmux-plugins/tpm) が必要です。

```tmux
set -g @plugin 'ToshihiroOgino/imectl'
set -ag status-right ' #{@imectl}'
```

他のプラグインより後に書いてください。`prefix + I` で導入、`prefix + U` で更新します。更新後の監視プロセス (`watch`) は、tmux サーバーの再起動後に入れ替わります。

`prefix` キーは設定したものをそのまま使います。prefix 入力中は英数に切り替え、終わったら元のモードに戻します。`#{@imectl}` には `あ`、`A`、`?` のいずれかが表示されます。

プラグインは `prefix` を `None` にするため、`#{client_prefix}` は常に 0 になります。代わりに `#{==:#{client_key_table},prefix}` を使ってください。`prefix2` は変更せず、IME も切り替えません。

## Neovim

Insert モード以外では英数に切り替えます。

`vim.pack` を使う場合 (Neovim 0.12 以上):

```lua
vim.pack.add({ "https://github.com/ToshihiroOgino/imectl" })
require("imectl").setup({ restore = false })
```

更新は `:lua vim.pack.update({ "imectl" })` を実行し、`:write` で確定してから再起動します。

[lazy.nvim](https://github.com/folke/lazy.nvim) を使う場合 (Neovim 0.10 以上):

```lua
{ "ToshihiroOgino/imectl", opts = { restore = false } }
```

| オプション | 既定値 | 説明 |
| --- | --- | --- |
| `restore` | `false` | Insert モードに入るときに直前のモードへ戻します。`vim.b.imectl_restore` でバッファごとに上書きできます。 |

## 対応環境

- Windows (`get` と `set` のみ。tmux には対応しません)
- macOS
- Linux (fcitx5。`fcitx5-remote` と `dbus-monitor` が必要)

## 開発

### ビルド

```sh
make build
```

### 実行

```sh
./bin/imectl                # 現在のモードを表示: ja, en, ? (`get` と同じ。`get -s` は あ, A, ?)
./bin/imectl set en         # 英数入力
./bin/imectl set ja         # 日本語入力
./bin/imectl prefix CLIENT  # tmux クライアントが prefix テーブルを抜けるまで英数にして、元に戻す
./bin/imectl watch          # tmux の @imectl を更新し続ける
```

Linux と macOS では、`imectl prefix` は Unix ソケット経由で実行中の `imectl watch` に処理を任せます。ソケットは `$XDG_RUNTIME_DIR/imectl-prefix-<サーバーPID>.sock` で、`XDG_RUNTIME_DIR` が使えない場合は一時ディレクトリ配下の専用ディレクトリ `imectl-<uid>` に作ります。`watch` は `tmux -C` の接続を 1 つ保ち、prefix 入力中はそこからキーテーブルを確認するため、確認のたびに tmux のプロセスは起動しません。`watch` や制御接続がない場合は、`imectl prefix` が自分で `tmux list-clients` を繰り返し実行します。

### 構成

- `internal/inputmode`: IME のモードの読み取り、切り替え、監視。実装はプラットフォームごと
- `internal/tmuxctl`: tmux コマンドの実行 (都度実行の `Client` と、制御モード接続を使う `Pool`) と、`list-clients` の解析
- `internal/daemon`: tmux の `@imectl` を更新する監視プロセス、prefix の処理、両者をつなぐソケット (Linux と macOS)
- `internal/cli`: コマンドライン
