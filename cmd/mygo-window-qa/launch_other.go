//go:build !windows

package main

import (
	"os"
	"os/exec"
)

func hideConsole(*exec.Cmd) {}

func privateDir(dir string) error { return os.Mkdir(dir, 0700) }
