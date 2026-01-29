package consumers

import (
	"context"

	amqp "github.com/rabbitmq/amqp091-go"
)

type Consumer interface {
	Name() string
	Queue() string
	EnsureQueue() error
	Handle(ctx context.Context, msg amqp.Delivery) error
}
