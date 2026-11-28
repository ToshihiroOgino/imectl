//go:build windows

package watch

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"github.com/ToshihiroOgino/imectl/internal/inputmode"
	"github.com/ToshihiroOgino/imectl/internal/tmuxctl"
)

const (
	pollInterval    = 100 * time.Millisecond
	sessionInterval = 2 * time.Second

	synchronize    = 0x00100000
	infinite       = 0xFFFFFFFF
	waitObject0    = 0x00000000
	waitAbandoned0 = 0x00000080
	detached       = 0x00000008
	newProcGroup   = 0x00000200
)

var (
	kernel32     = syscall.NewLazyDLL("kernel32.dll")
	createMutex  = kernel32.NewProc("CreateMutexW")
	waitMultiple = kernel32.NewProc("WaitForMultipleObjects")
)

var serverNames = map[string]bool{"tmux.exe": true, "psmux.exe": true, "pmux.exe": true}

// The watcher detaches because psmux starts run-shell through a pwsh process (~75 MB) that would otherwise live as long as it does.
func Run(socket string, serverPID uint32) error {
	if serverPID == 0 {
		pid, ok := serverProcess()
		if !ok {
			return fmt.Errorf("no psmux server among ancestors (pass --server-pid to run by hand)")
		}
		return detach(socket, pid)
	}

	runtime.LockOSThread()

	_, existed, err := namedMutex(fmt.Sprintf(`Local\imectl-server-%d`, serverPID))
	if err != nil {
		return err
	}
	if existed {
		return nil
	}

	name := `Local\imectl-watch`
	if socket != "" {
		name += "-" + socket
	}
	mu, _, err := namedMutex(name)
	if err != nil {
		return err
	}

	server, err := syscall.OpenProcess(synchronize, false, serverPID)
	if err != nil {
		return nil
	}
	handles := []syscall.Handle{mu, server}

	r, _, err := waitMultiple.Call(uintptr(len(handles)),
		uintptr(unsafe.Pointer(&handles[0])), 0, infinite)
	switch r {
	case waitObject0, waitAbandoned0:
	case waitObject0 + 1:
		return nil
	default:
		return fmt.Errorf("WaitForMultipleObjects: %w", err)
	}

	tmux := tmuxctl.Client{Socket: socket}
	var last string
	known := map[string]bool{}
	nextScan := time.Now().Add(sessionInterval)
	for {
		if ev, _ := syscall.WaitForSingleObject(server, 0); ev == waitObject0 {
			return nil
		}
		state, _ := inputmode.State()
		now := time.Now()
		if state != last {
			last = state
			known = push(tmux, state, known, true)
			nextScan = now.Add(sessionInterval)
		} else if now.After(nextScan) {
			known = push(tmux, state, known, false)
			nextScan = now.Add(sessionInterval)
		}
		time.Sleep(pollInterval)
	}
}

func namedMutex(name string) (h syscall.Handle, existed bool, err error) {
	namePtr, err := syscall.UTF16PtrFromString(name)
	if err != nil {
		return 0, false, err
	}
	r, _, callErr := createMutex.Call(0, 0, uintptr(unsafe.Pointer(namePtr)))
	if r == 0 {
		return 0, false, fmt.Errorf("CreateMutex %s: %w", name, callErr)
	}
	return syscall.Handle(r), callErr == syscall.ERROR_ALREADY_EXISTS, nil
}

func detach(socket string, pid uint32) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	args := []string{"watch", "--server-pid", fmt.Sprint(pid)}
	if socket != "" {
		args = append(args, "-L", socket)
	}
	cmd := exec.Command(exe, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: detached | newProcGroup}
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}

func serverProcess() (uint32, bool) {
	snap, err := syscall.CreateToolhelp32Snapshot(syscall.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return 0, false
	}
	defer syscall.CloseHandle(snap)

	type proc struct {
		parent uint32
		exe    string
	}
	procs := map[uint32]proc{}
	var e syscall.ProcessEntry32
	e.Size = uint32(unsafe.Sizeof(e))
	for err = syscall.Process32First(snap, &e); err == nil; err = syscall.Process32Next(snap, &e) {
		procs[e.ProcessID] = proc{e.ParentProcessID, strings.ToLower(syscall.UTF16ToString(e.ExeFile[:]))}
	}

	pid := uint32(os.Getppid())
	for depth := 0; depth < 16 && pid != 0; depth++ {
		p, ok := procs[pid]
		if !ok {
			return 0, false
		}
		if serverNames[p.exe] {
			return pid, true
		}
		pid = p.parent
	}
	return 0, false
}
