//go:build darwin || linux || windows

package daemon

import (
	"testing"

	"github.com/ToshihiroOgino/imectl/internal/inputmode"
)

func TestSession(t *testing.T) {
	cases := []struct {
		name               string
		initial, duringKey inputmode.Token
		want               inputmode.Token
	}{
		{"restores the previous source", "ja", "", "ja"},
		{"keeps alphanumeric", "en", "", "en"},
		{"keeps a manual switch", "ja", "other", "other"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			current := c.initial
			fake := ime{
				save:    func() (inputmode.Token, error) { return current, nil },
				set:     func(inputmode.State) error { current = "en"; return nil },
				restore: func(token inputmode.Token) error { current = token; return nil },
			}
			tables := []string{"prefix", "root"}
			session("client", func(string) (string, error) {
				table := tables[0]
				if len(tables) > 1 {
					tables = tables[1:]
				} else if c.duringKey != "" {
					current = c.duringKey
				}
				return table, nil
			}, fake)
			if current != c.want {
				t.Errorf("input source = %q, want %q", current, c.want)
			}
		})
	}
}
