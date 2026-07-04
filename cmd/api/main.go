package main

import (
	"context"
	"log"

	"zus-assessment/internal/config"
	"zus-assessment/internal/db"
	"zus-assessment/internal/handler"
	"zus-assessment/internal/queue"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	ctx := context.Background()

	pool, err := db.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("connect database: %v", err)
	}
	defer pool.Close()

	if err := db.EnsureInitialized(ctx, pool); err != nil {
		log.Fatalf("initialize database: %v", err)
	}

	queueClient := queue.NewClient(cfg.RedisAddr)
	defer queueClient.Close()

	r := handler.NewRouter(pool, queueClient)

	log.Printf("api listening on :%s", cfg.HTTPPort)
	if err := r.Run(":" + cfg.HTTPPort); err != nil {
		log.Fatalf("run server: %v", err)
	}
}
