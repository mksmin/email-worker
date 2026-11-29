package email

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

func DecodeTask(
	data []byte,
) (
	Task,
	error,
) {
	decoder := json.NewDecoder(
		bytes.NewReader(data),
	)
	decoder.DisallowUnknownFields()

	var task Task

	err := decoder.Decode(&task)
	if err != nil {
		return Task{}, fmt.Errorf(
			"decode email task: %w", err,
		)
	}

	var extra any

	err = decoder.Decode(&extra)
	if err == nil {
		return Task{}, errors.New(
			"expected a single JSON value",
		)

	}
	if err != io.EOF {
		return Task{}, fmt.Errorf(
			"unexpected data after email task: %w", err,
		)
	}

	return task, nil
}
