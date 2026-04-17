package cgroup

import (
	"os"
	"strconv"
)

func Setup(pid int) error {
	cgroupPath := "/sys/fs/cgroup/mydocker"

	os.MkdirAll(cgroupPath, 0755)

	// Memory limit
	os.WriteFile(cgroupPath+"/memory.max", []byte("50000000"), 0644)

	// Process limit
	os.WriteFile(cgroupPath+"/pids.max", []byte("20"), 0644)

	// Attach process
	return os.WriteFile(cgroupPath+"/cgroup.procs", []byte(strconv.Itoa(pid)), 0644)
}