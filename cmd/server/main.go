package main

import (
	"stugo/internal/config"
	"stugo/pkg/logger"
)

func main() {
	flags := parseFlag()

	cfg, err := config.Load(flags.ConfigPath)

	if err != nil {
		panic(err)
	}

	log, err := logger.NewLogger(cfg.Mode)

	if err != nil {
		panic(err)
	}

	defer func() { _ = log.Sync() }()
}
