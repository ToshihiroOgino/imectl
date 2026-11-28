//go:build windows

package inputmode

import (
	"context"
	"errors"
	"fmt"
	"iter"
	"syscall"
	"time"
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
	pollInterval         = 100 * time.Millisecond
)

var (
	errNoResponse = errors.New("IME did not respond")

	user32  = syscall.NewLazyDLL("user32.dll")
	imm32   = syscall.NewLazyDLL("imm32.dll")
	getFg   = user32.NewProc("GetForegroundWindow")
	sendMsg = user32.NewProc("SendMessageTimeoutW")
	imeWnd  = imm32.NewProc("ImmGetDefaultIMEWnd")
)

func Get() (State, error) {
	ime, err := foregroundIME()
	if err != nil {
		return Unknown, nil
	}
	open, mode, err := status(ime)
	if err != nil {
		return Unknown, nil
	}
	if open != 0 && mode&imeCmodeNative != 0 {
		return Native, nil
	}
	return Alnum, nil
}

func Set(state State) error {
	if state == Native {
		return apply(1, imeCmodeNative|imeCmodeFullShape)
	}
	return apply(0, 0)
}

func Save() (Token, error) {
	ime, err := foregroundIME()
	if err != nil {
		return "", err
	}
	open, mode, err := status(ime)
	if err != nil {
		return "", err
	}
	return Token(fmt.Sprintf("%d:%d", open, mode)), nil
}

func Restore(token Token) error {
	var open, mode uintptr
	if _, err := fmt.Sscanf(string(token), "%d:%d", &open, &mode); err != nil {
		return fmt.Errorf("bad token %q", token)
	}
	return apply(open, mode)
}

func Watch(ctx context.Context) iter.Seq[State] {
	return func(yield func(State) bool) {
		ticker := time.NewTicker(pollInterval)
		defer ticker.Stop()
		for ctx.Err() == nil {
			if state, _ := Get(); !yield(state) {
				return
			}
			select {
			case <-ctx.Done():
			case <-ticker.C:
			}
		}
	}
}

func apply(open, mode uintptr) error {
	ime, err := foregroundIME()
	if err != nil {
		return err
	}
	_, ok1 := sendIMC(ime, imcSetOpenStatus, open)
	ok2 := true
	if open != 0 {
		_, ok2 = sendIMC(ime, imcSetConversionMode, mode)
	}
	if !ok1 || !ok2 {
		return errNoResponse
	}
	return nil
}

func status(ime uintptr) (open, mode uintptr, err error) {
	open, ok1 := sendIMC(ime, imcGetOpenStatus, 0)
	mode, ok2 := sendIMC(ime, imcGetConversionMode, 0)
	if !ok1 || !ok2 {
		return 0, 0, errNoResponse
	}
	return open, mode, nil
}

func sendIMC(hwnd, cmd, arg uintptr) (result uintptr, ok bool) {
	r, _, _ := sendMsg.Call(hwnd, wmImeControl, cmd, arg,
		smtoAbortIfHung, timeoutMs, uintptr(unsafe.Pointer(&result)))
	return result, r != 0
}

func foregroundIME() (uintptr, error) {
	if fg, _, _ := getFg.Call(); fg != 0 {
		if ime, _, _ := imeWnd.Call(fg); ime != 0 {
			return ime, nil
		}
	}
	return 0, errors.New("no IME window")
}
