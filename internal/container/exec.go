package container

import (
	"fmt"
	"mdock/internal/paths"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

func Exec(containerID string, command []string) error {
	if len(command) == 0 {
		return fmt.Errorf("usage: mdock exec <container-id> <command> [args...]")
	}

	pid, err := readContainerPID(containerID)
	if err != nil {
		return err
	}

	if err := syscall.Kill(pid, 0); err != nil {
		return fmt.Errorf("container %s is not running", containerID)
	}

	if _, err := exec.LookPath("nsenter"); err != nil {
		return fmt.Errorf("nsenter binary not found")
	}

	nsenterArgs := []string{
		"-t", strconv.Itoa(pid),
		"-m", "-u", "-p", "-i", "-n",
		"--",
	}
	nsenterArgs = append(nsenterArgs, command...)

	cmd := exec.Command("nsenter", nsenterArgs...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	return cmd.Run()
}

func readContainerPID(containerID string) (int, error) {
	pidPath := filepath.Join(paths.ContainersDir(), containerID, "pid")
	data, err := os.ReadFile(pidPath)
	if err != nil {
		return 0, fmt.Errorf("container %s not found", containerID)
	}

	pid, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil || pid <= 0 {
		return 0, fmt.Errorf("invalid container pid for %s", containerID)
	}
	return pid, nil
}
