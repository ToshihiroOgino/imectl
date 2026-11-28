package daemon

import (
	"errors"
	"slices"
	"testing"

	"github.com/ToshihiroOgino/imectl/internal/inputmode"
)

func TestListSessions(t *testing.T) {
	got, err := listSessions(func(...string) (string, error) { return "1\ta\r\n2\tb c\r\n", nil })
	if err != nil || !slices.Equal(got, []string{"1\ta", "2\tb c"}) {
		t.Errorf("listSessions = %q, %v", got, err)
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
	step := func(name, symbol string, sessions []string, want ...string) {
		targets = nil
		publish(symbol, sessions)
		if !slices.Equal(targets, want) {
			t.Errorf("%s: set on %q, want %q", name, targets, want)
		}
	}
	sessions := []string{"1\ta", "2\tb c"}
	step("first", "A", sessions, "a", "b c")
	step("unchanged", "A", sessions)
	step("restarted session", "A", []string{"1\ta", "3\tb c"}, "b c")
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
			return "1\ta\n", nil
		}
		symbols = append(symbols, args[len(args)-1])
		return "", nil
	}, 0)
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
		}, 0)
		if err == nil || calls != c.wantCalls {
			t.Errorf("%s: %d calls, %v, want %d", c.name, calls, err, c.wantCalls)
		}
	}
}
