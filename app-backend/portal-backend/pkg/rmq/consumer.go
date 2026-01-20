package rmq

import (
	"context"

	amqp "github.com/rabbitmq/amqp091-go"

	"github.com/apadlab/portal-backend/pkg/log4v"
)

type ConsumeOptions struct {
	Queue     string
	Consumer  string
	AutoAck   bool
	Exclusive bool
	NoLocal   bool
	NoWait    bool
	Args      amqp.Table
}

type MessageHandler func(ctx context.Context, msg amqp.Delivery) error

func Consume(ctx context.Context, opts ConsumeOptions, handler MessageHandler) error {
	ch, err := GetChannel()
	if err != nil {
		return err
	}
	defer CloseChannel(ch)

	msgs, err := ch.Consume(
		opts.Queue,
		opts.Consumer,
		opts.AutoAck,
		opts.Exclusive,
		opts.NoLocal,
		opts.NoWait,
		opts.Args,
	)
	if err != nil {
		log4v.WithError(err).Error("Failed to register consumer")
		return err
	}

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case msg, ok := <-msgs:
			if !ok {
				return nil
			}
			if err := handler(ctx, msg); err != nil {
				log4v.WithError(err).Error("Message handler error")
				if !opts.AutoAck {
					msg.Nack(false, true)
				}
			} else if !opts.AutoAck {
				msg.Ack(false)
			}
		}
	}
}

func DeclareQueue(ch *amqp.Channel, name string, durable, autoDelete, exclusive, noWait bool, args amqp.Table) (amqp.Queue, error) {
	return ch.QueueDeclare(
		name,
		durable,
		autoDelete,
		exclusive,
		noWait,
		args,
	)
}

func BindQueue(ch *amqp.Channel, queueName, routingKey, exchange string, noWait bool, args amqp.Table) error {
	return ch.QueueBind(
		queueName,
		routingKey,
		exchange,
		noWait,
		args,
	)
}

