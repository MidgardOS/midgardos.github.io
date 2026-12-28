package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestPrintDisplayInfoGivesUpIfDomainNeverAppears(t *testing.T) {
	// "definitely-not-a-real-domain" won't exist, so `virsh domdisplay`
	// should keep failing until the short timeout below elapses, and the
	// returned channel should then close (the warning it prints goes to
	// stderr, not captured here).
	done := printDisplayInfo(context.Background(), "definitely-not-a-real-domain-createvm-test", 500*time.Millisecond)

	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("printDisplayInfo's background goroutine did not finish within the expected timeout")
	}
}

func TestPrintDisplayInfoReturnsPromptlyOnceDisplayIsAvailable(t *testing.T) {
	// Stub out `virsh` on PATH so "domdisplay" succeeds immediately,
	// exercising the success path without needing a real domain.
	dir := t.TempDir()
	script := "#!/bin/sh\necho vnc://127.0.0.1:5900\n"
	stub := filepath.Join(dir, "virsh")
	if err := os.WriteFile(stub, []byte(script), 0o755); err != nil {
		t.Fatalf("writing virsh stub: %v", err)
	}

	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))

	done := printDisplayInfo(context.Background(), "any-domain", 5*time.Second)

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("printDisplayInfo did not return promptly once the stub reported a display")
	}
}
