package daemon

import (
	"errors"
	"slices"
	"testing"

	"github.com/ToshihiroOgino/imectl/internal/inputmode"
)

func TestKeyTable(t *testing.T) {
	cases := []struct {
		name, out, want string
		wantErr         error
	}{
		{"typing client", "prefix\nprefix", "prefix", nil},
		{"only the control connection", "root", "", errNoClient},
	}
	for _, c := range cases {
		got, err := keyTable(func(string) (string, error) { return c.out, nil })("")
		if got != c.want || !errors.Is(err, c.wantErr) {
			t.Errorf("%s: keyTable = %q, %v, want %q, %v", c.name, got, err, c.want, c.wantErr)
		}
	}
}

func TestFollowPrefixSwitchesOncePerPrefix(t *testing.T) {
	tables := []string{"root", "prefix", "prefix", "prefix", "root", "prefix", "prefix", "root"}
	current := inputmode.Token("ja")
	var history []inputmode.Token
	use := func(token inputmode.Token) error {
		current = token
		history = append(history, token)
		return nil
	}
	followPrefix(func(string) (string, error) {
		if len(tables) == 0 {
			return "", errNoClient
		}
		table := tables[0]
		tables = tables[1:]
		return table, nil
	}, ime{
		save:    func() (inputmode.Token, error) { return current, nil },
		set:     func(inputmode.State) error { return use("en") },
		restore: use,
	})
	if want := []inputmode.Token{"en", "ja", "en", "ja"}; !slices.Equal(history, want) {
		t.Errorf("switched %q, want %q", history, want)
	}
}
