package email

import (
	"context"
	"errors"
	"testing"
)

type fakeSender struct {
	calls     int
	ctx       context.Context
	to        string
	subject   string
	body      string
	messageID string
	err       error
}

func (s *fakeSender) Send(
	ctx context.Context,
	to string,
	subject string,
	body string,
) (
	string,
	error,
) {
	s.calls++
	s.ctx = ctx
	s.to = to
	s.subject = subject
	s.body = body

	return s.messageID, s.err
}

func TestHandlerHandle(
	t *testing.T,
) {
	sender := &fakeSender{
		messageID: "message-123",
	}
	handler := NewHandler(sender)

	ctx, cancel := context.WithCancel(
		context.Background(),
	)
	defer cancel()

	data := []byte(`{
	"id": "task-123",
	"to": "recipient@example.com",
	"subject": "Test",
	"body": "Hello!"
}`)
	taskID, messageID, err := handler.Handle(ctx, data)
	if err != nil {
		t.Fatalf(
			"unexpected error: %v", err,
		)
	}

	if sender.calls != 1 {
		t.Fatalf(
			"got %d send calls, want 1", sender.calls,
		)
	}

	if taskID != "task-123" {
		t.Fatalf(
			"got task ID %q, want task-123", taskID,
		)
	}

	if messageID != "message-123" {
		t.Fatalf(
			"got message ID %q, want message-123", messageID,
		)
	}

	if sender.to != "recipient@example.com" ||
		sender.subject != "Test" ||
		sender.body != "Hello!" {
		t.Fatalf(
			"unexpected send arguments: %+v", sender,
		)
	}

	if sender.ctx != ctx {
		t.Fatal(
			"sender received a different context",
		)
	}
}

func TestHandlerHandleInvalidJSON(
	t *testing.T,
) {
	sender := &fakeSender{}
	handler := NewHandler(sender)

	taskID, messageID, err := handler.Handle(
		context.Background(),
		[]byte("{"),
	)
	if err == nil {
		t.Fatal(
			"expected an error for invalid JSON",
		)
	}

	if taskID != "" || messageID != "" {
		t.Fatalf(
			"got task ID %q and message ID %q, want empty IDs",
			taskID,
			messageID,
		)
	}

	invalidErr, ok := errors.AsType[*InvalidTaskError](err)
	if !ok {
		t.Fatalf(
			"got error %T, want *InvalidTaskError",
			err,
		)
	}

	if !invalidErr.Permanent() {
		t.Fatal(
			"expected a permanent task error",
		)
	}

	if sender.calls != 0 {
		t.Fatalf(
			"got %d send calls, want 0", sender.calls,
		)
	}

}

func TestHandlerHandleInvalidTask(
	t *testing.T,
) {
	sender := &fakeSender{}
	handler := NewHandler(sender)

	data := []byte(`{
		"id": "task-123",
		"to": "recipient@example.com",
		"subject": "",
		"body": "Hello!"
	}`)

	taskID, messageID, err := handler.Handle(
		context.Background(),
		data,
	)
	if err == nil {
		t.Fatal(
			"expected an error for empty subject",
		)
	}

	if taskID != "task-123" {
		t.Fatalf(
			"got task ID %q, want task-123", taskID,
		)
	}
	if messageID != "" {
		t.Fatalf(
			"got message ID %q, want empty string", messageID,
		)
	}

	invalidErr, ok := errors.AsType[*InvalidTaskError](err)
	if !ok {
		t.Fatalf(
			"got error %T, want *InvalidTaskError",
			err,
		)
	}

	if !invalidErr.Permanent() {
		t.Fatal(
			"expected a permanent task error",
		)
	}

	if sender.calls != 0 {
		t.Fatalf(
			"got %d send calls, want 0", sender.calls,
		)
	}
}

func TestHandlerHandleSenderError(
	t *testing.T,
) {
	wantErr := errors.New("sender unavailable")
	sender := &fakeSender{
		err: wantErr,
	}
	handler := NewHandler(sender)

	data := []byte(`{
		"id": "task-123",
		"to": "recipient@example.com",
		"subject": "Test",
		"body": "Hello!"
	}`)

	taskID, messageID, err := handler.Handle(
		context.Background(),
		data,
	)

	if !errors.Is(err, wantErr) {
		t.Fatalf(
			"got error %v, want %v", err, wantErr,
		)
	}

	if taskID != "task-123" {
		t.Fatalf(
			"got task ID %q, want task-123", taskID,
		)
	}

	_, ok := errors.AsType[*InvalidTaskError](err)
	if ok {
		t.Fatal(
			"sender error classified as an invalid task",
		)
	}

	if messageID != "" {
		t.Fatalf(
			"got message ID %q, want empty string", messageID,
		)
	}
	if sender.calls != 1 {
		t.Fatalf(
			"got %d send calls, want 1", sender.calls,
		)
	}
}
