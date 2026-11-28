//go:build !darwin && !linux

package watch

import (
	"fmt"
	"runtime"
)

func Run(string) error {
	return fmt.Errorf("watch not supported on %s", runtime.GOOS)
}
