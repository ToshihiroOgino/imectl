//go:build darwin || linux

package daemon

import (
	"os"
	"testing"
	"time"
)

func TestAcquireLockKeepsOneOwnerAndOneSuccessor(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	owner, err := acquireLock("t")
	if err != nil || owner == nil {
		t.Fatalf("owner = %v, %v", owner, err)
	}
	successor := make(chan *os.File)
	go func() {
		lock, err := acquireLock("t")
		if err != nil {
			t.Error(err)
		}
		successor <- lock
	}()
	time.Sleep(100 * time.Millisecond)
	if extra, err := acquireLock("t"); err != nil || extra != nil {
		t.Errorf("third watcher = %v, %v, want none", extra, err)
	}
	owner.Close()
	select {
	case lock := <-successor:
		if lock == nil {
			t.Fatal("successor got no lock")
		}
		lock.Close()
	case <-time.After(time.Second):
		t.Fatal("successor did not take over")
	}
}
