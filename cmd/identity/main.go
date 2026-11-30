package main

import (
	"context"

	"github.com/sonyasyuy/chirp/internal/config"
)

func main() {
	ctx := context.Background()

	cfg, _ := config.NewConfig("local.yaml")

}
