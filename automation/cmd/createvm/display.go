package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

// printDisplayInfo polls `virsh domdisplay <name>` in the background until
// it succeeds (the domain's VNC/SPICE graphics server is ready to describe)
// or waitTimeout/ctx expires first, then prints the connection URI so it
// can be opened with a VNC/SPICE client (e.g. virt-viewer, remote-viewer).
// This is purely a live debugging aid: it never affects VM creation, and
// there is no process to tear down afterward. The returned channel is
// closed once the background goroutine finishes (found the display or gave
// up); callers are not required to read from it.
func printDisplayInfo(ctx context.Context, name string, waitTimeout time.Duration) <-chan struct{} {
	done := make(chan struct{})

	go func() {
		defer close(done)

		waitCtx, cancel := context.WithTimeout(ctx, waitTimeout)
		defer cancel()

		ticker := time.NewTicker(500 * time.Millisecond)
		defer ticker.Stop()

		for {
			out, err := exec.Command("virsh", "domdisplay", name).Output()
			if err == nil {
				if uri := strings.TrimSpace(string(out)); uri != "" {
					fmt.Printf("Graphical console available at: %s (open with virt-viewer, remote-viewer, or a VNC/SPICE client)\n", uri)
					return
				}
			}

			select {
			case <-waitCtx.Done():
				fmt.Fprintf(os.Stderr, "createvm: warning: graphical console for domain %q was not available within %s; skipping --attach-console\n", name, waitTimeout)
				return
			case <-ticker.C:
			}
		}
	}()

	return done
}
