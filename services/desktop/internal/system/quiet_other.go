//go:build !windows

package system

import "os/exec"

// Quiet só é preciso no Windows.
func Quiet(*exec.Cmd) {}
