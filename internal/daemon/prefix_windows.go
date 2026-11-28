package daemon

import (
	"strings"
	"sync"
	"time"

	"github.com/ToshihiroOgino/imectl/internal/tmuxctl"
)

const prefixClients = `list-clients -F "#{client_key_table}"`

type commandRunner func(command string) (string, error)

// The control connection is a client too, so a session with a single client has nobody typing in it.
func keyTable(run commandRunner) tmuxctl.TableFunc {
	return func(string) (string, error) {
		out, err := run(prefixClients)
		if err != nil {
			return "", err
		}
		tables := strings.Fields(out)
		if len(tables) < 2 {
			return "", errNoClient
		}
		return tables[0], nil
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

func prefixFollower(socket string) func([]psmuxSession) {
	var mu sync.Mutex
	following := map[string]bool{}
	return func(sessions []psmuxSession) {
		mu.Lock()
		defer mu.Unlock()
		for _, s := range sessions {
			if !s.attached || following[s.name] {
				continue
			}
			following[s.name] = true
			go func(name string) {
				pool := &tmuxctl.Pool{Socket: socket, Target: name}
				defer func() {
					pool.Close()
					mu.Lock()
					defer mu.Unlock()
					delete(following, name)
				}()
				followPrefix(keyTable(pool.Run), systemIME)
			}(s.name)
		}
	}
}
