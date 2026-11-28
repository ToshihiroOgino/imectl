package cli

import (
	"fmt"

	"github.com/ToshihiroOgino/imectl/internal/inputmode"
	"github.com/alecthomas/kong"
)

type root struct {
	Get getCmd `cmd:"" default:"withargs" help:"Print the mode: ja, en or ? (default command)."`
	Set setCmd `cmd:"" help:"Switch to alphanumeric (en) or native Japanese (ja) input."`
	tmuxCommands
	Help helpCmd `cmd:"" help:"Show help for imectl or a command."`
}

type helpCmd struct {
	Command []string `arg:"" optional:"" help:"Command to describe."`
}

func (c *helpCmd) Run(ctx *kong.Context) error {
	_, err := ctx.Kong.Parse(append(c.Command, "--help"))
	return err
}

type getCmd struct {
	Symbol bool `short:"s" help:"Print the status bar symbols あ or A instead of ja or en."`
}

func (c *getCmd) Run() error {
	state, err := inputmode.Get()
	if err != nil {
		return err
	}
	if c.Symbol {
		fmt.Print(state.Symbol())
	} else {
		fmt.Print(state)
	}
	return nil
}

type setCmd struct {
	Mode string `arg:"" enum:"en,ja" help:"en or ja."`
}

func (c *setCmd) Run() error {
	state := inputmode.Alnum
	if c.Mode == inputmode.Native.String() {
		state = inputmode.Native
	}
	return inputmode.Set(state)
}

func Run() error {
	ctx := kong.Parse(&root{},
		kong.Name("imectl"),
		kong.Description("Reads and switches the IME input mode of the foreground window."),
		kong.UsageOnError(),
	)
	return ctx.Run()
}
