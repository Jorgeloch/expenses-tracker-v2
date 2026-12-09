//go:build unix

package faturas

import (
	"os/exec"
	"syscall"
)

// killProcessGroup starts the command in its own process group and makes canceling it
// kill the whole group: `uv run python` runs Python as a child, which killing uv alone
// would leave running.
func killProcessGroup(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
}
