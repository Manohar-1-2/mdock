package container

import (
	"fmt"
	"mdock/internal/paths"
	"os"
	"path/filepath"
)

func Remove(id string) {
	err := os.RemoveAll(filepath.Join(paths.ContainersDir(), id))
	if err != nil {
		fmt.Println("Error removing container:", err)
		return
	}

	fmt.Println("Removed container", id)
}
