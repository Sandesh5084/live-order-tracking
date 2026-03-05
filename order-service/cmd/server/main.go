package main

import (
	"os"
	"net/http"
    "mylotapp/internal/infra/postgres"
    "mylotapp/internal/handler"
    "mylotapp/internal/domain/order/service"
    "mylotapp/internal/infra/event"
    "mylotapp/internal/infra/config"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

func main() {
	cfg := config.LoadConfig()
	db := postgres.MustConnectDB(cfg)
	redisAddr := os.Getenv("REDIS_ADDR")
    rdb := redis.NewClient(&redis.Options{
            Addr: redisAddr,
        })
	logger := zap.NewExample()
	defer logger.Sync()
    publisher := event.NewRedisPublisher(rdb, logger)

	orderRepo := postgres.NewOrderRepo(db)
	orderService := service.NewOrderService(orderRepo, *publisher)
	orderHandler := handler.NewOrderHandler(orderService)

	router := setupRouter(orderHandler)

	logger.Info("server running on port", zap.String("port", cfg.Port))
	err := http.ListenAndServe(":"+cfg.Port, router)
	if err != nil {
		logger.Error("server failed to start", zap.Error(err))
	}
}
