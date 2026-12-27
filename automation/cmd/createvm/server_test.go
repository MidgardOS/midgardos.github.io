package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestParseNetworkSpec(t *testing.T) {
	cases := []struct {
		spec string
		want map[string]string
	}{
		{"network=default,model=virtio", map[string]string{"network": "default", "model": "virtio"}},
		{"bridge=br0", map[string]string{"bridge": "br0"}},
		{"type=direct,source=eth0", map[string]string{"type": "direct", "source": "eth0"}},
		{"", map[string]string{}},
	}

	for _, c := range cases {
		got := parseNetworkSpec(c.spec)
		if len(got) != len(c.want) {
			t.Fatalf("parseNetworkSpec(%q) = %v, want %v", c.spec, got, c.want)
		}
		for k, v := range c.want {
			if got[k] != v {
				t.Fatalf("parseNetworkSpec(%q)[%q] = %q, want %q", c.spec, k, got[k], v)
			}
		}
	}
}

func TestNoDirectoryListing(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "ks.cfg"), []byte("fake kickstart"), 0o644); err != nil {
		t.Fatalf("writing test file: %v", err)
	}

	handler := noDirectoryListing(http.FileServer(http.Dir(dir)))

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("GET / = %d, want %d", rec.Code, http.StatusNotFound)
	}

	req = httptest.NewRequest(http.MethodGet, "/ks.cfg", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /ks.cfg = %d, want %d", rec.Code, http.StatusOK)
	}
	if rec.Body.String() != "fake kickstart" {
		t.Fatalf("GET /ks.cfg body = %q, want %q", rec.Body.String(), "fake kickstart")
	}
}

func TestRunInstallSuccess(t *testing.T) {
	dir := t.TempDir()
	srv := newKickstartServer("127.0.0.1", 0, dir)

	cmd := exec.Command("true")
	if err := runInstall(context.Background(), srv, cmd); err != nil {
		t.Fatalf("runInstall returned error: %v", err)
	}

	// The server should be shut down; a second Shutdown call must be a no-op.
	if err := srv.Shutdown(context.Background()); err != nil {
		t.Fatalf("second Shutdown returned error: %v", err)
	}
}

func TestRunInstallFailure(t *testing.T) {
	dir := t.TempDir()
	srv := newKickstartServer("127.0.0.1", 0, dir)

	cmd := exec.Command("false")
	if err := runInstall(context.Background(), srv, cmd); err == nil {
		t.Fatal("runInstall with a failing command returned nil error, want non-nil")
	}
}

func TestRunInstallTimeout(t *testing.T) {
	dir := t.TempDir()
	srv := newKickstartServer("127.0.0.1", 0, dir)

	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	cmd := exec.Command("sleep", "5")
	start := time.Now()
	err := runInstall(ctx, srv, cmd)
	elapsed := time.Since(start)

	if err == nil {
		t.Fatal("runInstall with a slow command and short timeout returned nil error, want timeout error")
	}
	if elapsed > 4*time.Second {
		t.Fatalf("runInstall took %v, expected it to be killed shortly after the 200ms timeout", elapsed)
	}
}
