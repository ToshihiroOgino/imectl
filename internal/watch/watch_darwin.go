//go:build darwin

package watch

import "time"

func Run(socket string) error {
	return runWatch(socket, func() func(time.Duration) string { return pollWait })
}
