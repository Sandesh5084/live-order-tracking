package service

import (
	"context"
	domain "mylotapp/internal/domain/order/model"
	"mylotapp/internal/domain/order/repository"
	"mylotapp/internal/infra/event"
	"github.com/google/uuid"
	"time"
)

type OrderService interface {
	CreateOrder(ctx context.Context, customerID uuid.UUID) (*domain.Order, error)
	GetOrder(ctx context.Context, id uuid.UUID) (*domain.Order, error)
	UpdateStatus(ctx context.Context, id uuid.UUID, status string) (string, error)
}

type orderService struct {
	repo repository.OrderRepository
	publisher event.Publisher
}

func NewOrderService(repo repository.OrderRepository, publisher event.Publisher) OrderService {
	return &orderService{
		repo: repo,
		publisher: publisher,
	}
}

func (s *orderService) CreateOrder(ctx context.Context, customerID uuid.UUID) (*domain.Order, error) {
	order := domain.NewOrder(customerID)
	err := s.repo.Create(ctx, order)
	if err != nil {
		return nil, err
	}
	event := event.EventEnvelope{
        Type:      "OrderCreated",
        Payload:   map[string]interface{}{
            "order_id": order.ID.String(),
            "status":   order.Status,
        },
        Timestamp: time.Now(),
    }

    err = s.publisher.Publish(ctx,event)
    if err != nil {
        return nil, err
    }

	return order, nil
}
func (s *orderService) GetOrder(ctx context.Context, id uuid.UUID) (*domain.Order, error) {
    return s.repo.FindByID(ctx, id)
}

func (s *orderService) UpdateStatus(ctx context.Context, id uuid.UUID, status string) (string, error) {
    err := s.repo.UpdateStatus(ctx, id, status)
    if err != nil {
        return "", err
    }

    event := event.EventEnvelope{
        Type:      "OrderDelivered",
        Payload:   map[string]interface{}{
            "order_id": id.String(),
            "status":   status,
        },
        Timestamp: time.Now(),
    }

    err = s.publisher.Publish(ctx,event)
    if err != nil {
        return "", err
    }

    return "Order delivered", nil
}
