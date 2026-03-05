package event

import (
	"context"
	"encoding/json"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"

	appEvent "notification-service/internal/application/event"
)

type RedisSubscriber struct {
	client   *redis.Client
	logger   *zap.Logger
	consumer appEvent.Consumer
}

func NewRedisSubscriber(client *redis.Client, logger *zap.Logger, consumer appEvent.Consumer) appEvent.Subscriber {
	return &RedisSubscriber{
		client:   client,
		logger:   logger,
		consumer: consumer,
	}
}

func (r *RedisSubscriber) Start(ctx context.Context) error {

	pubsub := r.client.Subscribe(ctx, "order.events")

	_, err := pubsub.Receive(ctx)
	if err != nil {
		r.logger.Error("failed to subscribe", zap.Error(err))
		return err
	}

	ch := pubsub.Channel()

	r.logger.Info("redis subscriber started", zap.String("channel", "order.events"))

	for {
		select {

		case msg := <-ch:

			r.logger.Info("received event", zap.String("payload", msg.Payload))

			var envelope appEvent.EventEnvelope

			if err := json.Unmarshal([]byte(msg.Payload), &envelope); err != nil {
				r.logger.Error("failed to unmarshal event", zap.Error(err))
				continue
			}

			if err := r.consumer.Consume(ctx, envelope); err != nil {
				r.logger.Error("failed to consume event", zap.Error(err))
			}

		case <-ctx.Done():
			r.logger.Info("redis subscriber stopping")
			return pubsub.Close()
		}
	}
}
