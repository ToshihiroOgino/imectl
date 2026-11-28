package tmuxctl

import "os/exec"

type Client struct {
	Socket string
}

func (c Client) Run(args ...string) (string, error) {
	if c.Socket != "" {
		args = append([]string{"-L", c.Socket}, args...)
	}
	cmd := exec.Command("tmux", args...)
	out, err := cmd.Output()
	return string(out), err
}

func (c Client) SetGlobalOption(name, value string) error {
	_, err := c.Run("set-option", "-g", name, value)
	return err
}
