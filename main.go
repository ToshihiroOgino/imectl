// Command imectl reads and switches the IME input mode of the foreground
// window.
//
// On unsupported platforms nothing is printed to stdout; a message goes to
// stderr and the exit code is 1.
package main

import (
	"fmt"
	"os"

	"github.com/ToshihiroOgino/imectl/internal/cli"
)

func main() {
	if err := cli.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "imectl:", err)
		os.Exit(1)
	}
}
