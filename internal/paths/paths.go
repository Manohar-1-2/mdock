package paths

import (
	"os"
	"path/filepath"
)

var root = detectRoot()

func Root() string {
	return root
}

func ImagesDir() string {
	return filepath.Join(root, "images")
}

func ContainersDir() string {
	return filepath.Join(root, "containers")
}

func ResolveFromRoot(p string) string {
	if filepath.IsAbs(p) {
		return p
	}
	return filepath.Join(root, p)
}

func detectRoot() string {
	if home := os.Getenv("MDOCK_HOME"); home != "" {
		if abs, err := filepath.Abs(home); err == nil {
			return abs
		}
		return home
	}

	cwd, _ := os.Getwd()
	if root, ok := findProjectRoot(cwd); ok {
		return root
	}

	exe, err := os.Executable()
	if err == nil {
		if root, ok := findProjectRoot(filepath.Dir(exe)); ok {
			return root
		}
	}

	if cwd != "" {
		return cwd
	}
	return "."
}

func findProjectRoot(start string) (string, bool) {
	if start == "" {
		return "", false
	}

	dir := start
	for {
		if isProjectRoot(dir) {
			return dir, true
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", false
		}
		dir = parent
	}
}

func isProjectRoot(dir string) bool {
	if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
		return true
	}

	_, imgErr := os.Stat(filepath.Join(dir, "images"))
	_, contErr := os.Stat(filepath.Join(dir, "containers"))
	return imgErr == nil && contErr == nil
}
