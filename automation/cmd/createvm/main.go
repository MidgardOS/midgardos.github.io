package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/pflag"
)

const version = "2026.12-1"

/*
Create VM command

This command is used to create a virtual machine via LibVirt and QEMU.

It takes the following required command line arguments:

	--name, -n              Name of the virtual machine
	--memory, -m            Amount of memory for the virtual machine, in MiB (plain integer)
	--cpus, -c              Number of CPU cores for the virtual machine
	--root-disk-size, -r    Size of the root disk for the virtual machine, in GiB (plain integer)
	--storage-disk-size, -s Size of the storage disk for the virtual machine, in GiB (plain integer)
	--network, -N           Network configuration for the virtual machine
	--port, -p              Port to be used by the internal web server for the answer file for the automated installation
	--answer-file, -a       Name of the file containing the kickstart (Anaconda) or AutoYaST
	                        (openSUSE) configuration for automated installation.
	                        --kickstart-file, -k is accepted as a deprecated alias.
	--os-variant            Target libvirt/osinfo OS variant (e.g. fedora39, opensuse-tumbleweed),
	                        passed to virt-install --os-variant.

At least one of --iso or --iso-url must also be provided:

	--iso, -i               Path to the Linux distribution ISO. If omitted, defaults to
	                        <iso-cache-dir>/<basename of --iso-url>.
	--iso-url               URL to download the Linux distribution ISO from, if it is not
	                        already present at --iso.

Optional flags:

	--iso-sha256            Expected SHA-256 checksum of the ISO; verified after download or,
	                        for a pre-existing/cached ISO, before it is reused.
	--iso-cache-dir         Directory used to cache downloaded ISOs (default /var/cache/midgardos/createvm/iso).
	--install-method        Target installer: "anaconda" or "autoyast". If omitted, inferred from
	                        the resolved ISO's filename; the command fails if inference is ambiguous.
	--kickstart-bind-address Explicit bind address for the answer-file web server, overriding
	                        auto-detection from --network.
	--install-timeout       Minutes to wait for the installation to complete before forcing
	                        shutdown (default 60; 0 disables the timeout).
	--disk-dir              Directory holding the root/storage qcow2 disk images
	                        (default /var/lib/libvirt/images).
	--graphics-type         Graphics backend for the VM's display: "vnc" or "spice" (default vnc).
	--attach-console        Once the VM is created, print the VNC/SPICE connection URI (via
	                        virsh domdisplay) so the installer can be watched live with a
	                        VNC/SPICE client, for debugging. Does not require a TTY.
	--help, -h              Show help message for the create VM command
	--version, -v           Show version information for the create VM command
*/
func main() {
	var (
		name               string
		memory             uint
		cpus               uint
		rootDiskSize       uint
		storageDiskSize    uint
		network            string
		iso                string
		isoURL             string
		isoSHA256          string
		isoCacheDir        string
		port               uint16
		answerFile         string
		kickstartFileAlias string
		installMethod      string
		kickstartBindAddr  string
		installTimeout     uint
		osVariant          string
		diskDir            string
		graphicsType       string
		attachConsole      bool
		showHelp           bool
		showVersion        bool
	)

	pflag.StringVarP(&name, "name", "n", "", "Name of the virtual machine")
	pflag.UintVarP(&memory, "memory", "m", 0, "Amount of memory for the virtual machine, in MiB")
	pflag.UintVarP(&cpus, "cpus", "c", 0, "Number of CPU cores for the virtual machine")
	pflag.UintVarP(&rootDiskSize, "root-disk-size", "r", 0, "Size of the root disk for the virtual machine, in GiB")
	pflag.UintVarP(&storageDiskSize, "storage-disk-size", "s", 0, "Size of the storage disk for the virtual machine, in GiB")
	pflag.StringVarP(&network, "network", "N", "", "Network configuration for the virtual machine")
	pflag.StringVarP(&iso, "iso", "i", "", "Path to the Linux distribution ISO")
	pflag.StringVar(&isoURL, "iso-url", "", "URL to download the Linux distribution ISO from, if not already present at --iso")
	pflag.StringVar(&isoSHA256, "iso-sha256", "", "Expected SHA-256 checksum of the ISO")
	pflag.StringVar(&isoCacheDir, "iso-cache-dir", "/var/cache/midgardos/createvm/iso", "Directory used to cache downloaded ISOs")
	pflag.Uint16VarP(&port, "port", "p", 0, "Port used by the internal web server for the answer file")
	pflag.StringVarP(&answerFile, "answer-file", "a", "", "Name of the file containing the kickstart or AutoYaST configuration for automated installation")
	pflag.StringVarP(&kickstartFileAlias, "kickstart-file", "k", "", "Deprecated alias for --answer-file")
	pflag.StringVar(&installMethod, "install-method", "", "Target installer: anaconda or autoyast (inferred from the ISO filename if omitted)")
	pflag.StringVar(&kickstartBindAddr, "kickstart-bind-address", "", "Explicit bind address for the answer-file web server, overriding auto-detection from --network")
	pflag.UintVar(&installTimeout, "install-timeout", 60, "Minutes to wait for installation to complete before forcing shutdown (0 disables)")
	pflag.StringVar(&osVariant, "os-variant", "", "Target libvirt/osinfo OS variant (e.g. fedora39, opensuse-tumbleweed)")
	pflag.StringVar(&diskDir, "disk-dir", "/var/lib/libvirt/images", "Directory holding the root/storage qcow2 disk images")
	pflag.StringVar(&graphicsType, "graphics-type", "vnc", "Graphics backend for the VM's display: vnc or spice")
	pflag.BoolVar(&attachConsole, "attach-console", false, "Once the VM is created, print the VNC/SPICE connection URI to watch the installer live")
	pflag.BoolVarP(&showHelp, "help", "h", false, "Show help message for the create VM command")
	pflag.BoolVarP(&showVersion, "version", "v", false, "Show version information for the create VM command")
	if err := pflag.CommandLine.MarkDeprecated("kickstart-file", "use --answer-file instead"); err != nil {
		panic(err)
	}

	pflag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: createvm [options]\n\n")
		pflag.PrintDefaults()
	}

	pflag.Parse()

	if showHelp {
		pflag.Usage()
		os.Exit(0)
	}

	if showVersion {
		fmt.Printf("createvm version %s\n", version)
		os.Exit(0)
	}

	if pflag.NArg() > 0 {
		fmt.Fprintf(os.Stderr, "createvm: unexpected positional argument(s): %v\n", pflag.Args())
		fmt.Fprintln(os.Stderr, "createvm: this usually means a flag was passed with a single dash (e.g. -name) instead of --name or -n;")
		fmt.Fprintln(os.Stderr, "createvm: single-dash multi-letter options are parsed as shorthand clusters, not long names.")
		fmt.Fprintln(os.Stderr)
		pflag.Usage()
		os.Exit(2)
	}

	if answerFile == "" {
		answerFile = kickstartFileAlias
	}

	installMethod = strings.ToLower(strings.TrimSpace(installMethod))
	if installMethod != "" && installMethod != "anaconda" && installMethod != "autoyast" {
		fmt.Fprintf(os.Stderr, "createvm: invalid --install-method %q (must be \"anaconda\" or \"autoyast\")\n\n", installMethod)
		pflag.Usage()
		os.Exit(2)
	}

	graphicsType = strings.ToLower(strings.TrimSpace(graphicsType))
	if graphicsType != "vnc" && graphicsType != "spice" {
		fmt.Fprintf(os.Stderr, "createvm: invalid --graphics-type %q (must be \"vnc\" or \"spice\")\n\n", graphicsType)
		pflag.Usage()
		os.Exit(2)
	}

	var missing []string
	if name == "" {
		missing = append(missing, "--name")
	}
	if memory == 0 {
		missing = append(missing, "--memory")
	}
	if cpus == 0 {
		missing = append(missing, "--cpus")
	}
	if rootDiskSize == 0 {
		missing = append(missing, "--root-disk-size")
	}
	if storageDiskSize == 0 {
		missing = append(missing, "--storage-disk-size")
	}
	if network == "" {
		missing = append(missing, "--network")
	}
	if iso == "" && isoURL == "" {
		missing = append(missing, "--iso or --iso-url")
	}
	if port == 0 {
		missing = append(missing, "--port")
	}
	if answerFile == "" {
		missing = append(missing, "--answer-file")
	}
	if osVariant == "" {
		missing = append(missing, "--os-variant")
	}

	if len(missing) > 0 {
		fmt.Fprintf(os.Stderr, "createvm: missing required flag(s): %v\n\n", missing)
		pflag.Usage()
		os.Exit(2)
	}

	if _, err := os.Stat(answerFile); err != nil {
		fmt.Fprintf(os.Stderr, "createvm: answer file %q not found: %v\n", answerFile, err)
		os.Exit(1)
	}

	isoPath, err := resolveISO(iso, isoURL, isoCacheDir, isoSHA256)
	if err != nil {
		fmt.Fprintf(os.Stderr, "createvm: %v\n", err)
		os.Exit(1)
	}

	if installMethod == "" {
		inferred, err := inferInstallMethod(isoPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "createvm: %v\n", err)
			os.Exit(1)
		}
		installMethod = inferred
	}

	bindAddr, err := resolveBindAddress(network, kickstartBindAddr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "createvm: %v\n", err)
		os.Exit(1)
	}

	srv := newKickstartServer(bindAddr, port, filepath.Dir(answerFile))
	answerFileURL := srv.URL(answerFileURLName(answerFile))

	opts := vmOptions{
		name:            name,
		memoryMiB:       memory,
		cpus:            cpus,
		rootDiskSize:    rootDiskSize,
		storageDiskSize: storageDiskSize,
		network:         network,
		osVariant:       osVariant,
		diskDir:         diskDir,
		isoPath:         isoPath,
		installMethod:   installMethod,
		answerFileURL:   answerFileURL,
		graphicsType:    graphicsType,
		bindAddr:        bindAddr,
	}
	rootDisk, storageDisk := opts.diskPaths()
	diskPaths := []string{rootDisk, storageDisk}

	installCmd, err := buildVirtInstallCmd(opts)
	if err != nil {
		fmt.Fprintf(os.Stderr, "createvm: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Create VM command")
	fmt.Printf("Using ISO: %s\n", isoPath)
	fmt.Printf("Using install method: %s\n", installMethod)
	fmt.Printf("Answer file will be served at: %s\n", answerFileURL)

	ctx := context.Background()
	if installTimeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, time.Duration(installTimeout)*time.Minute)
		defer cancel()
	}

	if attachConsole {
		printDisplayInfo(ctx, name, 5*time.Second)
	}

	if err := runInstall(ctx, srv, installCmd); err != nil {
		destroyAndUndefine(name, diskPaths)
		fmt.Fprintf(os.Stderr, "createvm: %v\n", err)
		os.Exit(1)
	}

	// virt-install's own exit code (with --wait -1) is the authoritative
	// signal that installation completed; it already handles both
	// "poweroff"-ending kickstarts (domain ends up "shut off") and
	// "reboot"-ending ones (virt-install restarts the domain into the
	// freshly-installed OS, leaving it "running" -- also success). Report
	// the resulting state for visibility only; never treat either state as
	// a failure requiring cleanup.
	if state, err := domainState(name); err == nil {
		fmt.Printf("Domain %q is now in state %q\n", name, state)
	}

	fmt.Println("VM installation completed")
}

// inferInstallMethod guesses the target installer ("anaconda" or
// "autoyast") from isoPath's filename, used when --install-method is not
// explicitly provided.
func inferInstallMethod(isoPath string) (string, error) {
	name := strings.ToLower(filepath.Base(isoPath))

	autoyastKeywords := []string{"opensuse", "leap", "tumbleweed", "suse"}
	anacondaKeywords := []string{"fedora", "rocky", "alma", "centos", "rhel"}

	isAutoyast := containsAny(name, autoyastKeywords)
	isAnaconda := containsAny(name, anacondaKeywords)

	switch {
	case isAutoyast && !isAnaconda:
		return "autoyast", nil
	case isAnaconda && !isAutoyast:
		return "anaconda", nil
	default:
		return "", fmt.Errorf("could not infer --install-method from ISO filename %q; please specify --install-method explicitly (anaconda|autoyast)", filepath.Base(isoPath))
	}
}

func containsAny(s string, substrings []string) bool {
	for _, sub := range substrings {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}
