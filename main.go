package main

import (
	"fmt"
	"log"

	"github.com/amiulam/rss-go/internal/config"
)

func main() {
	cfg, err := config.Read()
	if err != nil {
		log.Fatalf("error reading config: %v", err)
	}
	err = cfg.SetUser("amiulam")
	if err != nil {
		log.Fatalf("fail to set user: %v", err)
	}

	cfg, err = config.Read()
	if err != nil {
		log.Fatalf("error reading config: %v", err)
	}

	fmt.Println(cfg)
}
