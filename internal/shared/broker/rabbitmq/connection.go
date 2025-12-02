package rabbitmq

import (
	"fmt"

	"wheres-my-pizza/internal/shared/broker"

	amqp "github.com/rabbitmq/amqp091-go"
)

type RMQ struct {
	Conn *amqp.Connection
	Ch   *amqp.Channel

	config *broker.BrokerConfig
}

func New(config *broker.BrokerConfig) (*RMQ, error) {
	conn, err := amqp.Dial(config.GetConnectionString())
	if err != nil {
		return nil, err
	}
	ch, err := conn.Channel()
	if err != nil {
		return nil, fmt.Errorf("failed to open a channel: %w", err)
	}
	return &RMQ{
		Conn: conn,
		Ch:   ch,

		config: config,
	}, nil
}

func (r *RMQ) DeclareExchange(name, kind string, durable, autoDelete, internal, noWait bool, args amqp.Table) error {
	return r.Ch.ExchangeDeclare(
		name,
		kind,
		durable,
		autoDelete,
		internal,
		noWait,
		args,
	)
}

func (r *RMQ) Close() error {
	if r.Ch != nil {
		return r.Ch.Close()
	}

	if r.Conn != nil {
		return r.Conn.Close()
	}
	return nil
}
