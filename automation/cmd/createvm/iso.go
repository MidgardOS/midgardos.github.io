package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/schollz/progressbar/v3"
	"golang.org/x/term"
)

// resolveISO determines the local ISO path to use for VM creation, downloading
// it from isoURL into cacheDir if necessary, and verifying it against
// sha256Sum when provided.
//
//   - If isoURL is empty, isoPath must already exist locally.
//   - If isoURL is set, the ISO is downloaded (or reused from cacheDir if
//     already present) and, when isoPath differs from the cache location,
//     copied/linked to isoPath.
func resolveISO(isoPath, isoURL, cacheDir, sha256Sum string) (string, error) {
	if isoURL == "" {
		if isoPath == "" {
			return "", fmt.Errorf("no ISO path or URL provided")
		}
		if _, err := os.Stat(isoPath); err != nil {
			return "", fmt.Errorf("ISO file %q not found: %w", isoPath, err)
		}
		if sha256Sum != "" {
			if err := verifySHA256(isoPath, sha256Sum); err != nil {
				return "", err
			}
		}
		return isoPath, nil
	}

	parsed, err := url.Parse(isoURL)
	if err != nil {
		return "", fmt.Errorf("invalid --iso-url %q: %w", isoURL, err)
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return "", fmt.Errorf("unsupported --iso-url scheme %q (only http/https are supported)", parsed.Scheme)
	}

	if err := os.MkdirAll(cacheDir, 0o755); err != nil {
		return "", fmt.Errorf("creating ISO cache directory %q: %w", cacheDir, err)
	}

	cachePath := filepath.Join(cacheDir, path.Base(parsed.Path))

	if _, err := os.Stat(cachePath); err == nil {
		// Reuse the cached ISO, but if it fails checksum verification,
		// remove it and fall through to a fresh download.
		if sha256Sum == "" {
			return finalizeISO(cachePath, isoPath)
		}
		if err := verifySHA256(cachePath, sha256Sum); err == nil {
			return finalizeISO(cachePath, isoPath)
		}
		fmt.Fprintf(os.Stderr, "createvm: cached ISO %q failed checksum verification, re-downloading\n", cachePath)
		if rmErr := os.Remove(cachePath); rmErr != nil {
			return "", fmt.Errorf("removing stale cached ISO %q: %w", cachePath, rmErr)
		}
	}

	if err := downloadFile(isoURL, cachePath); err != nil {
		return "", err
	}

	if sha256Sum != "" {
		if err := verifySHA256(cachePath, sha256Sum); err != nil {
			os.Remove(cachePath)
			return "", err
		}
	}

	return finalizeISO(cachePath, isoPath)
}

// finalizeISO returns cachePath as the ISO to use, unless the caller
// requested an explicit destination (isoPath) different from the cache
// location, in which case the cached ISO is copied/linked there first.
func finalizeISO(cachePath, isoPath string) (string, error) {
	if isoPath == "" || isoPath == cachePath {
		return cachePath, nil
	}
	if err := copyFile(cachePath, isoPath); err != nil {
		return "", fmt.Errorf("placing ISO at %q: %w", isoPath, err)
	}
	return isoPath, nil
}

// downloadFile streams url into a temporary file inside destDir's
// directory, then atomically renames it to destPath on success, so a
// failed/interrupted download never leaves a corrupt file at destPath.
func downloadFile(rawURL, destPath string) error {
	fmt.Printf("Downloading ISO from %s to %s\n", rawURL, destPath)

	resp, err := http.Get(rawURL)
	if err != nil {
		return fmt.Errorf("downloading %q: %w", rawURL, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("downloading %q: unexpected HTTP status %s", rawURL, resp.Status)
	}

	destDir := filepath.Dir(destPath)
	tmpFile, err := os.CreateTemp(destDir, filepath.Base(destPath)+".download-*")
	if err != nil {
		return fmt.Errorf("creating temporary download file in %q: %w", destDir, err)
	}
	tmpPath := tmpFile.Name()
	defer func() {
		tmpFile.Close()
		os.Remove(tmpPath) // no-op once the file has been renamed away
	}()

	writer, finish := progressWriter(resp.ContentLength, filepath.Base(destPath))
	if _, err := io.Copy(io.MultiWriter(tmpFile, writer), resp.Body); err != nil {
		return fmt.Errorf("writing %q: %w", tmpPath, err)
	}
	finish()

	if err := tmpFile.Close(); err != nil {
		return fmt.Errorf("closing %q: %w", tmpPath, err)
	}

	if err := os.Rename(tmpPath, destPath); err != nil {
		return fmt.Errorf("renaming %q to %q: %w", tmpPath, destPath, err)
	}

	fmt.Printf("Downloaded ISO to %s\n", destPath)
	return nil
}

// progressWriter returns an io.Writer that reports download progress, and a
// finish func to call once the copy completes. On a TTY it renders a live
// progress bar; otherwise it prints plain-text progress lines periodically,
// to avoid filling logs with carriage-return control characters.
func progressWriter(contentLength int64, label string) (io.Writer, func()) {
	if term.IsTerminal(int(os.Stdout.Fd())) {
		bar := progressbar.DefaultBytes(contentLength, "Downloading "+label)
		return bar, func() { bar.Finish() }
	}

	pw := &plainProgressWriter{total: contentLength, label: label, start: time.Now()}
	return pw, func() { pw.final() }
}

// plainProgressWriter prints a progress line every 10% of total bytes (or
// every 30 seconds when the total size is unknown) instead of a live bar.
type plainProgressWriter struct {
	label      string
	total      int64
	written    int64
	lastPct    int
	lastReport time.Time
	start      time.Time
}

func (w *plainProgressWriter) Write(p []byte) (int, error) {
	n := len(p)
	w.written += int64(n)

	if w.total > 0 {
		pct := int(float64(w.written) / float64(w.total) * 100)
		if pct >= w.lastPct+10 || pct == 100 {
			w.lastPct = pct - (pct % 10)
			fmt.Printf("Downloading %s: %d%% (%s / %s)\n", w.label, pct, formatBytes(w.written), formatBytes(w.total))
		}
		return n, nil
	}

	if w.lastReport.IsZero() {
		w.lastReport = w.start
	}
	if time.Since(w.lastReport) >= 30*time.Second {
		w.lastReport = time.Now()
		fmt.Printf("Downloading %s: %s\n", w.label, formatBytes(w.written))
	}
	return n, nil
}

func (w *plainProgressWriter) final() {
	fmt.Printf("Downloading %s: 100%% (%s)\n", w.label, formatBytes(w.written))
}

func formatBytes(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for v := n / unit; v >= unit; v /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB", float64(n)/float64(div), "KMGTPE"[exp])
}

// verifySHA256 checks that path's SHA-256 checksum matches expectedHex
// (case-insensitive).
func verifySHA256(path, expectedHex string) error {
	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("opening %q for checksum verification: %w", path, err)
	}
	defer f.Close()

	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return fmt.Errorf("reading %q for checksum verification: %w", path, err)
	}

	actual := hex.EncodeToString(h.Sum(nil))
	expected := strings.ToLower(strings.TrimSpace(expectedHex))
	if actual != expected {
		return fmt.Errorf("checksum mismatch for %q: expected %s, got %s", path, expected, actual)
	}
	return nil
}

// copyFile copies src to dst, trying a hard link first (fast path when both
// paths are on the same filesystem) and falling back to a full copy.
func copyFile(src, dst string) error {
	if err := os.Link(src, dst); err == nil {
		return nil
	}

	in, err := os.Open(src)
	if err != nil {
		return fmt.Errorf("opening %q: %w", src, err)
	}
	defer in.Close()

	out, err := os.CreateTemp(filepath.Dir(dst), filepath.Base(dst)+".copy-*")
	if err != nil {
		return fmt.Errorf("creating %q: %w", dst, err)
	}
	tmpPath := out.Name()
	defer func() {
		out.Close()
		os.Remove(tmpPath)
	}()

	if _, err := io.Copy(out, in); err != nil {
		return fmt.Errorf("copying %q to %q: %w", src, tmpPath, err)
	}
	if err := out.Close(); err != nil {
		return fmt.Errorf("closing %q: %w", tmpPath, err)
	}
	if err := os.Rename(tmpPath, dst); err != nil {
		return fmt.Errorf("renaming %q to %q: %w", tmpPath, dst, err)
	}
	return nil
}
