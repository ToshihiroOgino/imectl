//go:build darwin || linux || windows

package cli

import "github.com/ToshihiroOgino/imectl/internal/daemon"

type socketFlag struct {
	Socket string `short:"L" help:"tmux or psmux socket name (default socket if empty)."`
}

type watchCmd struct {
	socketFlag
}

func (c *watchCmd) Run() error {
	return daemon.Watch(c.Socket)
}
