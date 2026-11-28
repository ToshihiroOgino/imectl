//go:build darwin || linux || windows

package daemon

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

type ime struct {
	save    func() (inputmode.Token, error)
	set     func(inputmode.State) error
	restore func(inputmode.Token) error
}

var systemIME = ime{inputmode.Save, inputmode.Set, inputmode.Restore}

func session(client string, table tmuxctl.TableFunc, ime ime) {
	prev, err := ime.save()
	if err != nil {
		return
	}
	if err := ime.set(inputmode.Alnum); err != nil {
		return
	}
	cur, err := ime.save()
	if err != nil || cur == prev {
		return
	}
	defer func() {
		if now, err := ime.save(); err == nil && now == cur {
			ime.restore(prev)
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
