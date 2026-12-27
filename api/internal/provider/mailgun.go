package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/mail"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"golang.org/x/net/publicsuffix"

	"github.com/davcs86/commsgun/api/internal/constants"
	"github.com/davcs86/commsgun/api/internal/model"
)

func mailgunURL(region string) string {
	if region == RegionEU {
		return "https://api.eu.mailgun.net"
	}
	return "https://api.mailgun.net"
}

// Mailgun sends through one domain of a Mailgun account. It has no idempotency key: a repeated send is a second email
// with the same Message-Id.
type Mailgun struct {
	apiKey, domain string
	hc             *http.Client
	baseURL        string
	now            func() time.Time
}

func NewMailgun(apiKey, domain string, hc *http.Client, baseURL string) *Mailgun {
	return &Mailgun{apiKey: apiKey, domain: domain, hc: hc, baseURL: strings.TrimRight(baseURL, "/"), now: time.Now}
}

func (g *Mailgun) Name() string { return "mailgun" }

func (g *Mailgun) Send(ctx context.Context, m model.Message, body Body) SendResult {
	if !g.sendsFor(m.Sender) {
		return SendResult{Outcome: Permanent, ErrorType: model.ErrSenderNotVerified,
			Message: "the sender's domain does not belong to this provider's domain"}
	}
	var form bytes.Buffer
	w := multipart.NewWriter(&form)
	for _, f := range [][2]string{
		{"from", m.Sender}, {"to", m.Recipient}, {"subject", body.Subject}, {"text", body.Text}, {"html", body.HTML},
		{"h:Reply-To", body.ReplyTo}, {"h:Message-Id", "<" + m.ID + "@" + g.domain + ">"}, {"o:tracking", "no"},
	} {
		if f[1] == "" {
			continue
		}
		if err := w.WriteField(f[0], f[1]); err != nil {
			return SendResult{Outcome: Permanent, ErrorType: model.ErrUnknown, Message: "could not encode request"}
		}
	}
	if err := w.Close(); err != nil {
		return SendResult{Outcome: Permanent, ErrorType: model.ErrUnknown, Message: "could not encode request"}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, g.baseURL+"/v3/"+url.PathEscape(g.domain)+"/messages", &form)
	if err != nil {
		return SendResult{Outcome: Permanent, ErrorType: model.ErrUnknown, Message: "could not build request"}
	}
	req.SetBasicAuth("api", g.apiKey)
	req.Header.Set("Content-Type", w.FormDataContentType())

	ans, failed := exchange(ctx, g.hc, req)
	if failed != nil {
		return *failed
	}
	var out struct {
		ID      string `json:"id"`
		Message string `json:"message"`
	}
	_ = json.Unmarshal(ans.body, &out)
	if ans.ok() {
		id := strings.Trim(out.ID, "<> ")
		if id == "" {
			return noID(ans.status)
		}
		return SendResult{Outcome: Accepted, ProviderID: id, Status: ans.status}
	}
	res := g.classify(ans, out.Message)
	res.Status, res.Message = ans.status, safeMessage(out.Message)
	return res
}

// sendsFor reports whether sender's organisational domain is the account domain's: Mailgun takes any sender, and one
// from elsewhere fails DMARC.
func (g *Mailgun) sendsFor(sender string) bool {
	a, err := mail.ParseAddress(sender)
	if err != nil {
		return false
	}
	return organisation(a.Address[strings.LastIndexByte(a.Address, '@')+1:]) == organisation(g.domain)
}

func organisation(domain string) string {
	domain = strings.ToLower(domain)
	if org, err := publicsuffix.EffectiveTLDPlusOne(domain); err == nil {
		return org
	}
	return domain
}

// accountPause holds the provider, not the message: its domain or account is the owner's to fix.
var accountPause = SendResult{Outcome: Throttled, PauseFor: constants.AuthPause, PauseReason: PauseAccount}

func (g *Mailgun) classify(ans answer, message string) SendResult {
	l := strings.ToLower(message)
	switch {
	case ans.status == http.StatusTooManyRequests, ans.status == 420:
		return SendResult{Outcome: Throttled, PauseReason: PauseRateLimit, PauseFor: g.pause(ans.header, message)}
	case ans.status == http.StatusUnauthorized:
		return authPause
	case ans.status == http.StatusRequestTimeout, ans.status >= 500:
		return unavailable(ans.status)
	// "authorized recipients": an unpaid account refuses this recipient, not every message.
	case strings.Contains(l, "is not allowed to send") && !strings.Contains(l, "authorized recipients"),
		ans.status == http.StatusPaymentRequired, ans.status == http.StatusForbidden, ans.status == http.StatusNotFound:
		return accountPause
	case ans.status == http.StatusBadRequest && strings.HasPrefix(l, "to parameter"):
		return SendResult{Outcome: Permanent, ErrorType: model.ErrInvalidRecipient}
	}
	return SendResult{Outcome: Permanent, ErrorType: model.ErrProviderRejected}
}

var tryAgain = regexp.MustCompile(`(?i)try again after (?:(\d{1,9}) seconds?|(\w{3}, \d{1,2} \w{3} \d{4} \d{2}:\d{2}:\d{2} \w{3}))`)

// pause is how long a 420 or 429 asks to wait: Retry-After, the message's seconds or time, or X-RateLimit-Reset (unix
// milliseconds), else MailgunRatePause.
func (g *Mailgun) pause(h http.Header, message string) time.Duration {
	if h.Get("Retry-After") != "" {
		return parseRetryAfter(h.Get("Retry-After"))
	}
	wait := time.Duration(0)
	if m := tryAgain.FindStringSubmatch(message); m != nil {
		if n, err := strconv.ParseInt(m[1], 10, 64); err == nil {
			wait = ratePause(n)
		} else if at, err := time.Parse("Mon, 2 Jan 2006 15:04:05 MST", m[2]); err == nil {
			wait = at.Sub(g.now())
		}
	} else if ms, err := strconv.ParseInt(h.Get("X-RateLimit-Reset"), 10, 64); err == nil {
		wait = time.UnixMilli(ms).Sub(g.now())
	}
	if wait <= 0 {
		return constants.MailgunRatePause
	}
	return min(max(wait, constants.RateLimitDefaultPause), constants.RateLimitMaxPause)
}

type logsRequest struct {
	Duration   string `json:"duration"`
	Filter     any    `json:"filter"`
	Pagination any    `json:"pagination"`
}

type logsAnswer struct {
	Items []struct {
		Event    string `json:"event"`
		Severity string `json:"severity"`
		Reason   string `json:"reason"`
		Message  struct {
			Headers map[string]any `json:"headers"`
		} `json:"message"`
	} `json:"items"`
}

// Status reads the message's events from Mailgun's logs, which need a key that may read them.
func (g *Mailgun) Status(ctx context.Context, providerID string) (DeliveryStatus, error) {
	type obj = map[string]any
	payload, err := json.Marshal(logsRequest{
		Duration: fmt.Sprintf("%dd", constants.MailgunLogsWindow/(24*time.Hour)),
		Filter: obj{"AND": []obj{{"attribute": "message_id", "comparator": "=",
			"values": []obj{{"label": providerID, "value": providerID}}}}},
		Pagination: obj{"limit": constants.MailgunLogsLimit},
	})
	if err != nil {
		return Pending, errors.New("could not encode status request")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, g.baseURL+"/v1/analytics/logs", bytes.NewReader(payload))
	if err != nil {
		return Pending, errors.New("could not build status request")
	}
	req.SetBasicAuth("api", g.apiKey)
	req.Header.Set("Content-Type", "application/json")
	ans, failed := exchange(ctx, g.hc, req)
	if failed != nil {
		return Pending, errStatus(*failed)
	}
	if !ans.ok() {
		return Pending, fmt.Errorf("status http %d", ans.status)
	}
	var out logsAnswer
	if json.Unmarshal(ans.body, &out) != nil {
		return Pending, errors.New("status response not json")
	}
	status := Pending
	for _, it := range out.Items {
		// The filter is Mailgun's to honour; another message's event must never settle this one.
		if id, _ := it.Message.Headers["message-id"].(string); strings.Trim(id, "<> ") != providerID {
			continue
		}
		if s := mapEvent(it.Event, it.Severity, it.Reason); rank(s) > rank(status) {
			status = s
		}
	}
	return status, nil
}

func mapEvent(event, severity, reason string) DeliveryStatus {
	switch event {
	case "delivered":
		return Delivered
	case "complained":
		return Complained
	case "rejected":
		return Rejected
	case "failed":
		switch {
		case severity != "permanent":
			return Pending
		case strings.HasPrefix(reason, "suppress-"):
			return Rejected
		}
		return Bounced
	}
	return Pending
}

// rank orders one message's events: a complaint follows its delivery, and a bounce may follow it too.
func rank(s DeliveryStatus) int {
	switch s {
	case Pending:
		return 0
	case Delivered:
		return 1
	case Rejected, Bounced:
		return 2
	}
	return 3
}
