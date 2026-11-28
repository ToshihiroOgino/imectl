//go:build darwin

package watch

import "time"

func Run(socket string, _ uint32) error {
	return runWatch(socket, func() func(time.Duration) string { return pollWait })
}
