package rabbitmq

import "errors"

type permanentError interface {
	error
	Permanent() bool
}

func isPermanent(
	err error,
) bool {
	permanent, ok := errors.AsType[permanentError](err)
	return ok && permanent.Permanent()
}
