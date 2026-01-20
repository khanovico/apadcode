package rmq

import (
	"context"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"

	"github.com/apadlab/portal-backend/pkg/log4v"
)

type PublishOptions struct {
	Exchange   string
	RoutingKey string
	Mandatory  bool
	Immediate  bool
	Headers    amqp.Table
}

func Publish(ctx context.Context, body []byte, opts PublishOptions) error {
	ch, err := GetChannel()
	if err != nil {
		return err
	}
	defer CloseChannel(ch)

	err = ch.PublishWithContext(
		ctx,
		opts.Exchange,
		opts.RoutingKey,
		opts.Mandatory,
		opts.Immediate,
		amqp.Publishing{
			Headers:      opts.Headers,
			ContentType:  "application/json",
			DeliveryMode: amqp.Persistent,
			Timestamp:    time.Now(),
			Body:         body,
		},
	)

	if err != nil {
		log4v.WithError(err).Error("Failed to publish message")
		return err
	}

	return nil
}

func DeclareExchange(ch *amqp.Channel, name, kind string, durable, autoDelete, internal, noWait bool, args amqp.Table) error {
	return ch.ExchangeDeclare(
		name,
		kind,
		durable,
		autoDelete,
		internal,
		noWait,
		args,
	)
}

