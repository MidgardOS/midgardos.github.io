package main

import (
	"strings"
	"testing"
)

func TestInstallerKernelArg(t *testing.T) {
	cases := []struct {
		method  string
		url     string
		want    string
		wantErr bool
	}{
		{"anaconda", "http://192.168.122.1:8080/ks.cfg", "inst.ks=http://192.168.122.1:8080/ks.cfg", false},
		{"autoyast", "http://192.168.122.1:8080/autoinst.xml", "autoyast=http://192.168.122.1:8080/autoinst.xml", false},
		{"bogus", "http://example.com/x", "", true},
	}

	for _, c := range cases {
		got, err := installerKernelArg(c.method, c.url)
		if c.wantErr {
			if err == nil {
				t.Fatalf("installerKernelArg(%q, %q) = nil error, want error", c.method, c.url)
			}
			continue
		}
		if err != nil {
			t.Fatalf("installerKernelArg(%q, %q) returned error: %v", c.method, c.url, err)
		}
		if got != c.want {
			t.Fatalf("installerKernelArg(%q, %q) = %q, want %q", c.method, c.url, got, c.want)
		}
	}
}

func TestNetworkArg(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"network=default", "network=default,model=virtio"},
		{"bridge=br0,model=e1000e", "bridge=br0,model=e1000e"},
		{"type=direct,source=eth0", "type=direct,source=eth0,model=virtio"},
	}

	for _, c := range cases {
		got := networkArg(c.in)
		if got != c.want {
			t.Fatalf("networkArg(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestBuildVirtInstallCmd(t *testing.T) {
	opts := vmOptions{
		name:            "test-vm",
		memoryMiB:       4096,
		cpus:            2,
		rootDiskSize:    40,
		storageDiskSize: 100,
		network:         "network=default",
		osVariant:       "fedora39",
		diskDir:         "/var/lib/libvirt/images",
		isoPath:         "/tmp/fedora.iso",
		installMethod:   "anaconda",
		answerFileURL:   "http://192.168.122.1:8080/ks.cfg",
	}

	cmd, err := buildVirtInstallCmd(opts)
	if err != nil {
		t.Fatalf("buildVirtInstallCmd returned error: %v", err)
	}

	joined := strings.Join(cmd.Args, " ")
	for _, want := range []string{
		"virt-install",
		"--name test-vm",
		"--memory 4096",
		"--vcpus 2",
		"--os-variant fedora39",
		"path=/var/lib/libvirt/images/test-vm-root.qcow2,size=40,format=qcow2,bus=nvme,serial=test-vm-root",
		"path=/var/lib/libvirt/images/test-vm-storage.qcow2,size=100,format=qcow2,bus=nvme,serial=test-vm-storage",
		"--network network=default,model=virtio",
		"--boot uefi",
		"--graphics none",
		"--noautoconsole",
		"--wait -1",
		"--location /tmp/fedora.iso",
		"inst.ks=http://192.168.122.1:8080/ks.cfg",
	} {
		if !strings.Contains(joined, want) {
			t.Errorf("virt-install args missing %q; got: %s", want, joined)
		}
	}

	rootDisk, storageDisk := opts.diskPaths()
	if rootDisk != "/var/lib/libvirt/images/test-vm-root.qcow2" {
		t.Errorf("diskPaths() root = %q, want %q", rootDisk, "/var/lib/libvirt/images/test-vm-root.qcow2")
	}
	if storageDisk != "/var/lib/libvirt/images/test-vm-storage.qcow2" {
		t.Errorf("diskPaths() storage = %q, want %q", storageDisk, "/var/lib/libvirt/images/test-vm-storage.qcow2")
	}
}

func TestBuildVirtInstallCmdAutoyast(t *testing.T) {
	opts := vmOptions{
		name:          "suse-vm",
		installMethod: "autoyast",
		answerFileURL: "http://192.168.122.1:8080/autoinst.xml",
		diskDir:       "/var/lib/libvirt/images",
	}

	cmd, err := buildVirtInstallCmd(opts)
	if err != nil {
		t.Fatalf("buildVirtInstallCmd returned error: %v", err)
	}

	joined := strings.Join(cmd.Args, " ")
	if !strings.Contains(joined, "autoyast=http://192.168.122.1:8080/autoinst.xml") {
		t.Errorf("virt-install args missing autoyast kernel arg; got: %s", joined)
	}
}
