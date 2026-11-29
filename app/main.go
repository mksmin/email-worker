package main

import (
	"context"
	"email-worker/app/internal/config"
	"email-worker/app/internal/postbox"
	"log"
	"os"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/sesv2"
)

func main() {
	appCfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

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
		log.Fatal(err)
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

	messageID, err := sender.Send(
		ctx,
		os.Getenv(
			"EMAIL_TO",
		),
		"Email Worker Test",
		"Second letter from GO!",
	)

	if err != nil {
		log.Fatal(err)
	}
	log.Printf("Email accepted: %s", messageID)
}
