//go:build !darwin && !linux

package prefix

func Serve(string) (stop func()) { return func() {} }

func Notify(socket, client string) bool { return false }
