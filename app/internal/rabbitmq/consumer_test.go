package rabbitmq

import (
	"context"
	"errors"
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
	error,
) {
	h.calls++

	if h.err != nil {
		return "", h.err
	}

	return "message-123", nil
}

func TestConsumerProcessCanceledContext(
	t *testing.T,
) {
	handler := &fakeHandler{}
	consumer := NewConsumer(
		nil,
		"email.send",
		handler,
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
	ackCalls    int
	nackCalls   int
	rejectCalls int
	ackTag      uint64
	ackMultiple bool
	ackErr      error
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
	return nil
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
