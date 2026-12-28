package main

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
)

// vmOptions holds the resolved parameters needed to build the virt-install
// invocation for creating and unattended-installing a VM.
type vmOptions struct {
	name            string
	memoryMiB       uint
	cpus            uint
	rootDiskSize    uint // GiB
	storageDiskSize uint // GiB
	network         string
	osVariant       string
	diskDir         string
	isoPath         string
	installMethod   string // "anaconda" or "autoyast"
	answerFileURL   string
	graphicsType    string // "vnc" or "spice"
	bindAddr        string // listen address for the graphics server
}

// diskPaths returns the root and storage disk image paths for opts, in that
// order.
func (opts vmOptions) diskPaths() (rootDisk, storageDisk string) {
	return filepath.Join(opts.diskDir, opts.name+"-root.qcow2"),
		filepath.Join(opts.diskDir, opts.name+"-storage.qcow2")
}

// installerKernelArg returns the kernel command-line argument that tells
// the in-guest installer where to fetch its unattended answer file.
func installerKernelArg(installMethod, answerFileURL string) (string, error) {
	switch installMethod {
	case "anaconda":
		return "inst.text inst.ks=" + answerFileURL, nil
	case "autoyast":
		return "textmode=1 autoyast=" + answerFileURL, nil
	default:
		return "", fmt.Errorf("unsupported install method %q", installMethod)
	}
}

// networkArg returns opts.network augmented with "model=virtio", unless the
// caller already specified a model.
func networkArg(network string) string {
	for _, part := range strings.Split(network, ",") {
		key, _, ok := strings.Cut(part, "=")
		if ok && strings.TrimSpace(key) == "model" {
			return network
		}
	}
	return network + ",model=virtio"
}

// graphicsArg returns the --graphics value for virt-install: the given
// backend ("vnc" or "spice"), listening on bindAddr so the console is
// reachable wherever the libvirt network is reachable without exposing it
// on every host interface.
func graphicsArg(graphicsType, bindAddr string) string {
	return fmt.Sprintf("%s,listen=%s", graphicsType, bindAddr)
}

// buildVirtInstallCmd constructs the virt-install command that creates and
// unattended-installs the VM described by opts. virt-install's own CLI
// doesn't attach interactively (--noautoconsole) and blocks until
// installation finishes (--wait -1); a VNC or SPICE graphics device (per
// opts.graphicsType) plus a serial console device are both present so the
// installer's output can optionally be watched live via --attach-console,
// with --location/--extra-args pointing the in-guest installer at the
// HTTP-served answer file.
func buildVirtInstallCmd(opts vmOptions) (*exec.Cmd, error) {
	kernelArg, err := installerKernelArg(opts.installMethod, opts.answerFileURL)
	if err != nil {
		return nil, err
	}

	rootDisk, storageDisk := opts.diskPaths()
	extraArgs := fmt.Sprintf("%s console=ttyS0,115200n8 console=tty0", kernelArg)

	// Unlike virtio/scsi, libvirt requires an explicit, non-empty "serial"
	// for NVMe controllers. Both disks here land on the same auto-assigned
	// NVMe controller (as separate namespaces), and libvirt requires every
	// disk on a controller to share that controller's serial, so both
	// --disk entries must use the identical value, not one each.
	nvmeSerial := opts.name + "-nvme0"

	args := []string{
		"--name", opts.name,
		"--memory", fmt.Sprintf("%d", opts.memoryMiB),
		"--vcpus", fmt.Sprintf("%d", opts.cpus),
		"--os-variant", opts.osVariant,
		"--disk", fmt.Sprintf("path=%s,size=%d,format=qcow2,bus=nvme,serial=%s", rootDisk, opts.rootDiskSize, nvmeSerial),
		"--disk", fmt.Sprintf("path=%s,size=%d,format=qcow2,bus=nvme,serial=%s", storageDisk, opts.storageDiskSize, nvmeSerial),
		"--network", networkArg(opts.network),
		"--boot", "uefi",
		"--graphics", graphicsArg(opts.graphicsType, opts.bindAddr),
		"--console", "pty,target_type=serial",
		"--noautoconsole",
		"--wait", "-1",
		"--location", opts.isoPath,
		"--extra-args", extraArgs,
	}

	return exec.Command("virt-install", args...), nil
}
