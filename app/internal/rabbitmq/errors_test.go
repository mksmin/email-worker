package rabbitmq

import (
	"errors"
	"fmt"
	"testing"
)

type classifiedTestError struct {
	permanent bool
}

func (e classifiedTestError) Error() string {
	return "test error"
}

func (e classifiedTestError) Permanent() bool {
	return e.permanent
}

func TestIsPermanent(
	t *testing.T,

) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{
			name: "nil",
			err:  nil,
			want: false,
		},
		{
			name: "ordinary error",
			err:  errors.New("connection failed"),
			want: false,
		},
		{
			name: "permanent error",
			err: classifiedTestError{
				permanent: true,
			},
			want: true,
		},
		{
			name: "wrapped permanent error",
			err: fmt.Errorf(
				"process task: %w",
				classifiedTestError{
					permanent: true,
				},
			),
			want: true,
		},
		{
			name: "explicitly non-permanent error",
			err: classifiedTestError{
				permanent: false,
			},
			want: false,
		},
	}

	for _, test := range tests {
		t.Run(
			test.name,
			func(
				t *testing.T,
			) {
				got := isPermanent(test.err)
				if got != test.want {
					t.Fatalf(
						"got %t, want %t",
						got,
						test.want,
					)
				}
			},
		)
	}
}
