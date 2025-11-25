package ports

import amqp "github.com/rabbitmq/amqp091-go"

type Consumer interface {
	Consume(queueName, consumerTag string) (<-chan amqp.Delivery, error)
	Close() error
}
