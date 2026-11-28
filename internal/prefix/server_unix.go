//go:build darwin || linux

package prefix

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/ToshihiroOgino/imectl/internal/tmuxctl"
)

// The socket must not sit in a shared directory, where another user could create it first or connect.
func socketDir() (string, error) {
	if d := os.Getenv("XDG_RUNTIME_DIR"); d != "" {
		return d, nil
	}
	d := filepath.Join(os.TempDir(), fmt.Sprintf("imectl-%d", os.Getuid()))
	if err := os.MkdirAll(d, 0o700); err != nil {
		return "", err
	}
	fi, err := os.Lstat(d)
	if err != nil {
		return "", err
	}
	if !fi.IsDir() || fi.Mode().Perm()&0o077 != 0 || !ownedByMe(fi) {
		return "", fmt.Errorf("%s is not a private directory", d)
	}
	return d, nil
}

func ownedByMe(fi os.FileInfo) bool {
	st, ok := fi.Sys().(*syscall.Stat_t)
	return ok && int(st.Uid) == os.Getuid()
}

func socketPath(socket string) (string, error) {
	d, err := socketDir()
	if err != nil {
		return "", err
	}
	name := "imectl-prefix"
	if socket != "" {
		name += "-" + socket
	}
	return filepath.Join(d, name+".sock"), nil
}

// Below the shortest sun_path (104 bytes on macOS, 108 on Linux), counting the terminating NUL.
const maxSocketPath = 104

func Serve(socket string) (stop func()) {
	path, err := socketPath(socket)
	if err == nil && len(path) >= maxSocketPath {
		err = fmt.Errorf("%s is too long for a Unix socket", path)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "imectl: prefix sessions run per key press:", err)
		return func() {}
	}
	os.Remove(path)
	l, err := net.Listen("unix", path)
	if err != nil {
		fmt.Fprintln(os.Stderr, "imectl: prefix sessions run per key press:", err)
		return func() {}
	}
	pool := &tmuxctl.Pool{Socket: socket}
	lookup := pool.Table(tmuxctl.SpawnTable(tmuxctl.Client{Socket: socket}))
	var closing atomic.Bool
	table := func(client string) (string, error) {
		if closing.Load() {
			return "", errors.New("watcher is stopping")
		}
		return lookup(client)
	}
	var sessions sync.WaitGroup
	accepted := make(chan struct{})
	go func() {
		defer close(accepted)
		for {
			conn, err := l.Accept()
			if err != nil {
				return
			}
			sessions.Add(1)
			go func() {
				defer sessions.Done()
				defer func() { recover() }()
				conn.SetReadDeadline(time.Now().Add(time.Second))
				line, err := bufio.NewReader(conn).ReadString('\n')
				conn.Close()
				if client := strings.TrimSpace(line); err == nil && client != "" {
					Session(client, table)
				}
			}()
		}
	}()
	return func() {
		l.Close()
		<-accepted
		closing.Store(true)
		done := make(chan struct{})
		go func() { sessions.Wait(); close(done) }()
		select {
		case <-done:
		case <-time.After(2 * time.Second):
		}
		pool.Close()
	}
}

func Notify(socket, client string) bool {
	path, err := socketPath(socket)
	if err != nil {
		return false
	}
	conn, err := net.DialTimeout("unix", path, 200*time.Millisecond)
	if err != nil {
		return false
	}
	defer conn.Close()
	conn.SetWriteDeadline(time.Now().Add(time.Second))
	_, err = io.WriteString(conn, client+"\n")
	return err == nil
}
