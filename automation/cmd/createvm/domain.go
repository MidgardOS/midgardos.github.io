package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// domainState returns the current state of the named libvirt domain (e.g.
// "running", "shut off"), purely for informational/logging purposes.
func domainState(name string) (string, error) {
	out, err := exec.Command("virsh", "domstate", name).Output()
	if err != nil {
		return "", fmt.Errorf("running virsh domstate %q: %w", name, err)
	}
	return strings.TrimSpace(string(out)), nil
}

// destroyAndUndefine attempts to remove a partially- or unsuccessfully-
// created domain and its disk images. It is best-effort: failures are
// logged to stderr but never returned, so they don't shadow the original
// error that triggered cleanup.
func destroyAndUndefine(name string, diskPaths []string) {
	// Ignore errors: the domain may already be shut off/not running.
	_ = exec.Command("virsh", "destroy", name).Run()

	if err := exec.Command("virsh", "undefine", name, "--remove-all-storage").Run(); err != nil {
		fmt.Fprintf(os.Stderr, "createvm: warning: virsh undefine %q --remove-all-storage failed: %v\n", name, err)
		// Fall back to directly removing the known disk image paths, in
		// case undefine couldn't resolve storage outside a managed pool.
		for _, path := range diskPaths {
			if rmErr := os.Remove(path); rmErr != nil && !os.IsNotExist(rmErr) {
				fmt.Fprintf(os.Stderr, "createvm: warning: failed to remove disk image %q: %v\n", path, rmErr)
			}
		}
	}
}
