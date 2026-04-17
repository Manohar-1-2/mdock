package container

import (
	"encoding/json"
	"errors"
	"fmt"
	"mdock/internal/cgroup"
	"mdock/internal/image"
	"mdock/internal/network"
	"mdock/internal/overlay"
	"mdock/internal/paths"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

func Run(args []string, containerIDOpt ...string) error {
	if len(args) < 1 {
		return errors.New("usage: mdock run <image> [command...]")
	}

	var containerID string

	if len(containerIDOpt) > 0 {
		containerID = containerIDOpt[0]
	} else {
		containerID = strconv.FormatInt(time.Now().UnixNano(), 10)
	}

	imageName := args[0]
	commandArgs := args[1:]
	if len(commandArgs) == 0 {
		cfg := strings.TrimSpace(image.GetImgCMD(imageName))
		if cfg == "" {
			return fmt.Errorf("image %s has no default CMD", imageName)
		}
		commandArgs = strings.Fields(cfg)
	}

	if len(commandArgs) == 0 {
		return errors.New("no command provided")
	}

	merged, err := overlay.Setup(imageName, containerID)
	if err != nil {
		fmt.Println("Overlay error:", err)
		return err
	}
	defer syscall.Unmount(merged, 0)

	fmt.Printf("Running %v\n", append([]string{imageName}, commandArgs...))

	cmd := exec.Command("/proc/self/exe", append([]string{"child", merged}, commandArgs...)...)

	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	cmd.SysProcAttr = &syscall.SysProcAttr{
		Cloneflags: syscall.CLONE_NEWUTS |
			syscall.CLONE_NEWPID |
			syscall.CLONE_NEWNS |
			syscall.CLONE_NEWNET,
	}

	if err := cmd.Start(); err != nil {
		fmt.Println("Error:", err)
		return err
	}

	if err := network.EnsureBridge(); err != nil {
		fmt.Println("Network bridge error:", err)
		_ = cmd.Process.Kill()
		_, _ = cmd.Process.Wait()
		return err
	}
	netCfg, err := network.SetupContainerNetwork(containerID, cmd.Process.Pid)
	if err != nil {
		fmt.Println("Network setup error:", err)
		_ = cmd.Process.Kill()
		_, _ = cmd.Process.Wait()
		return err
	}
	defer network.CleanupContainerNetwork(netCfg.HostVeth)

	// Apply cgroup
	if err := cgroup.Setup(cmd.Process.Pid); err != nil {
		fmt.Println("Cgroup error:", err)
		_ = cmd.Process.Kill()
		_, _ = cmd.Process.Wait()
		return err
	}

	containerPath := filepath.Join(paths.ContainersDir(), containerID)
	if err := os.MkdirAll(containerPath, 0o755); err != nil {
		_ = cmd.Process.Kill()
		_, _ = cmd.Process.Wait()
		return err
	}
	if err := os.WriteFile(filepath.Join(containerPath, "pid"), []byte(strconv.Itoa(cmd.Process.Pid)), 0o644); err != nil {
		_ = cmd.Process.Kill()
		_, _ = cmd.Process.Wait()
		return err
	}

	configData, _ := json.MarshalIndent(Container{
		ID:        containerID,
		PID:       cmd.Process.Pid,
		Command:   strings.Join(commandArgs, " "),
		Status:    "running",
		ImageName: imageName,
		IP:        netCfg.IP,
		HostVeth:  netCfg.HostVeth,
	}, "", "  ")
	if err := os.WriteFile(filepath.Join(containerPath, "config.json"), configData, 0o644); err != nil {
		_ = cmd.Process.Kill()
		_, _ = cmd.Process.Wait()
		return err
	}

	waitErr := cmd.Wait()
	finalStatus := "exited"
	if waitErr != nil {
		finalStatus = "failed"
	}
	updateContainerStatus(containerID, finalStatus)
	return waitErr
}

func updateContainerStatus(containerID, status string) {
	configPath := filepath.Join(paths.ContainersDir(), containerID, "config.json")
	data, err := os.ReadFile(configPath)
	if err != nil {
		return
	}

	var c Container
	if err := json.Unmarshal(data, &c); err != nil {
		return
	}
	c.Status = status

	updated, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return
	}
	_ = os.WriteFile(configPath, updated, 0o644)
}
