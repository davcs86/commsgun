package service_test

// Ported from the legacy admin API's tests (e6fd09d api/internal/admin/handler_test.go and probe_test.go): the same
// cases against the Connect RPCs, each refusal's error name in the Connect message and its field, retry delay or
// window in google.rpc details. Routing, method and bearer cases are the kit chain's now (see docs/test-map.md).

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/davcs86/commsgun/api/internal/enqueue"
	"github.com/davcs86/commsgun/api/internal/model"
	"github.com/davcs86/commsgun/api/internal/store"
	apiv1 "github.com/davcs86/commsgun/gen/commsgun/v1"
)

// refusal is what a client reads of a refusal: its code, its error name, and the first field, retry delay and quota
// subject its details carry.
type refusal struct {
	code  connect.Code
	name  string
	field string
	retry time.Duration
	quota string
}

func refusalOf(t *testing.T, err error) refusal {
	t.Helper()
	var ce *connect.Error
	if !errors.As(err, &ce) {
		t.Fatalf("err %v is not a Connect error", err)
	}
	r := refusal{code: ce.Code(), name: ce.Message()}
	for _, d := range ce.Details() {
		v, derr := d.Value()
		if derr != nil {
			t.Fatalf("detail %s: %v", d.Type(), derr)
		}
		switch m := v.(type) {
		case *errdetails.BadRequest:
			if fv := m.GetFieldViolations(); len(fv) > 0 && r.field == "" {
				r.field = fv[0].GetField()
			}
		case *errdetails.RetryInfo:
			r.retry = m.GetRetryDelay().AsDuration()
		case *errdetails.QuotaFailure:
			if v := m.GetViolations(); len(v) > 0 && r.quota == "" {
				r.quota = v[0].GetSubject()
			}
		}
	}
	return r
}

func at(s string) *timestamppb.Timestamp {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		panic(err)
	}
	return timestamppb.New(t)
}

// TestAdminMethodsNeedASessionAndTheirPermission: every admin RPC refuses an anonymous caller and a signed-in user
// without the admin role (the legacy TestAdminAuth).
func TestAdminMethodsNeedASessionAndTheirPermission(t *testing.T) {
	e := newEnv(t)
	_, noRole := e.signIn(t, "nobody")
	ctx := context.Background()
	calls := map[string]func(token string) error{
		"GetStats": func(tk string) error { _, err := e.client.GetStats(ctx, as(tk, &apiv1.GetStatsRequest{})); return err },
		"ListMessages": func(tk string) error {
			_, err := e.client.ListMessages(ctx, as(tk, &apiv1.ListMessagesRequest{}))
			return err
		},
		"GetMessage": func(tk string) error {
			_, err := e.client.GetMessage(ctx, as(tk, &apiv1.GetMessageRequest{Id: "x"}))
			return err
		},
		"GetFacets": func(tk string) error {
			_, err := e.client.GetFacets(ctx, as(tk, &apiv1.GetFacetsRequest{}))
			return err
		},
		"GetOverview": func(tk string) error {
			_, err := e.client.GetOverview(ctx, as(tk, &apiv1.GetOverviewRequest{}))
			return err
		},
		"ListProbes": func(tk string) error {
			_, err := e.client.ListProbes(ctx, as(tk, &apiv1.ListProbesRequest{}))
			return err
		},
		"SendProbe": func(tk string) error {
			_, err := e.client.SendProbe(ctx, as(tk, &apiv1.SendProbeRequest{Channel: "email", To: "me@example.com"}))
			return err
		},
		"ListProviders": func(tk string) error {
			_, err := e.client.ListProviders(ctx, as(tk, &apiv1.ListProvidersRequest{}))
			return err
		},
		"CreateProvider": func(tk string) error {
			_, err := e.client.CreateProvider(ctx, as(tk, createMailgun("x")))
			return err
		},
		"UpdateProvider": func(tk string) error {
			_, err := e.client.UpdateProvider(ctx, as(tk, &apiv1.UpdateProviderRequest{Channel: "email", Id: "fake", Settings: mailgunSettings("x")}))
			return err
		},
		"DeleteProvider": func(tk string) error {
			_, err := e.client.DeleteProvider(ctx, as(tk, &apiv1.DeleteProviderRequest{Channel: "email", Id: "fake"}))
			return err
		},
	}
	for name, call := range calls {
		if code := connect.CodeOf(call("")); code != connect.CodeUnauthenticated {
			t.Errorf("%s without a session: %v, want unauthenticated", name, code)
		}
		if code := connect.CodeOf(call(noRole)); code != connect.CodePermissionDenied {
			t.Errorf("%s without the admin role: %v, want permission_denied", name, code)
		}
	}
	_, admin := e.signIn(t, "admin", "admin")
	if err := calls["GetFacets"](admin); err != nil {
		t.Fatalf("admin GetFacets: %v", err)
	}
}

// TestAdminBadFilters: the legacy query refusals, by name and field, for GetStats and ListMessages.
func TestAdminBadFilters(t *testing.T) {
	e := newEnv(t)
	_, token := e.signIn(t, "admin", "admin")
	ctx := context.Background()
	long := strings.Repeat("a", 201)
	cases := []struct {
		name        string
		f           *apiv1.MessageFilter
		code, field string
	}{
		{"from after to", &apiv1.MessageFilter{From: at("2026-11-13T12:00:00Z"), To: at("2026-11-13T11:00:00Z")}, "invalid_range", "filter.from"},
		{"empty range", &apiv1.MessageFilter{From: at("2026-11-13T12:00:00Z"), To: at("2026-11-13T12:00:00Z")}, "invalid_range", "filter.from"},
		{"over 31 days", &apiv1.MessageFilter{From: at("2026-10-01T00:00:00Z"), To: at("2026-11-13T00:00:00Z")}, "range_too_long", "filter.from"},
		{"channel", &apiv1.MessageFilter{Channel: "fax"}, "invalid_channel", "filter.channel"},
		{"state", &apiv1.MessageFilter{State: "lost"}, "invalid_state", "filter.state"},
		{"recipient", &apiv1.MessageFilter{Recipient: long}, "filter_too_long", "filter.recipient"},
		{"sender", &apiv1.MessageFilter{Sender: long}, "filter_too_long", "filter.sender"},
		{"app", &apiv1.MessageFilter{App: long}, "filter_too_long", "filter.app"},
		{"error_type", &apiv1.MessageFilter{ErrorType: long}, "filter_too_long", "filter.error_type"},
		{"first of several", &apiv1.MessageFilter{Sender: long, Recipient: long, App: long}, "filter_too_long", "filter.app"},
	}
	for _, c := range cases {
		_, err := e.client.GetStats(ctx, as(token, &apiv1.GetStatsRequest{Filter: c.f}))
		_, err2 := e.client.ListMessages(ctx, as(token, &apiv1.ListMessagesRequest{Filter: c.f}))
		for rpc, err := range map[string]error{"GetStats": err, "ListMessages": err2} {
			if r := refusalOf(t, err); r.code != connect.CodeInvalidArgument || r.name != c.code || r.field != c.field {
				t.Errorf("%s %s: %+v, want invalid_argument %s field %s", rpc, c.name, r, c.code, c.field)
			}
		}
	}
	_, err := e.client.ListMessages(ctx, as(token, &apiv1.ListMessagesRequest{Cursor: "@@"}))
	if r := refusalOf(t, err); r.code != connect.CodeInvalidArgument || r.name != "invalid_cursor" || r.field != "cursor" {
		t.Errorf("bad cursor: %+v", r)
	}
	if _, err := e.client.GetStats(ctx, as(token, &apiv1.GetStatsRequest{Filter: &apiv1.MessageFilter{
		From: at("2026-10-13T12:00:00Z"), To: at("2026-11-13T12:00:00Z")}})); err != nil {
		t.Errorf("exactly 31 days: %v", err)
	}
}

func seed(t *testing.T, st *store.Store) {
	t.Helper()
	in := store.EnqueueInput{
		App: "app1", Channel: model.ChannelEmail, IdempotencyKey: "k", BodyHash: sha256.Sum256([]byte("b")),
		Recipients: []string{"a@x.com"}, Sender: "s@x.com", Subject: "SECRET-SUBJECT", Text: "SECRET-BODY",
		ExpiresAt: now.Add(time.Hour), PerMinute: 10, PerDay: 10, Provider: "fake", SourceIP: "192.0.2.9",
	}
	if _, err := st.Enqueue(context.Background(), now.Add(-time.Minute), in); err != nil {
		t.Fatal(err)
	}
}

// TestAdminAnswers: each read RPC's answer over one seeded message, never its body (the legacy shape test).
func TestAdminAnswers(t *testing.T) {
	e := newEnv(t)
	seed(t, e.rt.Store)
	_, token := e.signIn(t, "admin", "admin")
	ctx := context.Background()
	noBody := func(name string, m proto.Message) {
		t.Helper()
		if b, _ := protojson.Marshal(m); strings.Contains(string(b), "SECRET") {
			t.Fatalf("%s leaks a body: %s", name, b)
		}
	}

	stats, err := e.client.GetStats(ctx, as(token, &apiv1.GetStatsRequest{}))
	if err != nil {
		t.Fatal(err)
	}
	noBody("GetStats", stats.Msg)
	// The hour to now, aligned to the series bucket, as the legacy answer was.
	if s := stats.Msg; !s.GetTo().AsTime().Equal(at("2026-11-13T12:01:00Z").AsTime()) ||
		!s.GetFrom().AsTime().Equal(at("2026-11-13T11:01:00Z").AsTime()) {
		t.Errorf("default range %v..%v, want 11:01..12:01", s.GetFrom().AsTime(), s.GetTo().AsTime())
	}
	if got := stats.Msg.GetTotals().GetEnqueued(); got != 1 {
		t.Errorf("totals.enqueued %d, want 1", got)
	}
	if stats.Msg.GetBucketSeconds() <= 0 || len(stats.Msg.GetSeries()) == 0 {
		t.Errorf("bucket %d, %d series points", stats.Msg.GetBucketSeconds(), len(stats.Msg.GetSeries()))
	}

	list, err := e.client.ListMessages(ctx, as(token, &apiv1.ListMessagesRequest{}))
	if err != nil {
		t.Fatal(err)
	}
	noBody("ListMessages", list.Msg)
	if len(list.Msg.GetItems()) != 1 || list.Msg.GetNextCursor() != "" {
		t.Fatalf("list %v", list.Msg)
	}
	m := list.Msg.GetItems()[0]
	if m.GetSourceIp() != "192.0.2.9" || m.GetApp() != "app1" || m.GetState() != "queued" || m.SentAt != nil {
		t.Errorf("listed message %v", m)
	}

	one, err := e.client.GetMessage(ctx, as(token, &apiv1.GetMessageRequest{Id: m.GetId()}))
	if err != nil {
		t.Fatal(err)
	}
	noBody("GetMessage", one.Msg)
	if one.Msg.GetMessage().GetId() != m.GetId() || one.Msg.GetMessage().GetSourceIp() != "192.0.2.9" || len(one.Msg.GetAttempts()) != 0 {
		t.Errorf("detail %v", one.Msg)
	}
	_, err = e.client.GetMessage(ctx, as(token, &apiv1.GetMessageRequest{Id: "unknown"}))
	if r := refusalOf(t, err); r.code != connect.CodeNotFound || r.name != "not_found" {
		t.Errorf("unknown id: %+v", r)
	}

	facets, err := e.client.GetFacets(ctx, as(token, &apiv1.GetFacetsRequest{}))
	if err != nil {
		t.Fatal(err)
	}
	if f := facets.Msg; len(f.GetApps()) != 1 || len(f.GetChannels()) != 2 || len(f.GetStates()) == 0 {
		t.Errorf("facets %v", f)
	}
	ov, err := e.client.GetOverview(ctx, as(token, &apiv1.GetOverviewRequest{}))
	if err != nil {
		t.Fatal(err)
	}
	if ov.Msg.GetQueueDepth() != 1 || len(ov.Msg.GetProviders()) != 2 || ov.Msg.GetOldestWaitingAt() == nil {
		t.Errorf("overview %v", ov.Msg)
	}
}

func probe(token, key, channel, to string, provider *string) *connect.Request[apiv1.SendProbeRequest] {
	req := as(token, &apiv1.SendProbeRequest{Channel: channel, To: to, ExpectedProvider: &apiv1.ExpectedProvider{Name: provider}})
	req.Header().Set("X-Forwarded-For", "203.0.113.7")
	if key != "" {
		req.Header().Set("Idempotency-Key", key)
	}
	return req
}

func ptr(s string) *string { return &s }

var fake = ptr("fake")

func TestListProbes(t *testing.T) {
	ctx := context.Background()
	for _, tc := range []struct {
		name      string
		ops, sms  bool
		available bool
		want      string
	}{
		{"ops with sms", true, true, true,
			`{"app":"ops","available":true,"channels":[{"channel":"email","enabled":true,"provider":"fake","sender":"Ops <ops@example.com>","providerLabels":["Fake"]},{"channel":"sms","enabled":true}]}`},
		{"ops without sms", true, false, true,
			`{"app":"ops","available":true,"channels":[{"channel":"email","enabled":true,"provider":"fake","sender":"Ops <ops@example.com>","providerLabels":["Fake"]},{"channel":"sms"}]}`},
		{"no ops app", false, false, false, `{"app":"ops"}`},
	} {
		e := newEnvWith(t, testConfig(tc.ops, tc.sms), testKeys(tc.ops))
		_, token := e.signIn(t, "admin", "admin")
		res, err := e.client.ListProbes(ctx, as(token, &apiv1.ListProbesRequest{}))
		if err != nil {
			t.Fatal(err)
		}
		if got := compactJSON(t, res.Msg); got != tc.want {
			t.Errorf("%s: %s\nwant %s", tc.name, got, tc.want)
		}
	}
}

// compactJSON is m's protojson without the whitespace protojson varies between runs.
func compactJSON(t *testing.T, m proto.Message) string {
	t.Helper()
	b, err := protojson.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := json.Compact(&out, b); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

func TestSendProbeEmail(t *testing.T) {
	e := newEnv(t)
	_, token := e.signIn(t, "admin", "admin")
	res, err := e.client.SendProbe(context.Background(), probe(token, "k1", "email", "me@example.com", fake))
	if err != nil {
		t.Fatal(err)
	}
	out := res.Msg
	if out.GetHeld() || out.GetDuplicate() || out.GetRequestId() == "" || len(out.GetMessageIds()) != 1 {
		t.Fatalf("answer %v", out)
	}
	m, _, err := e.rt.Store.GetMessage(context.Background(), out.GetMessageIds()[0])
	if err != nil {
		t.Fatal(err)
	}
	if m.App != "ops" || m.Channel != model.ChannelEmail || m.Recipient != "me@example.com" || m.Sender != opsSender ||
		m.Provider == nil || *m.Provider != "fake" || m.HoldReason != nil || m.SourceIP != "203.0.113.7" ||
		m.BodyBytes != len("commsgun probe")+len("Hello world") {
		t.Errorf("message %+v", m)
	}
}

func TestSendProbeSMSHeld(t *testing.T) {
	e := newEnv(t)
	_, token := e.signIn(t, "admin", "admin")
	res, err := e.client.SendProbe(context.Background(), probe(token, "k1", "sms", "+15551234567", nil))
	if err != nil {
		t.Fatal(err)
	}
	m, _, err := e.rt.Store.GetMessage(context.Background(), res.Msg.GetMessageIds()[0])
	if err != nil {
		t.Fatal(err)
	}
	if !res.Msg.GetHeld() || m.HoldReason == nil || *m.HoldReason != "no_provider" || m.BodyBytes != len("Hello world") {
		t.Errorf("held=%v message %+v", res.Msg.GetHeld(), m)
	}
}

func TestSendProbeIdempotent(t *testing.T) {
	e := newEnv(t)
	_, token := e.signIn(t, "admin", "admin")
	ctx := context.Background()
	first, err := e.client.SendProbe(ctx, probe(token, "k1", "email", "me@example.com", fake))
	if err != nil {
		t.Fatal(err)
	}
	again, err := e.client.SendProbe(ctx, probe(token, "k1", "email", "me@example.com", fake))
	if err != nil {
		t.Fatal(err)
	}
	if !again.Msg.GetDuplicate() || again.Msg.GetMessageIds()[0] != first.Msg.GetMessageIds()[0] || again.Msg.GetHeld() {
		t.Errorf("repeat %v, first %v", again.Msg, first.Msg)
	}
	items, _, err := e.rt.Store.ListMessages(ctx, store.Filter{From: now.Add(-time.Hour), To: now.Add(time.Hour)}, "", 50)
	if err != nil || len(items) != 1 {
		t.Errorf("messages = %d, %v", len(items), err)
	}
	_, err = e.client.SendProbe(ctx, probe(token, "k1", "email", "you@example.com", fake))
	if r := refusalOf(t, err); r.code != connect.CodeFailedPrecondition || r.name != "idempotency_conflict" {
		t.Errorf("other body under the same key: %+v", r)
	}
	held, err := e.client.SendProbe(ctx, probe(token, "k2", "sms", "+15551234567", nil))
	if err != nil {
		t.Fatal(err)
	}
	rep, err := e.client.SendProbe(ctx, probe(token, "k2", "sms", "+15551234567", nil))
	if err != nil || !rep.Msg.GetHeld() || !held.Msg.GetHeld() || !rep.Msg.GetDuplicate() {
		t.Errorf("held repeat %v: %v", rep, err)
	}
}

func TestSendProbeKeyIsNamespaced(t *testing.T) {
	e := newEnv(t)
	_, token := e.signIn(t, "admin", "admin")
	if _, err := e.client.SendProbe(context.Background(), probe(token, "k1", "email", "me@example.com", fake)); err != nil {
		t.Fatal(err)
	}
	for key, want := range map[string]bool{"probe/k1": true, "k1": false, "probe:k1": false} {
		if _, _, found, err := e.rt.Store.LookupRequest(context.Background(), "ops", key); err != nil || found != want {
			t.Errorf("lookup %q: found=%v err=%v", key, found, err)
		}
	}
}

func TestSendProbeKeyCannotCollideWithAnOpsKey(t *testing.T) {
	e := newEnvWith(t, strings.Replace(testConfig(true, true), `"per_minute":2,"per_day":5`, `"per_minute":10,"per_day":10`, 1), testKeys(true))
	_, token := e.signIn(t, "admin", "admin")
	app := e.rt.Config.Apps["ops"]
	other := []byte(`{"channel":"email","to":["x@example.com"],"subject":"s","text":"t"}`)
	for _, key := range []string{"k1", "probe:k1", "probe.k1"} {
		if _, fail := enqueue.Submit(context.Background(), e.rt.Store, now, &app, key, other, ""); fail != nil {
			t.Fatalf("ops enqueue %q: %+v", key, fail)
		}
	}
	if _, err := e.client.SendProbe(context.Background(), probe(token, "k1", "email", "me@example.com", fake)); err != nil {
		t.Fatalf("probe under k1: %v", err)
	}
}

func TestSendProbeKeyLengthFollowsEnqueue(t *testing.T) {
	e := newEnv(t)
	_, token := e.signIn(t, "admin", "admin")
	ctx := context.Background()
	if _, err := e.client.SendProbe(ctx, probe(token, strings.Repeat("k", 200), "email", "me@example.com", fake)); err != nil {
		t.Errorf("200-character key: %v", err)
	}
	_, err := e.client.SendProbe(ctx, probe(token, strings.Repeat("k", 201), "email", "me@example.com", fake))
	if r := refusalOf(t, err); r.code != connect.CodeInvalidArgument {
		t.Errorf("201-character key: %+v", r)
	}
}

// TestSendProbeRefusals: the legacy probe refusals that remain on the RPC, each by code, name and field, and none
// queues a message. The JSON decoding cases (not JSON, trailing data, unknown field, wrong type, too large) are the
// Connect codec's now.
func TestSendProbeRefusals(t *testing.T) {
	email := func(to string) func(string) *connect.Request[apiv1.SendProbeRequest] {
		return func(tk string) *connect.Request[apiv1.SendProbeRequest] { return probe(tk, "k", "email", to, fake) }
	}
	for _, tc := range []struct {
		name   string
		config string
		req    func(token string) *connect.Request[apiv1.SendProbeRequest]
		want   refusal
	}{
		{"channel", "", func(tk string) *connect.Request[apiv1.SendProbeRequest] { return probe(tk, "k", "fax", "a@b.io", nil) },
			refusal{code: connect.CodeInvalidArgument, name: "invalid_channel", field: "channel"}},
		{"no ops app", testConfig(false, false), email("a@b.io"), refusal{code: connect.CodeFailedPrecondition, name: "probe_app_missing"}},
		{"provider absent", "", func(tk string) *connect.Request[apiv1.SendProbeRequest] {
			r := probe(tk, "k", "email", "a@b.io", nil)
			r.Msg.ExpectedProvider = nil
			return r
		}, refusal{code: connect.CodeInvalidArgument, name: "provider_required", field: "expected_provider"}},
		{"provider other", "", func(tk string) *connect.Request[apiv1.SendProbeRequest] {
			return probe(tk, "k", "email", "a@b.io", ptr("resend"))
		},
			refusal{code: connect.CodeFailedPrecondition, name: "provider_mismatch"}},
		{"provider none for email", "", func(tk string) *connect.Request[apiv1.SendProbeRequest] {
			return probe(tk, "k", "email", "a@b.io", nil)
		},
			refusal{code: connect.CodeFailedPrecondition, name: "provider_mismatch"}},
		{"provider named for sms", "", func(tk string) *connect.Request[apiv1.SendProbeRequest] {
			return probe(tk, "k", "sms", "+15551234567", fake)
		}, refusal{code: connect.CodeFailedPrecondition, name: "provider_mismatch"}},
		{"no key", "", func(tk string) *connect.Request[apiv1.SendProbeRequest] {
			return probe(tk, "", "email", "a@b.io", fake)
		},
			refusal{code: connect.CodeInvalidArgument, name: "idempotency_key_required", field: "Idempotency-Key"}},
		{"bad key", "", func(tk string) *connect.Request[apiv1.SendProbeRequest] {
			return probe(tk, "a b", "email", "a@b.io", fake)
		},
			refusal{code: connect.CodeInvalidArgument, name: "invalid_idempotency_key", field: "Idempotency-Key"}},
		{"display name", "", email("Me <me@example.com>"), refusal{code: connect.CodeInvalidArgument, name: "invalid_recipient", field: "to"}},
		{"crlf", "", email("a@b.io\r\nBcc: x@y.io"), refusal{code: connect.CodeInvalidArgument, name: "invalid_recipient", field: "to"}},
		{"empty", "", email(""), refusal{code: connect.CodeInvalidArgument, name: "invalid_recipient", field: "to"}},
		{"script", "", email("<script>alert(1)</script>"), refusal{code: connect.CodeInvalidArgument, name: "invalid_recipient", field: "to"}},
		{"not e164", "", func(tk string) *connect.Request[apiv1.SendProbeRequest] {
			return probe(tk, "k", "sms", "5551234567", nil)
		},
			refusal{code: connect.CodeInvalidArgument, name: "invalid_recipient", field: "to"}},
		{"sms off", testConfig(true, false), func(tk string) *connect.Request[apiv1.SendProbeRequest] {
			return probe(tk, "k", "sms", "+15551234567", nil)
		}, refusal{code: connect.CodePermissionDenied, name: "channel_not_allowed"}},
	} {
		cfg, keys := tc.config, testKeys(true)
		if cfg == "" {
			cfg = testConfig(true, true)
		}
		if !strings.Contains(cfg, `"id":"ops"`) {
			keys = testKeys(false)
		}
		e := newEnvWith(t, cfg, keys)
		_, token := e.signIn(t, "admin", "admin")
		_, err := e.client.SendProbe(context.Background(), tc.req(token))
		if got := refusalOf(t, err); got != tc.want {
			t.Errorf("%s: %+v, want %+v", tc.name, got, tc.want)
		}
		if items, _, _ := e.rt.Store.ListMessages(context.Background(), store.Filter{From: now.Add(-time.Hour), To: now.Add(time.Hour)}, "", 50); len(items) != 0 {
			t.Errorf("%s: %d messages queued", tc.name, len(items))
		}
	}
}

func TestSendProbeRateLimited(t *testing.T) {
	e := newEnv(t)
	_, token := e.signIn(t, "admin", "admin")
	ctx := context.Background()
	for _, k := range []string{"k1", "k2"} {
		if _, err := e.client.SendProbe(ctx, probe(token, k, "email", "me@example.com", fake)); err != nil {
			t.Fatal(err)
		}
	}
	_, err := e.client.SendProbe(ctx, probe(token, "k3", "email", "me@example.com", fake))
	want := refusal{code: connect.CodeResourceExhausted, name: "rate_limited", retry: 30 * time.Second, quota: "minute"}
	if got := refusalOf(t, err); got != want {
		t.Errorf("third probe in a minute: %+v, want %+v", got, want)
	}
}

func TestSendProbeLogHasNoDestination(t *testing.T) {
	e := newEnv(t)
	_, token := e.signIn(t, "admin", "admin")
	ctx := context.Background()
	res, err := e.client.SendProbe(ctx, probe(token, "k1", "email", "me@example.com", fake))
	if err != nil {
		t.Fatal(err)
	}
	_, _ = e.client.SendProbe(ctx, probe(token, "k2", "email", "Me <me@example.com>", fake))
	logged := e.log.String()
	if strings.Count(logged, `"msg":"probe"`) != 2 || !strings.Contains(logged, res.Msg.GetRequestId()) ||
		!strings.Contains(logged, `"status":"accepted"`) || !strings.Contains(logged, `"status":"invalid_recipient"`) {
		t.Errorf("log lines: %s", logged)
	}
	for _, banned := range []string{"me@example.com", "Hello world", "commsgun probe", "203.0.113.7", token} {
		if strings.Contains(logged, banned) {
			t.Errorf("log contains %q: %s", banned, logged)
		}
	}
}

// A column that holds text where a number belongs makes database/sql quote that text in its error.
func TestUnexpectedStoreErrorLogsCauseWithoutText(t *testing.T) {
	e := newEnv(t)
	_, token := e.signIn(t, "admin", "admin")
	if _, err := e.client.SendProbe(context.Background(), probe(token, "k1", "email", "me@example.com", fake)); err != nil {
		t.Fatal(err)
	}
	if _, err := e.db.Writer().Exec(`UPDATE messages SET attempts = recipient`); err != nil {
		t.Fatal(err)
	}
	e.clk.Advance(time.Minute)
	_, err := e.client.ListMessages(context.Background(), as(token, &apiv1.ListMessagesRequest{}))
	if connect.CodeOf(err) != connect.CodeInternal {
		t.Fatalf("list = %v, want internal", err)
	}
	out := e.log.String()
	if !strings.Contains(out, "service: list messages failed") || !strings.Contains(out, `"cause":"*errors.errorString"`) {
		t.Fatalf("the failure is not logged with its cause: %s", out)
	}
	if strings.Contains(out, "me@example.com") {
		t.Fatalf("log carries a recipient: %s", out)
	}
}

func TestSendProbeStoreFailureLogsCauseWithoutText(t *testing.T) {
	e := newEnv(t)
	_, token := e.signIn(t, "admin", "admin")
	if _, err := e.db.Writer().Exec(`ALTER TABLE requests RENAME TO requests_gone`); err != nil {
		t.Fatal(err)
	}
	_, err := e.client.SendProbe(context.Background(), probe(token, "k1", "email", "me@example.com", fake))
	if r := refusalOf(t, err); r.code != connect.CodeInternal || r.name != "internal" {
		t.Fatalf("store failure: %+v", r)
	}
	out := e.log.String()
	if !strings.Contains(out, `"cause":"sqlite_1"`) || strings.Contains(out, "me@example.com") || strings.Contains(out, "requests_gone") {
		t.Fatalf("log %s", out)
	}
}
