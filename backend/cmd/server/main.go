package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/troybhareswara/aeterna-fashion/backend/internal/api"
	"github.com/troybhareswara/aeterna-fashion/backend/internal/config"
	"github.com/troybhareswara/aeterna-fashion/backend/internal/db"
	"github.com/troybhareswara/aeterna-fashion/backend/internal/store"
)

func main() {
	var staticDirFlag, adminEmailFlag, adminPasswordFileFlag string
	flag.StringVar(&staticDirFlag, "static-dir", "", "optional static frontend directory")
	flag.StringVar(&adminEmailFlag, "admin-email", "", "optional bootstrap admin email")
	flag.StringVar(&adminPasswordFileFlag, "admin-password-file", "", "optional path to bootstrap admin password file")
	flag.Parse()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	cfg := config.Load()
	if staticDirFlag != "" {
		cfg.StaticDir = staticDirFlag
	}
	if adminEmailFlag != "" {
		cfg.AdminEmail = strings.TrimSpace(adminEmailFlag)
	}
	if adminPasswordFileFlag != "" {
		cleanPath := filepath.Clean(adminPasswordFileFlag)
		secretRoot, err := os.OpenRoot(filepath.Dir(cleanPath))
		if err != nil {
			logger.Error("failed to open admin secret directory", "error", err)
			os.Exit(1)
		}
		raw, err := secretRoot.ReadFile(filepath.Base(cleanPath))
		_ = secretRoot.Close()
		if err != nil {
			logger.Error("failed to read admin password file", "error", err)
			os.Exit(1)
		}
		cfg.AdminPassword = strings.TrimSpace(string(raw))
	}

	if err := os.MkdirAll(cfg.MediaDir, 0o750); err != nil {
		logger.Error("failed to create media directory", "error", err)
		os.Exit(1)
	}
	if err := os.MkdirAll(cfg.ProofDir, 0o750); err != nil {
		logger.Error("failed to create proof directory", "error", err)
		os.Exit(1)
	}

	mediaRoot, err := os.OpenRoot(cfg.MediaDir)
	if err != nil {
		logger.Error("failed to open media root", "error", err)
		os.Exit(1)
	}
	defer func() { _ = mediaRoot.Close() }()

	proofRoot, err := os.OpenRoot(cfg.ProofDir)
	if err != nil {
		logger.Error("failed to open proof root", "error", err)
		os.Exit(1)
	}
	defer func() { _ = proofRoot.Close() }()

	startupCtx, cancelStartup := context.WithTimeout(context.Background(), 15*time.Second)
	sqlDB, err := db.Open(startupCtx, cfg.DBPath)
	if err != nil {
		cancelStartup()
		logger.Error("failed to open sqlite database", "error", err)
		os.Exit(1)
	}
	defer func() { _ = sqlDB.Close() }()

	if err := db.Seed(startupCtx, sqlDB, mediaRoot, cfg.AdminEmail, cfg.AdminPassword); err != nil {
		cancelStartup()
		logger.Error("failed to seed database", "error", err)
		os.Exit(1)
	}
	cancelStartup()

	var staticRoot *os.Root
	if cfg.StaticDir != "" {
		staticRoot, err = os.OpenRoot(cfg.StaticDir)
		if err != nil {
			logger.Error("failed to open static directory", "error", err)
			os.Exit(1)
		}
		defer func() { _ = staticRoot.Close() }()
	}

	srv := &http.Server{
		Addr:              cfg.ListenAddr,
		Handler:           api.NewServer(cfg, store.New(sqlDB), mediaRoot, proofRoot, staticRoot),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		logger.Info("aeterna backend listening", "addr", cfg.ListenAddr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("http server failed", "error", err)
			stop()
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelShutdown()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("graceful shutdown error", "error", err)
	}
}
