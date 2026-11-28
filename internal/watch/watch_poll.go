//go:build darwin || linux

package watch

import (
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"time"

	"github.com/ToshihiroOgino/imectl/internal/inputmode"
	"github.com/ToshihiroOgino/imectl/internal/prefix"
	"github.com/ToshihiroOgino/imectl/internal/tmuxctl"
)

const (
	pollInterval    = 100 * time.Millisecond
	sessionInterval = 2 * time.Second
	maxFailures     = 3
)

func pollWait(d time.Duration) string {
	state, _ := inputmode.State()
	time.Sleep(min(d, pollInterval))
	return state
}

func openLock(name string) (*os.File, error) {
	var dirs []string
	if exe, err := os.Executable(); err == nil {
		dirs = append(dirs, filepath.Dir(exe))
	}
	dirs = append(dirs, os.TempDir())
	var err error
	for _, d := range dirs {
		var f *os.File
		if f, err = os.OpenFile(filepath.Join(d, name+".lock"), os.O_CREATE|os.O_RDWR, 0o600); err == nil {
			return f, nil
		}
	}
	return nil, err
}

func runWatch(socket string, newWait func() func(d time.Duration) string) error {
	name := "imectl-watch"
	if socket != "" {
		name += "-" + socket
	}
	lock, err := openLock(name)
	if err != nil {
		return err
	}
	defer lock.Close()
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX); err != nil {
		return fmt.Errorf("flock: %w", err)
	}

	defer prefix.Serve(socket)()
	wait := newWait()
	tmux := tmuxctl.Client{Socket: socket}
	var last string
	failures := 0
	nextAlive := time.Now().Add(sessionInterval)
	for {
		state := wait(time.Until(nextAlive))
		if state != last && tmux.SetGlobalOption("@imectl", state) == nil {
			last = state
		}
		if now := time.Now(); now.After(nextAlive) {
			nextAlive = now.Add(sessionInterval)
			if tmux.Alive() {
				failures = 0
			} else if failures++; failures >= maxFailures {
				return nil
			}
		}
	}
}
