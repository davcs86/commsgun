package tasks

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/davcs86/homelab-tenant-kit/go/app"
)

// serveTasks runs the kit's serve with ts as its only work, until ctx ends or serve stops itself.
func serveTasks(ctx context.Context, ts ...app.Task) error {
	return app.Run(ctx, app.Spec{Args: []string{"serve"}, Stdout: io.Discard,
		Start: func(context.Context, *slog.Logger) (app.Runtime, error) { return app.Runtime{Tasks: ts}, nil }})
}

// TestLoopReturningBeforeShutdownStopsServe: a loop that stops while serve runs (the worker, poller or sweeper
// returning early) stops serve, naming the task; a loop that runs until shutdown lets serve stop cleanly.
func TestLoopReturningBeforeShutdownStopsServe(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	err := serveTasks(ctx, loop("early", func(context.Context) {}))
	if ctx.Err() != nil {
		t.Fatal("serve kept running after a task's loop returned")
	}
	if want := "task early returned before shutdown"; err == nil || err.Error() != want {
		t.Fatalf("serve = %v, want %q", err, want)
	}

	running, stop := context.WithCancel(context.Background())
	started := make(chan struct{})
	done := make(chan error, 1)
	go func() {
		done <- serveTasks(running, loop("steady", func(ctx context.Context) { close(started); <-ctx.Done() }))
	}()
	<-started
	stop()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("serve = %v at shutdown, want nil", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("serve did not stop at shutdown")
	}
}
