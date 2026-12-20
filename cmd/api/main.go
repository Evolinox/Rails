package main

import (
	"Rails/internal/config"
	"fmt"
	"log"
)

func main() {
	cfg, cfgErr := config.Load()
	if cfgErr != nil {
		log.Fatal(cfgErr)
	}
	fmt.Println(cfg.Version())
}
