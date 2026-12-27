// Package config parses and validates COMMSGUN_CONFIG and the process environment.
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/mail"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/davcs86/homelab-tenant-kit/go/acl"

	"github.com/davcs86/commsgun/api/internal/constants"
	"github.com/davcs86/commsgun/api/internal/model"
	"github.com/davcs86/commsgun/api/internal/provider"
)

var appIDPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,31}$`)

// The permissions a keyed service needs on each listener (api/acl/roles.yaml's service_classes).
const (
	PermEnqueue = "message:enqueue"
	PermSubmit  = "message:submit"
)

// KeyAuth proves that app's key is its SERVICE_KEYS key and that its class holds permission: the kit's ServiceKeys,
// then its authorizer. It costs the same for an unknown app.
type KeyAuth func(app, key, permission string) bool

type Sender struct {
	Raw     string
	Address string // lower-cased
}

type ChannelCfg struct {
	PerMinute, PerDay int
	Senders           []Sender
	DefaultSender     *Sender
}

type App struct {
	ID             string
	Channels       map[model.Channel]ChannelCfg
	SMTPSubmission bool
	SendWindow     time.Duration
}

// ProviderCfg is a channel's first provider, imported once into the database under its type's name.
type ProviderCfg struct {
	Type              string
	PerMinute, PerDay int
}

// Config is COMMSGUN_CONFIG and the variables the kit does not read; the kit binds the listeners (tenantkit.yaml's
// bind), so SMTPAddr says only whether SMTP is on.
type Config struct {
	Apps                                      map[string]App
	Providers                                 map[model.Channel]*ProviderCfg
	ResendAPIKey, CredentialsKey              string
	AllowFake                                 bool
	SMTPAddr, SMTPTLSCertFile, SMTPTLSKeyFile string
	keyAuth                                   KeyAuth
}

type rawConfig struct {
	Apps      []rawApp                `json:"apps"`
	Providers map[string]*rawProvider `json:"providers"`
}

type rawApp struct {
	ID                string                `json:"id"`
	Key               json.RawMessage       `json:"key"`
	Channels          map[string]rawChannel `json:"channels"`
	SMTPSubmission    bool                  `json:"smtp_submission"`
	SendWindowSeconds *int                  `json:"send_window_seconds"`
}

type rawChannel struct {
	PerMinute     int      `json:"per_minute"`
	PerDay        int      `json:"per_day"`
	Senders       []string `json:"senders"`
	DefaultSender string   `json:"default_sender"`
}

type rawProvider struct {
	Name      string `json:"name"`
	PerMinute int    `json:"per_minute"`
	PerDay    int    `json:"per_day"`
}

// Load validates everything and never puts a key or token value in an error.
func Load(getenv func(string) string) (*Config, error) {
	var raw rawConfig
	dec := json.NewDecoder(strings.NewReader(getenv("COMMSGUN_CONFIG")))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&raw); err != nil {
		return nil, fmt.Errorf("COMMSGUN_CONFIG: invalid JSON: %w", err)
	}
	if dec.More() {
		return nil, fmt.Errorf("COMMSGUN_CONFIG: trailing data after JSON document")
	}

	c := &Config{
		Apps:         map[string]App{},
		Providers:    map[model.Channel]*ProviderCfg{},
		ResendAPIKey: getenv("RESEND_API_KEY"),
		AllowFake:    getenv("COMMSGUN_ALLOW_FAKE") == "1",

		CredentialsKey: getenv("CREDENTIALS_KEY"),
	}
	if len(c.CredentialsKey) < constants.MinSecretLen {
		return nil, fmt.Errorf("CREDENTIALS_KEY: must be at least %d characters", constants.MinSecretLen)
	}
	if err := c.loadSMTP(getenv); err != nil {
		return nil, err
	}
	if len(raw.Apps) == 0 {
		return nil, fmt.Errorf("COMMSGUN_CONFIG apps: at least one app is required")
	}
	for i, ra := range raw.Apps {
		app, err := buildApp(i, ra)
		if err != nil {
			return nil, err
		}
		if _, dup := c.Apps[app.ID]; dup {
			return nil, fmt.Errorf("COMMSGUN_CONFIG apps[%d].id: duplicate app id %q", i, app.ID)
		}
		c.Apps[app.ID] = app
	}
	if err := c.buildProviders(raw.Providers); err != nil {
		return nil, err
	}
	return c, nil
}

// loadSMTP reads whether SMTP is on (SMTP_ADDR set, its value the kit's to check) and its TLS files, which it needs
// then and refuses otherwise.
func (c *Config) loadSMTP(getenv func(string) string) error {
	c.SMTPAddr, c.SMTPTLSCertFile, c.SMTPTLSKeyFile = getenv("SMTP_ADDR"), getenv("SMTP_TLS_CERT_FILE"), getenv("SMTP_TLS_KEY_FILE")
	for _, f := range [][2]string{{"SMTP_TLS_CERT_FILE", c.SMTPTLSCertFile}, {"SMTP_TLS_KEY_FILE", c.SMTPTLSKeyFile}} {
		switch {
		case c.SMTPAddr != "" && f[1] == "":
			return fmt.Errorf("%s: required when SMTP_ADDR is set", f[0])
		case c.SMTPAddr == "" && f[1] != "":
			return fmt.Errorf("%s: refused when SMTP_ADDR is unset", f[0])
		}
	}
	return nil
}

func buildApp(i int, ra rawApp) (App, error) {
	p := fmt.Sprintf("COMMSGUN_CONFIG apps[%d]", i)
	if !appIDPattern.MatchString(ra.ID) {
		return App{}, fmt.Errorf("%s.id: must match %s", p, appIDPattern)
	}
	if !acl.IsName(ra.ID) {
		return App{}, fmt.Errorf("%s.id: %q must also match %s, the service names SERVICE_KEYS takes", p, ra.ID, acl.NamePattern())
	}
	if ra.Key != nil {
		return App{}, fmt.Errorf("%s (%s).key: refused; the app's key is its SERVICE_KEYS entry", p, ra.ID)
	}
	app := App{ID: ra.ID, Channels: map[model.Channel]ChannelCfg{},
		SMTPSubmission: ra.SMTPSubmission, SendWindow: constants.MaxSendWindow}
	if ra.SendWindowSeconds != nil {
		maxSec := int(constants.MaxSendWindow / time.Second)
		if sec := *ra.SendWindowSeconds; sec <= 0 || sec > maxSec {
			return App{}, fmt.Errorf("%s.send_window_seconds: must be 1 to %d", p, maxSec)
		}
		app.SendWindow = time.Duration(*ra.SendWindowSeconds) * time.Second
	}
	for name, rc := range ra.Channels {
		ch := model.Channel(name)
		cp := fmt.Sprintf("%s.channels.%s", p, name)
		if !ch.Valid() {
			return App{}, fmt.Errorf("%s: unknown channel", cp)
		}
		cfg, err := buildChannel(cp, ch, rc)
		if err != nil {
			return App{}, err
		}
		app.Channels[ch] = cfg
	}
	return app, nil
}

func buildChannel(p string, ch model.Channel, rc rawChannel) (ChannelCfg, error) {
	if rc.PerMinute <= 0 {
		return ChannelCfg{}, fmt.Errorf("%s.per_minute: must be positive", p)
	}
	if rc.PerDay <= 0 {
		return ChannelCfg{}, fmt.Errorf("%s.per_day: must be positive", p)
	}
	cfg := ChannelCfg{PerMinute: rc.PerMinute, PerDay: rc.PerDay}
	if ch != model.ChannelEmail {
		if len(rc.Senders) > 0 || rc.DefaultSender != "" {
			return ChannelCfg{}, fmt.Errorf("%s.senders: only valid for email", p)
		}
		return cfg, nil
	}
	if len(rc.Senders) == 0 {
		return ChannelCfg{}, fmt.Errorf("%s.senders: at least one sender is required", p)
	}
	for j, raw := range rc.Senders {
		s, err := parseSender(raw)
		if err != nil {
			return ChannelCfg{}, fmt.Errorf("%s.senders[%d]: %w", p, j, err)
		}
		cfg.Senders = append(cfg.Senders, s)
	}
	if rc.DefaultSender != "" {
		d, err := parseSender(rc.DefaultSender)
		if err != nil {
			return ChannelCfg{}, fmt.Errorf("%s.default_sender: %w", p, err)
		}
		found := false
		for _, s := range cfg.Senders {
			found = found || s.Address == d.Address
		}
		if !found {
			return ChannelCfg{}, fmt.Errorf("%s.default_sender: not in senders", p)
		}
		cfg.DefaultSender = &d
	}
	return cfg, nil
}

func parseSender(raw string) (Sender, error) {
	if strings.ContainsAny(raw, "\r\n") {
		return Sender{}, fmt.Errorf("invalid address")
	}
	a, err := mail.ParseAddress(raw)
	if err != nil {
		return Sender{}, fmt.Errorf("invalid address")
	}
	return Sender{Raw: raw, Address: strings.ToLower(a.Address)}, nil
}

func (c *Config) buildProviders(raw map[string]*rawProvider) error {
	for name, rp := range raw {
		ch := model.Channel(name)
		p := "COMMSGUN_CONFIG providers." + name
		if !ch.Valid() {
			return fmt.Errorf("%s: unknown channel", p)
		}
		if rp == nil {
			continue
		}
		switch t, ok := provider.LookupType(rp.Name, ch); {
		case !ok || t.Domain:
			return fmt.Errorf("%s.name: unknown provider for this channel", p)
		case t.Credential && c.ResendAPIKey == "":
			return fmt.Errorf("RESEND_API_KEY: required when %s.name is %q", p, t.Name)
		case t.TestOnly && !c.AllowFake:
			return fmt.Errorf("COMMSGUN_ALLOW_FAKE: must be 1 when %s.name is %q", p, t.Name)
		}
		if rp.PerMinute <= 0 {
			return fmt.Errorf("%s.per_minute: must be positive", p)
		}
		if rp.PerDay <= 0 {
			return fmt.Errorf("%s.per_day: must be positive", p)
		}
		c.Providers[ch] = &ProviderCfg{Type: rp.Name, PerMinute: rp.PerMinute, PerDay: rp.PerDay}
	}
	return nil
}

// UseKeys sets how Authenticate and AuthenticateSMTP prove a key; until it is set, they accept none.
func (c *Config) UseKeys(auth KeyAuth) { c.keyAuth = auth }

// CheckServiceClasses holds the apps to SERVICE_KEYS (name to class): each app has an entry and each entry an app, an
// smtp_submission app has class smtp and any other class app. Each refusal names the app, never a key.
func (c *Config) CheckServiceClasses(classes map[string]string) error {
	var errs []error
	for _, id := range slices.Sorted(maps.Keys(c.Apps)) {
		want := "app"
		if c.Apps[id].SMTPSubmission {
			want = "smtp"
		}
		switch class, ok := classes[id]; {
		case !ok:
			errs = append(errs, fmt.Errorf("COMMSGUN_CONFIG app %q: SERVICE_KEYS has no entry for it", id))
		case class != want:
			errs = append(errs, fmt.Errorf("COMMSGUN_CONFIG app %q: SERVICE_KEYS gives class %q, want %q (smtp_submission %t)", id, class, want, c.Apps[id].SMTPSubmission))
		}
	}
	for _, name := range slices.Sorted(maps.Keys(classes)) {
		if _, ok := c.Apps[name]; !ok {
			errs = append(errs, fmt.Errorf("SERVICE_KEYS service %q: COMMSGUN_CONFIG lists no such app", name))
		}
	}
	return errors.Join(errs...)
}

// Authenticate is the enqueue listener's: app's key with permission message:enqueue. KeyAuth costs the same for an
// unknown app, so neither the key's length nor the app's existence shows in the timing.
func (c *Config) Authenticate(appID, key string) (*App, bool) {
	return c.authenticate(appID, key, PermEnqueue)
}

// AuthenticateSMTP is the SMTP listener's: app's key with permission message:submit, an smtp_submission app only.
func (c *Config) AuthenticateSMTP(appID, key string) (*App, bool) {
	app, ok := c.authenticate(appID, key, PermSubmit)
	if !ok || !app.SMTPSubmission {
		return nil, false
	}
	return app, true
}

func (c *Config) authenticate(appID, key, permission string) (*App, bool) {
	if c.keyAuth == nil || !c.keyAuth(appID, key, permission) {
		return nil, false
	}
	app, known := c.Apps[appID]
	if !known {
		return nil, false
	}
	return &app, true
}
