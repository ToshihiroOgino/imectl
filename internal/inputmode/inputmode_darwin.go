//go:build darwin

package inputmode

/*
#cgo LDFLAGS: -framework Carbon -framework CoreFoundation
#include <stdlib.h>
#include "inputmode_darwin.h"
*/
import "C"

import (
	"context"
	"fmt"
	"iter"
	"runtime"
	"time"
	"unsafe"
)

const pollInterval = 100 * time.Millisecond

func init() {
	runtime.LockOSThread()
}

func Get() (State, error) {
	switch C.imeMode() {
	case 1:
		return Native, nil
	case 0:
		return Alnum, nil
	}
	return Unknown, nil
}

func Set(state State) error {
	ja := C.int(0)
	if state == Native {
		ja = 1
	}
	if C.imeSelect(ja) != 0 {
		return fmt.Errorf("failed to select input source")
	}
	return nil
}

func Save() (Token, error) {
	var buf [256]C.char
	if C.imeToken(&buf[0], C.size_t(len(buf))) != 0 {
		return "", fmt.Errorf("failed to read input source")
	}
	return Token(C.GoString(&buf[0])), nil
}

func Restore(token Token) error {
	cs := C.CString(string(token))
	defer C.free(unsafe.Pointer(cs))
	if C.imeRestore(cs) != 0 {
		return fmt.Errorf("failed to restore input source %q", token)
	}
	return nil
}

func Watch(ctx context.Context) iter.Seq[State] {
	return func(yield func(State) bool) {
		for ctx.Err() == nil {
			if state, _ := Get(); !yield(state) {
				return
			}
			time.Sleep(pollInterval)
		}
	}
}
