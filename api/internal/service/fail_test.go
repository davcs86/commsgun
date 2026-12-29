package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/genproto/googleapis/rpc/errdetails"

	"github.com/davcs86/commsgun/api/internal/store"
)

// TestAdminFailBusyAndInternal (legacy admin/handler_test.go): a busy store answers unavailable with a one-second
// retry; any other store error is logged by its cause's class and answered opaquely.
func TestAdminFailBusyAndInternal(t *testing.T) {
	var logs strings.Builder
	s := &Service{log: slog.New(slog.NewJSONHandler(&logs, nil))}
	ctx := context.Background()

	var ce *connect.Error
	if err := s.fail(ctx, "stats", fmt.Errorf("wrapped: %w", store.ErrBusy)); !errors.As(err, &ce) ||
		ce.Code() != connect.CodeUnavailable || ce.Message() != "unavailable" {
		t.Fatalf("busy = %v", err)
	}
	var retry time.Duration
	for _, d := range ce.Details() {
		if v, err := d.Value(); err == nil {
			if ri, ok := v.(*errdetails.RetryInfo); ok {
				retry = ri.GetRetryDelay().AsDuration()
			}
		}
	}
	if retry != time.Second {
		t.Fatalf("busy retry delay %v, want 1s", retry)
	}
	if logs.Len() != 0 {
		t.Fatalf("busy is logged: %s", logs.String())
	}

	err := s.fail(ctx, "stats", errors.New("boom"))
	var line map[string]any
	if jerr := json.Unmarshal([]byte(logs.String()), &line); jerr != nil {
		t.Fatalf("log %q: %v", logs.String(), jerr)
	}
	if connect.CodeOf(err) != connect.CodeInternal || strings.Contains(err.Error(), "boom") || line["cause"] != "*errors.errorString" ||
		strings.Contains(logs.String(), "boom") {
		t.Fatalf("internal = %v, log %v", err, line)
	}
}
