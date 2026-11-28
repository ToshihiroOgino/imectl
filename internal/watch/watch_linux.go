//go:build linux

package watch

import (
	"bufio"
	"os/exec"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/ToshihiroOgino/imectl/internal/inputmode"
)

func Run(socket string, _ uint32) error {
	return runWatch(socket, func() func(time.Duration) string {
		return newSignalSource().wait
	})
}

const currentIMMatch = "type='signal',interface='org.fcitx.Fcitx.InputContext1',member='CurrentIM'"

var stringLine = regexp.MustCompile(`^\s+string "(.*)"$`)

type signalSource struct {
	mu     sync.Mutex
	state  string
	notify chan struct{}
	first  bool
}

func newSignalSource() *signalSource {
	s := &signalSource{notify: make(chan struct{}, 1), first: true}
	s.resync()
	go s.run()
	return s
}

func (s *signalSource) resync() {
	state, err := inputmode.State()
	if err != nil {
		state = "?"
	}
	s.set(state)
}

func (s *signalSource) set(state string) {
	s.mu.Lock()
	changed := s.state != state
	s.state = state
	s.mu.Unlock()
	if changed {
		select {
		case s.notify <- struct{}{}:
		default:
		}
	}
}

func (s *signalSource) wait(d time.Duration) string {
	if !s.first {
		select {
		case <-s.notify:
		case <-time.After(d):
			s.resync()
		}
	}
	s.first = false
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.state
}

// A CurrentIM signal carries (description, name, language).
func (s *signalSource) run() {
	// Pdeathsig is tied to the thread that starts dbus-monitor, so keep this
	runtime.LockOSThread()
	for {
		s.monitor()
		time.Sleep(sessionInterval)
	}
}

func (s *signalSource) monitor() {
	cmd := exec.Command("dbus-monitor", "--session", currentIMMatch)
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
					s.set(inputmode.ModeOf(m[1]))
					strs = -1
				}
			}
		}
	}
}
