package image

import (
	"encoding/json"
	"fmt"
	"io"
	"mdock/internal/paths"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func copyFile(src, dst string) error {
	srcFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer srcFile.Close()

	srcInfo, err := srcFile.Stat()
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}

	dstFile, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, srcInfo.Mode().Perm())
	if err != nil {
		return err
	}
	defer dstFile.Close()

	_, err = io.Copy(dstFile, srcFile)
	if err != nil {
		return err
	}

	return os.Chmod(dst, srcInfo.Mode().Perm())
}

func copyDir(src, dst string) error {
	return filepath.Walk(src, func(path string, info os.FileInfo, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}

		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}

		targetPath := filepath.Join(dst, rel)
		if info.Mode()&os.ModeSymlink != 0 {
			linkTarget, err := os.Readlink(path)
			if err != nil {
				return err
			}
			if err := os.MkdirAll(filepath.Dir(targetPath), 0o755); err != nil {
				return err
			}
			_ = os.Remove(targetPath)
			return os.Symlink(linkTarget, targetPath)
		}
		if info.IsDir() {
			return os.MkdirAll(targetPath, 0o755)
		}
		return copyFile(path, targetPath)
	})
}

func copyPath(src, dst string) error {
	info, err := os.Lstat(src)
	if err != nil {
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		linkTarget, err := os.Readlink(src)
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return err
		}
		_ = os.Remove(dst)
		return os.Symlink(linkTarget, dst)
	}
	if info.IsDir() {
		return copyDir(src, dst)
	}
	return copyFile(src, dst)
}

func saveCMD(imageName string, cmd string) {
	data, _ := json.Marshal(struct {
		Cmd string `json:"cmd"`
	}{Cmd: cmd})

	if err := os.WriteFile(filepath.Join(paths.ImagesDir(), imageName, "config.json"), data, 0o644); err != nil {
		fmt.Println("ERROR:", err)
	}
}

func rootfsDestination(rootfs string, instructionDest string) (string, error) {
	cleanDest := filepath.Clean(strings.TrimPrefix(instructionDest, "/"))
	if cleanDest == "." {
		return rootfs, nil
	}
	target := filepath.Join(rootfs, cleanDest)
	rel, err := filepath.Rel(rootfs, target)
	if err != nil {
		return "", err
	}
	if strings.HasPrefix(rel, "..") {
		return "", fmt.Errorf("copy destination escapes rootfs: %s", instructionDest)
	}
	return target, nil
}

func RunCommand(imageName string, command string) {
	rootfs := filepath.Join(paths.ImagesDir(), imageName, "rootfs")
	cmd := exec.Command("chroot", rootfs, "/bin/sh", "-c", command)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	if err := cmd.Run(); err != nil {
		fmt.Println("RUN failed:", err)
	}
}

func Build(imageName, sourcePath string) {
	contextPath := paths.ResolveFromRoot(sourcePath)
	instructions, err := ParseMdockFile(filepath.Join(contextPath, "MdockFile"))
	if err != nil {
		fmt.Println("Error parsing MdockFile:", err)
		return
	}

	imageDir := filepath.Join(paths.ImagesDir(), imageName)
	rootfs := filepath.Join(imageDir, "rootfs")
	var baseRootfs string

	for _, instruction := range instructions {
		switch instruction.Type {
		case "FROM":
			if len(instruction.Args) != 1 {
				fmt.Println("Invalid FROM instruction")
				return
			}
			baseImageName := instruction.Args[0]
			if !isImageExist(baseImageName) {
				fmt.Println("Base image not found:", baseImageName)
				return
			}

			baseRootfs = filepath.Join(paths.ImagesDir(), baseImageName, "rootfs")
			if err := os.RemoveAll(rootfs); err != nil {
				fmt.Println("Error resetting rootfs:", err)
				return
			}
			if err := copyDir(baseRootfs, rootfs); err != nil {
				fmt.Println("Error copying base image:", err)
				return
			}

		case "COPY":
			if baseRootfs == "" {
				fmt.Println("COPY instruction before FROM is not allowed")
				return
			}
			if len(instruction.Args) != 2 {
				fmt.Println("Invalid COPY instruction")
				return
			}

			src := filepath.Join(contextPath, instruction.Args[0])
			dst, err := rootfsDestination(rootfs, instruction.Args[1])
			if err != nil {
				fmt.Println("Invalid COPY destination:", err)
				return
			}

			if err := copyPath(src, dst); err != nil {
				fmt.Println("Error copying files:", err)
				return
			}

		case "CMD":
			if len(instruction.Args) == 0 {
				fmt.Println("Invalid CMD instruction")
				return
			}
			saveCMD(imageName, strings.Join(instruction.Args, " "))
		case "RUN":
			if len(instruction.Args) == 0 {
				fmt.Println("Invalid RUN instruction")
				return
			}
			RunCommand(imageName, strings.Join(instruction.Args, " "))
		}
	}
}
