package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"
)

func defaultWALPath() string {
	if path := os.Getenv("WAL_PATH"); path != "" {
		return path
	}
	return filepath.Join("data", "wal", "wal.log")
}

// registerRoutes wires the HTTP API on a standard net/http ServeMux using
// Go 1.22+ method/path patterns. It replaces the previous echo v3 router.
func registerRoutes(mux *http.ServeMux, ex *Exchange) {
	mux.HandleFunc("GET /book/{market}", ex.handleGetBook)
	mux.HandleFunc("POST /order", ex.handlePlaceOrder)
	mux.HandleFunc("DELETE /order/{id}", ex.cancelOrder)
}

func runServer(addr, walPath string) error {
	return runServerWithConfig(addr, walPath, DefaultExchangeConfig())
}

func runServerWithConfig(addr, walPath string, cfg ExchangeConfig) error {
	// Phase A: validate configuration before any filesystem or network action.
	if err := validateExchangeConfig(cfg); err != nil {
		return fmt.Errorf("validate config: %w", err)
	}
	ex, err := NewExchangeWithWALConfig(walPath, cfg)
	if err != nil {
		return fmt.Errorf("initialize exchange: %w", err)
	}
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return errors.Join(fmt.Errorf("listen %s: %w", addr, err), ex.CloseWithError())
	}
	stop := make(chan struct{})
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(sigCh)
	go func() {
		<-sigCh
		close(stop)
	}()
	return serveListener(ln, ex, stop)
}

// serveListener runs the HTTP server until it fails or stop is closed. On stop
// it first shuts down the HTTP server (stop accepting requests, wait for active
// handlers), then closes the Engine and WAL.
func serveListener(ln net.Listener, ex *Exchange, stop <-chan struct{}) error {
	mux := http.NewServeMux()
	registerRoutes(mux, ex)
	srv := &http.Server{Handler: mux}

	serveErrCh := make(chan error, 1)
	go func() {
		serveErrCh <- srv.Serve(ln)
	}()

	var serveErr error
	select {
	case err := <-serveErrCh:
		if !errors.Is(err, http.ErrServerClosed) {
			serveErr = err
		}
	case <-stop:
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		shutdownErr := srv.Shutdown(ctx)
		cancel()
		srvErr := <-serveErrCh
		if errors.Is(srvErr, http.ErrServerClosed) {
			srvErr = nil
		}
		serveErr = errors.Join(shutdownErr, srvErr)
	}
	closeErr := ex.CloseWithError()
	return errors.Join(serveErr, closeErr)
}
