package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/Project-Sylos/Sylos-API/pkg/app"
	"github.com/Project-Sylos/Sylos-API/pkg/config"
	"github.com/Project-Sylos/Sylos/internal/browser"
	"github.com/Project-Sylos/Sylos/internal/osalert"
	sylosui "github.com/Project-Sylos/Sylos/internal/ui"
)

const (
	healthPollAttempts = 15
	healthPollInterval = 200 * time.Millisecond
	startupTimeout     = 120 * time.Second
)

func main() {
	noBrowser := flag.Bool("no-browser", false, "do not open the web UI in a browser")
	apiOnly := flag.Bool("api-only", false, "serve the API only; do not serve the embedded web UI")
	port := flag.Int("port", 0, "HTTP port override (default 8086)")
	dataDir := flag.String("data-dir", "", "data directory (default: <executable-dir>/data, or SYLOS_DATA_DIR)")
	flag.Parse()

	cfg := config.DefaultConfig()
	if *dataDir != "" {
		cfg.Runtime.DataDir = *dataDir
	}
	if err := cfg.NormalizeRuntime(); err != nil {
		fatal("", "Sylos could not prepare its data directory.", err)
	}

	if *port > 0 {
		cfg.HTTP.Port = *port
	}

	var staticHandler http.Handler
	if !*apiOnly {
		var err error
		staticHandler, err = sylosui.StaticHandler()
		if err != nil {
			fatal(cfg.Runtime.DataDir, "Sylos could not load the embedded web UI.", err)
		}
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	ready := make(chan struct{})
	errCh := make(chan error, 1)
	go func() {
		errCh <- app.Run(ctx, app.Options{
			Config:        cfg,
			StaticHandler: staticHandler,
			Ready:         ready,
		})
	}()

	if !*apiOnly && !*noBrowser {
		if err := waitUntilReady(ready, errCh, startupTimeout); err != nil {
			stop()
			fatal(cfg.Runtime.DataDir, formatListenFailure(cfg.HTTP.Port, err), nil)
		}

		if err := waitForHealthy(cfg.HTTP.Port); err != nil {
			stop()
			fatal(cfg.Runtime.DataDir, "Sylos started but did not become healthy in time.", err)
		}

		url := fmt.Sprintf("http://localhost:%d/", cfg.HTTP.Port)
		if err := browser.OpenURL(url); err != nil {
			osalert.Warn(
				fmt.Sprintf("Sylos is running, but the browser could not be opened automatically.\n\nOpen this URL manually:\n%s\n\nDetails: %v", url, err),
				cfg.Runtime.DataDir,
			)
		}
	}

	if err := <-errCh; err != nil {
		fatal(cfg.Runtime.DataDir, formatListenFailure(cfg.HTTP.Port, err), nil)
	}
}

func fatal(dataDir, message string, err error) {
	if err != nil {
		if strings.TrimSpace(message) == "" {
			message = err.Error()
		} else {
			message = fmt.Sprintf("%s\n\nDetails: %v", message, err)
		}
	}
	osalert.Error(message, dataDir)
	os.Exit(1)
}

func formatListenFailure(port int, err error) string {
	if err == nil {
		return "Sylos failed to start."
	}
	if isAddrInUse(err) {
		return fmt.Sprintf(
			"Sylos could not start because port %d is already in use.\n\nAnother Sylos instance may already be running. Stop that process, or start with --port to use a different port.\n\nDetails: %v",
			port,
			err,
		)
	}
	return fmt.Sprintf("Sylos failed to start.\n\nDetails: %v", err)
}

func isAddrInUse(err error) bool {
	var opErr *net.OpError
	if errors.As(err, &opErr) {
		var sysErr *os.SyscallError
		if errors.As(opErr.Err, &sysErr) {
			return errors.Is(sysErr.Err, syscall.EADDRINUSE)
		}
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "address already in use") || strings.Contains(msg, "only one usage of each socket address")
}

func waitForHealthy(port int) error {
	url := fmt.Sprintf("http://127.0.0.1:%d/health", port)
	client := &http.Client{Timeout: 2 * time.Second}

	for attempt := 0; attempt < healthPollAttempts; attempt++ {
		resp, err := client.Get(url)
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return nil
			}
		}
		time.Sleep(healthPollInterval)
	}

	return fmt.Errorf("timed out waiting for %s", url)
}

func waitUntilReady(ready <-chan struct{}, errCh <-chan error, timeout time.Duration) error {
	timer := time.NewTimer(timeout)
	defer timer.Stop()

	select {
	case <-ready:
		return nil
	case err := <-errCh:
		if err != nil {
			return err
		}
		return fmt.Errorf("server exited before becoming ready")
	case <-timer.C:
		return fmt.Errorf("timed out after %s waiting for HTTP listener", timeout)
	}
}
