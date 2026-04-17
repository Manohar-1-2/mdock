package container

import (
	"errors"
	"fmt"
	"mdock/internal/paths"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

func Stop(id string) {
	pidPath := filepath.Join(paths.ContainersDir(), id, "pid")
	data, err := os.ReadFile(pidPath)
	if err != nil {
		fmt.Println(pidPath)
		fmt.Println("Container not found")
		return
	}
	pid, _ := strconv.Atoi(strings.TrimSpace(string(data)))

	err = syscall.Kill(pid, syscall.SIGTERM)
	if err != nil {
		if errors.Is(err, syscall.ESRCH) {
			updateContainerStatus(id, "exited")
			fmt.Println("Container already exited", id)
			return
		}
		fmt.Println("Container not stopped : ", err)
		return
	}
	updateContainerStatus(id, "stopped")
	fmt.Println("Stopped container", id)

}
