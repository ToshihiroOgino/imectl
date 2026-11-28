package daemon

import (
	"fmt"
	"iter"
	"strings"
	"time"

	"github.com/ToshihiroOgino/imectl/internal/inputmode"
)

const (
	sessionFormat   = "#{pid}\t#{session_name}"
	maxListFailures = 5
)

type tmuxRunner func(args ...string) (string, error)

func publishStates(states iter.Seq[inputmode.State], tmux tmuxRunner, listInterval time.Duration) error {
	publish := publisher(tmux)
	var sessions []string
	var listed time.Time
	failures := 0
	known := inputmode.Unknown
	for state := range states {
		if time.Since(listed) >= listInterval {
			listed = time.Now()
			if next, err := listSessions(tmux); err == nil {
				sessions, failures = next, 0
			} else if failures++; failures >= maxListFailures {
				return fmt.Errorf("list the psmux sessions: %w", err)
			}
		}
		if state != inputmode.Unknown {
			known = state
		}
		publish(known.Symbol(), sessions)
	}
	return nil
}

func listSessions(tmux tmuxRunner) ([]string, error) {
	out, err := tmux("list-sessions", "-F", sessionFormat)
	if err != nil {
		return nil, err
	}
	return strings.FieldsFunc(out, func(r rune) bool { return r == '\r' || r == '\n' }), nil
}

func publisher(tmux tmuxRunner) func(symbol string, sessions []string) {
	published := map[string]string{}
	return func(symbol string, sessions []string) {
		next := make(map[string]string, len(sessions))
		for _, session := range sessions {
			if published[session] != symbol {
				_, name, _ := strings.Cut(session, "\t")
				if _, err := tmux("set-option", "-g", "-t", name, "@imectl", symbol); err != nil {
					continue
				}
			}
			next[session] = symbol
		}
		published = next
	}
}
