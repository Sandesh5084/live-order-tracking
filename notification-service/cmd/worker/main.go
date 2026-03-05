package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"

	appEvent "notification-service/internal/application/event"
	"notification-service/internal/domain/notification/service"
	"notification-service/internal/handler"
	infraEvent "notification-service/internal/infra/event"
	infraSender "notification-service/internal/infra/notification/dummy"
)

func main() {
	// ---------- base setup ----------
	logger, _ := zap.NewProduction()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// ---------- infra: redis ----------
	redisClient := redis.NewClient(&redis.Options{
		Addr: "lot-redis:6379",
	})

	// ---------- infra: sender ----------
	sender := &infraSender.DummySender{}

	// ---------- domain ----------
	notificationService := service.NewNotificationService(sender)

	// ---------- handler ----------
	eventHandler := handler.NewEventHandler(
		notificationService,
		logger,
	)

	// ---------- subscriber ----------
	var subscriber appEvent.Subscriber
	subscriber = infraEvent.NewRedisSubscriber(redisClient, logger, eventHandler)

	// ---------- start subscriber ----------
	go func() {
		if err := subscriber.Start(ctx); err != nil {
			logger.Fatal("subscriber stopped with error", zap.Error(err))
		}
	}()

	// ---------- graceful shutdown ----------
	waitForShutdown(logger, cancel)
}

func waitForShutdown(logger *zap.Logger, cancel context.CancelFunc) {
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGINT, syscall.SIGTERM)

	<-ch
	logger.Info("shutdown signal received")
	cancel()
}
