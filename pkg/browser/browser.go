package browser

import (
	"errors"
	"os/exec"
	"runtime"
)

// OpenWebPage opens the given URL in the user's default browser.
// It returns immediately after the launcher process is started; the child
// process is reaped in the background to avoid zombie processes.
func OpenWebPage(url string) error {
	var cmd string
	switch runtime.GOOS {
	case "darwin":
		cmd = "open"
	case "linux":
		cmd = "xdg-open"
	default:
		return errors.New("browser: unsupported platform")
	}
	command := exec.Command(cmd, url) //nolint:gosec // cmd is a fixed platform command, not user input
	if err := command.Start(); err != nil {
		return err
	}
	go func() {
		// Reap the child process to avoid zombie processes.
		_ = command.Wait()
	}()
	return nil
}
