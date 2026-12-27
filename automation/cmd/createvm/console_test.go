package main

import (
	"context"
	"testing"
	"time"
)

func TestConsoleWatcherNilStopIsSafe(t *testing.T) {
	var w *consoleWatcher
	w.Stop() // must not panic
}

func TestConsoleWatcherStopBeforeAttachIsSafe(t *testing.T) {
	w := &consoleWatcher{}
	w.Stop() // no cmd set yet; must not panic
}

func TestStartConsoleWatcherGivesUpIfDomainNeverAppears(t *testing.T) {
	// "definitely-not-a-real-domain" won't exist, so `virsh domstate` should
	// keep failing until the short timeout below elapses, and the watcher
	// should give up without ever attaching a console process.
	w := startConsoleWatcher(context.Background(), "definitely-not-a-real-domain-createvm-test", 1*time.Second)

	time.Sleep(1500 * time.Millisecond)

	w.mu.Lock()
	cmd := w.cmd
	w.mu.Unlock()

	if cmd != nil {
		t.Fatalf("expected no console process to be attached for a nonexistent domain, got %v", cmd)
	}

	w.Stop() // should still be a safe no-op
}
