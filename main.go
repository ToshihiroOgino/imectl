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
