package rmq

import (
	amqp "github.com/rabbitmq/amqp091-go"

	"github.com/apadlab/portal-backend/pkg/log4v"
)

func GetChannel() (*amqp.Channel, error) {
	if !IsConnected() {
		return nil, amqp.ErrClosed
	}

	ch, err := conn.Channel()
	if err != nil {
		log4v.WithError(err).Error("Failed to open channel")
		return nil, err
	}

	return ch, nil
}

func CloseChannel(ch *amqp.Channel) error {
	if ch != nil && !ch.IsClosed() {
		return ch.Close()
	}
	return nil
}

