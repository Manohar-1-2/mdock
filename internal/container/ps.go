package container

import (
	"encoding/json"
	"fmt"
	"mdock/internal/paths"
	"os"
	"path/filepath"
	"syscall"
)

type Container struct {
	ID        string `json:"id"`
	PID       int    `json:"pid"`
	Command   string `json:"command"`
	Status    string `json:"status"`
	ImageName string `json:"imageName"`
	IP        string `json:"ip,omitempty"`
	HostVeth  string `json:"hostVeth,omitempty"`
}

func List() {
	files, _ := os.ReadDir(paths.ContainersDir())
	fmt.Printf("%-20s %-10s %-10s %-15s\n", "ID", "PID", "STATUS", "IP")
	for _, f := range files {
		id := f.Name()

		data, err := os.ReadFile(filepath.Join(paths.ContainersDir(), id, "config.json"))
		if err != nil {
			continue
		}
		var c Container
		err = json.Unmarshal(data, &c)
		if c.Status == "running" && !isPIDRunning(c.PID) {
			c.Status = "exited"
			updateContainerStatus(c.ID, c.Status)
		}
		fmt.Printf("%-20s %-10d %-10s %-15s\n", c.ID, c.PID, c.Status, c.IP)

	}
}

func isPIDRunning(pid int) bool {
	if pid <= 0 {
		return false
	}
	err := syscall.Kill(pid, 0)
	return err == nil || err == syscall.EPERM
}
