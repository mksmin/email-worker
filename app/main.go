package main

import (
	"context"
	"log"
	"os"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/sesv2"
	"github.com/aws/aws-sdk-go-v2/service/sesv2/types"
)

func main() {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		15*time.Second,
	)
	defer cancel()

	cfg, err := config.LoadDefaultConfig(
		ctx,
		config.WithRegion(
			os.Getenv(
				"POSTBOX_REGION",
			),
		),
	)
	if err != nil {
		log.Fatal(err)
	}

	client := sesv2.NewFromConfig(
		cfg,
		func(o *sesv2.Options) {
			o.BaseEndpoint = aws.String(
				os.Getenv(
					"POSTBOX_ENDPOINT"),
			)
		},
	)

	input := &sesv2.SendEmailInput{
		FromEmailAddress: aws.String(
			os.Getenv(
				"EMAIL_FROM"),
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
