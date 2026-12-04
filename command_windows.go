//go:build windows

package main

import (
	"os/exec"
	"syscall"
)

// newCommand 创建不弹出控制台窗口的子进程命令。
// 本程序以 -H windowsgui 构建（无自身控制台），若不加 HideWindow，
// 每次调用 cmd / whoami / reg / explorer 等控制台程序都会闪现黑色窗口。
func newCommand(name string, args ...string) *exec.Cmd {
	cmd := exec.Command(name, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	return cmd
}
