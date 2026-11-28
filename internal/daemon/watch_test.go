//go:build darwin || linux

package daemon

import (
	"context"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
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
	start := time.Now()
	waitForExit(ctx, cmd.Process.Pid)
	if ctx.Err() != nil {
		t.Errorf("still waiting after %v", time.Since(start))
	}
}
