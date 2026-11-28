//go:build darwin || linux

package daemon

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"time"

	"github.com/ToshihiroOgino/imectl/internal/inputmode"
	"github.com/ToshihiroOgino/imectl/internal/tmuxctl"
)

const (
	aliveInterval = 2 * time.Second
	maxFailures   = 3
)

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

func Watch(socket string) error {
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

	defer serve(socket)()
	tmux := tmuxctl.Client{Socket: socket}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		defer cancel()
		waitForServerExit(ctx, tmux)
	}()
	last := ""
	for state := range inputmode.Watch(ctx) {
		if symbol := state.Symbol(); symbol != last && tmux.SetGlobalOption("@imectl", symbol) == nil {
			last = symbol
		}
	}
	return nil
}

func waitForServerExit(ctx context.Context, tmux tmuxctl.Client) {
	ticker := time.NewTicker(aliveInterval)
	defer ticker.Stop()
	for failures := 0; failures < maxFailures; {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
		if tmux.Alive() {
			failures = 0
		} else {
			failures++
		}
	}
}
