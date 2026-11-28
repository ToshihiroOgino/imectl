//go:build darwin || linux

package daemon

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ToshihiroOgino/imectl/internal/inputmode"
	"github.com/ToshihiroOgino/imectl/internal/tmuxctl"
)

const aliveInterval = 2 * time.Second

func acquireLock(path string) (*os.File, error) {
	for {
		lock, err := tryLock(path)
		if err != nil || lock == nil || isFileAt(lock, path) {
			return lock, err
		}
		lock.Close()
	}
}

func isFileAt(file *os.File, path string) bool {
	opened, err := file.Stat()
	if err != nil {
		return false
	}
	current, err := os.Stat(path)
	return err == nil && os.SameFile(opened, current)
}

func tryLock(path string) (*os.File, error) {
	lock, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		lock.Close()
		if errors.Is(err, syscall.EWOULDBLOCK) {
			return nil, nil
		}
		return nil, fmt.Errorf("flock: %w", err)
	}
	return lock, nil
}

func Watch(socket string) error {
	pid, err := serverPID(socket)
	if err != nil {
		return fmt.Errorf("find the tmux server: %w", err)
	}
	path, err := lockPath(pid)
	if err != nil {
		return err
	}
	lock, err := acquireLock(path)
	if err != nil || lock == nil {
		return err
	}
	defer lock.Close()
	defer os.Remove(path)

	defer serve(pid, socket)()
	tmux := tmuxctl.Client{Socket: socket}
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGHUP, syscall.SIGINT, syscall.SIGTERM)
	defer cancel()
	go func() {
		waitForExit(ctx, pid)
		cancel()
	}()
	last := ""
	for state := range inputmode.Watch(ctx) {
		if symbol := state.Symbol(); symbol != last && tmux.SetGlobalOption("@imectl", symbol) == nil {
			last = symbol
		}
	}
	return nil
}

func waitForExit(ctx context.Context, pid int) {
	ticker := time.NewTicker(aliveInterval)
	defer ticker.Stop()
	for processAlive(pid) {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
