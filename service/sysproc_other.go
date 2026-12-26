//go:build !windows

package service

import "os/exec"

func configureChildProcess(cmd *exec.Cmd) {}
