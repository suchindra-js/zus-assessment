package main

import (
	"log"

	"zus-assessment/internal/config"
	"zus-assessment/internal/queue"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	srv := queue.NewServer(cfg.RedisAddr)
	mux := queue.NewServeMux()

	log.Printf("worker started (redis=%s)", cfg.RedisAddr)
	log.Fatal(srv.Run(mux))
}
