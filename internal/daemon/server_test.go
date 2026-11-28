//go:build darwin || linux

package daemon

import (
	"os"
	"strings"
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

func TestSocketDirIsPrivateWithoutXDG(t *testing.T) {
	t.Setenv("XDG_RUNTIME_DIR", "")
	t.Setenv("TMPDIR", shortTempDir(t))
	d, err := socketDir()
	if err != nil {
		t.Fatal(err)
	}
	fi, err := os.Stat(d)
	if err != nil || fi.Mode().Perm()&0o077 != 0 {
		t.Errorf("%s: %v, mode %v", d, err, fi.Mode())
	}
}

func TestServeWithTooLongPathFallsBack(t *testing.T) {
	t.Setenv("XDG_RUNTIME_DIR", "/tmp/"+strings.Repeat("x", 120))
	serve(1, "t")()
}

func shortTempDir(t *testing.T) string {
	d, err := os.MkdirTemp("/tmp", "imectl")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(d) })
	return d
}
