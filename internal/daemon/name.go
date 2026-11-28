//go:build darwin || linux

package daemon

import (
	"fmt"
	"hash/crc32"
	"os"
	"path/filepath"
	"strings"
)

func instanceName(base, socket string) string {
	if socket == "" {
		socket = socketFromEnv()
	}
	if socket == "" {
		return base
	}
	return base + "-" + socket
}

func socketFromEnv() string {
	path, _, _ := strings.Cut(os.Getenv("TMUX"), ",")
	switch {
	case path == "":
		return ""
	case filepath.Base(filepath.Dir(path)) != fmt.Sprintf("tmux-%d", os.Getuid()):
		return fmt.Sprintf("%08x", crc32.ChecksumIEEE([]byte(path)))
	case filepath.Base(path) == "default":
		return ""
	}
	return filepath.Base(path)
}
