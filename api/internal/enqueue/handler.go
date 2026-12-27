package enqueue

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"math"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/davcs86/commsgun/api/internal/clock"
	"github.com/davcs86/commsgun/api/internal/config"
	"github.com/davcs86/commsgun/api/internal/constants"
	"github.com/davcs86/commsgun/api/internal/model"
	"github.com/davcs86/commsgun/api/internal/store"
)

// HeaderIdempotencyKey is the request header carrying the caller's idempotency key on both listeners.
const HeaderIdempotencyKey = "Idempotency-Key"

// Failure and validation codes that other listeners map; the values are wire contract.
const (
	CodeChannelNotAllowed   = "channel_not_allowed"
	CodeIdempotencyConflict = "idempotency_conflict"
	CodeSenderNotAllowed    = "sender_not_allowed"
	CodeInvalidSubject      = "invalid_subject"
	CodeBodyRequired        = "body_required"
	CodeInvalidReplyTo      = "invalid_reply_to"
)

const (
	headerApp         = "X-Commsgun-App"
	bearerPrefix      = "bearer "
	contentTypeJSON   = "application/json"
	errUnauthorized   = "unauthorized"
	errUnavailable    = "unavailable"
	errRateLimited    = "rate_limited"
	errInternal       = "internal"
	errInvalidKey     = "invalid_idempotency_key"
	errKeyRequired    = "idempotency_key_required"
	errUnreadableBody = "invalid_json"
)

var keyPattern = regexp.MustCompile(`^[A-Za-z0-9._:-]+$`)

// Enqueuer is the one store method the handler needs.
type Enqueuer interface {
	Enqueue(ctx context.Context, now time.Time, in store.EnqueueInput) (store.EnqueueResult, error)
	LookupRequest(ctx context.Context, app, idempotencyKey string) (hash [32]byte, res store.EnqueueResult, found bool, err error)
	// NextProvider is "" when channel has no enabled provider.
	NextProvider(ctx context.Context, channel model.Channel) (string, error)
}

type handler struct {
	cfg  *config.Config
	st   Enqueuer
	clk  clock.Clock
	log  *slog.Logger
	gate chan struct{}
}

// NewHandler serves exactly POST /v1/messages.
func NewHandler(cfg *config.Config, st Enqueuer, clk clock.Clock, log *slog.Logger) http.Handler {
	return &handler{cfg: cfg, st: st, clk: clk, log: log, gate: make(chan struct{}, constants.EnqueueMaxConcurrent)}
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

// logInfo holds the only request facts that may reach the log.
type logInfo struct {
	app, channel, requestID string
	recipients              int
}

func (h *handler) ServeHTTP(rw http.ResponseWriter, r *http.Request) {
	start := h.clk.Now()
	w := &statusWriter{ResponseWriter: rw, status: http.StatusOK}
	var info logInfo
	select {
	case h.gate <- struct{}{}:
		defer func() { <-h.gate }()
		h.serve(w, r, start, &info)
	default:
		unavailable(w)
	}
	h.log.Info("enqueue", "status", w.status, "app", info.app, "channel", info.channel,
		"recipients", info.recipients, "request_id", info.requestID,
		"duration_ms", h.clk.Now().Sub(start).Milliseconds())
}

func (h *handler) serve(w *statusWriter, r *http.Request, now time.Time, info *logInfo) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, constants.MaxBodyBytes+1))
	if err != nil {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": errUnreadableBody})
		return
	}
	if len(body) > constants.MaxBodyBytes {
		w.WriteHeader(http.StatusRequestEntityTooLarge)
		return
	}

	appID := r.Header.Get(headerApp)
	app, ok := h.cfg.Authenticate(appID, bearer(r))
	if !ok || app.SMTPSubmission {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": errUnauthorized})
		return
	}
	info.app = app.ID

	out, fail := Submit(r.Context(), h.st, now, app, r.Header.Get(HeaderIdempotencyKey), body, SourceIP(r))
	info.channel, info.recipients, info.requestID = string(out.Channel), out.Recipients, out.Result.RequestID
	if fail != nil {
		if fail.Status == http.StatusInternalServerError {
			h.log.Error("enqueue store failure", "cause", fail.Cause, "request_id", info.requestID)
		}
		WriteFailure(w, fail)
		return
	}
	writeAccepted(w, out.Result)
}

func writeAccepted(w http.ResponseWriter, res store.EnqueueResult) {
	status := http.StatusAccepted
	if res.Duplicate {
		status = http.StatusOK
	}
	ids := res.MessageIDs
	if ids == nil {
		ids = []string{}
	}
	writeJSON(w, status, struct {
		RequestID  string   `json:"request_id"`
		MessageIDs []string `json:"message_ids"`
		Duplicate  bool     `json:"duplicate"`
	}{res.RequestID, ids, res.Duplicate})
}

// RetryAfterSeconds renders a Retry-After value; it rounds up and never advertises less than RetryAfterBusy.
func RetryAfterSeconds(d time.Duration) string {
	d = max(d, constants.RetryAfterBusy)
	return strconv.Itoa(int(math.Ceil(d.Seconds())))
}

func unavailable(w http.ResponseWriter) {
	w.Header().Set("Retry-After", RetryAfterSeconds(constants.RetryAfterBusy))
	writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": errUnavailable})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", contentTypeJSON)
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func bearer(r *http.Request) string {
	h := r.Header.Get("Authorization")
	if len(h) >= len(bearerPrefix) && strings.EqualFold(h[:len(bearerPrefix)], bearerPrefix) {
		return h[len(bearerPrefix):]
	}
	return ""
}
