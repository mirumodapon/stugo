package main

import (
	"context"
	"fmt"
	"github.com/pressly/goose/v3"
	"os"
	"stugo/internal/config"
	"stugo/internal/database"
)

const migrationsDir = "migrations"

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}

	command := os.Args[1]

	if command == "-h" || command == "--help" || command == "help" {
		usage()
		return
	}

	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to load config: %v\n", err)
		os.Exit(1)
	}

	db, err := database.NewDatabase(&cfg.DB)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to connect database: %v\n", err)
		os.Exit(1)
	}
	defer db.Close()

	if err := goose.SetDialect("mysql"); err != nil {
		fmt.Fprintf(os.Stderr, "failed to set dialect: %v\n", err)
		os.Exit(1)
	}

	if err := goose.RunContext(context.Background(), command, db.Db, migrationsDir, os.Args[2:]...); err != nil {
		fmt.Fprintf(os.Stderr, "migration failed: %v\n", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintf(os.Stderr, "Usage: migrate <command> [args]\n\nCommands:\n")
	for _, c := range []string{
		"up", "up-by-one", "up-to",
		"down", "down-to",
		"redo", "reset",
		"status", "version",
		"create", "fix",
	} {
		fmt.Fprintf(os.Stderr, "  %s\n", c)
	}
	fmt.Fprintln(os.Stderr)
}
