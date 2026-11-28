//go:build darwin || linux

package daemon

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNotifyWithoutServer(t *testing.T) {
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir())
	if notify(1, "client-1") {
		t.Error("Notify succeeded with no server")
	}
}

func TestServeCreatesAndRemovesSocket(t *testing.T) {
	t.Setenv("XDG_RUNTIME_DIR", shortTempDir(t))
	stop := serve(1, "t")
	path, err := socketPath(1)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("socket not created: %v", err)
	}
	stop()
	if _, err := os.Stat(path); err == nil {
		t.Error("socket left behind after stop")
	}
}

func TestRuntimeDirIsPrivateWithoutXDG(t *testing.T) {
	t.Setenv("XDG_RUNTIME_DIR", "")
	t.Setenv("TMPDIR", shortTempDir(t))
	d, err := runtimeDir()
	if err != nil {
		t.Fatal(err)
	}
	fi, err := os.Stat(d)
	if err != nil || fi.Mode().Perm()&0o077 != 0 {
		t.Errorf("%s: %v, mode %v", d, err, fi.Mode())
	}
}

func TestRuntimeDirSkipsUnusableXDG(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing")
	t.Setenv("XDG_RUNTIME_DIR", missing)
	t.Setenv("TMPDIR", shortTempDir(t))
	if d, err := runtimeDir(); err != nil || d == missing {
		t.Errorf("runtimeDir = %q, %v", d, err)
	}
}

func shortTempDir(t *testing.T) string {
	d, err := os.MkdirTemp("/tmp", "imectl")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(d) })
	return d
}
