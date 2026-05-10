package main

import (
	"fmt"

	"github.com/amiulam/rss-go/internal/config"
)

func main() {
	cfg := config.Read()
	cfg.SetUser("amiulam")

	cfg = config.Read()
	fmt.Println(*cfg)
}
