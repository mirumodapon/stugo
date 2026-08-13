package main

import (
	"fmt"
	flag "github.com/spf13/pflag"
)

type Flags struct {
	ConfigPath string
}

func parseFlag() Flags {
	configPath := flag.StringP("config", "c", "./config.yaml", "path to config file")

	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), "Usage: stugo server [options]\n\nOptions:\n")
		flag.PrintDefaults()
	}

	flag.Parse()

	return Flags{
		ConfigPath: *configPath,
	}
}
