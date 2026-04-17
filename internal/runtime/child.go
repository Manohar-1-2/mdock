package runtime

import (
	"fmt"
	"os"
	"os/exec"
	"syscall"
	"time"
)

func Child() {
	time.Sleep(500 * time.Millisecond)
	if len(os.Args) < 4 {
		fmt.Println("Child usage: mdock child <rootfs> <command> [args...]")
		os.Exit(2)
	}

	rootfs := os.Args[2]

	fmt.Printf("Running in container: %v\n", os.Args[3:])

	syscall.Sethostname([]byte("mycontainer"))

	if err := syscall.Chroot(rootfs); err != nil {
		fmt.Println("Chroot error:", err)
		os.Exit(1)
	}

	if err := os.Chdir("/"); err != nil {
		fmt.Println("Chdir error:", err)
		os.Exit(1)
	}

	if err := syscall.Mount("proc", "/proc", "proc", 0, ""); err != nil {
		fmt.Println("Mount error:", err)
		os.Exit(1)
	}
	defer syscall.Unmount("/proc", 0)

	cmd := exec.Command(os.Args[3], os.Args[4:]...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		fmt.Printf("Command failed: %v\n", err)
		if exitErr, ok := err.(*exec.ExitError); ok {
			if status, ok := exitErr.Sys().(syscall.WaitStatus); ok {
				os.Exit(status.ExitStatus())
			}
		}
		os.Exit(127)
	}
}
