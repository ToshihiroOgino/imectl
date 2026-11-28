package tmuxctl

import (
	"os/exec"
	"strings"
)

type Client struct {
	Socket string
}

func (c Client) Run(args ...string) (string, error) {
	if c.Socket != "" {
		args = append([]string{"-L", c.Socket}, args...)
	}
	cmd := exec.Command("tmux", args...)
	hideConsole(cmd)
	out, err := cmd.Output()
	return string(out), err
}

func (c Client) Sessions() ([]string, error) {
	out, err := c.Run("list-sessions", "-F", "#{session_name}")
	if err != nil {
		return nil, err
	}
	var names []string
	for _, line := range strings.Split(out, "\n") {
		if name := strings.TrimSpace(line); name != "" {
			names = append(names, name)
		}
	}
	return names, nil
}

// psmux runs one server per session, so -t is required and takes a session name, not a session_id.
func (c Client) SetOption(session, name, value string) {
	c.Run("set-option", "-t", session, "-g", name, value)
}
