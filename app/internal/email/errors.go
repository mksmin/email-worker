package email

type InvalidTaskError struct {
	Err error
}

func (e *InvalidTaskError) Error() string {
	return "invalid email task: " + e.Err.Error()
}

func (e *InvalidTaskError) Unwrap() error {
	return e.Err
}

func (e *InvalidTaskError) Permanent() bool {
	return true
}
