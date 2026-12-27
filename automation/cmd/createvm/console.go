package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"sync"
	"time"

	"golang.org/x/term"
)

// isInteractive reports whether createvm's own stdin and stdout are both
// attached to a terminal, which `virsh console` requires (it puts the
// terminal into raw mode for interactive passthrough).
func isInteractive() bool {
	return term.IsTerminal(int(os.Stdin.Fd())) && term.IsTerminal(int(os.Stdout.Fd()))
}

// consoleWatcher attaches to a domain's serial console once it becomes
// available, purely as a live debugging aid. It is fully decoupled from the
// install-completion lifecycle: Stop is always safe to call, including on a
// nil *consoleWatcher.
type consoleWatcher struct {
	mu  sync.Mutex
	cmd *exec.Cmd
}

// startConsoleWatcher polls `virsh domstate <name>` until it succeeds (the
// domain exists) or waitTimeout/ctx expires first, then attaches an
// interactive `virsh console <name>` session with the current process's
// stdio. If the domain never becomes available in time, it logs a warning
// and gives up without affecting VM creation.
func startConsoleWatcher(ctx context.Context, name string, waitTimeout time.Duration) *consoleWatcher {
	w := &consoleWatcher{}

	go func() {
		waitCtx, cancel := context.WithTimeout(ctx, waitTimeout)
		defer cancel()

		ticker := time.NewTicker(500 * time.Millisecond)
		defer ticker.Stop()

		for {
			if err := exec.Command("virsh", "domstate", name).Run(); err == nil {
				break
			}

			select {
			case <-waitCtx.Done():
				fmt.Fprintf(os.Stderr, "createvm: warning: domain %q did not become available within %s; skipping --attach-console\n", name, waitTimeout)
				return
			case <-ticker.C:
			}
		}

		cmd := exec.Command("virsh", "console", name)
		cmd.Stdin = os.Stdin
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Start(); err != nil {
			fmt.Fprintf(os.Stderr, "createvm: warning: failed to attach console for domain %q: %v\n", name, err)
			return
		}

		w.mu.Lock()
		w.cmd = cmd
		w.mu.Unlock()

		// Reap the process if it exits on its own (e.g. the guest shut
		// down and virsh console detected the session ending).
		_ = cmd.Wait()
	}()

	return w
}

// Stop force-terminates the console session if one is currently attached.
// Safe to call on a nil *consoleWatcher (e.g. --attach-console wasn't set,
// the terminal wasn't interactive, or the domain never became available).
func (w *consoleWatcher) Stop() {
	if w == nil {
		return
	}

	w.mu.Lock()
	cmd := w.cmd
	w.mu.Unlock()

	if cmd != nil && cmd.Process != nil {
		_ = cmd.Process.Kill()
	}
}
