package daemon

import (
	"errors"
	"fmt"
	"iter"
	"strings"
	"time"

	"github.com/ToshihiroOgino/imectl/internal/inputmode"
)

const (
	sessionFormat   = "#{pid}\t#{session_attached}\t#{session_name}"
	maxListFailures = 5
)

var errNoClient = errors.New("no client is attached")

type tmuxRunner func(args ...string) (string, error)

type psmuxSession struct {
	pid, name string
	attached  bool
}

func publishStates(states iter.Seq[inputmode.State], tmux tmuxRunner, listInterval time.Duration, onList func([]psmuxSession)) error {
	publish := publisher(tmux)
	var sessions []psmuxSession
	var listed time.Time
	failures := 0
	known := inputmode.Unknown
	for state := range states {
		if time.Since(listed) >= listInterval {
			listed = time.Now()
			if next, err := listSessions(tmux); err == nil {
				sessions, failures = next, 0
				onList(sessions)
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

func listSessions(tmux tmuxRunner) ([]psmuxSession, error) {
	out, err := tmux("list-sessions", "-F", sessionFormat)
	if err != nil {
		return nil, err
	}
	var sessions []psmuxSession
	for _, line := range strings.FieldsFunc(out, func(r rune) bool { return r == '\r' || r == '\n' }) {
		if f := strings.SplitN(line, "\t", 3); len(f) == 3 {
			sessions = append(sessions, psmuxSession{pid: f[0], name: f[2], attached: f[1] != "0"})
		}
	}
	return sessions, nil
}

func publisher(tmux tmuxRunner) func(symbol string, sessions []psmuxSession) {
	type server struct{ pid, name string }
	published := map[server]string{}
	return func(symbol string, sessions []psmuxSession) {
		next := make(map[server]string, len(sessions))
		for _, s := range sessions {
			key := server{s.pid, s.name}
			if published[key] != symbol {
				if _, err := tmux("set-option", "-g", "-t", s.name, "@imectl", symbol); err != nil {
					continue
				}
			}
			next[key] = symbol
		}
		published = next
	}
}
