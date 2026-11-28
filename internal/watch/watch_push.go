package watch

import "github.com/ToshihiroOgino/imectl/internal/tmuxctl"

func push(c tmuxctl.Client, state string, known map[string]bool, all bool) map[string]bool {
	names, err := c.Sessions()
	if err != nil {
		return known
	}
	current := make(map[string]bool, len(names))
	for _, name := range names {
		if all || !known[name] {
			c.SetOption(name, "@imectl", state)
		}
		current[name] = true
	}
	return current
}
