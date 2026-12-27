package service_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"connectrpc.com/connect"

	"github.com/davcs86/commsgun/api/internal/model"
	apiv1 "github.com/davcs86/commsgun/gen/commsgun/v1"
)

const token1, token2 = "mg-token-unique-0001", "mg-token-unique-0002"

func mailgunSettings(label string) *apiv1.ProviderSettings {
	return &apiv1.ProviderSettings{Label: label, Domain: "mg.example.com", Region: "eu", PerMinute: 30, PerDay: 10, PerMonth: 500}
}

func createMailgun(label string) *apiv1.CreateProviderRequest {
	return &apiv1.CreateProviderRequest{Channel: "email", Type: "mailgun", Settings: mailgunSettings(label), Credential: token1}
}

// sealed is the provider's stored credential.
func (e env) sealed(t *testing.T, id string) []byte {
	t.Helper()
	var b []byte
	if err := e.db.Reader().QueryRow(`SELECT credential FROM providers WHERE id=$1`, id).Scan(&b); err != nil {
		t.Fatal(err)
	}
	return b
}

func TestListProviders(t *testing.T) {
	e := newEnv(t)
	_, tk := e.signIn(t, "admin", "admin")
	res, err := e.client.ListProviders(context.Background(), as(tk, &apiv1.ListProvidersRequest{}))
	if err != nil {
		t.Fatal(err)
	}
	want := `{"providers":[{"channel":"email","id":"fake","type":"fake","label":"Fake","perMinute":"60","perDay":"100","enabled":true,"usable":true,` +
		`"createdAt":"2026-11-13T12:00:30Z","updatedAt":"2026-11-13T12:00:30Z"}],` +
		`"types":[{"name":"resend","label":"Resend","channels":["email"],"needsCredential":true},` +
		`{"name":"mailgun","label":"Mailgun","channels":["email"],"needsCredential":true,"needsDomain":true},` +
		`{"name":"fake","label":"Fake","channels":["email","sms"]}],"defaultPerMinute":"60"}`
	if got := compactJSON(t, res.Msg); got != want {
		t.Errorf("%s\nwant %s", got, want)
	}
}

func TestCreateProvider(t *testing.T) {
	ctx, e := context.Background(), newEnv(t)
	_, tk := e.signIn(t, "admin", "admin")
	res, err := e.client.CreateProvider(ctx, as(tk, createMailgun("Mailgun EU")))
	if err != nil {
		t.Fatal(err)
	}
	p := res.Msg.GetProvider()
	id := p.GetId()
	if !strings.HasPrefix(id, "mailgun-") || len(id) != len("mailgun-")+8 {
		t.Fatalf("id %q", id)
	}
	if !p.GetEnabled() || !p.GetUsable() || p.GetDomain() != "mg.example.com" || p.GetRegion() != "eu" || p.GetPerMonth() != 500 {
		t.Fatalf("%+v", p)
	}
	if b := e.sealed(t, id); len(b) == 0 || strings.Contains(string(b), token1) {
		t.Fatal("the token is missing or stored in plain text")
	}
	if logs := e.log.String(); strings.Contains(logs, token1) || !strings.Contains(logs, "provider added") || !strings.Contains(logs, id) {
		t.Fatalf("log:\n%s", logs)
	}

	// The next two messages go one through each.
	for _, k := range []string{"k1", "k2"} {
		if _, err := e.client.SendProbe(ctx, probe(tk, k, "email", "me@example.com", &id)); err != nil {
			t.Fatal(err)
		}
	}
	if err := e.rt.Worker.Tick(ctx); err != nil {
		t.Fatal(err)
	}
	ov, err := e.client.GetOverview(ctx, as(tk, &apiv1.GetOverviewRequest{}))
	if err != nil {
		t.Fatal(err)
	}
	for _, ps := range ov.Msg.GetProviders()[:2] {
		if ps.GetDay().GetUsed() != 1 || ps.GetMonth().GetUsed() != 1 || !ps.GetEnabled() || ps.GetLabel() == "" {
			t.Errorf("usage %+v, want one message", ps)
		}
	}
	e.clk.Advance(time.Second)
	msgs, err := e.client.ListMessages(ctx, as(tk, &apiv1.ListMessagesRequest{}))
	if err != nil {
		t.Fatal(err)
	}
	labels := map[string]bool{}
	for _, m := range msgs.Msg.GetItems() {
		labels[m.GetProviderLabel()] = true
		got, err := e.client.GetMessage(ctx, as(tk, &apiv1.GetMessageRequest{Id: m.GetId()}))
		if err != nil {
			t.Fatal(err)
		}
		if a := got.Msg.GetAttempts(); len(a) != 1 || a[0].GetProviderLabel() != m.GetProviderLabel() || a[0].GetProvider() != m.GetProvider() {
			t.Errorf("attempts %+v of a message through %s", a, m.GetProviderLabel())
		}
	}
	if !labels["Fake"] || !labels["Mailgun EU"] {
		t.Errorf("messages went through %v", labels)
	}
}

func TestProviderRefusals(t *testing.T) {
	ctx, e := context.Background(), newEnv(t)
	_, tk := e.signIn(t, "admin", "admin")
	bad := connect.CodeInvalidArgument
	for name, tc := range map[string]struct {
		change func(*apiv1.CreateProviderRequest)
		want   refusal
	}{
		"unknown type":      {func(r *apiv1.CreateProviderRequest) { r.Type = "smtp" }, refusal{code: bad, name: "unknown_type", field: "type"}},
		"type of a channel": {func(r *apiv1.CreateProviderRequest) { r.Channel = "sms" }, refusal{code: bad, name: "unknown_type", field: "type"}},
		"no token":          {func(r *apiv1.CreateProviderRequest) { r.Credential = "" }, refusal{code: bad, name: "credential_required", field: "credential"}},
		"no domain":         {func(r *apiv1.CreateProviderRequest) { r.Settings.Domain = "" }, refusal{code: bad, name: "domain_required", field: "settings.domain"}},
		"no region":         {func(r *apiv1.CreateProviderRequest) { r.Settings.Region = "" }, refusal{code: bad, name: "region_required", field: "settings.region"}},
		"no quota": {func(r *apiv1.CreateProviderRequest) { r.Settings.PerDay, r.Settings.PerMonth = 0, 0 },
			refusal{code: bad, name: "limit_required", field: "settings.per_day"}},
		"taken label": {func(r *apiv1.CreateProviderRequest) { r.Settings.Label = "fAKE" },
			refusal{code: connect.CodeAlreadyExists, name: "label_taken", field: "settings.label"}},
	} {
		req := createMailgun("New")
		tc.change(req)
		_, err := e.client.CreateProvider(ctx, as(tk, req))
		if got := refusalOf(t, err); got != tc.want {
			t.Errorf("%s: %+v, want %+v", name, got, tc.want)
		}
	}
	for name, change := range map[string]func(*apiv1.CreateProviderRequest){
		"no settings":       func(r *apiv1.CreateProviderRequest) { r.Settings = nil },
		"token with spaces": func(r *apiv1.CreateProviderRequest) { r.Credential = "a b" },
		"token with a CRLF": func(r *apiv1.CreateProviderRequest) { r.Credential = "a\r\nX: y" },
		"domain with path":  func(r *apiv1.CreateProviderRequest) { r.Settings.Domain = "example.com/../x" },
		"upper-case domain": func(r *apiv1.CreateProviderRequest) { r.Settings.Domain = "MG.example.com" },
		"region":            func(r *apiv1.CreateProviderRequest) { r.Settings.Region = "asia" },
		"blank label":       func(r *apiv1.CreateProviderRequest) { r.Settings.Label = " " },
		"padded label":      func(r *apiv1.CreateProviderRequest) { r.Settings.Label = "a " },
		"no minute limit":   func(r *apiv1.CreateProviderRequest) { r.Settings.PerMinute = 0 },
		"negative quota":    func(r *apiv1.CreateProviderRequest) { r.Settings.PerDay = -1 },
	} {
		req := createMailgun("New")
		change(req)
		if _, err := e.client.CreateProvider(ctx, as(tk, req)); connect.CodeOf(err) != bad || strings.Contains(err.Error(), token1) {
			t.Errorf("%s: %v, want invalid_argument without the token", name, err)
		}
	}
	for name, err := range map[string]error{
		"update": func() error {
			_, err := e.client.UpdateProvider(ctx, as(tk, &apiv1.UpdateProviderRequest{Channel: "email", Id: "gone", Settings: mailgunSettings("x")}))
			return err
		}(),
		"delete": func() error {
			_, err := e.client.DeleteProvider(ctx, as(tk, &apiv1.DeleteProviderRequest{Channel: "email", Id: "gone"}))
			return err
		}(),
	} {
		if connect.CodeOf(err) != connect.CodeNotFound {
			t.Errorf("%s of no provider: %v, want not_found", name, err)
		}
	}
	if res, err := e.client.ListProviders(ctx, as(tk, &apiv1.ListProvidersRequest{})); err != nil || len(res.Msg.GetProviders()) != 1 {
		t.Fatalf("a refused request changed the providers: %v (%v)", res, err)
	}
}

func (e *env) revision(t *testing.T, id string) time.Time {
	t.Helper()
	p, err := e.rt.Store.FindProvider(context.Background(), "email", id)
	if err != nil {
		t.Fatal(err)
	}
	return p.UpdatedAt
}

func TestUpdateProvider(t *testing.T) {
	ctx, e := context.Background(), newEnv(t)
	_, tk := e.signIn(t, "admin", "admin")
	made, err := e.client.CreateProvider(ctx, as(tk, createMailgun("One")))
	if err != nil {
		t.Fatal(err)
	}
	id := made.Msg.GetProvider().GetId()
	first := string(e.sealed(t, id))
	update := func(credential string, enabled bool) *apiv1.Provider {
		t.Helper()
		s := mailgunSettings("Two")
		s.PerDay = 0
		res, err := e.client.UpdateProvider(ctx, as(tk, &apiv1.UpdateProviderRequest{Channel: "email", Id: id, Settings: s, Credential: credential, Enabled: enabled}))
		if err != nil {
			t.Fatal(err)
		}
		return res.Msg.GetProvider()
	}
	if err := e.rt.Store.PauseProvider(ctx, "email", id, e.revision(t, id), now.Add(time.Hour), "auth"); err != nil {
		t.Fatal(err)
	}
	if p := update("", false); p.GetLabel() != "Two" || p.GetPerDay() != 0 || p.GetEnabled() || !p.GetUsable() {
		t.Fatalf("%+v", p)
	}
	if string(e.sealed(t, id)) != first {
		t.Fatal("an empty credential replaced the stored one")
	}
	if ok, _, _, err := e.rt.Store.ProviderReserve(ctx, now, "email", id, e.revision(t, id), model.Limits{PerMinute: 1, PerDay: 1}); err != nil || !ok {
		t.Fatalf("the pause outlived the change (%v)", err)
	}
	update(token2, true)
	if got := string(e.sealed(t, id)); got == first || strings.Contains(got, token2) {
		t.Fatal("the new token is not stored sealed")
	}
	if strings.Contains(e.log.String(), token2) {
		t.Fatal("the log carries the token")
	}
}

// TestDeleteProvider: the credential is gone at once, and what it sent keeps its label.
func TestDeleteProvider(t *testing.T) {
	ctx, e := context.Background(), newEnv(t)
	_, tk := e.signIn(t, "admin", "admin")
	made, err := e.client.SendProbe(ctx, probe(tk, "k1", "email", "me@example.com", fake))
	if err != nil {
		t.Fatal(err)
	}
	if err := e.rt.Worker.Tick(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := e.client.DeleteProvider(ctx, as(tk, &apiv1.DeleteProviderRequest{Channel: "email", Id: "fake"})); err != nil {
		t.Fatal(err)
	}
	if b := e.sealed(t, "fake"); b != nil {
		t.Fatal("the credential outlived its provider")
	}
	m, err := e.client.GetMessage(ctx, as(tk, &apiv1.GetMessageRequest{Id: made.Msg.GetMessageIds()[0]}))
	if err != nil || m.Msg.GetMessage().GetProviderLabel() != "Fake" {
		t.Fatalf("label %q (%v)", m.Msg.GetMessage().GetProviderLabel(), err)
	}
	pr, err := e.client.ListProbes(ctx, as(tk, &apiv1.ListProbesRequest{}))
	if err != nil {
		t.Fatal(err)
	}
	if ch := pr.Msg.GetChannels()[0]; ch.Provider != nil || len(ch.GetProviderLabels()) != 0 {
		t.Fatalf("probe still offers %+v", ch)
	}
	held, err := e.client.SendProbe(ctx, probe(tk, "k2", "email", "me@example.com", nil))
	if err != nil || !held.Msg.GetHeld() {
		t.Fatalf("held %v (%v), want a held probe", held.Msg.GetHeld(), err)
	}
}

// TestTestTypeNeedsAllowFake: production lists and adds no fake provider.
func TestOverviewTellsAnUnreadableCredential(t *testing.T) {
	ctx, e := context.Background(), newEnv(t)
	_, tk := e.signIn(t, "admin", "admin")
	res, err := e.client.CreateProvider(ctx, as(tk, createMailgun("Mailgun")))
	if err != nil {
		t.Fatal(err)
	}
	id := res.Msg.GetProvider().GetId()
	reasons := func() map[string]string {
		ov, err := e.client.GetOverview(ctx, as(tk, &apiv1.GetOverviewRequest{}))
		if err != nil {
			t.Fatal(err)
		}
		out := map[string]string{}
		for _, p := range ov.Msg.GetProviders() {
			out[p.GetId()] = p.GetPauseReason()
		}
		return out
	}
	if got := reasons(); got[id] != "" {
		t.Fatalf("a readable credential is told as %q", got[id])
	}
	if _, err := e.db.Writer().Exec(`UPDATE providers SET credential=x'00' WHERE id=?`, id); err != nil {
		t.Fatal(err)
	}
	if got := reasons(); got[id] != "credential" || got["fake"] != "" {
		t.Fatalf("reasons %v", got)
	}
}

func TestTestTypeNeedsAllowFake(t *testing.T) {
	ctx, e := context.Background(), newEnv(t)
	_, tk := e.signIn(t, "admin", "admin")
	e.rt.Config.AllowFake = false
	res, err := e.client.ListProviders(ctx, as(tk, &apiv1.ListProvidersRequest{}))
	if err != nil || len(res.Msg.GetTypes()) != 2 {
		t.Fatalf("types %+v (%v), want resend and mailgun", res.Msg.GetTypes(), err)
	}
	_, err = e.client.CreateProvider(ctx, as(tk, &apiv1.CreateProviderRequest{Channel: "email", Type: "fake", Settings: mailgunSettings("F")}))
	if got := refusalOf(t, err); got.name != "unknown_type" {
		t.Fatalf("%+v", got)
	}
}
