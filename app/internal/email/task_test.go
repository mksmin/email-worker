package email

import "testing"

func validTask() Task {
	return Task{
		ID:      "task-123",
		To:      "recipient@example.com",
		Subject: "Test",
		Body:    "Hello!",
	}
}
func TestTaskValidate(
	t *testing.T,
) {
	task := validTask()

	err := task.Validate()
	if err != nil {
		t.Fatalf(
			"unexpected validation error: %v", err,
		)
	}

}

func TestTaskValidateWhitespaceSubject(
	t *testing.T,
) {
	task := validTask()
	task.Subject = "\t\n"

	err := task.Validate()
	if err == nil {
		t.Fatal(
			"expected an error for whitespace-only subject",
		)
	}
}

func TestTaskValidateEmptyID(
	t *testing.T,
) {
	task := validTask()
	task.ID = ""

	err := task.Validate()
	if err == nil {
		t.Fatal(
			"expected an error for empty ID",
		)
	}

}

func TestTaskValidateEmptyTo(
	t *testing.T,
) {
	task := validTask()
	task.To = ""

	err := task.Validate()
	if err == nil {
		t.Fatal(
			"expected an error for empty To",
		)
	}
}

func TestTaskValidateEmptySubject(
	t *testing.T,
) {
	task := validTask()
	task.Subject = ""

	err := task.Validate()
	if err == nil {
		t.Fatal(
			"expected an error for empty Subject")
	}
}

func TestTaskValidateEmptyBody(
	t *testing.T,
) {
	task := validTask()
	task.Body = ""

	err := task.Validate()
	if err == nil {
		t.Fatal(
			"expected an error for empty Body",
		)
	}
}

func TestTaskValidateInvalidTo(
	t *testing.T,
) {
	task := validTask()
	task.To = "not-an-email"

	err := task.Validate()
	if err == nil {
		t.Fatal(
			"expected an error for invalid To",
		)
	}
}

func TestTaskValidateDisplayNameTo(
	t *testing.T,
) {
	task := validTask()
	task.To = "Alice <recipient@example.com>"

	err := task.Validate()
	if err == nil {
		t.Fatal(
			"expected an error for invalid To",
		)
	}
}
