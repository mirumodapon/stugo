package main

import (
	"fmt"
	"stugo/internal/config"
)

func main() {
	flags := parseFlag()

	fmt.Println("Hello, stugo")

	if cfg, err := config.Load(flags.ConfigPath); err != nil {
		panic(err)
	} else {
		fmt.Println(cfg)
	}
}
