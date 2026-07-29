package main

import (
	"fmt"
	"stugo/internal/config"
)

func main() {
	fmt.Println("Hello, stugo")

	if cfg, err := config.Load("./config.yaml"); err != nil {
		panic(err)
	} else {
		fmt.Println(cfg)
	}
}
