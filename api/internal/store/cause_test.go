package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"testing"
)

type addrErr struct{ s string }

func (e *addrErr) Error() string { return e.s }

func TestCauseClass(t *testing.T) {
	for _, c := range []struct {
		err  error
		want string
	}{
		{fmt.Errorf("a: %w", context.Canceled), "context_canceled"},
		{context.DeadlineExceeded, "context_deadline_exceeded"},
		{fmt.Errorf("a: %w", &addrErr{"bob@example.com"}), "*store.addrErr"},
		{errors.New("bob@example.com"), "*errors.errorString"},
		{errors.Join(fmt.Errorf("a: %w", &addrErr{"bob@example.com"}), errors.New("b")), "*store.addrErr"},
		{fmt.Errorf("a: %w", ErrNotSending), "not_sending"},
		{errors.Join(ErrNotSent), "not_sent"},
	} {
		if got := CauseClass(c.err); got != c.want {
			t.Errorf("CauseClass(%v) = %q, want %q", c.err, got, c.want)
		}
	}
}

func TestCauseClassNamesTheSQLiteCode(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	_, err = db.Exec(`SELECT subject FROM missing`)
	if got := CauseClass(errors.Join(fmt.Errorf("%w: %w", ErrBusy, err))); got != "sqlite_1" {
		t.Errorf("CauseClass(%v) = %q, want sqlite_1", err, got)
	}
}
