package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/hibiken/asynq"
)

func HandleOrderPlaced(ctx context.Context, task *asynq.Task) error {
	var payload OrderPlacedPayload
	if err := json.Unmarshal(task.Payload(), &payload); err != nil {
		return fmt.Errorf("unmarshal order placed payload: %w", err)
	}

	slog.Info("order placed",
		slog.String("order_id", payload.OrderID),
		slog.String("status", payload.Status),
		slog.Time("created_at", payload.CreatedAt),
		slog.Any("items", payload.Items),
	)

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
