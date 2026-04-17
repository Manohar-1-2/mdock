package overlay

import (
	"fmt"
	"mdock/internal/paths"
	"os"
	"path/filepath"
	"syscall"
)

func Setup(imageName, containerID string) (string, error) {

	base := filepath.Join(paths.ImagesDir(), imageName, "rootfs")

	containerPath := filepath.Join(paths.ContainersDir(), containerID)

	upper := filepath.Join(containerPath, "upper")
	work := filepath.Join(containerPath, "work")
	merged := filepath.Join(containerPath, "merged")

	os.MkdirAll(upper, 0755)
	os.MkdirAll(work, 0755)
	os.MkdirAll(merged, 0755)

	opts := fmt.Sprintf("lowerdir=%s,upperdir=%s,workdir=%s", base, upper, work)

	if err := syscall.Mount("overlay", merged, "overlay", 0, opts); err != nil {
		return "", err
	}

	return merged, nil
}
