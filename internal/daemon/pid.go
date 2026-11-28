//go:build darwin || linux

package daemon

import (
	"errors"
	"os"
	"strconv"
	"strings"
	"syscall"

	"github.com/ToshihiroOgino/imectl/internal/tmuxctl"
)

func serverPID(socket string) (int, error) {
	if env := strings.Split(os.Getenv("TMUX"), ","); socket == "" && len(env) == 3 {
		return strconv.Atoi(env[1])
	}
	out, err := tmuxctl.Client{Socket: socket}.Run("display-message", "-p", "#{pid}")
	if err != nil {
		return 0, err
	}
	return strconv.Atoi(strings.TrimSpace(out))
}

func processAlive(pid int) bool {
	err := syscall.Kill(pid, 0)
	return err == nil || errors.Is(err, syscall.EPERM)
}
