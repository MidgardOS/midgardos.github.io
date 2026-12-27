package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

// kickstartServer is a temporary HTTP server that serves the directory
// containing the kickstart/AutoYaST answer file, so the VM guest can fetch
// it (and any sibling files it %include/references) during installation.
type kickstartServer struct {
	addr string
	port uint16
	dir  string

	srv *http.Server
	ln  net.Listener
}

// newKickstartServer creates a server bound to addr:port that serves dir.
// It does not start listening until Start is called.
func newKickstartServer(addr string, port uint16, dir string) *kickstartServer {
	s := &kickstartServer{addr: addr, port: port, dir: dir}

	mux := http.NewServeMux()
	mux.Handle("/", noDirectoryListing(http.FileServer(http.Dir(dir))))

	s.srv = &http.Server{
		Addr:    net.JoinHostPort(addr, fmt.Sprintf("%d", port)),
		Handler: logRequests(mux),
	}

	return s
}

// noDirectoryListing wraps a handler so that requests resolving to a
// directory (including "/") return 404 instead of an auto-generated
// directory listing, while direct file requests are served normally.
func noDirectoryListing(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" || len(r.URL.Path) > 0 && r.URL.Path[len(r.URL.Path)-1] == '/' {
			http.NotFound(w, r)
			return
		}
		h.ServeHTTP(w, r)
	})
}

// statusRecorder captures the response status code for logging purposes.
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

// logRequests logs method, path, remote address, and response status for
// every request, so it's possible to confirm the VM actually fetched the
// answer file (and anything it references).
func logRequests(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		h.ServeHTTP(rec, r)
		fmt.Printf("kickstart-server: %s %s %s -> %d\n", r.RemoteAddr, r.Method, r.URL.Path, rec.status)
	})
}

// Start begins listening and serving in the background. It returns once the
// listener is ready, surfacing any bind error synchronously.
func (s *kickstartServer) Start() error {
	ln, err := net.Listen("tcp", s.srv.Addr)
	if err != nil {
		return fmt.Errorf("starting kickstart server on %s: %w", s.srv.Addr, err)
	}
	s.ln = ln
	// Reflect the actual bound address (relevant when port 0 requests an
	// OS-assigned ephemeral port, e.g. in tests) in subsequent logging/URLs.
	s.srv.Addr = ln.Addr().String()

	go func() {
		if err := s.srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			fmt.Fprintf(os.Stderr, "kickstart-server: unexpected error: %v\n", err)
		}
	}()

	fmt.Printf("Kickstart server listening on http://%s (serving %s)\n", s.srv.Addr, s.dir)
	return nil
}

// URL returns the fully-qualified URL the VM guest should use to fetch
// filename from this server.
func (s *kickstartServer) URL(filename string) string {
	return fmt.Sprintf("http://%s/%s", s.srv.Addr, filename)
}

// Shutdown gracefully stops the server, waiting up to ctx's deadline for
// in-flight requests to finish.
func (s *kickstartServer) Shutdown(ctx context.Context) error {
	if s.srv == nil {
		return nil
	}
	return s.srv.Shutdown(ctx)
}

// runInstall starts srv, runs cmd synchronously (inheriting stdout/stderr so
// install progress streams live), and always shuts srv down afterward,
// regardless of how cmd finished. If timeout is non-zero and cmd hasn't
// finished within it, cmd is killed and a timeout error is returned.
//
// This ties the server's lifetime to the installer subprocess: cmd is
// expected to be a virt-install invocation run in blocking/headless mode
// (e.g. "--noautoconsole --wait -1") so that it only returns once the
// in-guest installer has actually finished with the answer file, rather
// than merely having started the install.
func runInstall(ctx context.Context, srv *kickstartServer, cmd *exec.Cmd) error {
	if err := srv.Start(); err != nil {
		return err
	}
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			fmt.Fprintf(os.Stderr, "kickstart-server: error shutting down: %v\n", err)
		}
	}()

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("starting %q: %w", cmd.Path, err)
	}

	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()

	select {
	case err := <-done:
		if err != nil {
			return fmt.Errorf("running %q: %w", cmd.Path, err)
		}
		return nil
	case <-ctx.Done():
		if cmd.Process != nil {
			_ = cmd.Process.Kill()
		}
		<-done // reap the process
		return fmt.Errorf("installation timed out: %w", ctx.Err())
	}
}

// answerFileURLName returns the filename portion that should be used when
// building the URL to the answer file served by srv.
func answerFileURLName(answerFile string) string {
	return filepath.Base(answerFile)
}
