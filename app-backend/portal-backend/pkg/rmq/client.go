package rmq

import (
	"context"
	"os"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"

	"github.com/apadlab/portal-backend/pkg/log4v"
)

var conn *amqp.Connection

func Init() {
	connStr := os.Getenv("RMQ_CONN_STR")
	if connStr == "" {
		log4v.Fatal("RMQ_CONN_STR environment variable is not set")
	}

	var err error
	conn, err = amqp.Dial(connStr)
	if err != nil {
		log4v.WithError(err).Fatal("Failed to connect to RabbitMQ")
	}

	log4v.Info("RabbitMQ connected successfully")
}

func GetConnection() *amqp.Connection {
	return conn
}

func Close() error {
	if conn != nil && !conn.IsClosed() {
		return conn.Close()
	}
	return nil
}

func IsConnected() bool {
	return conn != nil && !conn.IsClosed()
}

func Reconnect(ctx context.Context, maxRetries int, retryInterval time.Duration) {
	for i := 0; i < maxRetries; i++ {
		select {
		case <-ctx.Done():
			log4v.Fatal("Context cancelled during RabbitMQ reconnection")
		default:
		}

		connStr := os.Getenv("RMQ_CONN_STR")
		if connStr == "" {
			log4v.Fatal("RMQ_CONN_STR environment variable is not set")
		}

		var err error
		conn, err = amqp.Dial(connStr)
		if err == nil {
			log4v.Info("RabbitMQ reconnected successfully")
			return
		}

		if i < maxRetries-1 {
			time.Sleep(retryInterval)
		} else {
			log4v.WithError(err).Fatal("Failed to reconnect to RabbitMQ after max retries")
		}
	}
}

