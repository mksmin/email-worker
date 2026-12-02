package rabbitmq

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"

	amqp "github.com/rabbitmq/amqp091-go"
)

type fakeHandler struct {
	calls int
	err   error
}

func (h *fakeHandler) Handle(
	ctx context.Context,
	data []byte,
) (
	string,
	string,
	error,
) {
	h.calls++

	if h.err != nil {
		return "task-123", "", h.err
	}

	return "task-123", "message-123", nil
}

func TestConsumerProcessCanceledContext(
	t *testing.T,
) {
	handler := &fakeHandler{}
	consumer := NewConsumer(
		nil,
		"email.send",
		handler,
		slog.New(
			slog.NewTextHandler(
				io.Discard,
				nil,
			),
		),
	)

	ctx, cancel := context.WithCancel(
		context.Background(),
	)
	cancel()

	err := consumer.process(
		ctx,
		amqp.Delivery{},
	)
	if !errors.Is(
		err,
		context.Canceled,
	) {
		t.Fatalf(
			"got error %v, want context.Canceled",
			err,
		)
	}

	if handler.calls != 0 {
		t.Fatalf(
			"got %d handler calls, want 0",
			handler.calls,
		)
	}
}

type fakeAcknowledger struct {
	ackCalls      int
	nackCalls     int
	rejectCalls   int
	ackTag        uint64
	ackMultiple   bool
	ackErr        error
	rejectTag     uint64
	rejectRequeue bool
	rejectErr     error
}

func (a *fakeAcknowledger) Ack(
	tag uint64,
	multiple bool,
) error {
	a.ackCalls++
	a.ackTag = tag
	a.ackMultiple = multiple

	return a.ackErr
}

func (a *fakeAcknowledger) Nack(
	tag uint64,
	multiple bool,
	requeue bool,
) error {
	a.nackCalls++
	return nil
}

func (a *fakeAcknowledger) Reject(
	tag uint64,
	requeue bool,
) error {
	a.rejectCalls++
	a.rejectTag = tag
	a.rejectRequeue = requeue
	return a.rejectErr
}

func TestConsumerProcessSuccess(
	t *testing.T,
) {
	handler := &fakeHandler{}
	acknowledger := &fakeAcknowledger{}
	consumer := NewConsumer(
		nil,
		"email.send",
		handler,
		slog.New(
			slog.NewTextHandler(
				io.Discard,
				nil,
			),
		),
	)

	delivery := amqp.Delivery{
		Acknowledger: acknowledger,
		DeliveryTag:  42,
		Body:         []byte("test payload"),
	}

	err := consumer.process(
		context.Background(),
		delivery,
	)
	if err != nil {
		t.Fatalf(
			"unexpected error: %v", err,
		)
	}

	if handler.calls != 1 {
		t.Fatalf(
			"got %d handler calls, want 1",
			handler.calls,
		)
	}

	if acknowledger.ackCalls != 1 {
		t.Fatalf(
			"got %d ACK calls, want 1",
			acknowledger.ackCalls,
		)
	}

	if acknowledger.ackTag != delivery.DeliveryTag {
		t.Fatalf(
			"got ACK tag %d, want %d",
			acknowledger.ackTag,
			delivery.DeliveryTag,
		)
	}

	if acknowledger.ackMultiple {
		t.Fatal(
			"expected ACK with multiple=false",
		)
	}

	if acknowledger.nackCalls != 0 || acknowledger.rejectCalls != 0 {
		t.Fatal(
			"unexpected NACK or Reject",
		)
	}
}

func TestConsumerProcessHandlerError(
	t *testing.T,
) {
	wantErr := errors.New("handler failed")
	handler := &fakeHandler{
		err: wantErr,
	}
	acknowledger := &fakeAcknowledger{}
	consumer := NewConsumer(
		nil,
		"email.send",
		handler,
		slog.New(
			slog.NewTextHandler(
				io.Discard,
				nil,
			),
		),
	)

	delivery := amqp.Delivery{
		Acknowledger: acknowledger,
		DeliveryTag:  42,
		Body:         []byte("test payload"),
	}

	err := consumer.process(
		context.Background(),
		delivery,
	)

	if !errors.Is(
		err,
		wantErr,
	) {
		t.Fatalf(
			"got error %v, want %v",
			err,
			wantErr,
		)
	}

	if handler.calls != 1 {
		t.Fatalf(
			"got %d  handler calls, want 1",
			handler.calls,
		)
	}

	if acknowledger.ackCalls != 0 {
		t.Fatalf(
			"got %d ACK calls, want 0",
			acknowledger.ackCalls,
		)
	}

}

func TestConsumerProcessAckError(
	t *testing.T,
) {
	wantErr := errors.New("ack failed ")
	handler := &fakeHandler{}
	acknowledger := &fakeAcknowledger{
		ackErr: wantErr,
	}
	consumer := NewConsumer(
		nil,
		"email.send",
		handler,
		slog.New(
			slog.NewTextHandler(
				io.Discard,
				nil,
			),
		),
	)

	delivery := amqp.Delivery{
		Acknowledger: acknowledger,
		DeliveryTag:  42,
		Body:         []byte("test payload"),
	}
	err := consumer.process(
		context.Background(),
		delivery,
	)

	if !errors.Is(
		err,
		wantErr,
	) {
		t.Fatalf(
			"got error %v, want %v",
			err,
			wantErr,
		)
	}

	if handler.calls != 1 {
		t.Fatalf(
			"got %d  handler calls, want 1",
			handler.calls,
		)
	}

	if acknowledger.ackCalls != 1 {
		t.Fatalf(
			"got %d ACK calls, want 1",
			acknowledger.ackCalls,
		)
	}
}

func TestConsumerProcessPermanentError(
	t *testing.T,
) {
	handler := &fakeHandler{
		err: classifiedTestError{
			permanent: true,
		},
	}
	acknowledger := &fakeAcknowledger{}
	consumer := NewConsumer(
		nil,
		"email.send",
		handler,
		slog.New(
			slog.NewTextHandler(
				io.Discard,
				nil,
			),
		),
	)

	delivery := amqp.Delivery{
		Acknowledger: acknowledger,
		DeliveryTag:  42,
		Body:         []byte("test payload"),
	}

	err := consumer.process(
		context.Background(),
		delivery,
	)
	if err != nil {
		t.Fatalf(
			"unexpected error: %v",
			err,
		)
	}

	if handler.calls != 1 {
		t.Fatalf(
			"got %d  handler calls, want 1",
			handler.calls,
		)
	}

	if acknowledger.rejectCalls != 1 {
		t.Fatalf(
			"got %d Reject calls, want 1",
			acknowledger.rejectCalls,
		)
	}
	if acknowledger.rejectTag != delivery.DeliveryTag {
		t.Fatalf(
			"got Reject tag %d, want %d",
			acknowledger.rejectTag,
			delivery.DeliveryTag,
		)
	}

	if acknowledger.rejectRequeue {
		t.Fatal(
			"expected Reject with requeue=false",
		)
	}

	if acknowledger.ackCalls != 0 || acknowledger.nackCalls != 0 {
		t.Fatal(
			"unexpected ACK or NACK",
		)
	}
}

func TestConsumerProcessRejectError(
	t *testing.T,
) {
	handlerErr := classifiedTestError{
		permanent: true,
	}
	rejectErr := errors.New(
		"reject failed",
	)

	handler := &fakeHandler{
		err: handlerErr,
	}
	acknowledger := &fakeAcknowledger{
		rejectErr: rejectErr,
	}
	consumer := NewConsumer(
		nil,
		"email.send",
		handler,
		slog.New(
			slog.NewTextHandler(
				io.Discard,
				nil,
			),
		),
	)

	delivery := amqp.Delivery{
		Acknowledger: acknowledger,
		DeliveryTag:  42,
		Body:         []byte("test payload"),
	}

	err := consumer.process(
		context.Background(),
		delivery,
	)

	if !errors.Is(
		err,
		handlerErr,
	) {
		t.Fatalf(
			"handler error not preserved: %v",
			err,
		)
	}

	if !errors.Is(
		err,
		rejectErr,
	) {
		t.Fatalf(
			"Reject error not preserved: %v",
			err,
		)
	}

	if handler.calls != 1 {
		t.Fatalf(
			"got %d handler calls, want 1",
			handler.calls,
		)
	}

	if acknowledger.rejectCalls != 1 {
		t.Fatalf(
			"got %d Reject calls, want 1",
			acknowledger.rejectCalls,
		)
	}

	if acknowledger.ackCalls != 0 {
		t.Fatalf(
			"got %d ACK calls, want 0",
			acknowledger.ackCalls,
		)
	}
}
