package event

import "context"

// Subscriber defines how the application consumes events.
// Infra (Redis, Kafka, etc.) will implement this.
type Subscriber interface {
	Start(ctx context.Context) error
}