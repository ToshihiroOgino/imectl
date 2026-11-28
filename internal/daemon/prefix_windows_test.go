package daemon

import (
	"errors"
	"slices"
	"testing"
	"testing/synctest"

	"github.com/ToshihiroOgino/imectl/internal/inputmode"
)

func TestPrefixFollowerFollowsARenamedSessionOnce(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var followed []string
		stop := make(chan struct{})
		defer close(stop)
		follow := prefixFollower(func(name string) {
			followed = append(followed, name)
			<-stop
		})
		for _, name := range []string{"a", "renamed"} {
			follow([]psmuxSession{{pid: "1", name: name, attached: true}})
			synctest.Wait()
		}
		if want := []string{"a"}; !slices.Equal(followed, want) {
			t.Errorf("followed %q, want %q", followed, want)
		}
	})
}

func TestFollowPrefixSwitchesOncePerPrefix(t *testing.T) {
	const root, prefix = "1 root\n0 root", "1 prefix\n0 prefix"
	clients := []string{root, prefix, prefix, prefix, root, prefix, prefix, root, "1 prefix"}
	current := inputmode.Token("ja")
	var history []inputmode.Token
	use := func(token inputmode.Token) error {
		current = token
		history = append(history, token)
		return nil
	}
	followPrefix(keyTable(func(string) (string, error) {
		if len(clients) == 0 {
			return "", errors.New("read past the last client")
		}
		out := clients[0]
		clients = clients[1:]
		return out, nil
	}), ime{
		save:    func() (inputmode.Token, error) { return current, nil },
		set:     func(inputmode.State) error { return use("en") },
		restore: use,
	})
	if want := []inputmode.Token{"en", "ja", "en", "ja"}; !slices.Equal(history, want) {
		t.Errorf("switched %q, want %q", history, want)
	}
}
