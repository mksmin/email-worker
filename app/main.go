package main

import (
	"context"
	"email-worker/app/internal/config"
	"email-worker/app/internal/email"
	"email-worker/app/internal/postbox"
	"email-worker/app/internal/rabbitmq"
	"errors"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/sesv2"
)

func run() error {
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	appCfg, err := config.Load()
	if err != nil {
		return err
	}

	conn, err := rabbitmq.Connect(
		appCfg.RabbitMQ.URL,
	)
	if err != nil {
		return err
	}

	defer func() {
		err := conn.Close()
		if err != nil {
			log.Printf(
				"close RabbitMQ connection: %v", err)
		}
	}()

	log.Print("RabbitMQ connected")

	ch, err := conn.Channel()
	if err != nil {
		return fmt.Errorf(
			"open RabbitMQ channel: %w", err,
		)
	}

	defer func() {
		err := ch.Close()
		if err != nil {
			log.Printf(
				"close RabbitMQ channel: %v", err,
			)
		}
	}()

	queue, err := ch.QueueDeclare(
		appCfg.RabbitMQ.Queue,
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return fmt.Errorf(
			"declare email queue: %w", err,
		)
	}

	log.Printf(
		"RabbitMQ queue ready %s", queue.Name,
	)

	deadQueue, err := ch.QueueDeclare(
		queue.Name+".dlq",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return fmt.Errorf(
			"declare dead-letter queue: %w", err,
		)
	}

	log.Printf(
		"RabbitMQ dead-letter queue ready %s",
		deadQueue.Name,
	)

	deadExchange := queue.Name + ".dlx"

	err = ch.ExchangeDeclare(
		deadExchange,
		"direct",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return fmt.Errorf(
			"declare dead-letter exchange: %w", err,
		)
	}

	err = ch.QueueBind(
		deadQueue.Name,
		deadQueue.Name,
		deadExchange,
		false,
		nil,
	)
	if err != nil {
		return fmt.Errorf(
			"bind dead-letter queue: %w",
			err,
		)
	}

	log.Printf(
		"RabbitMQ dead-letter route ready: %s -> %s",
		deadExchange,
		deadQueue.Name,
	)

	cfg, err := awsconfig.LoadDefaultConfig(
		ctx,
		awsconfig.WithRegion(
			appCfg.Postbox.Region,
		),
	)
	if err != nil {
		return err
	}

	client := sesv2.NewFromConfig(
		cfg,
		func(o *sesv2.Options) {
			o.BaseEndpoint = aws.String(
				appCfg.Postbox.Endpoint,
			)
		},
	)

	sender := postbox.NewSender(
		client,
		appCfg.Postbox.From,
	)

	handler := email.NewHandler(sender)

	consumer := rabbitmq.NewConsumer(
		ch,
		queue.Name,
		handler,
	)

	log.Printf(
		"Starting email consumer: queue=%s", queue.Name,
	)

	err = consumer.Run(ctx)
	if ctx.Err() != nil && errors.Is(
		err,
		context.Canceled,
	) {
		log.Print("Email worker stopped")
		return nil
	}

	return err
}

func main() {
	err := run()
	if err != nil {
		log.Fatal(err)
	}
}
