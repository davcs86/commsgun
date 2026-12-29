package store

import (
	"context"
	"errors"
	"fmt"

	"modernc.org/sqlite"
)

// CauseClass names err for a log. Never log err's own text: database/sql quotes the stored value it cannot convert.
func CauseClass(err error) string {
	var se *sqlite.Error
	switch {
	case errors.Is(err, context.Canceled):
		return "context_canceled"
	case errors.Is(err, context.DeadlineExceeded):
		return "context_deadline_exceeded"
	case errors.As(err, &se):
		return fmt.Sprintf("sqlite_%d", se.Code())
	case errors.Is(err, ErrNotSending):
		return "not_sending"
	case errors.Is(err, ErrNotSent):
		return "not_sent"
	}
	for {
		next := errors.Unwrap(err)
		if j, ok := err.(interface{ Unwrap() []error }); ok && len(j.Unwrap()) > 0 {
			next = j.Unwrap()[0]
		}
		if next == nil {
			return fmt.Sprintf("%T", err)
		}
		err = next
	}
}
