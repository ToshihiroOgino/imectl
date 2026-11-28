//go:build darwin || linux

package daemon

import (
	"fmt"
	"os"
	"testing"
)

func TestInstanceName(t *testing.T) {
	dir := fmt.Sprintf("/tmp/tmux-%d", os.Getuid())
	cases := []struct {
		socket, env, want string
	}{
		{"", "", "x"},
		{"", dir + "/default,1,0", "x"},
		{"", dir + "/foo,1,0", "x-foo"},
		{"foo", "", "x-foo"},
		{"bar", dir + "/foo,1,0", "x-bar"},
	}
	for _, c := range cases {
		t.Setenv("TMUX", c.env)
		if got := instanceName("x", c.socket); got != c.want {
			t.Errorf("instanceName(%q) with TMUX=%q = %q, want %q", c.socket, c.env, got, c.want)
		}
	}
	t.Setenv("TMUX", "/a/default,1,0")
	a := instanceName("x", "")
	t.Setenv("TMUX", "/b/default,1,0")
	if b := instanceName("x", ""); a == b || a == "x" {
		t.Errorf("custom socket paths share a name: %q, %q", a, b)
	}
}
