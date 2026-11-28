package tmuxctl

import (
	"context"
	"os/exec"
	"runtime"
	"time"
)

const commandTimeout = 5 * time.Second

var binary = func() string {
	if runtime.GOOS == "windows" {
		return "psmux"
	}
	return "tmux"
}()

type Client struct {
	Socket string
}

func (c Client) Run(args ...string) (string, error) {
	if c.Socket != "" {
		args = append([]string{"-L", c.Socket}, args...)
	}
	ctx, cancel := context.WithTimeout(context.Background(), commandTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, binary, args...)
	cmd.WaitDelay = time.Second
	out, err := cmd.Output()
	return string(out), err
}

func (c Client) SetGlobalOption(name, value string) error {
	_, err := c.Run("set-option", "-g", name, value)
	return err
}
