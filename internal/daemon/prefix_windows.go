package daemon

import (
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/ToshihiroOgino/imectl/internal/tmuxctl"
)

const prefixClients = `list-clients -F "#{client_control_mode} #{client_key_table}"`

var errNoClient = errors.New("no client is attached")

func prefixFollower(follow func(name string)) func([]psmuxSession) {
	var mu sync.Mutex
	following := map[string]bool{}
	return func(sessions []psmuxSession) {
		mu.Lock()
		defer mu.Unlock()
		for _, s := range sessions {
			if !s.attached || following[s.pid] {
				continue
			}
			following[s.pid] = true
			go func() {
				defer func() {
					mu.Lock()
					defer mu.Unlock()
					delete(following, s.pid)
				}()
				follow(s.name)
			}()
		}
	}
}

func followSession(socket, name string) {
	pool := &tmuxctl.Pool{Socket: socket, Target: name}
	defer pool.Close()
	followPrefix(keyTable(pool.Run), systemIME)
}

func keyTable(run func(command string) (string, error)) tmuxctl.TableFunc {
	return func(string) (string, error) {
		out, err := run(prefixClients)
		if err != nil {
			return "", err
		}
		for _, line := range strings.Split(out, "\n") {
			if table, ok := strings.CutPrefix(strings.TrimSpace(line), "0 "); ok {
				return table, nil
			}
		}
		return "", errNoClient
	}
}

func followPrefix(table tmuxctl.TableFunc, ime ime) {
	last := ""
	seen := func(client string) (string, error) {
		current, err := table(client)
		if err == nil {
			last = current
		}
		return current, err
	}
	for ; ; time.Sleep(prefixPoll) {
		previous := last
		current, err := seen("")
		if err != nil {
			return
		}
		if current == "prefix" && previous != "prefix" {
			session("", seen, ime)
		}
	}
}
