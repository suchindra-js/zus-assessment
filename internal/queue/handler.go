package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/hibiken/asynq"
)

func HandleOrderPlaced(ctx context.Context, task *asynq.Task) error {
	var payload OrderPlacedPayload
	if err := json.Unmarshal(task.Payload(), &payload); err != nil {
		return fmt.Errorf("unmarshal order placed payload: %w", err)
	}

	log.Printf("order placed: id=%s total_cents=%d item_count=%d placed_at=%s",
		payload.OrderID, payload.TotalCents, payload.ItemCount, payload.PlacedAt)

	return nil
}

func NewServeMux() *asynq.ServeMux {
	mux := asynq.NewServeMux()
	mux.HandleFunc(TypeOrderPlaced, HandleOrderPlaced)
	return mux
}

func NewServer(redisAddr string) *asynq.Server {
	return asynq.NewServer(asynq.RedisClientOpt{Addr: redisAddr}, asynq.Config{})
}
