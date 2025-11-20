package rabbitmq

import (
	"context"
	"fmt"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

func (r *RMQ) Publish(exchange, key string, body []byte) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	err := r.Ch.PublishWithContext(ctx,
		exchange,
		key,
		false, //mandatory
		false, // imeddiate
		amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
			Timestamp:   time.Now(),
		},
	)
	if err != nil {
		fmt.Errorf("")
	}
	return nil
}
