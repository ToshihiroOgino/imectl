package cli

import (
	"fmt"

	"github.com/ToshihiroOgino/imectl/internal/inputmode"
	"github.com/ToshihiroOgino/imectl/internal/prefix"
	"github.com/ToshihiroOgino/imectl/internal/tmuxctl"
	"github.com/ToshihiroOgino/imectl/internal/watch"
	"github.com/alecthomas/kong"
)

type root struct {
	Get    getCmd    `cmd:"" default:"withargs" help:"Print the mode: ja, en or ? (default command)."`
	Set    setCmd    `cmd:"" help:"Switch to alphanumeric (en) or native Japanese (ja) input."`
	Prefix prefixCmd `cmd:"" help:"Switch to alphanumeric input until the tmux client leaves the prefix key table, then restore the mode."`
	Watch  watchCmd  `cmd:"" help:"Stay resident and keep the tmux user option @imectl of every session updated. On Linux and macOS, also run the sessions that the prefix command hands over."`
}

type getCmd struct {
	Symbol bool `short:"s" help:"Print the status bar symbols あ or A instead of ja or en."`
}

func (c *getCmd) Run() error {
	s, err := inputmode.State()
	if err != nil {
		return err
	}
	if !c.Symbol {
		switch s {
		case "あ":
			s = "ja"
		case "A":
			s = "en"
		}
	}
	fmt.Print(s)
	return nil
}

type setCmd struct {
	Mode string `arg:"" enum:"en,ja" help:"en or ja."`
}

func (c *setCmd) Run() error {
	return inputmode.Set(c.Mode == "ja")
}

type socketFlag struct {
	Socket string `short:"L" help:"tmux socket name (default socket if empty)."`
}

type prefixCmd struct {
	socketFlag
	Client string `arg:"" help:"tmux client name."`
}

func (c *prefixCmd) Run() error {
	// A running watcher does the work if there is one; it keeps a
	// single tmux connection instead of starting tmux per poll.
	if !prefix.Notify(c.Socket, c.Client) {
		prefix.Session(c.Client, tmuxctl.SpawnTable(tmuxctl.Client{Socket: c.Socket}))
	}
	return nil
}

type watchCmd struct {
	socketFlag
	ServerPID uint32 `name:"server-pid" hidden:""`
}

func (c *watchCmd) Run() error {
	return watch.Run(c.Socket, c.ServerPID)
}

func Run() error {
	ctx := kong.Parse(&root{},
		kong.Name("imectl"),
		kong.Description("Reads and switches the IME input mode of the foreground window."),
		kong.UsageOnError(),
	)
	return ctx.Run()
}
