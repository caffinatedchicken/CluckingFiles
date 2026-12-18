//go:build !windows

// CluckingFiles is a Windows program.
package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Fprintln(os.Stderr, "CluckingFiles runs on Windows 10/11 only.")
	os.Exit(1)
}
