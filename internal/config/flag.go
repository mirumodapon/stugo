package config

import (
	"fmt"
	flag "github.com/spf13/pflag"
)

func parseFlags() {
	flag.StringP("config", "c", "./config.yaml", "path to config file")
	flag.StringP("mode", "m", "", "override config mode")

	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), "Usage: stugo server [options]\n\nOptions:\n")
		flag.PrintDefaults()
	}

	flag.Parse()
}
