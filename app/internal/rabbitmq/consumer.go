package rabbitmq

import (
	"context"
	"fmt"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

type Handler interface {
	Handle(
		ctx context.Context,
		data []byte,
	) (
		string,
		error,
	)
}

type Consumer struct {
	channel *amqp.Channel
	queue   string
	handler Handler
}

func NewConsumer(
	channel *amqp.Channel,
	queue string,
	handler Handler,
) *Consumer {
	return &Consumer{
		channel: channel,
		queue:   queue,
		handler: handler,
	}
}

func (c *Consumer) subscribe(
	ctx context.Context,
) (
	<-chan amqp.Delivery,
	error,
) {
	err := c.channel.Qos(
		1,
		0,
		false,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"configure RabbitMQ prefetch: %w", err,
		)
	}

	deliveries, err := c.channel.ConsumeWithContext(
		ctx,
		c.queue,
		"",    // consumer: имя сгенерирует библиотека
		false, // autoAck: подтверждаем обработку вручную
		false, // exclusive: допускаем других потребителей
		false, // noLocal: не используется RabbitMQ
		false, // noWait: ждём подтверждения подписки
		nil,   // args: дополнительные параметры
	)
	if err != nil {
		return nil, fmt.Errorf(
			"subscribe to email queue: %w", err,
		)
	}
	return deliveries, nil
}

func waitBeforeSend(
	ctx context.Context,
) error {
	timer := time.NewTimer(
		time.Second,
	)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
