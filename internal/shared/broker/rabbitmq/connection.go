package rabbitmq

import (
	"fmt"

	amqp "github.com/rabbitmq/amqp091-go"
)

type RMQ struct {
	Conn *amqp.Connection
	Ch   *amqp.Channel
}

func New(connectionString string) (*RMQ, error) {
	conn, err := amqp.Dial(connectionString)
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
	}, nil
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
