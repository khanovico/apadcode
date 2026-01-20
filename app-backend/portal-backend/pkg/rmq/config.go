package rmq

import (
	amqp "github.com/rabbitmq/amqp091-go"
)

type ExchangeConfig struct {
	Name       string
	Kind       string
	Durable    bool
	AutoDelete bool
	Internal   bool
	NoWait     bool
	Args       amqp.Table
}

type QueueConfig struct {
	Name       string
	Durable    bool
	AutoDelete bool
	Exclusive  bool
	NoWait     bool
	Args       amqp.Table
}

type BindingConfig struct {
	QueueName  string
	RoutingKey string
	Exchange   string
	NoWait     bool
	Args       amqp.Table
}

