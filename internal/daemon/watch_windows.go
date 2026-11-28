package daemon

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"
	"unsafe"

	"github.com/ToshihiroOgino/imectl/internal/inputmode"
	"github.com/ToshihiroOgino/imectl/internal/tmuxctl"
)

const sessionsInterval = time.Second

var createMutex = syscall.NewLazyDLL("kernel32.dll").NewProc("CreateMutexW")

func acquireMutex(name string) (release func(), err error) {
	ptr, err := syscall.UTF16PtrFromString(name)
	if err != nil {
		return nil, err
	}
	handle, _, errno := createMutex.Call(0, 0, uintptr(unsafe.Pointer(ptr)))
	if handle == 0 {
		return nil, fmt.Errorf("create mutex: %w", errno)
	}
	release = func() { syscall.CloseHandle(syscall.Handle(handle)) }
	if errors.Is(errno, syscall.ERROR_ALREADY_EXISTS) {
		release()
		return nil, nil
	}
	return release, nil
}

func namespace(socket string) string {
	if socket == "default" {
		return ""
	}
	return socket
}

func Watch(socket string) error {
	socket = namespace(socket)
	release, err := acquireMutex(`Local\imectl-watch-` + socket)
	if err != nil || release == nil {
		return err
	}
	defer release()
	for _, name := range []string{"TMUX", "PSMUX_SESSION", "PSMUX_SESSION_NAME", "PSMUX_TARGET_SESSION"} {
		os.Unsetenv(name)
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	return publishStates(inputmode.Watch(ctx), tmuxctl.Client{Socket: socket}.Run, sessionsInterval, prefixFollower(socket))
}
