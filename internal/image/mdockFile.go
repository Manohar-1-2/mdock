package image

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type Instruction struct {
	Type string
	Args []string
}

func ParseMdockFile(path string) ([]Instruction, error) {
	file, err := os.Open(path)
	if err != nil {
		fmt.Println("Unable open mdockfile: ", err)
		return nil, err
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	var ins []Instruction
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		p := strings.Fields(line)
		if len(p) == 0 {
			continue
		}
		in := Instruction{
			Type: strings.ToUpper(p[0]),
			Args: p[1:],
		}
		ins = append(ins, in)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return ins, nil
}
