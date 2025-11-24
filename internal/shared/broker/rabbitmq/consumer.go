package rabbitmq

import (
	"fmt"
	"log"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

func (r *RMQ) Consume(queueName, consumerTag string) (<-chan amqp.Delivery, error) {
	_, err := r.Ch.QueueDeclare(
		queueName,
		true,  // durable
		false, // autoDelete
		false, // exclusive
		false, // noWait
		nil,   // argument
	)
	if err != nil {
		return nil, fmt.Errorf("")
	}
	err = r.Ch.Qos(
		1,     // prefetch
		0,     // prefetchsize
		false, // global
	)
	if err != nil {
		return nil, fmt.Errorf("")
	}

	message, err := r.Ch.Consume(
		queueName,
		consumerTag,
		false,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return nil, fmt.Errorf("")
	}
	return message, nil
}

func (r *RMQ) ConsumeWithHandler(queueName, consumerTag string, handler func(amqp.Delivery) error) error {
	message, err := r.Consume(queueName, consumerTag)
	if err != nil {
		return err
	}

	go func() {
		for msg := range message {
			if err := handler(msg); err != nil {
				log.Printf("")
				msg.Nack(false, true)
			} else {
				msg.Ack(false)
			}
		}
		log.Println("")
		time.Sleep(2 * time.Second)
	}()
	return nil
}
