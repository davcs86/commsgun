// tenantkit: generated, do not edit

// Command commsgun-api serves commsgun's API: serve | admin <verb> | migrate.
package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"net/http"
	"os"
	"slices"
	"time"

	"github.com/davcs86/homelab-tenant-kit/go/acl"
	"github.com/davcs86/homelab-tenant-kit/go/admincli"
	"github.com/davcs86/homelab-tenant-kit/go/app"
	"github.com/davcs86/homelab-tenant-kit/go/config"
	"github.com/davcs86/homelab-tenant-kit/go/directory"
	identityv1 "github.com/davcs86/homelab-tenant-kit/go/gen/tenantkit/identity/v1"
	"github.com/davcs86/homelab-tenant-kit/go/gen/tenantkit/identity/v1/identityv1connect"
	"github.com/davcs86/homelab-tenant-kit/go/health"
	"github.com/davcs86/homelab-tenant-kit/go/identity"
	"github.com/davcs86/homelab-tenant-kit/go/identity/adminsvc"
	"github.com/davcs86/homelab-tenant-kit/go/identity/ldap"
	"github.com/davcs86/homelab-tenant-kit/go/identity/local"
	"github.com/davcs86/homelab-tenant-kit/go/identity/sessionsvc"
	"github.com/davcs86/homelab-tenant-kit/go/importer"
	"github.com/davcs86/homelab-tenant-kit/go/rpc"
	"github.com/davcs86/homelab-tenant-kit/go/session"
	"github.com/davcs86/homelab-tenant-kit/go/store"

	aclfiles "github.com/davcs86/commsgun/api/acl"
	"github.com/davcs86/commsgun/api/internal/hooks"
	"github.com/davcs86/commsgun/api/internal/legacy"
	"github.com/davcs86/commsgun/api/internal/listeners"
	"github.com/davcs86/commsgun/api/internal/service"
	"github.com/davcs86/commsgun/api/internal/store/migrations"
	"github.com/davcs86/commsgun/api/internal/tasks"
	apiv1 "github.com/davcs86/commsgun/gen/commsgun/v1"
	apiv1connect "github.com/davcs86/commsgun/gen/commsgun/v1/commsgunv1connect"
)

// groupPrefix starts each directory group that grants a role: <tenant>-<role>.
const groupPrefix = "commsgun-"

const (
	// apiPort is the API's internal listener's port; ADMIN_ADDR sets its address (tenantkit.yaml's bind).
	apiPort           = 9201
	readHeaderTimeout = 10 * time.Second
	sessionTTL        = 12 * time.Hour
)

// The directory's kit tasks and caches (spec 2026-12-09 decision 20, decision 26, OQ-12): tenantkit-cleanup runs the due
// role-loss cleanups each cleanupInterval; tenantkit-directory re-checks every directory user each directoryInterval;
// an answer stands for session use for directoryCacheTTL; without a successful check the last roles stand for
// directoryBound.
const (
	cleanupInterval   = time.Minute
	directoryInterval = 5 * time.Minute
	directoryCacheTTL = 2 * time.Minute
	directoryBound    = 24 * time.Hour
)

// tenantListeners are tenantkit.yaml's listeners, name to port; serve refuses to start unless listeners.List returns
// exactly these.
var tenantListeners = map[string]int{"enqueue": 9200, "smtp": 9203}

// listenerBinds are tenantkit.yaml's bind entries for tenant listeners: the variable holding each one's address, and
// whether it stays off while the variable is unset or empty.
var listenerBinds = map[string]app.Bind{"enqueue": {Env: "ENQUEUE_ADDR", Port: 9200}, "smtp": {Env: "SMTP_ADDR", Port: 9203, OffWhenUnset: true}}

// identitySources are the sources compiled in, from tenantkit.yaml.
var identitySources = []string{"local", "sso"}

// authModes are the AUTH_MODE values the compiled-in sources allow: local (passwords), oidc (single sign-on), both.
var authModes = []string{"local", "oidc", "both"}

type settings struct {
	DataDir  string `env:"DATA_DIR" default:"/data"`
	AuthMode string `env:"AUTH_MODE" default:"both"`
	// ImportFrom is the legacy file's directory, which serve imports from once; unset, nothing is imported.
	ImportFrom string `env:"IMPORT_FROM"`
	// ImportFile is the legacy file's name; the guard refuses a file by that name in DATA_DIR.
	ImportFile string `env:"IMPORT_FILE"`
	// ExternalAccounts is tenantkit.yaml's external_accounts: provision or existing.
	ExternalAccounts string `env:"EXTERNAL_ACCOUNTS" default:"existing"`
	// OIDCIssuer is the provider whose sign-ins the UI server proves; needed unless AUTH_MODE is local.
	OIDCIssuer string `env:"OIDC_ISSUER"`
}

type serveSettings struct {
	InternalAPIToken string `env:"INTERNAL_API_TOKEN,required"`
	// ServiceKeys are the keys of the tenant's keyed services, a secret: required when roles.yaml declares
	// service_classes, refused when it does not, and never accepted by a Connect listener (spec 2026-12-09 §6.7).
	ServiceKeys string `env:"SERVICE_KEYS"`
	// AuditKey keys the username_hmac a refused sign-in's audit line holds instead of the username (tenantkit.yaml
	// audit: {usernames: hashed}, spec 2026-12-09 §6.7), a secret of at least sessionsvc.MinAuditKey characters.
	AuditKey string `env:"AUDIT_KEY,required"`
}

func main() {
	if err := run(context.Background(), os.Args[1:], os.Getenv, os.Stdin, os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, getenv func(string) string, stdin io.Reader, stdout, stderr io.Writer) error {
	var cfg settings
	if err := config.Load(getenv, &cfg); err != nil {
		return err
	}
	if !slices.Contains(authModes, cfg.AuthMode) {
		return fmt.Errorf("config: AUTH_MODE must be one of %v", authModes)
	}
	accounts, err := identity.ParseExternalAccounts(cfg.ExternalAccounts)
	if err != nil {
		return fmt.Errorf("config: EXTERNAL_ACCOUNTS %w", err)
	}
	// Before anything opens the store, on every start: legacy data in DATA_DIR refuses it.
	if err := importer.Guard(cfg.DataDir, "commsgun.db", cfg.ImportFile); err != nil {
		return err
	}
	imp := importer.Settings{DataDir: cfg.DataDir, From: cfg.ImportFrom, File: cmp.Or(cfg.ImportFile, "commsgun.db")}

	roles, err := acl.LoadRoles(aclfiles.FS, "roles.yaml")
	if err != nil {
		return err
	}
	// The tenant's user-created hook runs inside every creation's transaction: the admin CLI's, the admin RPCs', a first
	// sign-in's and identity.CreateUserTx's.
	identity.SetUserCreatedHook(hooks.UserCreated)
	// tenantkit.yaml's directory: the import's pre-flight resolves every enabled imported directory user before the
	// marker (spec 2026-12-09 §6.3, §7.2). serve and migrate --import-check --directory need the directory's settings;
	// migrate --import runs it only with them, so the rehearsal, with no network and no settings, skips it.
	importDirectory := func(required bool) (importer.Directory, error) {
		return importer.PreFlightDirectory(getenv, required, func() (importer.Directory, error) {
			var settings ldap.Settings
			if err := config.Load(getenv, &settings); err != nil {
				return nil, err
			}
			dir, err := ldap.NewDirectory(settings, "commsgun", roles)
			if err != nil {
				return nil, err
			}
			return dir, nil
		})
	}
	var db *store.DB
	var lock *importer.Lock
	defer func() {
		if db != nil {
			_ = db.Close()
		}
		if lock != nil {
			_ = lock.Release()
		}
	}()
	open := func(ctx context.Context) error {
		var err error
		if db, err = store.Open(ctx, store.Config{Driver: "sqlite", DataDir: cfg.DataDir, Name: "commsgun", SecureDelete: true}); err != nil {
			return err
		}
		return migrations.Run(ctx, db, roles)
	}
	return app.Run(ctx, app.Spec{
		Args:   args,
		Stdout: stdout,
		Start: func(ctx context.Context, log *slog.Logger) (app.Runtime, error) {
			var s serveSettings
			if err := config.Load(getenv, &s); err != nil {
				return app.Runtime{}, err
			}
			serviceKeys, err := rpc.ParseServiceKeys(s.ServiceKeys, roles)
			if err != nil {
				return app.Runtime{}, fmt.Errorf("config: %w", err)
			}
			if len(s.AuditKey) < sessionsvc.MinAuditKey {
				return app.Runtime{}, fmt.Errorf("config: AUDIT_KEY must be at least %d characters", sessionsvc.MinAuditKey)
			}
			// tenantkit.yaml's bind: every address is read and checked before the store opens or tenant code runs.
			listenAddr, err := app.BindAddr(getenv, "ADMIN_ADDR", apiPort)
			if err != nil {
				return app.Runtime{}, err
			}
			bound := map[string]app.Listener{}
			for _, name := range slices.Sorted(maps.Keys(listenerBinds)) {
				host, off, err := app.BindHost(getenv, listenerBinds[name])
				if err != nil {
					return app.Runtime{}, err
				}
				bound[name] = app.Listener{Host: host, Off: off}
			}
			var signIn []sessionsvc.Option
			// Refused sign-ins are audited with the username's keyed hash, never the username.
			signIn = append(signIn, sessionsvc.WithAuditKey([]byte(s.AuditKey)))
			// tenantkit.yaml's directory: serve builds the directory's client in every AUTH_MODE (spec 2026-12-09 §6.8), so
			// its settings are refused here, at start-up, never at a sign-in or a check.
			var ls ldap.Settings
			if err := config.Load(getenv, &ls); err != nil {
				return app.Runtime{}, err
			}
			dir, err := ldap.NewDirectory(ls, "commsgun", roles)
			if err != nil {
				return app.Runtime{}, err
			}
			// The import's directory pre-flight, before the marker.
			imp.Directory = dir
			// A role change found at sign-in is applied as a refresh applies it: the sessions end and a loss records its
			// delayed cleanup (spec 2026-12-09 decision 20, §6.8).
			signIn = append(signIn, sessionsvc.WithSignInChanges(directory.SignIn))
			if cfg.AuthMode != sessionsvc.AuthModeLocal {
				if cfg.OIDCIssuer == "" {
					return app.Runtime{}, errors.New("config: OIDC_ISSUER is required unless AUTH_MODE is local")
				}
				signIn = append(signIn, sessionsvc.WithOIDC(sessionsvc.OIDC{Issuer: cfg.OIDCIssuer, GroupPrefix: groupPrefix, Accounts: accounts}))
			}
			// Held until serve returns; the kernel releases it if the process dies first.
			l, err := importer.TakeLock(cfg.DataDir)
			if err != nil {
				return app.Runtime{}, err
			}
			lock = l
			if err := open(ctx); err != nil {
				return app.Runtime{}, err
			}
			// After migrations, before any task or listener; a refused import stays up serving only /healthz.
			if _, err := importer.Run(ctx, db, imp, legacy.New(), log); err != nil {
				if r := (*importer.Refusal)(nil); errors.As(err, &r) {
					return refused(r, listenAddr), nil
				}
				return app.Runtime{}, err
			}
			svc := service.New(db, log)
			// Role refresh: on each session use of a directory user, and in the kit task tenantkit-directory.
			refresher := &directory.Refresher{DB: db, Directory: dir, Now: time.Now, Log: log, CacheTTL: directoryCacheTTL,
				Bound: directoryBound}
			// Every setting of the kit's is checked before tenant code runs: tasks.List and listeners.List may refuse
			// settings of their own, which must not hide the kit's refusal.
			h, err := newAPIMux(db, roles, svc, s.InternalAPIToken, cfg.AuthMode, log, refresher.OnSessionUse, signIn...)
			if err != nil {
				return app.Runtime{}, err
			}
			// The tenant's tasks and listeners get the service keys and the kit's authorizer; the Connect chain's
			// authenticators stay the internal token's and the sessions'.
			deps := app.Deps{DB: db, Log: log, Getenv: getenv, ServiceKeys: serviceKeys, Authorizer: acl.NewAuthorizer(db, roles)}
			jobs, checks, err := tasks.List(svc, deps)
			if err != nil {
				return app.Runtime{}, err
			}
			// The kit's task: a role lost in the directory is cleaned up a day later, after a fresh check (spec 2026-12-09
			// decision 26).
			fresh := func(ctx context.Context, userID string) ([]string, error) {
				return directory.Fresh(ctx, db, dir, userID)
			}
			cleanup := &directory.Runner{DB: db, Resolve: fresh, Hook: hooks.RoleLoss, Now: time.Now, Log: log}
			jobs = append(jobs, app.Task{Name: "tenantkit-cleanup", Run: func(ctx context.Context) error { return cleanup.Run(ctx, cleanupInterval) }},
				app.Task{Name: "tenantkit-directory", Run: func(ctx context.Context) error { return refresher.Run(ctx, directoryInterval) }})
			handleHealthz(h, db, checks)
			servers := []*http.Server{{Addr: listenAddr, Handler: h, ReadHeaderTimeout: readHeaderTimeout}}
			deps.Checks = append([]health.Check{db.Check()}, checks...)
			tenant, err := listeners.List(svc, deps)
			if err != nil {
				return app.Runtime{}, err
			}
			if err := checkListeners(tenant); err != nil {
				return app.Runtime{}, err
			}
			for i, l := range tenant {
				if b, ok := bound[l.Name]; ok {
					tenant[i].Host, tenant[i].Off = b.Host, b.Off
				}
			}
			return app.Runtime{Servers: servers, Listeners: tenant, Tasks: jobs}, nil
		},
		Admin: func(ctx context.Context, args []string) error {
			if err := importer.RefuseWhilePending(ctx, cfg.DataDir, "commsgun.db"); err != nil {
				return err
			}
			if err := open(ctx); err != nil {
				return err
			}
			env := admincli.Env{DB: db, Roles: roles, Stdin: stdin, Stdout: stdout, Stderr: stderr,
				Sources: identitySources, AuthMode: cfg.AuthMode, RoleLoss: hooks.RoleLoss, PreChange: hooks.PreChange, UsesDirectory: true, Tenant: "commsgun",
				Issuer: cfg.OIDCIssuer}
			// The directory's verbs need its settings, which a network-less admin service lacks: there they are refused,
			// pointing to the running API container (spec 2026-12-09 §6.8).
			var dirSettings ldap.Settings
			if config.Load(getenv, &dirSettings) == nil {
				dir, err := ldap.NewDirectory(dirSettings, "commsgun", roles)
				if err != nil {
					return err
				}
				log := slog.New(slog.NewJSONHandler(stderr, nil))
				env.Directory = &directory.Refresher{DB: db, Directory: dir, Now: time.Now, Log: log, CacheTTL: directoryCacheTTL,
					Bound: directoryBound}
				fresh := func(ctx context.Context, userID string) ([]string, error) {
					return directory.Fresh(ctx, db, dir, userID)
				}
				env.Cleanup = &directory.Runner{DB: db, Resolve: fresh, Hook: hooks.RoleLoss, Now: time.Now, Log: log}
			}
			return admincli.Run(ctx, env, args)
		},
		Migrate: func(ctx context.Context) error {
			if err := importer.RefuseWhilePending(ctx, cfg.DataDir, "commsgun.db"); err != nil {
				return err
			}
			return open(ctx)
		},
		// --import-status reads DATA_DIR only and writes nothing; --import-check and --import hold the import lock,
		// and --import stops before any task or listener.
		MigrateArgs: func(ctx context.Context, args []string) error {
			// --import-check --directory adds the directory pre-flight: app.Run admits --directory in that pair only.
			withDirectory := slices.Equal(args, []string{"--import-check", app.MigrateDirectoryFlag})
			if withDirectory {
				args = args[:1]
			}
			if len(args) != 1 {
				return fmt.Errorf("migrate %v: give one of %v, alone", args, app.MigrateFlags)
			}
			if args[0] == "--import-status" {
				present, err := importer.Status(ctx, cfg.DataDir, "commsgun.db")
				if err != nil {
					return err
				}
				if present {
					_, err = fmt.Fprintln(stdout, "marker present")
				} else {
					_, err = fmt.Fprintln(stdout, "no marker")
				}
				return err
			}
			if cfg.ImportFrom == "" {
				return fmt.Errorf("config: migrate %s needs IMPORT_FROM", args[0])
			}
			if args[0] == "--import" || withDirectory {
				dir, err := importDirectory(withDirectory)
				if err != nil {
					return err
				}
				if dir == nil {
					if _, err := fmt.Fprintln(stdout, "directory pre-flight: skipped, no directory settings (LDAP_URL)"); err != nil {
						return err
					}
				}
				imp.Directory = dir
			}
			l, err := importer.TakeLock(cfg.DataDir)
			if err != nil {
				return err
			}
			lock = l
			if args[0] == "--import-check" {
				return importer.CheckOnly(ctx, imp, legacy.New(), stdout)
			}
			if err := open(ctx); err != nil {
				return err
			}
			out, err := importer.Run(ctx, db, imp, legacy.New(), slog.New(slog.NewJSONHandler(stdout, nil)))
			return errors.Join(err, out.Print(stdout))
		},
	})
}

// refused is serve's runtime after a refused import: the kit's listeners, on their bound addresses, answer only
// /healthz, 503 with the code, and no task or tenant listener starts.
func refused(r *importer.Refusal, listenAddr string) app.Runtime {
	return app.Runtime{Servers: []*http.Server{
		{Addr: listenAddr, Handler: r.Handler(), ReadHeaderTimeout: readHeaderTimeout},
	}}
}

// checkListeners refuses listeners that differ from tenantListeners, naming each missing, extra, repeated or
// re-ported one.
func checkListeners(got []app.Listener) error {
	var errs []error
	seen := map[string]bool{}
	for _, l := range got {
		want, listed := tenantListeners[l.Name]
		switch {
		case seen[l.Name]:
			errs = append(errs, fmt.Errorf("listener %s: listeners.List returns it twice", l.Name))
		case !listed:
			errs = append(errs, fmt.Errorf("listener %s: listeners.List returns it on port %d, tenantkit.yaml does not list it", l.Name, l.Port))
		case l.Port != want:
			errs = append(errs, fmt.Errorf("listener %s: listeners.List returns port %d, tenantkit.yaml lists port %d", l.Name, l.Port, want))
		}
		seen[l.Name] = true
	}
	for _, name := range slices.Sorted(maps.Keys(tenantListeners)) {
		if !seen[name] {
			errs = append(errs, fmt.Errorf("listener %s: tenantkit.yaml lists it on port %d, listeners.List does not return it", name, tenantListeners[name]))
		}
	}
	if len(errs) > 0 {
		return fmt.Errorf("listeners differ from tenantkit.yaml: %w", errors.Join(errs...))
	}
	return nil
}

// newHandler serves the tenant's RPCs and the kit's session, admin and access-token services behind one
// interceptor chain, and /healthz. roleCheck, when set, re-checks a directory user's roles on each
// session use. signIn configures the session service (sessionsvc.WithOIDC, sessionsvc.WithLDAP).
func newHandler(db *store.DB, roles acl.RoleSet, svc *service.Service, checks []health.Check, internalToken, authMode string, log *slog.Logger, roleCheck session.RoleCheck, signIn ...sessionsvc.Option) (http.Handler, error) {
	mux, err := newAPIMux(db, roles, svc, internalToken, authMode, log, roleCheck, signIn...)
	if err != nil {
		return nil, err
	}
	handleHealthz(mux, db, checks)
	return mux, nil
}

// handleHealthz serves the API listener's /healthz: the store check, then tasks.List's checks.
func handleHealthz(mux *http.ServeMux, db *store.DB, checks []health.Check) {
	mux.Handle("GET /healthz", health.Handler(append([]health.Check{db.Check()}, checks...)...))
}

// newAPIMux is newHandler without /healthz: serve builds it, checking the kit's settings, before tasks.List returns
// the checks /healthz runs.
func newAPIMux(db *store.DB, roles acl.RoleSet, svc *service.Service, internalToken, authMode string, log *slog.Logger, roleCheck session.RoleCheck, signIn ...sessionsvc.Option) (*http.ServeMux, error) {
	internal, err := rpc.InternalTokenAuthenticator(internalToken)
	if err != nil {
		return nil, fmt.Errorf("config: INTERNAL_API_TOKEN: %w", err)
	}
	sessions, err := session.NewManager(db, internal, sessionTTL, session.WithRoleCheck(roleCheck))
	if err != nil {
		return nil, err
	}
	sessionService, err := sessionsvc.New(db, local.NewSource(db), sessions, roles, authMode, log, signIn...)
	if err != nil {
		return nil, err
	}
	admin, err := adminsvc.New(db, roles, authMode, log, adminsvc.WithRoleLossHook(hooks.RoleLoss),
		adminsvc.WithPreChangeHook(hooks.PreChange))
	if err != nil {
		return nil, err
	}
	methods := maps.Clone(apiv1.Methods)
	for procedure, rule := range identityv1.Methods {
		if _, taken := methods[procedure]; taken {
			return nil, fmt.Errorf("the contracts and the kit both define %s", procedure)
		}
		methods[procedure] = rule
	}
	chain := rpc.NewHandler(methods, []rpc.Authenticator{internal, sessions}, acl.NewAuthorizer(db, roles), rpc.WithLogger(log),
		rpc.WithReplay(db))
	mux := http.NewServeMux()
	mux.Handle(apiv1connect.NewCommsgunServiceHandler(svc, chain))
	mux.Handle(identityv1connect.NewSessionServiceHandler(sessionService, chain))
	mux.Handle(identityv1connect.NewAdminServiceHandler(admin, chain))
	mux.Handle(identityv1connect.NewAccessTokenServiceHandler(admin, chain))
	return mux, nil
}
