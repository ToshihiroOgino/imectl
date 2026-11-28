package tmuxctl

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCtlRunSkipsGreetingAndNotifications(t *testing.T) {
	sr, sw := io.Pipe()
	cr, cw := io.Pipe()
	c := newCtl(sr, cw)
	go func() {
		io.WriteString(sw, "%begin 1 1 0\n%end 1 1 0\n%session-changed $0 a\n")
		sc := bufio.NewScanner(cr)
		for sc.Scan() {
			if strings.HasPrefix(sc.Text(), "bad") {
				io.WriteString(sw, "%begin 2 2 1\nparse error\n%error 2 2 1\n")
				continue
			}
			io.WriteString(sw, "%output %1 xx\n%begin 2 2 1\nclient-1\troot\n%end 2 2 1\n")
		}
		io.WriteString(sw, "%exit\n")
		sw.Close()
	}()

	out, err := c.run("list-clients")
	if err != nil || out != "client-1\troot" {
		t.Fatalf("run = %q, %v", out, err)
	}
	if _, err := c.run("bad"); err == nil || !strings.Contains(err.Error(), "parse error") {
		t.Fatalf("error = %v, want the tmux error", err)
	}
	c.close()
	if _, err := c.run("list-clients"); err == nil {
		t.Error("run on a closed connection succeeded")
	}
	if c.alive() {
		<-c.done
	}
}

func TestCtlPoolWithRealTmux(t *testing.T) {
	if _, err := exec.LookPath("tmux"); err != nil {
		t.Skip("tmux not installed")
	}
	t.Setenv("TMUX", "")
	const sock = "imectl-go-test"
	tmux := Client{Socket: sock}
	if _, err := tmux.Run("-f", "/dev/null", "new-session", "-d", "-s", "t"); err != nil {
		t.Skipf("cannot start tmux: %v", err)
	}
	t.Cleanup(func() { tmux.Run("kill-server") })

	pool := &Pool{Socket: sock}
	defer pool.Close()
	table := pool.Table(func(string) (string, error) { return "", fmt.Errorf("fallback used") })
	out, err := pool.Run(`list-clients -F "` + ClientFormat + `"`)
	if err != nil || !strings.Contains(out, "\troot") {
		t.Fatalf("list-clients = %q, %v", out, err)
	}
	name, _, _ := strings.Cut(out, "\t")
	if got, err := table(name); err != nil || got != "root" {
		t.Errorf("table(%q) = %q, %v", name, got, err)
	}
	tmux.Run("kill-server")
	if _, err := table(name); err == nil || !strings.Contains(err.Error(), "fallback") {
		t.Errorf("after kill-server: err = %v, want the fallback", err)
	}
}

func TestCtlPoolWithTMUXSet(t *testing.T) {
	if _, err := exec.LookPath("tmux"); err != nil {
		t.Skip("tmux not installed")
	}
	t.Setenv("TMUX", "")
	const sock = "imectl-go-test2"
	tmux := Client{Socket: sock}
	if _, err := tmux.Run("-f", "/dev/null", "new-session", "-d", "-s", "t"); err != nil {
		t.Skipf("cannot start tmux: %v", err)
	}
	t.Cleanup(func() { tmux.Run("kill-server") })
	info, err := tmux.Run("display-message", "-p", "#{socket_path},#{pid},0")
	if err != nil {
		t.Fatal(err)
	}

	t.Setenv("TMUX", strings.TrimSpace(info))
	pool := &Pool{}
	defer pool.Close()
	out, err := pool.Run(`list-clients -F "` + ClientFormat + `"`)
	if err != nil || !strings.Contains(out, "\troot") {
		t.Fatalf("list-clients = %q, %v", out, err)
	}
}

func TestCtlPoolBacksOffAfterFailedDial(t *testing.T) {
	if _, err := exec.LookPath("tmux"); err != nil {
		t.Skip("tmux not installed")
	}
	t.Setenv("TMUX", "")
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", home)
	marker := filepath.Join(home, "server-started")
	if err := os.WriteFile(filepath.Join(home, ".tmux.conf"), []byte("run-shell 'touch "+marker+"'\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	pool := &Pool{Socket: "imectl-go-test-none"}
	if c := pool.get(); c != nil {
		t.Fatal("connected to a server that does not exist")
	}
	if _, err := os.Stat(marker); err == nil {
		t.Error("dialing started a tmux server")
	}
	if pool.retry.IsZero() {
		t.Error("no backoff after a failed dial")
	}
	start := time.Now()
	for i := 0; i < 100; i++ {
		pool.get()
	}
	if d := time.Since(start); d > time.Second {
		t.Errorf("get during the backoff took %v, it must not dial", d)
	}
}
