# imectl

IME の入力モードを読み取り、自動で切り替える tmux, Neovim のプラグインです。

| Before                                      | After                                      |
| ------------------------------------------- | ------------------------------------------ |
| ![imectl なしの tmux](img/tmux_default.gif) | ![imectl ありの tmux](img/tmux_imectl.gif) |

## 対応環境

- Windows
- macOS
- Linux (`fcitx5-remote` と `dbus-monitor` が必要)

## tmux / psmux

- ステータスバーにIMEのモードを表示する
- コマンド入力中は半角英数入力に切り替え、終わったら元に戻す

tmux ([TPM](https://github.com/tmux-plugins/tpm)、tmux 3.2 以上):

このプラグインの有効化は `prefix` を参照または設定するプラグインよりも後に書いてください。

```tmux
set -g @plugin 'ToshihiroOgino/imectl'
set -ag status-right ' #{@imectl}'
# Neovim フォーカス時の IME 切り替えに必要
set -g focus-events on
```

psmux ([ppm](https://github.com/psmux/psmux-plugins/tree/main/ppm)、Windows):

```tmux
set -g @plugin 'ToshihiroOgino/imectl'
set -ag status-right ' #{@imectl}'
# Neovim フォーカス時の IME 切り替えに必要
set -g focus-events on
```

## Neovim

- Insert モードを抜けると半角英数入力に切り替える
- コマンドラインの出入りで半角英数入力に切り替える
- Normal モードで `Esc` を押すと半角英数入力に切り替える
- フォーカス時に半角英数入力に切り替える (Insert モードなどを除く)

`vim.pack`:

```lua
vim.pack.add({ "https://github.com/ToshihiroOgino/imectl" })
require("imectl").setup()
```

[lazy.nvim](https://github.com/folke/lazy.nvim):

```lua
{ "ToshihiroOgino/imectl", opts = {} }
```

| オプション     | 既定値  | 説明                                                 |
| -------------- | ------- | ---------------------------------------------------- |
| `restore`      | `false` | Insert モードに戻るとき、直前の IME の状態を復元する |
| `focus_gained` | `true`  | フォーカス時に英数にする                             |
| `normal_esc`   | `true`  | Normal モードで `Esc` を押したときに英数にする       |
