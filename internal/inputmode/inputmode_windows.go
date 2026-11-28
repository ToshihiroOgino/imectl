//go:build windows

package inputmode

import (
	"fmt"
	"syscall"
	"unsafe"
)

const (
	wmImeControl         = 0x0283
	imcGetConversionMode = 0x0001
	imcGetOpenStatus     = 0x0005
	imcSetConversionMode = 0x0002
	imcSetOpenStatus     = 0x0006
	imeCmodeFullShape    = 0x0008
	imeCmodeNative       = 0x0001
	smtoAbortIfHung      = 0x0002
	timeoutMs            = 50
)

var (
	user32  = syscall.NewLazyDLL("user32.dll")
	imm32   = syscall.NewLazyDLL("imm32.dll")
	getFg   = user32.NewProc("GetForegroundWindow")
	sendMsg = user32.NewProc("SendMessageTimeoutW")
	imeWnd  = imm32.NewProc("ImmGetDefaultIMEWnd")
)

// A modern MS-IME can report "open" while in half-width alphanumeric mode.
func State() (string, error) {
	ime := foregroundIME()
	if ime == 0 {
		return "?", nil
	}
	open, ok1 := sendIMC(ime, imcGetOpenStatus, 0)
	mode, ok2 := sendIMC(ime, imcGetConversionMode, 0)
	if !ok1 || !ok2 {
		return "?", nil
	}
	if open != 0 && mode&imeCmodeNative != 0 {
		return "あ", nil
	}
	return "A", nil
}

func Set(native bool) error {
	ime := foregroundIME()
	if ime == 0 {
		return fmt.Errorf("no IME window")
	}
	open, mode := uintptr(0), uintptr(0)
	if native {
		open, mode = 1, imeCmodeNative|imeCmodeFullShape
	}
	_, ok1 := sendIMC(ime, imcSetOpenStatus, open)
	ok2 := true
	if native {
		_, ok2 = sendIMC(ime, imcSetConversionMode, mode)
	}
	if !ok1 || !ok2 {
		return fmt.Errorf("IME did not respond")
	}
	return nil
}

func sendIMC(hwnd, cmd, arg uintptr) (result uintptr, ok bool) {
	r, _, _ := sendMsg.Call(hwnd, wmImeControl, cmd, arg,
		smtoAbortIfHung, timeoutMs, uintptr(unsafe.Pointer(&result)))
	return result, r != 0
}

func foregroundIME() uintptr {
	fg, _, _ := getFg.Call()
	if fg == 0 {
		return 0
	}
	ime, _, _ := imeWnd.Call(fg)
	return ime
}

func Save() (string, error) {
	ime := foregroundIME()
	if ime == 0 {
		return "", fmt.Errorf("no IME window")
	}
	open, ok1 := sendIMC(ime, imcGetOpenStatus, 0)
	mode, ok2 := sendIMC(ime, imcGetConversionMode, 0)
	if !ok1 || !ok2 {
		return "", fmt.Errorf("IME did not respond")
	}
	return fmt.Sprintf("%d:%d", open, mode), nil
}

func Restore(token string) error {
	var open, mode uintptr
	if _, err := fmt.Sscanf(token, "%d:%d", &open, &mode); err != nil {
		return fmt.Errorf("bad token %q", token)
	}
	ime := foregroundIME()
	if ime == 0 {
		return fmt.Errorf("no IME window")
	}
	_, ok1 := sendIMC(ime, imcSetOpenStatus, open)
	ok2 := true
	if open != 0 {
		_, ok2 = sendIMC(ime, imcSetConversionMode, mode)
	}
	if !ok1 || !ok2 {
		return fmt.Errorf("IME did not respond")
	}
	return nil
}
