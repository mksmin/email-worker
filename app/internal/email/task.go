package email

import (
	"errors"
	"fmt"
	"net/mail"
	"strings"
)

type Task struct {
	ID      string `json:"id"`
	To      string `json:"to"`
	Subject string `json:"subject"`
	Body    string `json:"body"`
}

func (t Task) Validate() error {
	if strings.TrimSpace(
		t.ID,
	) == "" {
		return errors.New(
			"id is required",
		)
	}

	if strings.TrimSpace(
		t.To,
	) == "" {
		return errors.New(
			"to is required",
		)
	}

	if strings.TrimSpace(
		t.Subject,
	) == "" {
		return errors.New(
			"subject is required",
		)

	}

	if strings.TrimSpace(
		t.Body,
	) == "" {
		return errors.New(
			"body is required",
		)
	}

	address, err := mail.ParseAddress(
		t.To,
	)
	if err != nil {
		return fmt.Errorf(
			"invalid to address: %w", err,
		)
	}

	if address.Address != t.To {
		return errors.New(
			"to must contain only an email address",
		)
	}

	return nil
}
