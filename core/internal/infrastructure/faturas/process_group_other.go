//go:build !unix

package faturas

import "os/exec"

// killProcessGroup only kills the command itself on this platform.
func killProcessGroup(*exec.Cmd) {}
