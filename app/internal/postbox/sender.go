package postbox

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sesv2"
	"github.com/aws/aws-sdk-go-v2/service/sesv2/types"
)

type Sender struct {
	client *sesv2.Client
	from   string
}

func NewSender(
	client *sesv2.Client,
	from string,
) *Sender {
	return &Sender{
		client: client,
		from:   from,
	}
}

func (s *Sender) Send(
	ctx context.Context,
	to string,
	subject string,
	body string,
) (
	string,
	error,
) {
	input := &sesv2.SendEmailInput{
		FromEmailAddress: aws.String(
			s.from,
		),
		Destination: &types.Destination{
			ToAddresses: []string{
				to,
			},
		},
		Content: &types.EmailContent{
			Simple: &types.Message{
				Subject: &types.Content{
					Data: aws.String(
						subject,
					),
					Charset: aws.String("UTF-8"),
				},
				Body: &types.Body{
					Text: &types.Content{
						Data:    aws.String(body),
						Charset: aws.String("UTF-8"),
					},
				},
			},
		},
	}

	result, err := s.client.SendEmail(ctx, input)
	if err != nil {
		return "", fmt.Errorf(
			"send email via PostBox: %w", err,
		)
	}

	return aws.ToString(
		result.MessageId,
	), nil
}
