package service

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"time"

	"github.com/davcs86/homelab-tenant-kit/go/app"

	"github.com/davcs86/commsgun/api/internal/clock"
	"github.com/davcs86/commsgun/api/internal/config"
	"github.com/davcs86/commsgun/api/internal/model"
	"github.com/davcs86/commsgun/api/internal/pool"
	"github.com/davcs86/commsgun/api/internal/provider"
	"github.com/davcs86/commsgun/api/internal/seal"
	"github.com/davcs86/commsgun/api/internal/store"
	"github.com/davcs86/commsgun/api/internal/worker"
)

// Options are a test's; the zero value is serve's: the real clock, uniform jitter, and the real provider clients.
type Options struct {
	Clock clock.Clock
	// Rand draws the worker's backoff jitter in [0, 1).
	Rand func() float64
	// Build makes the provider clients.
	Build pool.Build
}

// Runtime is what Open builds for the listeners and tasks: the configuration, the store over the kit's database, and
// the worker and poller, which the tasks run.
type Runtime struct {
	Config *config.Config
	Store  *store.Store
	Clock  clock.Clock
	Pool   *pool.Pool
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
	key, err := seal.New(cfg.CredentialsKey)
	if err != nil {
		return err
	}
	st := store.New(s.db)
	if err := st.ClearWindowPauses(ctx); err != nil {
		return err
	}
	build := o.Build
	if build == nil {
		build = pool.Clients(cfg.AllowFake)
	}
	clients := pool.New(st, key, build, s.log)
	if err := s.importProviders(ctx, cfg, st, clients, clk.Now()); err != nil {
		return err
	}
	s.rt = &Runtime{Config: cfg, Store: st, Clock: clk, Pool: clients, Worker: worker.New(st, clients, clk, s.log, rnd),
		Poller: worker.NewPoller(st, clients, clk, s.log)}
	return nil
}

// importProviders adds the providers COMMSGUN_CONFIG names, each once: afterwards the dashboard owns them, and neither
// the configuration nor RESEND_API_KEY changes one, deleted ones included.
func (s *Service) importProviders(ctx context.Context, cfg *config.Config, st *store.Store, clients *pool.Pool, now time.Time) error {
	for ch, pc := range cfg.Providers {
		t, ok := provider.LookupType(pc.Type, ch)
		if !ok {
			return fmt.Errorf("providers.%s: unknown provider %q", ch, pc.Type)
		}
		p := store.Provider{Channel: ch, ID: t.Name, Type: t.Name, Label: t.Label, Enabled: true,
			Limits: model.Limits{PerMinute: pc.PerMinute, PerDay: pc.PerDay}}
		if t.Credential {
			p.Credential = clients.Seal(ch, p.ID, cfg.ResendAPIKey)
		}
		added, err := st.ImportProvider(ctx, now, p)
		if err != nil {
			return err
		}
		if added {
			s.log.InfoContext(ctx, "provider imported from COMMSGUN_CONFIG", "provider", p.ID, "channel", string(ch))
		}
	}
	return nil
}

// Runtime is what Open built; nil before Open.
func (s *Service) Runtime() *Runtime { return s.rt }
