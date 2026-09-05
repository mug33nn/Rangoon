package main

import (
	"fmt"
	"os"

	"rangoon/internal/implant"
)

func main() {
	if err := implant.Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
