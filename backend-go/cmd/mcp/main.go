package main

import (
	"context"
	"log"
	"os"

	"boos-helper/backend-go/internal/config"
	"boos-helper/backend-go/internal/db"
	"boos-helper/backend-go/internal/mcp"
	"boos-helper/backend-go/internal/service"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	pool, err := db.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	srv := mcp.NewServer(service.NewJobService(pool))
	if err := srv.Run(ctx, os.Stdin, os.Stdout); err != nil {
		log.Fatal(err)
	}
}
