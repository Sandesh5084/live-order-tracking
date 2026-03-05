package event

import (
	"context"
	"time"
	)

type EventEnvelope struct {
	Type      string      `json:"type"`
	Payload   interface{} `json:"payload"`
	Timestamp time.Time   `json:"timestamp"`
}

type Consumer interface {
	Consume(ctx context.Context, envelope EventEnvelope) error
}
