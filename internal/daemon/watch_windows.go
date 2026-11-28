package daemon

import (
	"context"
	"errors"
	"fmt"
	"iter"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"github.com/ToshihiroOgino/imectl/internal/inputmode"
	"github.com/ToshihiroOgino/imectl/internal/tmuxctl"
)

const (
	sessionsInterval = time.Second
	sessionFormat    = "#{pid}\t#{session_attached}\t#{session_name}"
	maxListFailures  = 5
)

var createMutex = syscall.NewLazyDLL("kernel32.dll").NewProc("CreateMutexW")

type tmuxRunner func(args ...string) (string, error)

type psmuxSession struct {
	pid, name string
	attached  bool
}

func Watch(socket string) error {
	socket = namespace(socket)
	release, err := acquireMutex(`Local\imectl-watch-` + socket)
	if err != nil || release == nil {
		return err
	}
	defer release()
	for _, name := range []string{"TMUX", "PSMUX_SESSION", "PSMUX_SESSION_NAME", "PSMUX_TARGET_SESSION"} {
		os.Unsetenv(name)
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	follow := prefixFollower(func(name string) { followSession(socket, name) })
	return publishStates(inputmode.Watch(ctx), tmuxctl.Client{Socket: socket}.Run, sessionsInterval, follow)
}

func namespace(socket string) string {
	if socket == "default" {
		return ""
	}
	return socket
}

func acquireMutex(name string) (release func(), err error) {
	ptr, err := syscall.UTF16PtrFromString(name)
	if err != nil {
		return nil, err
	}
	handle, _, errno := createMutex.Call(0, 0, uintptr(unsafe.Pointer(ptr)))
	if handle == 0 {
		return nil, fmt.Errorf("create mutex: %w", errno)
	}
	release = func() { syscall.CloseHandle(syscall.Handle(handle)) }
	if errors.Is(errno, syscall.ERROR_ALREADY_EXISTS) {
		release()
		return nil, nil
	}
	return release, nil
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
