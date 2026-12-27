// Package pool turns the providers in the database into clients the worker and the poller share.
package pool

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/davcs86/commsgun/api/internal/constants"
	"github.com/davcs86/commsgun/api/internal/model"
	"github.com/davcs86/commsgun/api/internal/provider"
	"github.com/davcs86/commsgun/api/internal/seal"
	"github.com/davcs86/commsgun/api/internal/store"
)

// ErrUnusable: the provider's credential cannot be opened, or its type no longer exists.
var ErrUnusable = errors.New("pool: provider unusable")

type rows interface {
	EnabledProviders(ctx context.Context, channel model.Channel) ([]store.Provider, error)
	FindProvider(ctx context.Context, channel model.Channel, id string) (store.Provider, error)
}

// Build makes the client of a channel's provider, nil when it cannot.
type Build func(channel model.Channel, id string, s provider.Spec) provider.Provider

// Instance is an enabled provider as of Revision, its row's UpdatedAt. Client is nil while it is unusable.
type Instance struct {
	Channel  model.Channel
	ID       string
	Revision time.Time
	Limits   model.Limits
	Client   provider.Provider
}

type Pool struct {
	st    rows
	key   *seal.Key
	build Build
	log   *slog.Logger

	mu      sync.Mutex
	clients map[string]client
}

// client is what a provider's row last built; it is rebuilt when from changes.
type client struct {
	from provider.Spec
	p    provider.Provider
}

// Clients builds the real clients. A test type has none unless allowFake: it would accept mail and deliver nothing.
func Clients(allowFake bool) Build {
	hc := &http.Client{Timeout: constants.HTTPClientTimeout}
	return func(ch model.Channel, _ string, s provider.Spec) provider.Provider {
		t, ok := provider.LookupType(s.Type, ch)
		if !ok || t.TestOnly && !allowFake {
			return nil
		}
		return t.New(s, hc)
	}
}

// New makes a pool over st whose clients build makes.
func New(st rows, key *seal.Key, build Build, log *slog.Logger) *Pool {
	return &Pool{st: st, key: key, build: build, log: log, clients: map[string]client{}}
}

// Place names a provider for its scopes and for sealing: ids are unique only within a channel (API-08).
func Place(channel model.Channel, id string) string { return string(channel) + ":" + id }

// Seal encrypts a credential so that only the provider it is for can open it.
func (p *Pool) Seal(channel model.Channel, id, credential string) []byte {
	return p.key.Seal(credential, Place(channel, id))
}

// Enabled lists a channel's enabled providers, longest without a turn first.
func (p *Pool) Enabled(ctx context.Context, channel model.Channel) ([]Instance, error) {
	rows, err := p.st.EnabledProviders(ctx, channel)
	if err != nil {
		return nil, err
	}
	out := make([]Instance, len(rows))
	for i, r := range rows {
		out[i] = Instance{Channel: channel, ID: r.ID, Revision: r.UpdatedAt, Limits: r.Limits, Client: p.client(r)}
	}
	return out, nil
}

// Checker is the client that answers delivery status for a provider, also a disabled one; nil when it is deleted or
// its type has none.
func (p *Pool) Checker(ctx context.Context, channel model.Channel, id string) (provider.StatusChecker, error) {
	r, err := p.st.FindProvider(ctx, channel, id)
	if errors.Is(err, store.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	c := p.client(r)
	if c == nil {
		return nil, ErrUnusable
	}
	sc, _ := c.(provider.StatusChecker)
	return sc, nil
}

// Forget drops a deleted provider's client, which holds its credential.
func (p *Pool) Forget(channel model.Channel, id string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	delete(p.clients, Place(channel, id))
}

// Usable reports whether r's client can be built.
func (p *Pool) Usable(r store.Provider) bool { return p.client(r) != nil }

func (p *Pool) client(r store.Provider) provider.Provider {
	place := Place(r.Channel, r.ID)
	from := provider.Spec{Type: r.Type, Domain: r.Domain, Region: r.Region, Credential: string(r.Credential)}
	p.mu.Lock()
	defer p.mu.Unlock()
	if c, ok := p.clients[place]; ok && c.from == from {
		return c.p
	}
	c := client{from: from}
	spec := from
	var err error
	if len(r.Credential) > 0 {
		spec.Credential, err = p.key.Open(r.Credential, place)
	}
	if err == nil {
		c.p = p.build(r.Channel, r.ID, spec)
	}
	if c.p == nil {
		p.log.Error("provider unusable: its credential cannot be opened or its type is not available", "provider", r.ID, "channel", string(r.Channel))
	}
	p.clients[place] = c
	return c.p
}
