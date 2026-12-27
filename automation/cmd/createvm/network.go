package main

import (
	"encoding/xml"
	"fmt"
	"net"
	"os/exec"
	"strings"
)

// netDumpXML models the subset of `virsh net-dumpxml` output needed to find
// a libvirt network's host-side (gateway) address.
type netDumpXML struct {
	IPs []struct {
		Address string `xml:"address,attr"`
	} `xml:"ip"`
}

// resolveBindAddress determines the IP address the kickstart/answer-file
// HTTP server should bind to, so it is reachable from a VM guest attached to
// networkSpec but not exposed on every host interface.
//
//   - If override is non-empty, it is returned unchanged (explicit escape
//     hatch for network types auto-detection can't handle).
//   - Otherwise networkSpec (the --network flag's virt-install-style value,
//     e.g. "network=default,model=virtio" or "bridge=br0") is parsed to find
//     either a libvirt network name or a bridge interface name, and that
//     network/interface's host-side IPv4 address is returned.
func resolveBindAddress(networkSpec, override string) (string, error) {
	if override != "" {
		return override, nil
	}

	if networkSpec == "" {
		return "", fmt.Errorf("cannot auto-detect bind address: --network is empty; use --kickstart-bind-address to override")
	}

	fields := parseNetworkSpec(networkSpec)

	if name, ok := fields["network"]; ok {
		addr, err := libvirtNetworkAddress(name)
		if err != nil {
			return "", fmt.Errorf("auto-detecting bind address for libvirt network %q: %w; use --kickstart-bind-address to override", name, err)
		}
		return addr, nil
	}

	if bridge, ok := fields["bridge"]; ok {
		addr, err := interfaceAddress(bridge)
		if err != nil {
			return "", fmt.Errorf("auto-detecting bind address for bridge %q: %w; use --kickstart-bind-address to override", bridge, err)
		}
		return addr, nil
	}

	return "", fmt.Errorf("cannot auto-detect bind address for --network %q (unsupported network type, e.g. direct/macvtap has no host-local address); use --kickstart-bind-address to override", networkSpec)
}

// parseNetworkSpec parses a virt-install-style comma-separated key=value
// --network value (e.g. "network=default,model=virtio") into a map. Bare
// keys without an "=" (e.g. a leading network name shorthand) are ignored.
func parseNetworkSpec(spec string) map[string]string {
	fields := make(map[string]string)
	for _, part := range strings.Split(spec, ",") {
		key, value, ok := strings.Cut(part, "=")
		if !ok {
			continue
		}
		fields[strings.TrimSpace(key)] = strings.TrimSpace(value)
	}
	return fields
}

// libvirtNetworkAddress returns the host-side IPv4 address libvirt assigned
// to the named virtual network, by parsing `virsh net-dumpxml <name>`.
func libvirtNetworkAddress(name string) (string, error) {
	out, err := exec.Command("virsh", "net-dumpxml", name).Output()
	if err != nil {
		return "", fmt.Errorf("running virsh net-dumpxml %q: %w", name, err)
	}

	var dump netDumpXML
	if err := xml.Unmarshal(out, &dump); err != nil {
		return "", fmt.Errorf("parsing virsh net-dumpxml %q output: %w", name, err)
	}

	for _, ip := range dump.IPs {
		if addr := net.ParseIP(ip.Address); addr != nil && addr.To4() != nil {
			return ip.Address, nil
		}
	}

	return "", fmt.Errorf("no IPv4 address found in virsh net-dumpxml %q output", name)
}

// interfaceAddress returns the first IPv4 address assigned to the named
// network interface (e.g. a bridge device).
func interfaceAddress(ifaceName string) (string, error) {
	iface, err := net.InterfaceByName(ifaceName)
	if err != nil {
		return "", fmt.Errorf("looking up interface %q: %w", ifaceName, err)
	}

	addrs, err := iface.Addrs()
	if err != nil {
		return "", fmt.Errorf("listing addresses for interface %q: %w", ifaceName, err)
	}

	for _, addr := range addrs {
		ipNet, ok := addr.(*net.IPNet)
		if !ok {
			continue
		}
		if ip4 := ipNet.IP.To4(); ip4 != nil {
			return ip4.String(), nil
		}
	}

	return "", fmt.Errorf("no IPv4 address found on interface %q", ifaceName)
}
