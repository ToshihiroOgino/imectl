//go:build darwin || linux

package daemon

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/ToshihiroOgino/imectl/internal/tmuxctl"
)

func TestAcquireLockAllowsOneOwner(t *testing.T) {
	path := filepath.Join(t.TempDir(), "t.lock")
	owner, err := acquireLock(path)
	if err != nil || owner == nil {
		t.Fatalf("owner = %v, %v", owner, err)
	}
	defer owner.Close()
	if extra, err := acquireLock(path); err != nil || extra != nil {
		t.Errorf("second watcher = %v, %v, want none", extra, err)
	}
}

func TestWaitForExit(t *testing.T) {
	cmd := exec.Command("sleep", "0.1")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	go cmd.Wait()
	ctx, cancel := context.WithTimeout(context.Background(), 3*aliveInterval)
	defer cancel()
	waitForExit(ctx, cmd.Process.Pid)
	if ctx.Err() != nil {
		t.Error("still waiting after the process exited")
	}
}

func TestAcquireLockRejectsRemovedFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "t.lock")
	stale, err := tryLock(path)
	if err != nil || stale == nil {
		t.Fatalf("lock = %v, %v", stale, err)
	}
	defer stale.Close()
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if isFileAt(stale, path) {
		t.Error("a removed lock file counts as current")
	}
}

func TestWatchRunsOncePerServerAndCleansUp(t *testing.T) {
	if runtime.GOOS == "darwin" {
		t.Skip("the input source API needs the main thread")
	}
	if _, err := exec.LookPath("tmux"); err != nil {
		t.Skip("tmux not installed")
	}
	dir := shortTempDir(t)
	t.Setenv("XDG_RUNTIME_DIR", dir)
	t.Setenv("TMUX", "")
	const sock = "imectl-go-test-watch"
	tmux := tmuxctl.Client{Socket: sock}
	if _, err := tmux.Run("-f", "/dev/null", "new-session", "-d", "-s", "t"); err != nil {
		t.Skipf("cannot start tmux: %v", err)
	}
	t.Cleanup(func() { tmux.Run("kill-server") })
	pid, err := serverPID(sock)
	if err != nil {
		t.Fatal(err)
	}

	first := make(chan error, 1)
	go func() { first <- Watch(sock) }()
	path, err := socketPath(pid)
	if err != nil {
		t.Fatal(err)
	}
	for deadline := time.Now().Add(2 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		if _, err := os.Stat(path); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the watcher did not start")
		}
	}

	second := make(chan error, 1)
	go func() { second <- Watch(sock) }()
	select {
	case err := <-second:
		if err != nil {
			t.Errorf("second watcher: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("the second watcher did not exit")
	}

	tmux.Run("kill-server")
	select {
	case err := <-first:
		if err != nil {
			t.Errorf("watcher: %v", err)
		}
	case <-time.After(3 * aliveInterval):
		t.Fatal("the watcher outlived its server")
	}
	if left, err := os.ReadDir(dir); err != nil || len(left) != 0 {
		t.Errorf("left behind: %v, %v", left, err)
	}
}
