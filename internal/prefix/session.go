package prefix

import (
	"time"

	"github.com/ToshihiroOgino/imectl/internal/inputmode"
	"github.com/ToshihiroOgino/imectl/internal/tmuxctl"
)

const (
	prefixPoll    = 50 * time.Millisecond
	prefixEnter   = time.Second
	prefixMaxHold = 10 * time.Minute
)

// Session never fails because run-shell would show any output or non-zero exit in the pane on every prefix press.
func Session(client string, table tmuxctl.TableFunc) {
	prev, err := inputmode.Save()
	if err != nil {
		return
	}
	if err := inputmode.Set(false); err != nil {
		return
	}
	cur, err := inputmode.Save()
	if err != nil || cur == prev {
		return
	}
	defer func() {
		if now, err := inputmode.Save(); err == nil && now == cur {
			inputmode.Restore(prev)
		}
	}()

	for deadline := time.Now().Add(prefixEnter); time.Now().Before(deadline); time.Sleep(prefixPoll) {
		t, err := table(client)
		if err != nil {
			return
		}
		if t == "prefix" {
			break
		}
	}
	for deadline := time.Now().Add(prefixMaxHold); time.Now().Before(deadline); time.Sleep(prefixPoll) {
		if t, err := table(client); err != nil || t != "prefix" {
			return
		}
	}
}
