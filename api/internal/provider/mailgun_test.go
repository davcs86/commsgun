package provider

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/davcs86/commsgun/api/internal/constants"
	"github.com/davcs86/commsgun/api/internal/model"
)

const mgDomain = "mg.ex.org"

var mgNow = time.Date(2021, 12, 20, 20, 23, 21, 0, time.UTC)

func mailgun(t *testing.T, h http.HandlerFunc) *Mailgun {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	g := NewMailgun("secret", mgDomain, srv.Client(), srv.URL)
	g.now = func() time.Time { return mgNow }
	return g
}

func answering(status int, message string, hdr map[string]string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		for k, v := range hdr {
			w.Header().Set(k, v)
		}
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(map[string]string{"message": message})
	}
}

func TestMailgunRequestShapeAndAccepted(t *testing.T) {
	var form map[string][]string
	var path, user, key string
	g := mailgun(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Error(err)
		}
		form, path = r.MultipartForm.Value, r.Method+" "+r.URL.Path
		user, key, _ = r.BasicAuth()
		_, _ = io.WriteString(w, `{"id":"<msg-1@mg.ex.org>","message":"Queued. Thank you."}`)
	})
	res := g.Send(context.Background(), msg, Body{Subject: "hi", Text: "t", HTML: "<p>h</p>", ReplyTo: "r@ex.org"})
	if res.Outcome != Accepted || res.ProviderID != "msg-1@mg.ex.org" || res.Unsure {
		t.Fatalf("%+v", res)
	}
	if path != "POST /v3/mg.ex.org/messages" || user != "api" || key != "secret" {
		t.Fatalf("%s as %s", path, user)
	}
	want := map[string]string{"from": "Me <me@ex.org>", "to": "bob@example.com", "subject": "hi", "text": "t", "html": "<p>h</p>",
		"h:Reply-To": "r@ex.org", "h:Message-Id": "<msg-1@mg.ex.org>", "o:tracking": "no"}
	if len(form) != len(want) {
		t.Fatalf("form %v", form)
	}
	for k, v := range want {
		if len(form[k]) != 1 || form[k][0] != v {
			t.Errorf("%s = %v, want %q", k, form[k], v)
		}
	}
	g.Send(context.Background(), msg, Body{Subject: "hi", Text: "t"})
	for _, k := range []string{"html", "h:Reply-To"} {
		if _, ok := form[k]; ok {
			t.Errorf("empty %s sent", k)
		}
	}
}

// TestMailgunClassification: the messages are those of Mailgun's published error list (documentation repository,
// source/api-sending.rst) and its API reference.
func TestMailgunClassification(t *testing.T) {
	const notAllowed = "Domain mg.ex.org is not allowed to send: "
	cases := []struct {
		name    string
		status  int
		message string
		want    Outcome
		et      model.ErrorType
		pause   string
		unsure  bool
	}{
		{"recipient", 400, "to parameter is not a valid address. please check documentation", Permanent, model.ErrInvalidRecipient, "", false},
		{"sender", 400, "from parameter is not a valid address. please check documentation", Permanent, model.ErrProviderRejected, "", false},
		{"content", 400, "Need at least one of 'text' or 'html' parameters specified", Permanent, model.ErrProviderRejected, "", false},
		{"unverified domain", 400, notAllowed + "The domain is unverified and requires DNS configuration. Log in to your control panel to view required DNS records.", Throttled, "", PauseAccount, false},
		{"not activated", 400, notAllowed + "Please activate your Mailgun account.", Throttled, "", PauseAccount, false},
		{"sandbox recipient", 400, notAllowed + "Sandbox subdomains are for test purposes only. Please add your own domain or add the address to authorized recipients in Account Settings.", Permanent, model.ErrProviderRejected, "", false},
		{"bad key", 401, "Forbidden", Throttled, model.ErrAuth, PauseAuth, false},
		{"payment", 402, "", Throttled, "", PauseAccount, false},
		{"ip", 403, "Rejected: IP 192.0.2.1 can't be used to send the message", Throttled, "", PauseAccount, false},
		{"unknown domain", 404, "Domain not found: mg.ex.org", Throttled, "", PauseAccount, false},
		{"too large", 413, "request size exceeds 52.4MiB limit", Permanent, model.ErrProviderRejected, "", false},
		{"request timeout", 408, "", Retryable, model.ErrProviderUnavailable, "", false},
		{"recipients limit", 420, "", Throttled, "", PauseRateLimit, false},
		{"rate limit", 429, notAllowed + "request limit exceeded, try again after 120 seconds", Throttled, "", PauseRateLimit, false},
		{"internal", 500, "Internal Server Error", Retryable, model.ErrProviderUnavailable, "", false},
		{"bad gateway", 502, "", Retryable, model.ErrProviderUnavailable, "", true},
		{"unavailable", 503, "", Retryable, model.ErrProviderUnavailable, "", false},
		{"gateway timeout", 504, "", Retryable, model.ErrProviderUnavailable, "", true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			res := mailgun(t, answering(c.status, c.message, nil)).Send(context.Background(), msg, Body{Text: "t"})
			if res.Outcome != c.want || res.ErrorType != c.et || res.PauseReason != c.pause || res.Unsure != c.unsure || res.Status != c.status {
				t.Fatalf("%+v", res)
			}
			if c.pause != "" && c.pause != PauseRateLimit && res.PauseFor != constants.AuthPause {
				t.Fatalf("pause %v", res.PauseFor)
			}
		})
	}
}

// TestMailgunBareForbidden: a 401's body is the JSON string "Forbidden", not an object.
func TestMailgunBareForbidden(t *testing.T) {
	g := mailgun(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = io.WriteString(w, `"Forbidden"`)
	})
	if res := g.Send(context.Background(), msg, Body{}); res.Outcome != Throttled || res.PauseReason != PauseAuth {
		t.Fatalf("%+v", res)
	}
}

func TestMailgunPause(t *testing.T) {
	reset := func(d time.Duration) string { return strconv.FormatInt(mgNow.Add(d).UnixMilli(), 10) }
	cases := []struct {
		name, message string
		hdr           map[string]string
		want          time.Duration
	}{
		{"seconds", "limit exceeded, try again after 120 seconds", nil, 2 * time.Minute},
		{"time", "recipient limit exceeded, try again after Mon, 20 Dec 2021 20:33:21 UTC", nil, 10 * time.Minute},
		{"past time", "try again after Mon, 20 Dec 2021 20:03:21 UTC", nil, constants.MailgunRatePause},
		{"capped", "try again after Tue, 21 Dec 2021 20:33:21 UTC", nil, constants.RateLimitMaxPause},
		{"reset header", "slow down", map[string]string{"X-RateLimit-Reset": reset(30 * time.Second)}, 30 * time.Second},
		{"retry-after first", "try again after 120 seconds", map[string]string{"Retry-After": "7"}, 7 * time.Second},
		{"nothing", "", nil, constants.MailgunRatePause},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if res := mailgun(t, answering(429, c.message, c.hdr)).Send(context.Background(), msg, Body{}); res.PauseFor != c.want {
				t.Fatalf("pause %v, want %v", res.PauseFor, c.want)
			}
		})
	}
}

// TestMailgunRefusesAnotherOrganisationsSender: Mailgun would take it and DMARC would fail it at the recipient.
func TestMailgunRefusesAnotherOrganisationsSender(t *testing.T) {
	calls := 0
	h := func(w http.ResponseWriter, _ *http.Request) {
		calls++
		_, _ = io.WriteString(w, `{"id":"<x@y>"}`)
	}
	for _, c := range []struct {
		sender, domain string
		want           bool
	}{
		{"Me <me@ex.org>", "mg.ex.org", true},
		{"me@MAIL.ex.org", "mg.ex.org", true},
		{"me@other.org", "mg.ex.org", false},
		{"me@a.co.uk", "mg.b.co.uk", false},
		{"me@notex.org", "ex.org", false},
		{"me@ex.org", "sandbox123.mailgun.org", false},
	} {
		calls = 0
		g := mailgun(t, h)
		g.domain = c.domain
		m := msg
		m.Sender = c.sender
		res := g.Send(context.Background(), m, Body{Text: "t"})
		if (res.Outcome == Accepted) != c.want || (calls == 1) != c.want {
			t.Errorf("%s through %s: %+v after %d calls", c.sender, c.domain, res, calls)
		}
		if !c.want && (res.Outcome != Permanent || res.ErrorType != model.ErrSenderNotVerified || strings.Contains(res.Message, "@")) {
			t.Errorf("refusal %+v", res)
		}
	}
}

// TestUnsureOnlyOnceSent: a request that never left is safe with another provider; one that left is not.
func TestUnsureOnlyOnceSent(t *testing.T) {
	refused := httptest.NewServer(nil)
	refused.Close()
	drop := func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		c, _, err := w.(http.Hijacker).Hijack()
		if err == nil {
			c.(*net.TCPConn).Close()
		}
	}
	dropped := httptest.NewServer(http.HandlerFunc(drop))
	defer dropped.Close()
	release := make(chan struct{})
	hung := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { <-release }))
	defer hung.Close()
	defer close(release)
	noID := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, `{}`) }))
	defer noID.Close()

	for _, c := range []struct {
		name, url string
		et        model.ErrorType
		unsure    bool
	}{
		{"refused", refused.URL, model.ErrNetwork, false},
		{"dropped after the request", dropped.URL, model.ErrNetwork, true},
		{"no answer in time", hung.URL, model.ErrTimeout, true},
		{"2xx without an id", noID.URL, model.ErrProviderUnavailable, true},
	} {
		for _, p := range []Provider{NewMailgun("k", mgDomain, &http.Client{}, c.url), NewResend("k", &http.Client{}, c.url)} {
			ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
			res := p.Send(ctx, msg, Body{Text: "t"})
			cancel()
			if res.Outcome != Retryable || res.ErrorType != c.et || res.Unsure != c.unsure {
				t.Errorf("%s, %s: %+v", p.Name(), c.name, res)
			}
		}
	}
}

func TestMailgunStatus(t *testing.T) {
	item := func(id, event, severity, reason string) map[string]any {
		return map[string]any{"event": event, "severity": severity, "reason": reason,
			"message": map[string]any{"headers": map[string]any{"message-id": id}}}
	}
	const id = "msg-1@mg.ex.org"
	cases := []struct {
		name  string
		items []map[string]any
		want  DeliveryStatus
	}{
		{"none", nil, Pending},
		{"accepted", []map[string]any{item(id, "accepted", "", "")}, Pending},
		{"delivered", []map[string]any{item(id, "delivered", "", ""), item(id, "accepted", "", "")}, Delivered},
		{"temporary failure", []map[string]any{item(id, "failed", "temporary", "generic")}, Pending},
		{"bounce", []map[string]any{item(id, "failed", "permanent", "bounce")}, Bounced},
		{"suppressed", []map[string]any{item(id, "failed", "permanent", "suppress-bounce")}, Rejected},
		{"rejected", []map[string]any{item(id, "rejected", "", "")}, Rejected},
		{"complaint after delivery", []map[string]any{item(id, "delivered", "", ""), item(id, "complained", "", "")}, Complained},
		{"another message", []map[string]any{item("other@mg.ex.org", "delivered", "", "")}, Pending},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var got map[string]any
			g := mailgun(t, func(w http.ResponseWriter, r *http.Request) {
				if user, key, _ := r.BasicAuth(); r.Method+" "+r.URL.Path != "POST /v1/analytics/logs" || user != "api" || key != "secret" {
					t.Errorf("%s %s", r.Method, r.URL.Path)
				}
				_ = json.NewDecoder(r.Body).Decode(&got)
				_ = json.NewEncoder(w).Encode(map[string]any{"items": c.items})
			})
			st, err := g.Status(context.Background(), id)
			if err != nil || st != c.want {
				t.Fatalf("%v (%v), want %v", st, err, c.want)
			}
			raw, _ := json.Marshal(got)
			want := `{"duration":"3d","filter":{"AND":[{"attribute":"message_id","comparator":"=","values":[{"label":"msg-1@mg.ex.org","value":"msg-1@mg.ex.org"}]}]},"pagination":{"limit":50}}`
			if string(raw) != want {
				t.Fatalf("request %s", raw)
			}
		})
	}
	if _, err := mailgun(t, answering(403, "a@b.c may not", nil)).Status(context.Background(), id); err == nil || err.Error() != "status http 403" {
		t.Fatalf("err %v", err)
	}
	g := mailgun(t, func(http.ResponseWriter, *http.Request) {})
	ctx, cancel := context.WithCancelCause(context.Background())
	cancel(errors.New("gone"))
	if _, err := g.Status(ctx, id); err == nil || err.Error() != "status request failed" {
		t.Fatalf("err %v", err)
	}
}

func TestProviderTypes(t *testing.T) {
	for _, ty := range Types() {
		p := ty.New(Spec{Type: ty.Name, Domain: "mg.ex.org", Region: RegionEU, Credential: "k"}, &http.Client{})
		if p.Name() != ty.Name {
			t.Errorf("type %s builds %s", ty.Name, p.Name())
		}
		for _, ch := range model.Channels() {
			_, ok := LookupType(ty.Name, ch)
			if want := ch == model.ChannelEmail || ty.Name == "fake"; ok != want {
				t.Errorf("%s on %s: %v", ty.Name, ch, ok)
			}
		}
	}
	if _, ok := LookupType("nope", model.ChannelEmail); ok {
		t.Error("unknown type found")
	}
	eu := types[1].New(Spec{Region: RegionEU}, nil).(*Mailgun).baseURL
	us := types[1].New(Spec{Region: RegionUS}, nil).(*Mailgun).baseURL
	if eu != "https://api.eu.mailgun.net" || us != "https://api.mailgun.net" {
		t.Errorf("eu %s, us %s", eu, us)
	}
}
