package image

import (
	"encoding/json"
	"fmt"
	"mdock/internal/paths"
	"os"
	"path/filepath"
	"slices"
)

func ListImages() ([]string, error) {
	dirs, err := os.ReadDir(paths.ImagesDir())
	if err != nil {
		return nil, err
	}
	var imageNames []string
	for _, d := range dirs {
		imageName := d.Name()
		imageNames = append(imageNames, imageName)
	}
	return imageNames, nil
}
func isImageExist(imageName string) bool {
	imageNames, err := ListImages()
	if err != nil {
		fmt.Println("Error fetching images")
	}
	return slices.Contains(imageNames, imageName)
}

func GetImgCMD(imageName string) string {
	data, err := os.ReadFile(filepath.Join(paths.ImagesDir(), imageName, "config.json"))
	if err != nil {
		fmt.Println("ERROR:", err)
	}
	var command struct {
		Cmd string `json:"cmd"`
	}
	json.Unmarshal(data, &command)
	return command.Cmd
}
