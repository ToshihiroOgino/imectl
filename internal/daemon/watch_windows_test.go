package daemon

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"testing"

	"github.com/ToshihiroOgino/imectl/internal/inputmode"
)

func TestAcquireMutexAllowsOneOwner(t *testing.T) {
	name := fmt.Sprintf(`Local\imectl-test-%d`, os.Getpid())
	release, err := acquireMutex(name)
	if err != nil || release == nil {
		t.Fatalf("owner = %v", err)
	}
	if extra, err := acquireMutex(name); err != nil || extra != nil {
		t.Errorf("second watcher got the mutex, %v", err)
	}
	release()
	again, err := acquireMutex(name)
	if err != nil || again == nil {
		t.Fatalf("not released: %v", err)
	}
	again()
}

func TestPublisher(t *testing.T) {
	var targets []string
	fail := false
	publish := publisher(func(args ...string) (string, error) {
		if fail {
			return "", errors.New("no server")
		}
		targets = append(targets, args[3])
		return "", nil
	})
	step := func(name, symbol string, sessions []psmuxSession, want ...string) {
		targets = nil
		publish(symbol, sessions)
		if !slices.Equal(targets, want) {
			t.Errorf("%s: set on %q, want %q", name, targets, want)
		}
	}
	sessions := []psmuxSession{{pid: "1", name: "a"}, {pid: "2", name: "b c"}}
	step("first", "A", sessions, "a", "b c")
	step("unchanged", "A", sessions)
	step("restarted session", "A", []psmuxSession{sessions[0], {pid: "3", name: "b c"}}, "b c")
	fail = true
	step("failure", "あ", sessions)
	fail = false
	step("retry", "あ", sessions, "a", "b c")
}

func TestPublishStatesKeepsTheLastKnownState(t *testing.T) {
	var symbols []string
	states := slices.Values([]inputmode.State{inputmode.Native, inputmode.Unknown, inputmode.Alnum})
	err := publishStates(states, func(args ...string) (string, error) {
		if args[0] == "list-sessions" {
			return "1\t0\ta\n", nil
		}
		symbols = append(symbols, args[len(args)-1])
		return "", nil
	}, 0, func([]psmuxSession) {})
	if want := []string{"あ", "A"}; err != nil || !slices.Equal(symbols, want) {
		t.Errorf("published %q, %v, want %q", symbols, err, want)
	}
}

func TestPublishStatesGivesUpAfterRepeatedListFailures(t *testing.T) {
	calls := 0
	states := slices.Values(make([]inputmode.State, 2*maxListFailures))
	err := publishStates(states, func(...string) (string, error) {
		calls++
		return "", errors.New("no server")
	}, 0, func([]psmuxSession) {})
	if err == nil || calls != maxListFailures {
		t.Errorf("%d calls, %v, want %d and an error", calls, err, maxListFailures)
	}
}
