package main

import (
	"context"
	"fmt"
	"os"
	"slices"

	"github.com/pressly/goose/v3"
	"go.uber.org/zap"
	"stugo/internal/config"
	"stugo/internal/database"
	"stugo/pkg/logger"
)

const migrationsDir = "migrations"

var validCommands = []string{
	"up", "up-by-one", "up-to",
	"down", "down-to",
	"redo", "reset",
	"status", "version",
	"create", "fix",
}

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}

	// Filter out help flags before config.Load() parses pflag
	filtered := make([]string, 0, len(os.Args))
	helpRequested := false
	for _, arg := range os.Args {
		if arg == "-h" || arg == "--help" || arg == "help" {
			helpRequested = true
		} else {
			filtered = append(filtered, arg)
		}
	}
	os.Args = filtered

	if helpRequested || len(os.Args) < 2 {
		usage()
		return
	}

	sub := os.Args[1]

	if !slices.Contains(validCommands, sub) {
		fmt.Fprintf(os.Stderr, "unknown command: %q\n\n", sub)
		usage()
		os.Exit(2)
	}

	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}

	log, err := logger.NewLogger(cfg.Mode)
	if err != nil {
		panic(err)
	}
	defer func() { _ = log.Sync() }()

	db, err := database.NewDatabase(&cfg.DB)
	if err != nil {
		log.Fatal("failed to connect database", zap.Error(err))
	}
	defer db.Close()

	if err := goose.SetDialect("mysql"); err != nil {
		log.Fatal("failed to set dialect", zap.Error(err))
	}

	if err := goose.RunContext(context.Background(), sub, db.Db, migrationsDir, os.Args[2:]...); err != nil {
		log.Fatal("migration failed", zap.String("command", sub), zap.Error(err))
	}
}

func usage() {
	fmt.Fprintf(os.Stderr, "Usage: migrate <command> [args]\n\nCommands:\n")
	for _, c := range validCommands {
		fmt.Fprintf(os.Stderr, "  %s\n", c)
	}
	fmt.Fprintln(os.Stderr)
}
