//go:build windows

package mediamtx

import (
	"os/exec"

	"github.com/oxi-git/osaio-local/internal/winproc"
)

// hideWindow keeps helper processes from flashing (or, with Osaio Local's
// window-less build, opening) a console window.
func hideWindow(cmd *exec.Cmd) {
	winproc.Hide(cmd)
}
