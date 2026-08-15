package main

import (
	"go.uber.org/zap"
	"stugo/internal/config"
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
}
