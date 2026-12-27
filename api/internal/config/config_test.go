package config

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/davcs86/homelab-tenant-kit/go/acl"
	"github.com/davcs86/homelab-tenant-kit/go/rpc"

	aclfiles "github.com/davcs86/commsgun/api/acl"
	"github.com/davcs86/commsgun/api/internal/constants"
	"github.com/davcs86/commsgun/api/internal/model"
)

const (
	key1 = "k1-0123456789abcdef0123456789abcdef"
	key2 = "k2-0123456789abcdef0123456789abcdef"

	credentialsKey = "ck-0123456789abcdef0123456789abcdef"
)

// useKitKeys gives c serve's KeyAuth over SERVICE_KEYS (name to {key, class}) and commsgun's roles.yaml.
func useKitKeys(t *testing.T, c *Config, keys map[string][2]string) {
	t.Helper()
	roles, err := acl.LoadRoles(aclfiles.FS, "roles.yaml")
	if err != nil {
		t.Fatal(err)
	}
	raw := map[string]map[string]string{}
	for name, kc := range keys {
		raw[name] = map[string]string{"key": kc[0], "class": kc[1]}
	}
	b, _ := json.Marshal(raw)
	sk, err := rpc.ParseServiceKeys(string(b), roles)
	if err != nil {
		t.Fatal(err)
	}
	c.UseKeys(KitKeys(sk, acl.NewAuthorizer(nil, roles)))
}

type doc = map[string]any

func validDoc() doc {
	return doc{
		"apps": []any{doc{
			"id": "a",
			"channels": doc{
				"email": doc{"per_minute": 10, "per_day": 80,
					"senders":        []any{"Alerts <Alerts@Example.com>"},
					"default_sender": "Alerts <Alerts@Example.com>"},
				"sms": doc{"per_minute": 5, "per_day": 50},
			}}},
		"providers": doc{
			"email": doc{"name": "resend", "per_minute": 60, "per_day": 100},
			"sms":   nil,
		},
	}
}

func app0(d doc) doc  { return d["apps"].([]any)[0].(doc) }
func email(d doc) doc { return app0(d)["channels"].(doc)["email"].(doc) }
func prov(d doc, ch string) doc {
	return d["providers"].(doc)[ch].(doc)
}

type env map[string]string

func baseEnv() env {
	return env{"RESEND_API_KEY": "re_secret_value_123", "CREDENTIALS_KEY": credentialsKey}
}

func load(t *testing.T, d any, e env) (*Config, error) {
	t.Helper()
	b, err := json.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	e2 := env{}
	for k, v := range e {
		e2[k] = v
	}
	e2["COMMSGUN_CONFIG"] = string(b)
	return Load(func(k string) string { return e2[k] })
}

func TestLoadRejects(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(d doc, e env)
		raw    string // when set, used instead of the document
		field  string // text the error must contain
	}{
		{"duplicate app id", func(d doc, e env) {
			second := doc{"id": "a", "channels": doc{"sms": doc{"per_minute": 1, "per_day": 1}}}
			d["apps"] = append(d["apps"].([]any), second)
		}, "", "apps[1].id"},
		{"app id bad pattern", func(d doc, e env) { app0(d)["id"] = "Bad_ID" }, "", "apps[0].id"},
		{"app id empty", func(d doc, e env) { app0(d)["id"] = "" }, "", "apps[0].id"},
		{"app id too long", func(d doc, e env) { app0(d)["id"] = strings.Repeat("a", 33) }, "", "apps[0].id"},
		{"app id not a service name", func(d doc, e env) { app0(d)["id"] = "1ops" }, "", "apps[0].id"},
		{"a key left in the config", func(d doc, e env) { app0(d)["key"] = key1 }, "", "apps[0] (a).key"},
		{"an empty key left in the config", func(d doc, e env) { app0(d)["key"] = "" }, "", "apps[0] (a).key"},
		{"default sender not in senders", func(d doc, e env) {
			email(d)["default_sender"] = "Other <other@example.com>"
		}, "", "default_sender"},
		{"email enabled with no senders", func(d doc, e env) {
			email(d)["senders"] = []any{}
			delete(email(d), "default_sender")
		}, "", "senders"},
		{"sender not an address", func(d doc, e env) {
			email(d)["senders"] = []any{"not an address"}
			delete(email(d), "default_sender")
		}, "", "senders[0]"},
		{"zero per_day", func(d doc, e env) { email(d)["per_day"] = 0 }, "", "per_day"},
		{"negative per_minute", func(d doc, e env) { email(d)["per_minute"] = -1 }, "", "per_minute"},
		{"unknown app channel", func(d doc, e env) {
			app0(d)["channels"].(doc)["fax"] = doc{"per_minute": 1, "per_day": 1}
		}, "", "channels.fax"},
		{"unknown provider name", func(d doc, e env) { prov(d, "email")["name"] = "smtp" }, "", "providers.email.name"},
		{"resend for sms", func(d doc, e env) {
			d["providers"].(doc)["sms"] = doc{"name": "resend", "per_minute": 1, "per_day": 1}
		}, "", "providers.sms.name"},
		{"provider limit zero", func(d doc, e env) { prov(d, "email")["per_minute"] = 0 }, "", "providers.email.per_minute"},
		{"unknown provider channel", func(d doc, e env) {
			d["providers"].(doc)["fax"] = doc{"name": "fake", "per_minute": 1, "per_day": 1}
		}, "", "providers.fax"},
		{"resend without RESEND_API_KEY", func(d doc, e env) { delete(e, "RESEND_API_KEY") }, "", "RESEND_API_KEY"},
		{"fake without allow flag", func(d doc, e env) { prov(d, "email")["name"] = "fake" }, "", "COMMSGUN_ALLOW_FAKE"},
		{"fake with flag not 1", func(d doc, e env) {
			prov(d, "email")["name"] = "fake"
			e["COMMSGUN_ALLOW_FAKE"] = "true"
		}, "", "COMMSGUN_ALLOW_FAKE"},
		{"no apps", func(d doc, e env) { d["apps"] = []any{} }, "", "apps"},
		{"mailgun, which only the dashboard adds", func(d doc, e env) { prov(d, "email")["name"] = "mailgun" }, "", "providers.email.name"},
		{"no CREDENTIALS_KEY", func(d doc, e env) { delete(e, "CREDENTIALS_KEY") }, "", "CREDENTIALS_KEY"},
		{"short CREDENTIALS_KEY", func(d doc, e env) { e["CREDENTIALS_KEY"] = key1[:31] }, "", "CREDENTIALS_KEY"},
		{"invalid JSON", nil, `{"apps": [`, "COMMSGUN_CONFIG"},
		{"empty config", nil, ``, "COMMSGUN_CONFIG"},
		{"unknown field", func(d doc, e env) { app0(d)["secret_extra"] = 1 }, "", "COMMSGUN_CONFIG"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := baseEnv()
			var err error
			if tc.mutate == nil {
				e["COMMSGUN_CONFIG"] = tc.raw
				_, err = Load(func(k string) string { return e[k] })
			} else {
				d := validDoc()
				tc.mutate(d, e)
				_, err = load(t, d, e)
			}
			if err == nil {
				t.Fatal("Load succeeded, want error")
			}
			msg := err.Error()
			if !strings.Contains(msg, tc.field) {
				t.Errorf("error %q does not name %q", msg, tc.field)
			}
			for _, secret := range []string{key1, key2, "re_secret_value_123", credentialsKey, key1[:31]} {
				if strings.Contains(msg, secret) {
					t.Errorf("error leaks a secret value: %q", msg)
				}
			}
		})
	}
}

func TestLoadValid(t *testing.T) {
	c, err := load(t, validDoc(), baseEnv())
	if err != nil {
		t.Fatal(err)
	}
	if c.Providers[model.ChannelSMS] != nil {
		t.Errorf("sms provider = %+v, want nil", c.Providers[model.ChannelSMS])
	}
	if p := c.Providers[model.ChannelEmail]; p == nil || p.Type != "resend" || p.PerMinute != 60 || p.PerDay != 100 {
		t.Errorf("email provider = %+v", p)
	}
	if c.ResendAPIKey != "re_secret_value_123" || c.AllowFake {
		t.Errorf("env fields wrong: %+v", c)
	}
	a := c.Apps["a"]
	em := a.Channels[model.ChannelEmail]
	if em.PerMinute != 10 || em.PerDay != 80 || len(em.Senders) != 1 {
		t.Fatalf("email channel = %+v", em)
	}
	s := em.Senders[0]
	if s.Raw != "Alerts <Alerts@Example.com>" || s.Address != "alerts@example.com" {
		t.Errorf("sender = %+v", s)
	}
	if em.DefaultSender == nil || em.DefaultSender.Address != "alerts@example.com" {
		t.Errorf("default sender = %+v", em.DefaultSender)
	}
	if sms := a.Channels[model.ChannelSMS]; sms.PerMinute != 5 || sms.PerDay != 50 {
		t.Errorf("sms channel = %+v", sms)
	}
}

func TestLoadFake(t *testing.T) {
	d := validDoc()
	prov(d, "email")["name"] = "fake"
	d["providers"].(doc)["sms"] = doc{"name": "fake", "per_minute": 1, "per_day": 1}
	e := env{"COMMSGUN_ALLOW_FAKE": "1", "CREDENTIALS_KEY": credentialsKey}
	c, err := load(t, d, e)
	if err != nil {
		t.Fatal(err)
	}
	if !c.AllowFake || c.Providers[model.ChannelSMS].Type != "fake" {
		t.Errorf("config = %+v", c)
	}
}

// TestAuthenticate: the enqueue listener accepts an app's SERVICE_KEYS key with class app, and nothing else.
func TestAuthenticate(t *testing.T) {
	d := validDoc()
	d["apps"] = append(d["apps"].([]any), doc{"id": "b",
		"channels": doc{"sms": doc{"per_minute": 1, "per_day": 1}}},
		doc{"id": "s", "smtp_submission": true, "channels": doc{"sms": doc{"per_minute": 1, "per_day": 1}}})
	c, err := load(t, d, baseEnv())
	if err != nil {
		t.Fatal(err)
	}
	if a, ok := c.Authenticate("a", key1); ok || a != nil {
		t.Errorf("before UseKeys: authenticated (%v, %v)", a, ok)
	}
	key3 := "k3-0123456789abcdef0123456789abcdef"
	useKitKeys(t, c, map[string][2]string{"a": {key1, "app"}, "b": {key2, "app"}, "s": {key3, "smtp"}})
	if a, ok := c.Authenticate("a", key1); !ok || a == nil || a.ID != "a" {
		t.Errorf("right key: got %v %v", a, ok)
	}
	if a, ok := c.Authenticate("b", key2); !ok || a.ID != "b" {
		t.Errorf("app b: got %v %v", a, ok)
	}
	for name, tc := range map[string][2]string{
		"wrong key":         {"a", key2},
		"other apps key":    {"b", key1},
		"unknown app":       {"zzz", key1},
		"empty bearer":      {"a", ""},
		"empty app":         {"", key1},
		"prefix of key":     {"a", key1[:31]},
		"key with suffix":   {"a", key1 + "x"},
		"unknown and empty": {"zzz", ""},
		"class smtp":        {"s", key3},
	} {
		if a, ok := c.Authenticate(tc[0], tc[1]); ok || a != nil {
			t.Errorf("%s: authenticated (%v, %v)", name, a, ok)
		}
	}
}

// smtp_submission default false; send_window_seconds default 86400; 0, 86401 → Load error
func TestSMTPAppConfig(t *testing.T) {
	c, err := load(t, validDoc(), baseEnv())
	if err != nil {
		t.Fatal(err)
	}
	if a := c.Apps["a"]; a.SMTPSubmission || a.SendWindow != constants.MaxSendWindow {
		t.Errorf("defaults: smtp %v window %v", a.SMTPSubmission, a.SendWindow)
	}
	d := validDoc()
	app0(d)["smtp_submission"] = true
	app0(d)["send_window_seconds"] = 3600
	if c, err = load(t, d, baseEnv()); err != nil {
		t.Fatal(err)
	}
	if a := c.Apps["a"]; !a.SMTPSubmission || a.SendWindow != time.Hour {
		t.Errorf("set: smtp %v window %v", a.SMTPSubmission, a.SendWindow)
	}
	app0(d)["send_window_seconds"] = 86400
	if c, err = load(t, d, baseEnv()); err != nil || c.Apps["a"].SendWindow != constants.MaxSendWindow {
		t.Errorf("86400: %v", err)
	}
	for _, v := range []any{0, -1, 86401, 1 << 62} {
		app0(d)["send_window_seconds"] = v
		if _, err := load(t, d, baseEnv()); err == nil || !strings.Contains(err.Error(), "send_window_seconds") {
			t.Errorf("send_window_seconds=%v: err %v", v, err)
		}
	}
}

// TestAuthenticateSMTP: the SMTP listener accepts an smtp_submission app's key with class smtp, and nothing else.
func TestAuthenticateSMTP(t *testing.T) {
	d := validDoc()
	d["apps"] = append(d["apps"].([]any), doc{"id": "b", "smtp_submission": true,
		"channels": doc{"sms": doc{"per_minute": 1, "per_day": 1}}})
	c, err := load(t, d, baseEnv())
	if err != nil {
		t.Fatal(err)
	}
	useKitKeys(t, c, map[string][2]string{"a": {key1, "app"}, "b": {key2, "smtp"}})
	if a, ok := c.AuthenticateSMTP("b", key2); !ok || a == nil || a.ID != "b" {
		t.Errorf("smtp app: got %v %v", a, ok)
	}
	for name, tc := range map[string][2]string{
		"non-smtp app": {"a", key1},
		"wrong key":    {"b", key1},
		"unknown app":  {"zzz", key2},
	} {
		if a, ok := c.AuthenticateSMTP(tc[0], tc[1]); ok || a != nil {
			t.Errorf("%s: authenticated (%v, %v)", name, a, ok)
		}
	}
}

// TestCheckServiceClasses: start-up refuses when the apps and SERVICE_KEYS differ or a class disagrees with
// smtp_submission, naming each app.
func TestCheckServiceClasses(t *testing.T) {
	d := validDoc()
	d["apps"] = append(d["apps"].([]any), doc{"id": "b", "smtp_submission": true,
		"channels": doc{"sms": doc{"per_minute": 1, "per_day": 1}}})
	c, err := load(t, d, baseEnv())
	if err != nil {
		t.Fatal(err)
	}
	if err := c.CheckServiceClasses(map[string]string{"a": "app", "b": "smtp"}); err != nil {
		t.Errorf("matching: %v", err)
	}
	for name, tc := range map[string]struct {
		classes map[string]string
		want    []string
	}{
		"app without a key":  {map[string]string{"b": "smtp"}, []string{`app "a": SERVICE_KEYS has no entry`}},
		"key without an app": {map[string]string{"a": "app", "b": "smtp", "c": "app"}, []string{`service "c": COMMSGUN_CONFIG lists no such app`}},
		"smtp app as app":    {map[string]string{"a": "app", "b": "app"}, []string{`app "b": SERVICE_KEYS gives class "app", want "smtp"`}},
		"app as smtp":        {map[string]string{"a": "smtp", "b": "smtp"}, []string{`app "a": SERVICE_KEYS gives class "smtp", want "app"`}},
		"both apps missing":  {map[string]string{}, []string{`app "a"`, `app "b"`}},
	} {
		err := c.CheckServiceClasses(tc.classes)
		if err == nil {
			t.Errorf("%s: accepted", name)
			continue
		}
		for _, w := range tc.want {
			if !strings.Contains(err.Error(), w) {
				t.Errorf("%s: %q does not say %q", name, err, w)
			}
		}
	}
}

// SMTP is off unless SMTP_ADDR is set, and then needs both TLS files; a TLS file without SMTP_ADDR is refused. The
// addresses themselves are the kit's (tenantkit.yaml's bind).
func TestSMTPListenerConfig(t *testing.T) {
	c, err := load(t, validDoc(), baseEnv())
	if err != nil {
		t.Fatal(err)
	}
	if c.SMTPAddr != "" || c.SMTPTLSCertFile != "" || c.SMTPTLSKeyFile != "" {
		t.Errorf("defaults: %q %q %q", c.SMTPAddr, c.SMTPTLSCertFile, c.SMTPTLSKeyFile)
	}
	e := baseEnv()
	e["SMTP_ADDR"], e["SMTP_TLS_CERT_FILE"], e["SMTP_TLS_KEY_FILE"] = "10.0.1.2:9203", "/tls/cert.pem", "/tls/key.pem"
	if c, err = load(t, validDoc(), e); err != nil {
		t.Fatal(err)
	}
	if c.SMTPAddr != "10.0.1.2:9203" || c.SMTPTLSCertFile != "/tls/cert.pem" || c.SMTPTLSKeyFile != "/tls/key.pem" {
		t.Errorf("set: %+v", c)
	}
	for name, tc := range map[string]struct {
		env  env
		want string
	}{
		"smtp without cert": {env{"SMTP_ADDR": ":9203", "SMTP_TLS_KEY_FILE": "/k"}, "SMTP_TLS_CERT_FILE"},
		"smtp without key":  {env{"SMTP_ADDR": ":9203", "SMTP_TLS_CERT_FILE": "/c"}, "SMTP_TLS_KEY_FILE"},
		"cert without smtp": {env{"SMTP_TLS_CERT_FILE": "/c"}, "SMTP_TLS_CERT_FILE"},
		"key without smtp":  {env{"SMTP_TLS_KEY_FILE": "/k"}, "SMTP_TLS_KEY_FILE"},
	} {
		e := baseEnv()
		for k, v := range tc.env {
			e[k] = v
		}
		if _, err := load(t, validDoc(), e); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: err %v, want one naming %s", name, err, tc.want)
		}
	}
}

func TestProviderErrorTextPinned(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(d doc, e env)
		want   string
	}{
		{"unknown type", func(d doc, e env) { prov(d, "email")["name"] = "smtp" },
			`COMMSGUN_CONFIG providers.email.name: unknown provider for this channel`},
		{"resend for sms", func(d doc, e env) {
			d["providers"].(doc)["sms"] = doc{"name": "resend", "per_minute": 1, "per_day": 1}
		}, `COMMSGUN_CONFIG providers.sms.name: unknown provider for this channel`},
		{"resend without key", func(d doc, e env) { delete(e, "RESEND_API_KEY") },
			`RESEND_API_KEY: required when COMMSGUN_CONFIG providers.email.name is "resend"`},
		{"fake without flag", func(d doc, e env) { prov(d, "email")["name"] = "fake" },
			`COMMSGUN_ALLOW_FAKE: must be 1 when COMMSGUN_CONFIG providers.email.name is "fake"`},
		{"unknown channel", func(d doc, e env) {
			d["providers"].(doc)["push"] = doc{"name": "fake", "per_minute": 1, "per_day": 1}
		}, `COMMSGUN_CONFIG providers.push: unknown channel`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d, e := validDoc(), baseEnv()
			tc.mutate(d, e)
			_, err := load(t, d, e)
			if err == nil || err.Error() != tc.want {
				t.Fatalf("got %v, want %s", err, tc.want)
			}
		})
	}
}
