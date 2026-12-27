package pool

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/davcs86/commsgun/api/internal/model"
	"github.com/davcs86/commsgun/api/internal/provider"
	"github.com/davcs86/commsgun/api/internal/seal"
	"github.com/davcs86/commsgun/api/internal/store"
	"github.com/davcs86/commsgun/api/internal/store/storetest"
)

var t0 = time.Date(2026, 12, 27, 12, 0, 0, 0, time.UTC)

type env struct {
	st   *store.Store
	logs *bytes.Buffer
}

func newEnv(t *testing.T) env {
	t.Helper()
	return env{store.New(storetest.DB(t)), &bytes.Buffer{}}
}

func (e env) pool(t *testing.T, secret string, b Build) *Pool {
	t.Helper()
	k, err := seal.New(secret)
	if err != nil {
		t.Fatal(err)
	}
	return New(e.st, k, b, slog.New(slog.NewJSONHandler(e.logs, nil)))
}

func (e env) add(t *testing.T, p *Pool, ch model.Channel, id, typ, credential string) store.Provider {
	t.Helper()
	sp := store.Provider{Channel: ch, ID: id, Type: typ, Label: "L " + id, Region: provider.RegionUS, Domain: "mg.ex.org",
		Limits: model.Limits{PerMinute: 1, PerDay: 1}, Enabled: true}
	if credential != "" {
		sp.Credential = p.Seal(ch, id, credential)
	}
	if err := e.st.CreateProvider(context.Background(), t0, sp); err != nil {
		t.Fatal(err)
	}
	return sp
}

func (e env) enabled(t *testing.T, p *Pool, ch model.Channel) []Instance {
	t.Helper()
	in, err := p.Enabled(context.Background(), ch)
	if err != nil {
		t.Fatal(err)
	}
	return in
}

const secret = "0123456789abcdef0123456789abcdef"

func TestEnabledBuildsEachClientOnce(t *testing.T) {
	ctx, e := context.Background(), newEnv(t)
	var tokens []string
	p := e.pool(t, secret, func(_ model.Channel, _ string, s provider.Spec) provider.Provider {
		tokens = append(tokens, s.Credential)
		return provider.NewFake()
	})
	a := e.add(t, p, model.ChannelEmail, "a", "resend", "token-1")
	first := e.enabled(t, p, model.ChannelEmail)
	if len(first) != 1 || first[0].ID != "a" || first[0].Client == nil || first[0].Limits != a.Limits {
		t.Fatalf("%+v", first)
	}
	if again := e.enabled(t, p, model.ChannelEmail); again[0].Client != first[0].Client {
		t.Fatal("rebuilt without a change")
	}
	// The poller asks for the same client, also once the provider is disabled.
	a.Enabled, a.Credential = false, nil
	if err := e.st.UpdateProvider(ctx, t0, a); err != nil {
		t.Fatal(err)
	}
	if c, err := p.Checker(ctx, model.ChannelEmail, "a"); err != nil || c != first[0].Client.(provider.StatusChecker) {
		t.Fatalf("checker %v (%v)", c, err)
	}
	if in := e.enabled(t, p, model.ChannelEmail); len(in) != 0 {
		t.Fatalf("disabled provider listed: %+v", in)
	}
	a.Enabled, a.Credential = true, p.Seal(a.Channel, a.ID, "token-2")
	if err := e.st.UpdateProvider(ctx, t0, a); err != nil {
		t.Fatal(err)
	}
	if in := e.enabled(t, p, model.ChannelEmail); in[0].Client == first[0].Client || strings.Join(tokens, " ") != "token-1 token-2" {
		t.Fatalf("a new token kept the old client; built with %v", tokens)
	}
}

func TestSameIDOnTwoChannels(t *testing.T) {
	e := newEnv(t)
	p := e.pool(t, secret, Clients(true))
	for _, ch := range model.Channels() {
		e.add(t, p, ch, "fake", "fake", "")
	}
	mail, sms := e.enabled(t, p, model.ChannelEmail), e.enabled(t, p, model.ChannelSMS)
	if len(mail) != 1 || len(sms) != 1 || mail[0].Client == nil || mail[0].Client == sms[0].Client {
		t.Fatalf("%+v %+v", mail, sms)
	}
}

func TestRealClients(t *testing.T) {
	e := newEnv(t)
	p := e.pool(t, secret, Clients(false))
	e.add(t, p, model.ChannelEmail, "a", "resend", "k")
	e.add(t, p, model.ChannelEmail, "b", "mailgun", "k")
	in := e.enabled(t, p, model.ChannelEmail)
	if _, ok := in[0].Client.(*provider.Resend); !ok {
		t.Errorf("a is %T", in[0].Client)
	}
	if _, ok := in[1].Client.(*provider.Mailgun); !ok {
		t.Errorf("b is %T", in[1].Client)
	}
}

func TestUnusable(t *testing.T) {
	ctx, e := context.Background(), newEnv(t)
	p := e.pool(t, secret, Clients(false))
	e.add(t, p, model.ChannelEmail, "a", "resend", "token-secret")
	e.add(t, p, model.ChannelEmail, "b", "gone", "")
	other := e.pool(t, secret+"x", Clients(false))
	for range 3 {
		in := e.enabled(t, other, model.ChannelEmail)
		if len(in) != 2 || in[0].Client != nil || in[1].Client != nil {
			t.Fatalf("%+v", in)
		}
	}
	for _, id := range []string{"a", "b"} {
		if c, err := other.Checker(ctx, model.ChannelEmail, id); c != nil || !errors.Is(err, ErrUnusable) {
			t.Fatalf("%s: checker %v (%v)", id, c, err)
		}
	}
	if n := strings.Count(e.logs.String(), "provider unusable"); n != 2 {
		t.Fatalf("logged %d times, want once a provider:\n%s", n, e.logs)
	}
	if strings.Contains(e.logs.String(), "token-secret") {
		t.Fatal("the log carries the token")
	}
}

type sendOnly struct{ provider.Provider }

func TestCheckerNone(t *testing.T) {
	ctx, e := context.Background(), newEnv(t)
	p := e.pool(t, secret, func(model.Channel, string, provider.Spec) provider.Provider { return sendOnly{provider.NewFake()} })
	e.add(t, p, model.ChannelEmail, "a", "fake", "")
	e.add(t, p, model.ChannelEmail, "b", "fake", "")
	if err := e.st.DeleteProvider(ctx, t0, model.ChannelEmail, "b"); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"a", "b", "never"} {
		if c, err := p.Checker(ctx, model.ChannelEmail, id); c != nil || err != nil {
			t.Fatalf("%s: checker %v (%v)", id, c, err)
		}
	}
}

// TestFakeLeftInTheDatabase: a test provider's row sends nothing, silently or not, where test providers are off.
func TestFakeLeftInTheDatabase(t *testing.T) {
	for allowed, name := range map[bool]string{false: "production", true: "tests"} {
		t.Run(name, func(t *testing.T) {
			e := newEnv(t)
			p := e.pool(t, secret, Clients(allowed))
			row := e.add(t, p, model.ChannelEmail, "fake", "fake", "")
			if in := e.enabled(t, p, model.ChannelEmail); len(in) != 1 || (in[0].Client != nil) != allowed || p.Usable(row) != allowed {
				t.Fatalf("%+v", in)
			}
		})
	}
}

func TestForgetDropsTheClient(t *testing.T) {
	e := newEnv(t)
	p := e.pool(t, secret, Clients(false))
	e.add(t, p, model.ChannelEmail, "a", "resend", "k")
	e.enabled(t, p, model.ChannelEmail)
	if len(p.clients) != 1 {
		t.Fatalf("%d clients, want 1", len(p.clients))
	}
	p.Forget(model.ChannelEmail, "a")
	if len(p.clients) != 0 {
		t.Fatal("the deleted provider's client, and its token, stayed")
	}
}
