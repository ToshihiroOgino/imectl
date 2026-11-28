package daemon

import (
	"errors"
	"slices"
	"testing"

	"github.com/ToshihiroOgino/imectl/internal/inputmode"
)

func ignoreSessions([]psmuxSession) {}

func TestListSessions(t *testing.T) {
	got, err := listSessions(func(...string) (string, error) { return "1\t0\ta\r\n2\t1\tb c\r\n", nil })
	want := []psmuxSession{{pid: "1", name: "a"}, {pid: "2", name: "b c", attached: true}}
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("listSessions = %v, %v, want %v", got, err, want)
	}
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
	step("attached", "A", []psmuxSession{{pid: "1", name: "a", attached: true}, sessions[1]})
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
	}, 0, ignoreSessions)
	if want := []string{"あ", "A"}; err != nil || !slices.Equal(symbols, want) {
		t.Errorf("published %q, %v, want %q", symbols, err, want)
	}
}

func TestPublishStatesGivesUpAfterRepeatedListFailures(t *testing.T) {
	cases := []struct {
		name      string
		succeedAt int
		wantCalls int
	}{
		{"never listed", 0, maxListFailures},
		{"recovers once", maxListFailures, 2 * maxListFailures},
	}
	for _, c := range cases {
		calls := 0
		forever := func(yield func(inputmode.State) bool) {
			for calls <= 3*maxListFailures && yield(inputmode.Alnum) {
			}
		}
		err := publishStates(forever, func(args ...string) (string, error) {
			if args[0] != "list-sessions" {
				return "", nil
			}
			if calls++; calls == c.succeedAt {
				return "", nil
			}
			return "", errors.New("no server")
		}, 0, ignoreSessions)
		if err == nil || calls != c.wantCalls {
			t.Errorf("%s: %d calls, %v, want %d", c.name, calls, err, c.wantCalls)
		}
	}
}
