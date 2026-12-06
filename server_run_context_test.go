package hyperserve

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/osauer/hyperserve/v2/mcp"
)

func TestRunUnexpectedServeExitCleansResources(t *testing.T) {
	t.Parallel()
	var shutdownCalls atomic.Int32
	srv, err := New(
		WithAddr("127.0.0.1:0"), WithHealthServer(), WithHealthAddr("127.0.0.1:0"),
		WithStaticDir(t.TempDir()), WithTemplateDir(t.TempDir()),
		WithMCPSupport("shutdown-regression", "1.0.0"),
		WithOnShutdown(func(context.Context) error { shutdownCalls.Add(1); return nil }),
	)
	if err != nil {
		t.Fatal(err)
	}
	if err := srv.HandleStatic("/static/"); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	runErr := make(chan error, 1)
	go func() { runErr <- srv.Run(ctx) }()
	deadline := time.Now().Add(2 * time.Second)
	for !srv.isRunning.Load() && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if !srv.isRunning.Load() {
		t.Fatal("server did not start")
	}
	// Fallback cleanup also runs when the regression leaves resources open.
	defer srv.healthListener.Close()
	defer srv.staticRoot.Close()
	defer srv.templateRoot.Close()
	healthAddr := srv.healthListener.Addr().String()
	if err := srv.listener.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-runErr:
		if !errors.Is(err, net.ErrClosed) {
			t.Errorf("Run error = %v, want original listener error", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Run did not return after listener failure")
	}
	if got := shutdownCalls.Load(); got != 1 {
		t.Errorf("shutdown hook calls = %d, want 1", got)
	}
	if srv.isRunning.Load() || srv.isReady.Load() {
		t.Error("server remained running or ready")
	}
	rebound, err := net.Listen("tcp", healthAddr)
	if err != nil {
		t.Errorf("health listener remained open: %v", err)
	} else {
		rebound.Close()
	}
	for name, root := range map[string]*os.Root{"static": srv.staticRoot, "template": srv.templateRoot} {
		if _, err := root.Stat("."); !errors.Is(err, os.ErrClosed) {
			t.Errorf("%s root after Run: %v, want closed", name, err)
		}
	}
	rec := httptest.NewRecorder()
	srv.mcpHandler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/mcp", nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Errorf("MCP still accepts requests after Run returned: status=%d", rec.Code)
	}
}

func TestRunCancellationGracefullyStopsServer(t *testing.T) {
	t.Parallel()

	var shutdownCalls atomic.Int32
	srv, err := New(
		WithAddr("127.0.0.1:0"),
		WithOnShutdown(func(context.Context) error {
			shutdownCalls.Add(1)
			return nil
		}),
	)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	runErr := make(chan error, 1)
	go func() {
		runErr <- srv.Run(ctx)
	}()

	deadline := time.Now().Add(2 * time.Second)
	for !srv.isRunning.Load() && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if !srv.isRunning.Load() {
		cancel()
		t.Fatal("server did not start")
	}

	cancel()
	select {
	case err := <-runErr:
		if err != nil {
			t.Fatalf("Run after cancellation: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Run did not return after cancellation")
	}

	if srv.isRunning.Load() || srv.isReady.Load() {
		t.Fatalf("server state after cancellation: running=%v ready=%v", srv.isRunning.Load(), srv.isReady.Load())
	}
	if got := shutdownCalls.Load(); got != 1 {
		t.Fatalf("shutdown hook calls = %d, want 1", got)
	}
}

func TestRunStartupFailureCleansPartiallyStartedServer(t *testing.T) {
	t.Parallel()

	mainListener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("reserve main address: %v", err)
	}
	defer mainListener.Close()

	healthProbe, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("reserve health address: %v", err)
	}
	healthAddr := healthProbe.Addr().String()
	if err := healthProbe.Close(); err != nil {
		t.Fatalf("release health address: %v", err)
	}

	var shutdownCalls atomic.Int32
	srv, err := New(
		WithAddr(mainListener.Addr().String()),
		WithHealthServer(),
		WithHealthAddr(healthAddr),
		WithOnShutdown(func(context.Context) error {
			shutdownCalls.Add(1)
			return nil
		}),
	)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	err = srv.Run(context.Background())
	if err == nil || !strings.Contains(err.Error(), "failed to listen") {
		t.Fatalf("Run startup error = %v, want listen failure", err)
	}
	if got := shutdownCalls.Load(); got != 1 {
		t.Fatalf("shutdown hook calls = %d, want 1", got)
	}
	rebound, err := net.Listen("tcp", healthAddr)
	if err != nil {
		t.Fatalf("health listener remained open after main startup failure: %v", err)
	}
	_ = rebound.Close()
}

func TestRunAlreadyCanceledSkipsStartupAndCleansUp(t *testing.T) {
	t.Parallel()

	srv, err := New()
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if err := srv.Run(ctx); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if srv.httpServer != nil || srv.isRunning.Load() {
		t.Fatalf("pre-canceled context started server: httpServer=%v running=%v", srv.httpServer != nil, srv.isRunning.Load())
	}
}

func TestRunRejectsNilAndStdio(t *testing.T) {
	t.Run("nil", func(t *testing.T) {
		srv, err := New()
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		//lint:ignore SA1012 Passing nil is intentional: this exercises the public guard.
		if err := srv.Run(nil); err == nil || !strings.Contains(err.Error(), "nil context") {
			t.Fatalf("Run(nil) error=%v, want nil-context error", err)
		}
	})

	t.Run("stdio", func(t *testing.T) {
		srv, err := New()
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		srv.options.MCPEnabled = true
		srv.options.MCPTransport = mcp.StdioTransport

		if err := srv.Run(context.Background()); err == nil || !strings.Contains(err.Error(), "does not support MCP stdio") {
			t.Fatalf("Run(stdio) error=%v, want unsupported-transport error", err)
		}
	})
}

// TestRunOnReadyWithoutDeferredInitGatesReadiness: WithOnReady hooks run on
// the plain Run path too, and the server is not ready, nor serving
// application routes, until they succeed.
func TestRunOnReadyWithoutDeferredInitGatesReadiness(t *testing.T) {
	t.Parallel()
	release := make(chan struct{})
	var hookRan atomic.Bool
	srv, err := New(
		WithAddr("127.0.0.1:0"),
		WithOnReady(func(ctx context.Context, _ *Server) error {
			select {
			case <-release:
			case <-ctx.Done():
				return ctx.Err()
			}
			hookRan.Store(true)
			return nil
		}),
	)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	srv.HandleFunc("GET /app", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	runErr := make(chan error, 1)
	go func() { runErr <- srv.Run(ctx) }()

	deadline := time.Now().Add(2 * time.Second)
	for !srv.isRunning.Load() && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if !srv.isRunning.Load() {
		t.Fatal("server did not start")
	}
	if srv.IsReady() {
		t.Fatal("server reported ready before its OnReady hook finished")
	}
	url := "http://" + srv.listener.Addr().String() + "/app"
	if code := getStatus(t, url); code != http.StatusServiceUnavailable {
		t.Fatalf("application route before readiness = %d, want 503", code)
	}

	close(release)
	deadline = time.Now().Add(2 * time.Second)
	for !srv.IsReady() && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if !srv.IsReady() || !hookRan.Load() {
		t.Fatalf("after release: ready=%v hookRan=%v, want both true", srv.IsReady(), hookRan.Load())
	}
	if code := getStatus(t, url); code != http.StatusOK {
		t.Fatalf("application route after readiness = %d, want 200", code)
	}

	cancel()
	select {
	case err := <-runErr:
		if err != nil {
			t.Fatalf("Run after cancellation: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Run did not return after cancellation")
	}
}

func getStatus(t *testing.T, url string) int {
	t.Helper()
	resp, err := http.Get(url)
	if err != nil {
		t.Fatalf("GET %s: %v", url, err)
	}
	resp.Body.Close()
	return resp.StatusCode
}
