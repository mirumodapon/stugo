package main

import (
	"fmt"
	"go.uber.org/zap"
	"os"
	"os/signal"
	"stugo/internal/config"
	"stugo/internal/database"
	"stugo/internal/transport/http"
	"stugo/internal/valkey"
	"stugo/pkg/logger"
	"syscall"
	"time"
)

func main() {
	cfg, err := config.Load()

	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to load config: %v\n", err)
		os.Exit(1)
	}

	log, err := logger.NewLogger(cfg.Mode)

	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to create logger: %v\n", err)
		os.Exit(1)
	}

	defer func() { _ = log.Sync() }()

	db, err := database.NewDatabase(&cfg.DB)

	if err != nil {
		log.Fatal("failed to create database", zap.Error(err))
	}

	defer db.Close()

	vk, err := valkey.NewValkey(&cfg.Valkey)

	if err != nil {
		log.Fatal("failed to create valkey", zap.Error(err))
	}

	defer vk.Close()

	log.Info("server started", zap.String("mode", cfg.Mode))

	server, err := http.NewServer(log, cfg, db, vk)

	if err != nil {
		log.Fatal("failed to create server", zap.Error(err))
	}

	go func() {
		if err := server.Run(); err != nil {
			log.Error("server stopped", zap.Error(err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	if err := server.Shutdown(5 * time.Second); err != nil {
		log.Fatal("server forced to shutdown", zap.Error(err))
	}

	log.Info("server exited")
}
