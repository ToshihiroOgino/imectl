package tmuxctl

import (
	"fmt"
	"strings"
)

const ClientFormat = "#{client_name}\t#{client_key_table}"

type TableFunc func(client string) (string, error)

func SpawnTable(c Client) TableFunc {
	return func(client string) (string, error) {
		out, err := c.Run("list-clients", "-F", ClientFormat)
		if err != nil {
			return "", err
		}
		return TableOf(out, client)
	}
}

func TableOf(out, client string) (string, error) {
	if t, ok := ClientTable(out, client); ok {
		return t, nil
	}
	return "", fmt.Errorf("tmux client %q not found", client)
}

func ClientTable(out, client string) (string, bool) {
	for _, line := range strings.Split(out, "\n") {
		if name, table, ok := strings.Cut(strings.TrimSpace(line), "\t"); ok && name == client {
			return table, true
		}
	}
	return "", false
}
