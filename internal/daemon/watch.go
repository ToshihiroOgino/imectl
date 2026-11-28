//go:build darwin || linux

package daemon

import (
	"context"
	"errors"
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
	data := os.Getenv("XDG_DATA_HOME")
	if data == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, err
		}
		data = filepath.Join(home, ".local", "share")
	}
	dir := filepath.Join(data, "imectl")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	return os.OpenFile(filepath.Join(dir, name+".lock"), os.O_CREATE|os.O_RDWR, 0o600)
}

func acquireLock(name string) (*os.File, error) {
	next, err := openLock(name + "-next")
	if err != nil {
		return nil, err
	}
	defer next.Close()
	if err := syscall.Flock(int(next.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		if errors.Is(err, syscall.EWOULDBLOCK) {
			return nil, nil
		}
		return nil, fmt.Errorf("flock: %w", err)
	}
	lock, err := openLock(name)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX); err != nil {
		lock.Close()
		return nil, fmt.Errorf("flock: %w", err)
	}
	return lock, nil
}

func Watch(socket string) error {
	lock, err := acquireLock(instanceName("imectl-watch", socket))
	if err != nil || lock == nil {
		return err
	}
	defer lock.Close()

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
