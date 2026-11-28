package tmuxctl

import (
	"fmt"
	"strings"
)

const clientFormat = "#{client_name}\t#{client_key_table}"

type TableFunc func(client string) (string, error)

func SpawnTable(c Client) TableFunc {
	return func(client string) (string, error) {
		out, err := c.Run("list-clients", "-F", clientFormat)
		if err != nil {
			return "", err
		}
		return tableOf(out, client)
	}
}

func tableOf(out, client string) (string, error) {
	for _, line := range strings.Split(out, "\n") {
		if name, table, ok := strings.Cut(strings.TrimSpace(line), "\t"); ok && name == client {
			return table, nil
		}
	}
	return "", fmt.Errorf("tmux client %q not found", client)
}
