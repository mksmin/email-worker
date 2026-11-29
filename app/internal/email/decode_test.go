package email

import "testing"

func TestDecodeTask(
	t *testing.T,
) {
	data := []byte(`{
		"id": "task-123",
		"to": "recipient@example.com",
		"subject": "Test",
		"body": "Test hello!"
}`)

	task, err := DecodeTask(data)
	if err != nil {
		t.Fatalf(
			"unexpected error: %v", err,
		)
	}

	want := Task{
		ID:      "task-123",
		To:      "recipient@example.com",
		Subject: "Test",
		Body:    "Test hello!",
	}

	if task != want {
		t.Fatalf(
			"got %+v, want %+v",
			task,
			want,
		)
	}
}

func TestDecodeTaskInvalidJSON(
	t *testing.T,
) {
	_, err := DecodeTask(
		[]byte("{"),
	)
	if err == nil {
		t.Fatal(
			"expected an error for invalid JSON",
		)
	}
}
