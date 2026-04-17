package network

import (
	"fmt"
	"hash/fnv"
	"os/exec"
	"strconv"
	"strings"
)

const (
	BridgeName      = "mdock0"
	BridgeCIDR      = "10.200.0.1/24"
	SubnetCIDR      = "10.200.0.0/24"
	GatewayIP       = "10.200.0.1"
	containerIfName = "eth0"
)

type ContainerNet struct {
	IP       string
	HostVeth string
}

func EnsureBridge() error {
	if !linkExists(BridgeName) {
		if err := runCmd("ip", "link", "add", BridgeName, "type", "bridge"); err != nil {
			return fmt.Errorf("create bridge: %w", err)
		}
	}

	if !bridgeHasCIDR(BridgeName, BridgeCIDR) {
		if err := runCmd("ip", "addr", "add", BridgeCIDR, "dev", BridgeName); err != nil && !isAlreadyExists(err) {
			return fmt.Errorf("assign bridge address: %w", err)
		}
	}

	if err := runCmd("ip", "link", "set", BridgeName, "up"); err != nil {
		return fmt.Errorf("bring bridge up: %w", err)
	}

	if err := runCmd("sysctl", "-w", "net.ipv4.ip_forward=1"); err != nil {
		return fmt.Errorf("enable ip forwarding: %w", err)
	}

	if err := ensureMasqueradeRule(); err != nil {
		return fmt.Errorf("configure nat masquerade: %w", err)
	}

	return nil
}

func SetupContainerNetwork(containerID string, pid int) (ContainerNet, error) {
	netCfg := ContainerNet{
		IP:       allocateIP(containerID),
		HostVeth: hostVethName(containerID),
	}
	containerVeth := containerVethName(containerID)

	if err := runCmd("ip", "link", "add", netCfg.HostVeth, "type", "veth", "peer", "name", containerVeth); err != nil {
		return ContainerNet{}, fmt.Errorf("create veth pair: %w", err)
	}
	cleanupOnErr := true
	defer func() {
		if cleanupOnErr {
			_ = CleanupContainerNetwork(netCfg.HostVeth)
		}
	}()

	if err := runCmd("ip", "link", "set", containerVeth, "netns", strconv.Itoa(pid)); err != nil {
		return ContainerNet{}, fmt.Errorf("move veth into netns: %w", err)
	}

	if err := runCmd("ip", "link", "set", netCfg.HostVeth, "master", BridgeName); err != nil {
		return ContainerNet{}, fmt.Errorf("attach host veth to bridge: %w", err)
	}
	if err := runCmd("ip", "link", "set", netCfg.HostVeth, "up"); err != nil {
		return ContainerNet{}, fmt.Errorf("bring host veth up: %w", err)
	}

	nsPrefix := []string{"-t", strconv.Itoa(pid), "-n", "ip"}
	if err := runCmd("nsenter", append(nsPrefix, "link", "set", "lo", "up")...); err != nil {
		return ContainerNet{}, fmt.Errorf("bring loopback up: %w", err)
	}
	if err := runCmd("nsenter", append(nsPrefix, "link", "set", containerVeth, "name", containerIfName)...); err != nil {
		return ContainerNet{}, fmt.Errorf("rename container interface: %w", err)
	}
	if err := runCmd("nsenter", append(nsPrefix, "addr", "add", netCfg.IP+"/24", "dev", containerIfName)...); err != nil {
		return ContainerNet{}, fmt.Errorf("assign container ip: %w", err)
	}
	if err := runCmd("nsenter", append(nsPrefix, "link", "set", containerIfName, "up")...); err != nil {
		return ContainerNet{}, fmt.Errorf("bring container interface up: %w", err)
	}
	if err := runCmd("nsenter", append(nsPrefix, "route", "replace", "default", "via", GatewayIP)...); err != nil {
		return ContainerNet{}, fmt.Errorf("set default route: %w", err)
	}

	cleanupOnErr = false
	return netCfg, nil
}

func CleanupContainerNetwork(hostVeth string) error {
	if hostVeth == "" || !linkExists(hostVeth) {
		return nil
	}
	return runCmd("ip", "link", "del", hostVeth)
}

func allocateIP(containerID string) string {
	h := fnv.New32a()
	_, _ = h.Write([]byte(containerID))
	last := int(h.Sum32()%240) + 10
	return fmt.Sprintf("10.200.0.%d", last)
}

func hostVethName(containerID string) string {
	suffix := shortID(containerID)
	return "mdh" + suffix
}

func containerVethName(containerID string) string {
	suffix := shortID(containerID)
	return "mdc" + suffix
}

func shortID(containerID string) string {
	id := containerID
	if len(id) > 10 {
		id = id[len(id)-10:]
	}
	return id
}

func linkExists(name string) bool {
	return runCmd("ip", "link", "show", name) == nil
}

func bridgeHasCIDR(bridgeName, cidr string) bool {
	out, err := exec.Command("ip", "-4", "addr", "show", "dev", bridgeName).CombinedOutput()
	if err != nil {
		return false
	}
	return strings.Contains(string(out), cidr)
}

func runCmd(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		msg := strings.TrimSpace(string(out))
		if msg == "" {
			return err
		}
		return fmt.Errorf("%w: %s", err, msg)
	}
	return nil
}

func isAlreadyExists(err error) bool {
	if err == nil {
		return false
	}
	return strings.Contains(err.Error(), "File exists")
}

func ensureMasqueradeRule() error {
	iptablesBin := ""
	for _, candidate := range []string{"iptables", "iptables-nft"} {
		if _, err := exec.LookPath(candidate); err == nil {
			iptablesBin = candidate
			break
		}
	}

	if iptablesBin == "" {
		// Keep networking isolation working even when NAT tooling is unavailable.
		// In this mode containers can still communicate on the bridge, but outbound
		// internet access may not work.
		fmt.Println("Warning: iptables not found; skipping NAT setup (outbound internet may not work)")
		return nil
	}

	masqRule := []string{"-s", SubnetCIDR, "!", "-o", BridgeName, "-j", "MASQUERADE"}
	checkArgs := append([]string{"-t", "nat", "-C", "POSTROUTING"}, masqRule...)
	if err := runCmd(iptablesBin, checkArgs...); err == nil {
		return nil
	}

	addArgs := append([]string{"-t", "nat", "-A", "POSTROUTING"}, masqRule...)
	return runCmd(iptablesBin, addArgs...)
}
