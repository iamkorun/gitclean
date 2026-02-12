package git

import (
	"fmt"
	"os/exec"
	"runtime"
)

// FindGitBinary locates the git executable in PATH.
func FindGitBinary() (string, error) {
	path, err := exec.LookPath("git")
	if err != nil {
		hint := "install Git from https://git-scm.com"
		if runtime.GOOS == "windows" {
			hint = "install Git from https://git-scm.com or via: winget install Git.Git"
		}
		return "", fmt.Errorf("git not found in PATH: %s", hint)
	}
	return path, nil
}
