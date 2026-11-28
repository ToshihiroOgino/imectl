//go:build linux

package inputmode

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"iter"
	"os/exec"
	"regexp"
	"runtime"
	"strings"
	"syscall"
	"time"
)

const (
	queryTimeout   = 500 * time.Millisecond
	resyncInterval = 2 * time.Second
	currentIMMatch = "type='signal',interface='org.fcitx.Fcitx.InputContext1',member='CurrentIM'"
)

var stringLine = regexp.MustCompile(`^\s+string "(.*)"$`)

func fcitxRemote(args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), queryTimeout)
	defer cancel()
	out, err := exec.CommandContext(ctx, "fcitx5-remote", args...).Output()
	if err != nil {
		return "", fmt.Errorf("fcitx5-remote %s: %w", strings.Join(args, " "), err)
	}
	return strings.TrimSpace(string(out)), nil
}

func Get() (State, error) {
	name, err := fcitxRemote("-n")
	if errors.Is(err, exec.ErrNotFound) {
		return Unknown, err
	}
	if err != nil {
		return Unknown, nil
	}
	return stateOf(name), nil
}

func stateOf(name string) State {
	switch {
	case name == "":
		return Unknown
	case strings.HasPrefix(name, "keyboard-"):
		return Alnum
	default:
		return Native
	}
}

func Set(state State) error {
	flag := "-c"
	if state == Native {
		flag = "-o"
	}
	_, err := fcitxRemote(flag)
	return err
}

func Save() (Token, error) {
	name, err := fcitxRemote("-n")
	if err != nil {
		return "", err
	}
	if name == "" {
		return "", fmt.Errorf("no input method")
	}
	return Token(name), nil
}

func Restore(token Token) error {
	_, err := fcitxRemote("-s", string(token))
	return err
}

func Watch(ctx context.Context) iter.Seq[State] {
	return func(yield func(State) bool) {
		ctx, cancel := context.WithCancel(ctx)
		defer cancel()
		changes := make(chan State)
		go monitorLoop(ctx, changes)
		current := func() State {
			state, _ := Get()
			return state
		}
		for state := current(); ctx.Err() == nil && yield(state); {
			select {
			case <-ctx.Done():
			case state = <-changes:
			case <-time.After(resyncInterval):
				state = current()
			}
		}
	}
}

func monitorLoop(ctx context.Context, changes chan<- State) {
	// Pdeathsig is tied to the thread that starts dbus-monitor, so keep this goroutine on one thread for good.
	runtime.LockOSThread()
	for ctx.Err() == nil {
		monitor(ctx, changes)
		select {
		case <-ctx.Done():
		case <-time.After(resyncInterval):
		}
	}
}

func monitor(ctx context.Context, changes chan<- State) {
	cmd := exec.CommandContext(ctx, "dbus-monitor", "--session", currentIMMatch)
	cmd.SysProcAttr = &syscall.SysProcAttr{Pdeathsig: syscall.SIGTERM}
	out, err := cmd.StdoutPipe()
	if err != nil || cmd.Start() != nil {
		return
	}
	defer func() {
		cmd.Process.Kill()
		cmd.Wait()
	}()

	sc := bufio.NewScanner(out)
	strs := -1
	for sc.Scan() {
		line := sc.Text()
		switch {
		case strings.HasPrefix(line, "signal "):
			strs = -1
			if strings.Contains(line, "member=CurrentIM") {
				strs = 0
			}
		case strs >= 0:
			if m := stringLine.FindStringSubmatch(line); m != nil {
				if strs++; strs == 2 {
					select {
					case changes <- stateOf(m[1]):
					case <-ctx.Done():
						return
					}
					strs = -1
				}
			}
		}
	}
}
