package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"moneypot/internal/api"
	"moneypot/internal/store"
	"moneypot/web"
)

const (
	defaultDataDir    = "./data"
	defaultListenAddr = "0.0.0.0:8002"
	defaultHealthURL  = "http://127.0.0.1:8002/healthz"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "healthcheck" {
		os.Exit(runHealthcheck())
	}

	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "moneypot: %v\n", err)
		os.Exit(1)
	}
}

// run starts the HTTP server and blocks until a signal triggers a graceful
// shutdown. Startup creates the data directory and warns when the server is
// reachable from outside the machine, because the app has no authentication.
func run() error {
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))

	dataDir := envOr("DATA_DIR", defaultDataDir)
	listenAddr := envOr("LISTEN_ADDR", defaultListenAddr)

	st, err := store.New(dataDir)
	if err != nil {
		return fmt.Errorf("open data directory: %w", err)
	}

	handler := api.New(st, web.Dist, logger)
	server := &http.Server{
		Addr:              listenAddr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	if exposed, reason := isExposed(listenAddr); exposed {
		logger.Warn("listening on a non-loopback address without authentication; anyone who can reach this port can read and modify budgets",
			"addr", listenAddr,
			"reason", reason,
		)
	}
	logger.Info("starting moneypot", "addr", listenAddr, "data_dir", dataDir)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	listenErr := make(chan error, 1)
	go func() {
		listenErr <- server.ListenAndServe()
	}()

	select {
	case err := <-listenErr:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("serve: %w", err)
		}
		return nil
	case <-ctx.Done():
		logger.Info("shutting down")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			_ = server.Close()
			return fmt.Errorf("graceful shutdown: %w", err)
		}
		if err := <-listenErr; err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("serve: %w", err)
		}
		return nil
	}
}

// runHealthcheck probes the local /healthz endpoint and returns a process exit
// code. It gives the scratch container a healthcheck without a shell or curl.
func runHealthcheck() int {
	target := healthcheckTarget()
	client := &http.Client{Timeout: 3 * time.Second}

	resp, err := client.Get(target) //nolint:gosec // target is a fixed local URL
	if err != nil {
		fmt.Fprintf(os.Stderr, "healthcheck: %v\n", err)
		return 1
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)

	if resp.StatusCode != http.StatusOK {
		fmt.Fprintf(os.Stderr, "healthcheck: %s returned %s\n", target, resp.Status)
		return 1
	}
	return 0
}

// healthcheckTarget picks the probe URL. HEALTHCHECK_URL wins, then the port
// from LISTEN_ADDR (always probed on loopback), then the default port.
func healthcheckTarget() string {
	if override := strings.TrimSpace(os.Getenv("HEALTHCHECK_URL")); override != "" {
		return override
	}
	if addr := strings.TrimSpace(os.Getenv("LISTEN_ADDR")); addr != "" {
		if _, port, err := net.SplitHostPort(addr); err == nil && port != "" {
			return "http://127.0.0.1:" + port + "/healthz"
		}
	}
	return defaultHealthURL
}

// isExposed reports whether addr binds beyond loopback, along with a short
// human-readable reason for the warning.
func isExposed(addr string) (bool, string) {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return true, "address could not be parsed"
	}

	switch host {
	case "", "0.0.0.0", "::":
		return true, "binding all interfaces"
	case "localhost":
		return false, ""
	}

	ip := net.ParseIP(strings.Trim(host, "[]"))
	if ip == nil {
		// A hostname could resolve anywhere; treat it as reachable.
		return true, "hostname is not loopback"
	}
	if !ip.IsLoopback() {
		return true, "address is not loopback"
	}
	return false, ""
}

// envOr returns the trimmed environment value or fallback when it is empty.
func envOr(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}
