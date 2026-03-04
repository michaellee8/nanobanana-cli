package preview

import (
	"fmt"
	"os/exec"
	"runtime"
)

// OpenImage opens an image file with the system's default viewer.
func OpenImage(path string) error {
	var cmd string
	var args []string

	switch runtime.GOOS {
	case "darwin":
		cmd = "open"
		args = []string{path}
	case "windows":
		cmd = "cmd"
		args = []string{"/c", "start", "", path}
	default:
		cmd = "xdg-open"
		args = []string{path}
	}

	err := exec.Command(cmd, args...).Start()
	if err != nil {
		return fmt.Errorf("failed to open preview: %w", err)
	}
	return nil
}
