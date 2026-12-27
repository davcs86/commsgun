package enqueue

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"time"

	"github.com/davcs86/commsgun/api/internal/config"
	"github.com/davcs86/commsgun/api/internal/constants"
	"github.com/davcs86/commsgun/api/internal/model"
	"github.com/davcs86/commsgun/api/internal/store"
)

// Outcome's Channel and Recipients stay zero for an idempotent repeat; Held is always set.
type Outcome struct {
	Result     store.EnqueueResult
	Channel    model.Channel
	Recipients int
	Held       bool
}

// Failure is rendered by the caller; Code is the JSON "error" value and never carries request data.
type Failure struct {
	Status     int
	Code       string
	Field      string
	Window     string
	RetryAfter time.Duration
	Cause      string // set only on a 500: an enumerated class, never error text (Rule 4)
}

func unprocessable(code, field string) *Failure {
	return &Failure{Status: http.StatusUnprocessableEntity, Code: code, Field: field}
}

// namespaceSep is outside keyPattern, so a namespaced key can never equal a caller-supplied one.
const namespaceSep = "/"

// Submit is the only path into the queue: idempotency, validation, channel check and limits.
func Submit(ctx context.Context, st Enqueuer, now time.Time,
	app *config.App, key string, body []byte, sourceIP string) (Outcome, *Failure) {
	return SubmitNamespaced(ctx, st, now, app, "", key, body, sourceIP)
}

// SubmitNamespaced validates key by the caller-facing rules, then stores it under namespace.
func SubmitNamespaced(ctx context.Context, st Enqueuer, now time.Time,
	app *config.App, namespace, key string, body []byte, sourceIP string) (Outcome, *Failure) {
	return SubmitWindowed(ctx, st, now, app, namespace, key, body, sourceIP, 0)
}

// SubmitWindowed is SubmitNamespaced; a window > 0 sets expires_at to now+window after hashing,
// so it never changes the request hash. window must not exceed MaxSendWindow (API-10).
func SubmitWindowed(ctx context.Context, st Enqueuer, now time.Time,
	app *config.App, namespace, key string, body []byte, sourceIP string, window time.Duration) (Outcome, *Failure) {
	var out Outcome
	switch {
	case key == "":
		return out, unprocessable(errKeyRequired, HeaderIdempotencyKey)
	case len(key) > constants.IdempotencyKeyMaxLen || !keyPattern.MatchString(key):
		return out, unprocessable(errInvalidKey, HeaderIdempotencyKey)
	}
	if namespace != "" {
		key = namespace + namespaceSep + key
	}

	req, hash, verr := parse(body)
	if verr != nil {
		return out, unprocessable(verr.Message, verr.Field)
	}
	// The worker decides at the send; until then the message carries the provider next in turn.
	next, err := st.NextProvider(ctx, model.Channel(req.Channel))
	if err != nil {
		return out, storeFailure(err)
	}
	out.Held = next == ""

	prev, res, found, err := st.LookupRequest(ctx, app.ID, key)
	if err != nil {
		return out, storeFailure(err)
	}
	if found {
		if prev != hash {
			return out, &Failure{Status: http.StatusConflict, Code: CodeIdempotencyConflict}
		}
		out.Result = res
		return out, nil
	}

	in, verr := validateRequest(app, &req, hash, now)
	if verr != nil {
		return out, unprocessable(verr.Message, verr.Field)
	}
	if window > 0 {
		in.ExpiresAt = now.Add(window)
	}
	out.Channel, out.Recipients = in.Channel, len(in.Recipients)
	cc, enabled := app.Channels[in.Channel]
	if !enabled {
		return out, &Failure{Status: http.StatusForbidden, Code: CodeChannelNotAllowed}
	}

	in.IdempotencyKey = key
	in.SourceIP = sourceIP
	in.PerMinute, in.PerDay = cc.PerMinute, cc.PerDay
	in.Provider, in.Held = next, out.Held

	if out.Result, err = st.Enqueue(ctx, now, *in); err != nil {
		return out, storeFailure(err)
	}
	return out, nil
}

func storeFailure(err error) *Failure {
	var rl *store.RateLimitedError
	switch {
	case errors.Is(err, store.ErrIdempotencyConflict):
		return &Failure{Status: http.StatusConflict, Code: CodeIdempotencyConflict}
	case errors.As(err, &rl):
		return &Failure{Status: http.StatusTooManyRequests, Code: errRateLimited, Window: rl.Window, RetryAfter: rl.RetryAfter}
	case errors.Is(err, store.ErrQueueFull), errors.Is(err, store.ErrBusy):
		return &Failure{Status: http.StatusServiceUnavailable, Code: errUnavailable, RetryAfter: constants.RetryAfterBusy}
	default:
		return &Failure{Status: http.StatusInternalServerError, Code: errInternal, Cause: causeClass(err)}
	}
}

// causeClass names err without its text: a context error, else the Go type of the innermost wrapped error.
func causeClass(err error) string {
	switch {
	case errors.Is(err, context.Canceled):
		return "context_canceled"
	case errors.Is(err, context.DeadlineExceeded):
		return "context_deadline_exceeded"
	}
	for u := errors.Unwrap(err); u != nil; u = errors.Unwrap(err) {
		err = u
	}
	return fmt.Sprintf("%T", err)
}

// SourceIP prefers the first X-Forwarded-For address, which the reverse proxy sets.
func SourceIP(r *http.Request) string {
	first, _, _ := strings.Cut(r.Header.Get("X-Forwarded-For"), ",")
	if a, err := netip.ParseAddr(strings.TrimSpace(first)); err == nil {
		return a.String()
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// WriteFailure renders f the same way on every listener.
func WriteFailure(w http.ResponseWriter, f *Failure) {
	body := map[string]string{"error": f.Code}
	switch f.Status {
	case http.StatusUnprocessableEntity:
		body["field"] = f.Field
	case http.StatusTooManyRequests:
		body["window"] = f.Window
		w.Header().Set("Retry-After", RetryAfterSeconds(f.RetryAfter))
	case http.StatusServiceUnavailable:
		w.Header().Set("Retry-After", RetryAfterSeconds(f.RetryAfter))
	}
	writeJSON(w, f.Status, body)
}
