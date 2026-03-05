package handler

import (
	"context"
	"encoding/json"

	"go.uber.org/zap"

	appEvent "notification-service/internal/application/event"
	"notification-service/internal/domain/notification/service"
)
type OrderCreatedPayload struct {
	OrderID string `json:"order_id"`
	UserID  string `json:"user_id"`
}

type EventHandler struct {
	notificationService *service.NotificationService
	logger               *zap.Logger
}
func NewEventHandler(notificationService *service.NotificationService, logger *zap.Logger) *EventHandler {
    return &EventHandler{
        notificationService: notificationService,
        logger:               logger,
    }
}

func (h *EventHandler) Consume(ctx context.Context, event appEvent.EventEnvelope) error {
	switch event.Type {

	case "OrderCreated":
		h.handleOrderCreated(event.Payload)

	case "OrderDelivered":
		h.handleOrderDelivered(event.Payload)

	default:
		h.logger.Warn("unknown event type",
			zap.String("type", event.Type),
		)
	}
	return nil
}

func (h *EventHandler) handleOrderCreated(payload interface{}) {

	var data OrderCreatedPayload

	b, err := json.Marshal(payload)
	if err != nil {
		h.logger.Error("failed to marshal payload", zap.Error(err))
		return
	}

	if err := json.Unmarshal(b, &data); err != nil {
		h.logger.Error("failed to unmarshal OrderCreated payload", zap.Error(err))
		return
	}

	h.notificationService.SendOrderCreatedNotification(
		data.OrderID,
		data.UserID,
	)
}

func (h *EventHandler) handleOrderDelivered(payload interface{}) {
	var data OrderCreatedPayload

	b, err := json.Marshal(payload)
	if err != nil {
		h.logger.Error("failed to marshal payload", zap.Error(err))
		return
	}

	if err := json.Unmarshal(b, &data); err != nil {
		h.logger.Error("failed to unmarshal OrderCreated payload", zap.Error(err))
		return
	}

	h.notificationService.SendOrderDeliveredNotification(
		data.OrderID,
		data.UserID,
	)
}
