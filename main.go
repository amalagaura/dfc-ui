package main

import (
	"context"
	"embed"
	"errors"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/amalagaura/dfc-ui/internal/config"
	"github.com/amalagaura/dfc-ui/internal/server"
	"github.com/amalagaura/dfc-ui/internal/xdgsetup"
)

//go:embed web/static/*
var staticEmbed embed.FS

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

	// DFC probes XDG config paths and creates dirs; without a writable HOME
	// (common in distroless/serverless) that fails under /.config or /etc/xdg.
	if err := xdgsetup.EnsureWritableDirs(); err != nil {
		log.Error("xdg setup", "err", err)
		os.Exit(1)
	}

	cfg, err := config.Load()
	if err != nil {
		log.Error("config", "err", err)
		os.Exit(1)
	}

	staticFS, err := fs.Sub(staticEmbed, "web/static")
	if err != nil {
		log.Error("embed static", "err", err)
		os.Exit(1)
	}

	srv := server.New(cfg, log, staticFS)
	httpServer := &http.Server{
		Addr:              cfg.ListenAddr,
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       60 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	go func() {
		log.Info("listening",
			"addr", cfg.ListenAddr,
			"org", cfg.Org,
			"registry", cfg.Registry,
			"no_builtin", cfg.NoBuiltIn,
			"strict", cfg.Strict,
		)
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("listen", "err", err)
			os.Exit(1)
		}
	}()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		log.Error("shutdown", "err", err)
		os.Exit(1)
	}
	log.Info("stopped")
}
