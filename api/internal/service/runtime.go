package service

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"net/http"

	"github.com/davcs86/homelab-tenant-kit/go/app"

	"github.com/davcs86/commsgun/api/internal/clock"
	"github.com/davcs86/commsgun/api/internal/config"
	"github.com/davcs86/commsgun/api/internal/constants"
	"github.com/davcs86/commsgun/api/internal/provider"
	"github.com/davcs86/commsgun/api/internal/store"
	"github.com/davcs86/commsgun/api/internal/worker"
)

// Options are a test's; the zero value is serve's: the real clock, uniform jitter, and the configured providers.
type Options struct {
	Clock clock.Clock
	// Rand draws the worker's backoff jitter in [0, 1).
	Rand func() float64
	// Providers replace the configured providers, keyed as the worker keys them.
	Providers map[worker.InstanceKey]provider.Provider
}

// Runtime is what Open builds for the listeners and tasks: the configuration, the store over the kit's database, and
// the worker and poller, which the tasks run.
type Runtime struct {
	Config *config.Config
	Store  *store.Store
	Clock  clock.Clock
	Worker *worker.Worker
	Poller *worker.Poller
}

// Open reads COMMSGUN_CONFIG, holds its apps to SERVICE_KEYS and authenticates them by it, then builds the runtime
// over the kit's database. serve calls it from tasks.List, before any listener starts; a refusal stops serve.
func (s *Service) Open(ctx context.Context, d app.Deps, o Options) error {
	if s.rt != nil {
		return errors.New("service: already open")
	}
	cfg, err := config.Load(d.Getenv)
	if err != nil {
		return err
	}
	if err := cfg.CheckServiceClasses(d.ServiceKeys.Classes()); err != nil {
		return err
	}
	cfg.UseKeys(config.KitKeys(d.ServiceKeys, d.Authorizer))
	clk, rnd := o.Clock, o.Rand
	if clk == nil {
		clk = clock.Real{}
	}
	if rnd == nil {
		rnd = rand.Float64
	}
	providers := o.Providers
	if providers == nil {
		if providers, err = buildProviders(cfg); err != nil {
			return err
		}
	}
	checkers := statusCheckers(providers)
	st := store.New(s.db)
	if err := st.ClearWindowPauses(ctx); err != nil {
		return err
	}
	w, err := worker.New(st, providers, cfg, clk, s.log, rnd)
	if err != nil {
		return err
	}
	s.rt = &Runtime{Config: cfg, Store: st, Clock: clk, Worker: w, Poller: worker.NewPoller(st, checkers, clk, s.log)}
	return nil
}

// Runtime is what Open built; nil before Open.
func (s *Service) Runtime() *Runtime { return s.rt }

// buildProviders makes one instance per configured provider, which the worker and the poller share.
func buildProviders(cfg *config.Config) (map[worker.InstanceKey]provider.Provider, error) {
	hc := &http.Client{Timeout: constants.HTTPClientTimeout}
	providers := map[worker.InstanceKey]provider.Provider{}
	for ch, pc := range cfg.Providers {
		t, ok := config.LookupProviderType(pc.Name)
		if !ok {
			return nil, fmt.Errorf("providers.%s: unknown provider %q", ch, pc.Name)
		}
		if pc.ID == "" {
			return nil, fmt.Errorf("providers.%s: empty provider instance id", ch)
		}
		providers[worker.InstanceKey{Channel: ch, ID: pc.ID}] = t.New(cfg, hc)
	}
	return providers, nil
}

// statusCheckers are the providers that answer delivery status, under the same keys: the poller polls the very
// instances the worker sends through.
func statusCheckers(providers map[worker.InstanceKey]provider.Provider) map[worker.InstanceKey]provider.StatusChecker {
	checkers := map[worker.InstanceKey]provider.StatusChecker{}
	for k, p := range providers {
		if sc, ok := p.(provider.StatusChecker); ok {
			checkers[k] = sc
		}
	}
	return checkers
}
