// Package tasks holds commsgun's background tasks and health checks, which serve starts after migrations.
package tasks

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/davcs86/homelab-tenant-kit/go/app"
	"github.com/davcs86/homelab-tenant-kit/go/health"

	"github.com/davcs86/commsgun/api/internal/constants"
	"github.com/davcs86/commsgun/api/internal/service"
	"github.com/davcs86/commsgun/api/internal/store"
)

// errWorkerStale is the worker check's failure: no tick within constants.WorkerFresh.
var errWorkerStale = errors.New("worker: no tick within the freshness window")

// List returns the tasks serve runs until shutdown and the checks /healthz adds after the store's. A task that
// returns or panics before shutdown stops serve. It first opens the service, which the listeners serve from: a refused
// COMMSGUN_CONFIG or SERVICE_KEYS refuses start-up.
func List(svc *service.Service, d app.Deps) ([]app.Task, []health.Check, error) {
	if err := svc.Open(context.Background(), d, service.Options{}); err != nil {
		return nil, nil, err
	}
	tasks, checks := Build(svc.Runtime(), d.Log)
	return tasks, checks, nil
}

// Build is List over an opened runtime: the worker, the provider status poller and the sweeper, which sweeps once
// as it starts and then every constants.SweepInterval, as the legacy process did; and the worker check, failing once
// the last tick is older than constants.WorkerFresh, as 9200's /healthz does.
func Build(rt *service.Runtime, log *slog.Logger) ([]app.Task, []health.Check) {
	tasks := []app.Task{
		loop("worker", rt.Worker.Run),
		loop("poller", rt.Poller.Run),
		loop("sweeper", func(ctx context.Context) { sweepLoop(ctx, rt, log) }),
	}
	checks := []health.Check{{Name: "worker", Func: func(context.Context) error {
		if rt.Clock.Now().Sub(rt.Worker.LastTick()) > constants.WorkerFresh {
			return errWorkerStale
		}
		return nil
	}}}
	return tasks, checks
}

// loop makes a task of a loop that runs until ctx ends. It returns as soon as the loop does, with ctx's error: nil
// while ctx is live, so serve sees a loop that stopped early and stops too.
func loop(name string, run func(context.Context)) app.Task {
	return app.Task{Name: name, Run: func(ctx context.Context) error {
		run(ctx)
		return ctx.Err()
	}}
}

// sweepLoop sweeps once, then every constants.SweepInterval until ctx ends. A failed sweep is logged without its
// error, which may carry a path, and retried at the next interval.
func sweepLoop(ctx context.Context, rt *service.Runtime, log *slog.Logger) {
	sweep := func() {
		res, err := rt.Store.Sweep(ctx, rt.Clock.Now())
		switch {
		case ctx.Err() != nil:
		case err != nil:
			log.Error("sweep failed", "busy", errors.Is(err, store.ErrBusy))
		case res.Expired+res.Messages+res.Requests+res.Counters > 0:
			log.Info("sweep", "expired", res.Expired, "messages", res.Messages, "requests", res.Requests, "counters", res.Counters)
		}
	}
	sweep()
	t := time.NewTicker(constants.SweepInterval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			sweep()
		}
	}
}
