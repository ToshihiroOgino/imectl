package daemon

import (
	"fmt"
	"os"
	"testing"
)

func TestAcquireMutexAllowsOneOwner(t *testing.T) {
	name := fmt.Sprintf(`Local\imectl-test-%d`, os.Getpid())
	release, err := acquireMutex(name)
	if err != nil || release == nil {
		t.Fatalf("owner = %v", err)
	}
	if extra, err := acquireMutex(name); err != nil || extra != nil {
		t.Errorf("second watcher got the mutex, %v", err)
	}
	release()
	again, err := acquireMutex(name)
	if err != nil || again == nil {
		t.Fatalf("not released: %v", err)
	}
	again()
}

func TestNamespace(t *testing.T) {
	for socket, want := range map[string]string{"": "", "default": "", "work": "work"} {
		if got := namespace(socket); got != want {
			t.Errorf("namespace(%q) = %q, want %q", socket, got, want)
		}
	}
}
