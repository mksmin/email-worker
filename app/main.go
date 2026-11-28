package main

import (
	"context"
	"email-worker/app/internal/config"
	"log"
	"os"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/sesv2"
	"github.com/aws/aws-sdk-go-v2/service/sesv2/types"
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

	input := &sesv2.SendEmailInput{
		FromEmailAddress: aws.String(
			appCfg.Postbox.From,
		),
		Destination: &types.Destination{
			ToAddresses: []string{
				os.Getenv("EMAIL_TO"),
			},
		},

		Content: &types.EmailContent{
			Simple: &types.Message{
				Subject: &types.Content{
					Data: aws.String(
						"Email Worker Teset",
					),
					Charset: aws.String(
						"UTF-8",
					),
				},
				Body: &types.Body{
					Text: &types.Content{
						Data: aws.String(
							"First letter from GO!",
						),
						Charset: aws.String(
							"UTF-8",
						),
					},
				},
			},
		},
	}
	result, err := client.SendEmail(
		ctx,
		input,
	)

	if err != nil {
		log.Fatal(err)
	}

	log.Printf(
		"Email accepted: %s",
		aws.ToString(
			result.MessageId,
		),
	)
}
