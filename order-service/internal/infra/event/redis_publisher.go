package event

import (
	"context"
	"encoding/json"
	"time"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

type EventEnvelope struct {
	Type      string      `json:"type"`
	Payload   interface{} `json:"payload"`
	Timestamp time.Time   `json:"timestamp"`
}

type Publisher struct {
	client *redis.Client
	logger *zap.Logger
}

func NewRedisPublisher(client *redis.Client, logger *zap.Logger) *Publisher{
    return &Publisher{
        client: client,
        logger: logger,
    }
}

func (p *Publisher) Publish(ctx context.Context, event any) error {
	data, err := json.Marshal(event)
	if err != nil {
		p.logger.Error("failed to marshal event", zap.Error(err))
		return err
	}

	err = p.client.Publish(ctx, "order.events", data).Err()
	if err != nil {
		p.logger.Error("failed to publish event", zap.Error(err))
		return err
	}
	return nil
}
