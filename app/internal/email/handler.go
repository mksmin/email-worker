package email

import (
	"context"
	"fmt"
)

type Sender interface {
	Send(
		ctx context.Context,
		to string,
		subject string,
		body string,

	) (
		string,
		error,
	)
}
type Handler struct {
	sender Sender
}

func NewHandler(
	sender Sender,
) *Handler {
	return &Handler{
		sender: sender,
	}
}

func (h *Handler) Handle(
	ctx context.Context,
	data []byte,
) (
	string,
	error,
) {
	task, err := DecodeTask(data)
	if err != nil {
		return "", &InvalidTaskError{
			Err: err,
		}
	}

	err = task.Validate()
	if err != nil {
		return "", &InvalidTaskError{
			fmt.Errorf(
				"validate email task: %w", err,
			),
		}
	}

	return h.sender.Send(
		ctx,
		task.To,
		task.Subject,
		task.Body,
	)
}
