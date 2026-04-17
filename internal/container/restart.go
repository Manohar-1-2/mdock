package container

import (
	"encoding/json"
	"fmt"
	"mdock/internal/paths"
	"os"
	"path/filepath"
	"strings"
)

func RestartContainer(containerID string) {
	containerConfigPath := filepath.Join(paths.ContainersDir(), containerID, "config.json")

	data, err := os.ReadFile(containerConfigPath)
	if err != nil {
		fmt.Println("Container not found: ", err)
		return
	}
	var v Container
	json.Unmarshal(data, &v)

	err = Run(append([]string{v.ImageName}, strings.Fields(v.Command)...), v.ID)
	if err != nil {
		fmt.Println("Restart failed", err)
	}

}
