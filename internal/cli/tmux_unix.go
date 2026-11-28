//go:build darwin || linux

package cli

import "github.com/ToshihiroOgino/imectl/internal/daemon"

type tmuxCommands struct {
	Prefix prefixCmd `cmd:"" help:"Switch to alphanumeric input until the tmux client leaves the prefix key table, then restore the mode."`
	Watch  watchCmd  `cmd:"" help:"Stay resident, keep the tmux user option @imectl updated, and run the sessions that the prefix command hands over."`
}

type prefixCmd struct {
	socketFlag
	Client string `arg:"" help:"tmux client name."`
}

func (c *prefixCmd) Run() error {
	daemon.Prefix(c.Socket, c.Client)
	return nil
}
