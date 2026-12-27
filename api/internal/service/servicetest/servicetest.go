// Package servicetest opens commsgun's service as serve does, for tests and the goldens harness: the kit's sqlite
// store under a directory, migrated, with roles.yaml, SERVICE_KEYS and the kit's authorizer in app.Deps.
package servicetest

import (
	"context"
	"errors"
	"io"
	"log/slog"

	"github.com/davcs86/homelab-tenant-kit/go/acl"
	"github.com/davcs86/homelab-tenant-kit/go/app"
	"github.com/davcs86/homelab-tenant-kit/go/rpc"
	kitstore "github.com/davcs86/homelab-tenant-kit/go/store"

	aclfiles "github.com/davcs86/commsgun/api/acl"
	"github.com/davcs86/commsgun/api/internal/model"
	"github.com/davcs86/commsgun/api/internal/pool"
	"github.com/davcs86/commsgun/api/internal/provider"
	"github.com/davcs86/commsgun/api/internal/service"
	"github.com/davcs86/commsgun/api/internal/store/migrations"
)

// Opened is a service Open opened and the deps it was given; Close closes the kit's store.
type Opened struct {
	Service *service.Service
	Deps    app.Deps
	DB      *kitstore.DB
}

// Close closes the kit's store.
func (o *Opened) Close() error { return o.DB.Close() }

// Build gives every provider the client p.
func Build(p provider.Provider) pool.Build {
	return func(model.Channel, string, provider.Spec) provider.Provider { return p }
}

// Open opens the kit's store under dir (commsgun.db), runs the migrations, and opens the service with getenv's
// COMMSGUN_CONFIG and SERVICE_KEYS and opts. A nil log discards.
func Open(dir string, getenv func(string) string, log *slog.Logger, opts service.Options) (*Opened, error) {
	ctx := context.Background()
	if log == nil {
		log = slog.New(slog.NewJSONHandler(io.Discard, nil))
	}
	roles, err := acl.LoadRoles(aclfiles.FS, "roles.yaml")
	if err != nil {
		return nil, err
	}
	keys, err := rpc.ParseServiceKeys(getenv("SERVICE_KEYS"), roles)
	if err != nil {
		return nil, err
	}
	db, err := kitstore.Open(ctx, kitstore.Config{Driver: "sqlite", DataDir: dir, Name: "commsgun", SecureDelete: true})
	if err != nil {
		return nil, err
	}
	if err := migrations.Run(ctx, db, roles); err != nil {
		return nil, errors.Join(err, db.Close())
	}
	deps := app.Deps{DB: db, Log: log, Getenv: getenv, ServiceKeys: keys, Authorizer: acl.NewAuthorizer(db, roles)}
	svc := service.New(db, log)
	if err := svc.Open(ctx, deps, opts); err != nil {
		return nil, errors.Join(err, db.Close())
	}
	return &Opened{Service: svc, Deps: deps, DB: db}, nil
}
