//go:build darwin || linux

package daemon

import "testing"

func TestServerPIDFromEnv(t *testing.T) {
	t.Setenv("TMUX", "/tmp/tmux-1000/default,123,0")
	if pid, err := serverPID(""); err != nil || pid != 123 {
		t.Errorf("serverPID = %d, %v, want 123", pid, err)
	}
}
