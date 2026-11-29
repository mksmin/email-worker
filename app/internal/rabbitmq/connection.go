package rabbitmq

import (
	"fmt"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

func Connect(
	url string,
) (
	*amqp.Connection,
	error,
) {
	conn, err := amqp.DialConfig(
		url,
		amqp.Config{
			Dial: amqp.DefaultDial(
				5 * time.Second,
			),
		},
	)
	if err != nil {
		return nil, fmt.Errorf(
			"connect to RabbitMQ: %w", err,
		)
	}
	return conn, nil
}
