package rabbitmq

import (
	"context"
	"errors"
	"fmt"
	"log"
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

func (c *Consumer) process(
	ctx context.Context,
	delivery amqp.Delivery,
) error {
	err := waitBeforeSend(ctx)
	if err != nil {
		return err
	}

	messageCtx, cancel := context.WithTimeout(
		ctx,
		15*time.Second,
	)
	defer cancel()

	_, err = c.handler.Handle(
		messageCtx,
		delivery.Body,
	)
	if err != nil {
		if isPermanent(err) {
			rejectErr := delivery.Reject(false)
			if rejectErr != nil {
				return errors.Join(
					fmt.Errorf(
						"handle email delivery: %w", err,
					),
					fmt.Errorf(
						"reject email delivery: %w", rejectErr,
					),
				)
			}

			log.Printf(
				"Rejected invalid email task: delivery_tag=%d reason=%v",
				delivery.DeliveryTag,
				err,
			)

			return nil
		}

		return fmt.Errorf(
			"handle email delivery: %w",
			err,
		)
	}

	err = delivery.Ack(false)
	if err != nil {
		return fmt.Errorf(
			"ack email delivery: %w", err,
		)
	}

	return nil
}

func (c *Consumer) Run(
	ctx context.Context,
) error {
	consumerCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	deliveries, err := c.subscribe(
		consumerCtx,
	)
	if err != nil {
		return err
	}

	var processErr error

	for delivery := range deliveries {
		if consumerCtx.Err() != nil {
			continue
		}

		processErr = c.process(
			consumerCtx,
			delivery,
		)
		if processErr != nil {
			cancel()
		}
	}

	if processErr != nil {
		return processErr
	}

	if ctx.Err() != nil {
		return ctx.Err()
	}

	return errors.New(
		"RabbitMQ deliveries channel closed unexpectedly",
	)

}
