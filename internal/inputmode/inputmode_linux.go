//go:build linux

package inputmode

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

const queryTimeout = 500 * time.Millisecond

func State() (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), queryTimeout)
	defer cancel()
	out, err := exec.CommandContext(ctx, "fcitx5-remote", "-n").Output()
	if errors.Is(err, exec.ErrNotFound) {
		return "", err
	}
	if err != nil {
		return "?", nil
	}
	return ModeOf(strings.TrimSpace(string(out))), nil
}

func ModeOf(name string) string {
	switch {
	case name == "":
		return "?"
	case strings.HasPrefix(name, "keyboard-"):
		return "A"
	default:
		return "あ"
	}
}

func Set(native bool) error {
	flag := "-c"
	if native {
		flag = "-o"
	}
	ctx, cancel := context.WithTimeout(context.Background(), queryTimeout)
	defer cancel()
	if err := exec.CommandContext(ctx, "fcitx5-remote", flag).Run(); err != nil {
		return fmt.Errorf("fcitx5-remote %s: %w", flag, err)
	}
	return nil
}

func Save() (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), queryTimeout)
	defer cancel()
	out, err := exec.CommandContext(ctx, "fcitx5-remote", "-n").Output()
	if err != nil {
		return "", err
	}
	name := strings.TrimSpace(string(out))
	if name == "" {
		return "", fmt.Errorf("no input method")
	}
	return name, nil
}

func Restore(token string) error {
	ctx, cancel := context.WithTimeout(context.Background(), queryTimeout)
	defer cancel()
	if err := exec.CommandContext(ctx, "fcitx5-remote", "-s", token).Run(); err != nil {
		return fmt.Errorf("fcitx5-remote -s %s: %w", token, err)
	}
	return nil
}
