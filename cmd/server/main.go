package main

import (
	"go.uber.org/zap"
	"stugo/internal/config"
	"stugo/internal/transport/http"
	"stugo/pkg/logger"
)

func main() {
	cfg, err := config.Load()

	if err != nil {
		panic(err)
	}

	log, err := logger.NewLogger(cfg.Mode)

	if err != nil {
		panic(err)
	}

	defer func() { _ = log.Sync() }()

	log.Info("server started", zap.String("mode", cfg.Mode))

	server, err := http.NewServer(log, cfg)

	if err != nil {
		log.Fatal("failed to create server", zap.Error(err))
	}

	if err := server.Run(); err != nil {
		log.Error("server stopped", zap.Error(err))
	}
}
