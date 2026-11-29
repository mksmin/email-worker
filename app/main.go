package main

import (
	"context"
	"email-worker/app/internal/config"
	"email-worker/app/internal/email"
	"email-worker/app/internal/postbox"
	"email-worker/app/internal/rabbitmq"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/sesv2"
)

func run() error {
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

	ctx, cancel := context.WithTimeout(
		context.Background(),
		15*time.Second,
	)
	defer cancel()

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

	task := email.Task{
		ID: "manual-test-1",
		To: os.Getenv(
			"EMAIL_TO",
		),
		Subject: "Email Worker Test",
		Body:    "Letter through Handler!",
	}

	data, err := json.Marshal(task)

	if err != nil {
		return err
	}

	messageID, err := handler.Handle(ctx, data)
	if err != nil {
		return err
	}
	log.Printf("Email accepted: %s", messageID)

	return nil
}

func main() {
	err := run()
	if err != nil {
		log.Fatal(err)
	}
}
