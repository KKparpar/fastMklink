//go:build !windows

package main

import "os/exec"

// newCommand 非 Windows 平台的回退实现（本项目仅面向 Windows，不会实际使用）。
func newCommand(name string, args ...string) *exec.Cmd {
	return exec.Command(name, args...)
}
