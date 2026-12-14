// Package main starts the SCAVIUM faucet HTTP server.
package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/app"
	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/httpapi"
	"scavium-netgen/cmd/scavium-faucet/internal/observability"
)

const (
	serverReadHeaderTimeout = 5 * time.Second
	serverReadTimeout       = 10 * time.Second
	serverWriteTimeout      = 10 * time.Second
	serverIdleTimeout       = 60 * time.Second
	serverShutdownTimeout   = 10 * time.Second
	appShutdownTimeout      = 10 * time.Second
	serverMaxHeaderBytes    = 1 << 20
)

func main() {
	logger := observability.DefaultLogger()

	cfg, err := config.LoadFromEnv()
	if err != nil {
		logger.Error("load config failed", map[string]any{"error": err.Error()})
		os.Exit(1)
	}

	application, err := app.NewWithLogger(cfg, logger)
	if err != nil {
		logger.Error("create application failed", map[string]any{"error": err.Error()})
		os.Exit(1)
	}
	server := &http.Server{
		Addr:              application.Config.BindAddr,
		Handler:           httpapi.RegistrationTiming6571(application.Handler),
		ReadHeaderTimeout: serverReadHeaderTimeout,
		ReadTimeout:       serverReadTimeout,
		WriteTimeout:      serverWriteTimeout,
		IdleTimeout:       serverIdleTimeout,
		MaxHeaderBytes:    serverMaxHeaderBytes,
	}

	errs := make(chan error, 1)
	go func() {
		logger.Info("scavium faucet listening", map[string]any{"addr": server.Addr})
		errs <- server.ListenAndServe()
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(stop)

	select {
	case err := <-errs:
		if err != nil && err != http.ErrServerClosed {
			appCtx, appCancel := context.WithTimeout(context.Background(), appShutdownTimeout)
			defer appCancel()
			if closeErr := application.Close(appCtx); closeErr != nil {
				logger.Error("application close failed", map[string]any{"error": closeErr.Error()})
			}
			logger.Error("server failed", map[string]any{"error": err.Error()})
			os.Exit(1)
		}
	case backgroundErr := <-application.BackgroundErrors():
		logger.Error("background component failed", map[string]any{"error": backgroundErr.Error()})
		httpCtx, httpCancel := context.WithTimeout(context.Background(), serverShutdownTimeout)
		if shutdownErr := server.Shutdown(httpCtx); shutdownErr != nil {
			logger.Error("server shutdown after background failure", map[string]any{"error": shutdownErr.Error()})
		}
		httpCancel()
		appCtx, appCancel := context.WithTimeout(context.Background(), appShutdownTimeout)
		defer appCancel()
		if closeErr := application.Close(appCtx); closeErr != nil {
			logger.Error("application close failed", map[string]any{"error": closeErr.Error()})
		}
		os.Exit(1)
	case <-stop:
		httpCtx, httpCancel := context.WithTimeout(context.Background(), serverShutdownTimeout)
		defer httpCancel()

		shutdownErr := server.Shutdown(httpCtx)

		appCtx, appCancel := context.WithTimeout(context.Background(), appShutdownTimeout)
		defer appCancel()
		closeErr := application.Close(appCtx)
		if shutdownErr != nil {
			logger.Error("server shutdown failed", map[string]any{"error": shutdownErr.Error()})
		}
		if closeErr != nil {
			logger.Error("application close failed", map[string]any{"error": closeErr.Error()})
		}
		if shutdownErr != nil || closeErr != nil {
			os.Exit(1)
		}
		logger.Info("server stopped", nil)
	}
}
