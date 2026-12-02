package main

import (
	"context"
	"email-worker/app/internal/config"
	"email-worker/app/internal/email"
	"email-worker/app/internal/postbox"
	"email-worker/app/internal/rabbitmq"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/sesv2"
)

func run(
	log *slog.Logger,
) error {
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
			log.Error(
				"Close RabbitMQ connection failed",
				"error", err,
			)
		}
	}()

	log.Info("RabbitMQ connected")

	ch, err := conn.Channel()
	if err != nil {
		return fmt.Errorf(
			"open RabbitMQ channel: %w", err,
		)
	}

	defer func() {
		err := ch.Close()
		if err != nil {
			log.Error(
				"Close RabbitMQ channel failed",
				"error", err,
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

	log.Info(
		"RabbitMQ queue ready",
		"queue", queue.Name,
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

	log.Info(
		"RabbitMQ dead-letter queue ready",
		"queue", deadQueue.Name,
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

	log.Info(
		"RabbitMQ dead-letter route ready",
		"exchange", deadExchange,
		"queue", deadQueue.Name,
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
		log,
	)

	log.Info(
		"Starting email consumer",
		"queue", queue.Name,
	)

	err = consumer.Run(ctx)
	if ctx.Err() != nil && errors.Is(
		err,
		context.Canceled,
	) {
		log.Info("Email worker stopped")
		return nil
	}

	return err
}

func main() {
	logger := slog.New(
		slog.NewJSONHandler(
			os.Stdout,
			nil,
		),
	)
	err := run(logger)
	if err != nil {
		logger.Error(
			"Email worker failed",
			"error",
			err,
		)
		os.Exit(1)
	}
}
