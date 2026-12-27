package service

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/netip"
	"slices"
	"strings"
	"time"

	"connectrpc.com/connect"
	"github.com/davcs86/homelab-tenant-kit/go/rpc"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/davcs86/commsgun/api/internal/constants"
	"github.com/davcs86/commsgun/api/internal/enqueue"
	"github.com/davcs86/commsgun/api/internal/model"
	"github.com/davcs86/commsgun/api/internal/store"
	apiv1 "github.com/davcs86/commsgun/gen/commsgun/v1"
)

// The legacy admin API's error names (admin/handler.go, admin/probe.go), now the Connect message of each refusal.
const (
	errInvalidRange   = "invalid_range"
	errRangeTooLong   = "range_too_long"
	errInvalidChannel = "invalid_channel"
	errInvalidState   = "invalid_state"
	errInvalidCursor  = "invalid_cursor"
	errFilterTooLong  = "filter_too_long"
	errNotFound       = "not_found"
	errUnavailable    = "unavailable"

	errProbeAppMissing    = "probe_app_missing"
	errProviderRequired   = "provider_required"
	errProviderMismatch   = "provider_mismatch"
	errProbeInternal      = "internal"
	probeApp              = "ops"
	probeSubject          = "commsgun probe"
	probeText             = "Hello world"
	probeNamespace        = "probe"
	headerForwardedFor    = "X-Forwarded-For"
	headerIdempotencyKeys = enqueue.HeaderIdempotencyKey
)

// runtime is Open's runtime, or the refusal every admin RPC answers before Open: serve opens the service before any
// listener starts, so only a test meets it.
func (s *Service) runtime() (*Runtime, error) {
	if s.rt == nil {
		return nil, rpc.Refuse(connect.CodeUnavailable, errUnavailable)
	}
	return s.rt, nil
}

// fail maps a store error as the legacy admin API did: a bad cursor is the caller's, a missing row not_found, a busy
// store unavailable with a retry delay; anything else is logged and opaque.
func (s *Service) fail(ctx context.Context, op string, err error) error {
	switch {
	case errors.Is(err, store.ErrBadCursor):
		return rpc.Refuse(connect.CodeInvalidArgument, errInvalidCursor, rpc.WithField("cursor"))
	case errors.Is(err, store.ErrNotFound):
		return rpc.Refuse(connect.CodeNotFound, errNotFound)
	case errors.Is(err, store.ErrBusy):
		return rpc.Refuse(connect.CodeUnavailable, errUnavailable, rpc.WithRetryAfter(constants.RetryAfterBusy))
	}
	return s.internal(ctx, op, err)
}

// filter is the legacy query filter: to defaults to now and from to AdminDefaultRange before it; the range must be
// positive and at most AdminMaxRange; channel and state must be known; each text filter is at most AdminFilterMaxLen.
func filter(f *apiv1.MessageFilter, now time.Time) (store.Filter, error) {
	var out store.Filter
	out.To = now.UTC()
	if f.GetTo() != nil {
		out.To = f.GetTo().AsTime().UTC()
	}
	out.From = out.To.Add(-constants.AdminDefaultRange)
	if f.GetFrom() != nil {
		out.From = f.GetFrom().AsTime().UTC()
	}
	if !out.From.Before(out.To) {
		return out, rpc.Refuse(connect.CodeInvalidArgument, errInvalidRange, rpc.WithField("filter.from"))
	}
	if out.To.Sub(out.From) > constants.AdminMaxRange {
		return out, rpc.Refuse(connect.CodeInvalidArgument, errRangeTooLong, rpc.WithField("filter.from"))
	}
	out.Channel, out.App, out.State = f.GetChannel(), f.GetApp(), f.GetState()
	out.ErrorType, out.Recipient, out.Sender = f.GetErrorType(), f.GetRecipient(), f.GetSender()
	if out.Channel != "" && !model.Channel(out.Channel).Valid() {
		return out, rpc.Refuse(connect.CodeInvalidArgument, errInvalidChannel, rpc.WithField("filter.channel"))
	}
	if out.State != "" && !model.State(out.State).Valid() {
		return out, rpc.Refuse(connect.CodeInvalidArgument, errInvalidState, rpc.WithField("filter.state"))
	}
	for _, t := range []struct{ field, v string }{{"app", out.App}, {"error_type", out.ErrorType}, {"recipient", out.Recipient}, {"sender", out.Sender}} {
		if len(t.v) > constants.AdminFilterMaxLen {
			return out, rpc.Refuse(connect.CodeInvalidArgument, errFilterTooLong, rpc.WithField("filter."+t.field))
		}
	}
	return out, nil
}

func ts(t time.Time) *timestamppb.Timestamp { return timestamppb.New(t) }

func tsp(t *time.Time) *timestamppb.Timestamp {
	if t == nil {
		return nil
	}
	return timestamppb.New(*t)
}

func errType(e *model.ErrorType) *string {
	if e == nil {
		return nil
	}
	v := string(*e)
	return &v
}

func (s *Service) GetStats(ctx context.Context, req *connect.Request[apiv1.GetStatsRequest]) (*connect.Response[apiv1.GetStatsResponse], error) {
	rt, err := s.runtime()
	if err != nil {
		return nil, err
	}
	now := rt.Clock.Now()
	f, err := filter(req.Msg.GetFilter(), now)
	if err != nil {
		return nil, err
	}
	st, err := rt.Store.Stats(ctx, f, now)
	if err != nil {
		return nil, s.fail(ctx, "stats", err)
	}
	t := st.Totals
	out := &apiv1.GetStatsResponse{From: ts(st.From), To: ts(st.To), BucketSeconds: st.BucketSeconds, Totals: &apiv1.Totals{
		Enqueued: int64(t.Enqueued), Sent: int64(t.Sent), Delivered: int64(t.Delivered), Bounced: int64(t.Bounced),
		Complained: int64(t.Complained), Failed: int64(t.Failed), Expired: int64(t.Expired), Retries: int64(t.Retries),
		QueuedNow: int64(t.QueuedNow)}}
	for _, p := range st.Series {
		out.Series = append(out.Series, &apiv1.SeriesPoint{T: ts(p.T), Enqueued: int64(p.Enqueued), Sent: int64(p.Sent),
			Delivered: int64(p.Delivered), Bounced: int64(p.Bounced), Complained: int64(p.Complained), Failed: int64(p.Failed),
			Expired: int64(p.Expired), Retries: int64(p.Retries)})
	}
	for _, c := range st.ByErrorType {
		out.ByErrorType = append(out.ByErrorType, &apiv1.Count{Key: c.ErrorType, Count: int64(c.Count)})
	}
	for _, c := range st.ByApp {
		out.ByApp = append(out.ByApp, &apiv1.Count{Key: c.App, Count: int64(c.Count)})
	}
	for _, c := range st.ByChannel {
		out.ByChannel = append(out.ByChannel, &apiv1.Count{Key: c.Channel, Count: int64(c.Count)})
	}
	return connect.NewResponse(out), nil
}

func message(m model.Message) *apiv1.Message {
	return &apiv1.Message{Id: m.ID, RequestId: m.RequestID, App: m.App, Channel: string(m.Channel), Recipient: m.Recipient,
		Sender: m.Sender, State: string(m.State), HoldReason: m.HoldReason, Attempts: int64(m.Attempts),
		ErrorType: errType(m.ErrorType), Provider: m.Provider, ProviderMessageId: m.ProviderMessageID,
		BodyBytes: int64(m.BodyBytes), CreatedAt: ts(m.CreatedAt), SentAt: tsp(m.SentAt), FinalAt: tsp(m.FinalAt),
		ExpiresAt: ts(m.ExpiresAt), NextAttemptAt: tsp(m.NextAttemptAt), SourceIp: m.SourceIP, ProviderLabel: m.ProviderLabel}
}

func (s *Service) ListMessages(ctx context.Context, req *connect.Request[apiv1.ListMessagesRequest]) (*connect.Response[apiv1.ListMessagesResponse], error) {
	rt, err := s.runtime()
	if err != nil {
		return nil, err
	}
	f, err := filter(req.Msg.GetFilter(), rt.Clock.Now())
	if err != nil {
		return nil, err
	}
	items, next, err := rt.Store.ListMessages(ctx, f, req.Msg.GetCursor(), constants.AdminPageSize)
	if err != nil {
		return nil, s.fail(ctx, "list messages", err)
	}
	out := &apiv1.ListMessagesResponse{NextCursor: next}
	for _, m := range items {
		out.Items = append(out.Items, message(m))
	}
	return connect.NewResponse(out), nil
}

func (s *Service) GetMessage(ctx context.Context, req *connect.Request[apiv1.GetMessageRequest]) (*connect.Response[apiv1.GetMessageResponse], error) {
	rt, err := s.runtime()
	if err != nil {
		return nil, err
	}
	m, attempts, err := rt.Store.GetMessage(ctx, req.Msg.GetId())
	if err != nil {
		return nil, s.fail(ctx, "get message", err)
	}
	out := &apiv1.GetMessageResponse{Message: message(m)}
	for _, a := range attempts {
		pa := &apiv1.Attempt{N: int64(a.N), StartedAt: ts(a.StartedAt), DurationMs: a.DurationMS, Outcome: string(a.Outcome),
			ErrorType: errType(a.ErrorType), ProviderError: a.ProviderError, Message: a.Message, Provider: a.Provider, ProviderLabel: a.ProviderLabel}
		if a.ProviderStatus != nil {
			v := int64(*a.ProviderStatus)
			pa.ProviderStatus = &v
		}
		out.Attempts = append(out.Attempts, pa)
	}
	return connect.NewResponse(out), nil
}

func (s *Service) GetFacets(ctx context.Context, _ *connect.Request[apiv1.GetFacetsRequest]) (*connect.Response[apiv1.GetFacetsResponse], error) {
	rt, err := s.runtime()
	if err != nil {
		return nil, err
	}
	f, err := rt.Store.Facets(ctx)
	if err != nil {
		return nil, s.fail(ctx, "facets", err)
	}
	return connect.NewResponse(&apiv1.GetFacetsResponse{Apps: f.Apps, Senders: f.Senders, ErrorTypes: f.ErrorTypes,
		Channels: f.Channels, States: f.States}), nil
}

func (s *Service) GetOverview(ctx context.Context, _ *connect.Request[apiv1.GetOverviewRequest]) (*connect.Response[apiv1.GetOverviewResponse], error) {
	rt, err := s.runtime()
	if err != nil {
		return nil, err
	}
	ov, err := rt.Store.Overview(ctx, rt.Clock.Now())
	if err != nil {
		return nil, s.fail(ctx, "overview", err)
	}
	out := &apiv1.GetOverviewResponse{QueueDepth: int64(ov.QueueDepth), OldestWaitingAt: tsp(ov.OldestWaitingAt)}
	window := func(u store.WindowUsage) *apiv1.DayUsage {
		return &apiv1.DayUsage{Used: int64(u.Used), Limit: int64(u.Limit), ResetsAt: ts(u.ResetsAt)}
	}
	for _, p := range ov.Providers {
		ps := &apiv1.ProviderStatus{Channel: string(p.Channel), Minute: &apiv1.Usage{Used: int64(p.Minute.Used), Limit: int64(p.Minute.Limit)},
			Day: window(p.Day), Month: window(p.Month), PausedUntil: tsp(p.PausedUntil), PauseReason: p.PauseReason, Held: int64(p.Held)}
		if p.Provider != nil {
			ps.Name, ps.Id, ps.Label, ps.Enabled = &p.Provider.Type, p.Provider.ID, p.Provider.Label, p.Provider.Enabled
			if !rt.Pool.Usable(*p.Provider) {
				reason := pauseCredential
				ps.PausedUntil, ps.PauseReason = nil, &reason
			}
		}
		out.Providers = append(out.Providers, ps)
	}
	return connect.NewResponse(out), nil
}

func (s *Service) ListProbes(ctx context.Context, _ *connect.Request[apiv1.ListProbesRequest]) (*connect.Response[apiv1.ListProbesResponse], error) {
	rt, err := s.runtime()
	if err != nil {
		return nil, err
	}
	app, available := rt.Config.Apps[probeApp]
	out := &apiv1.ListProbesResponse{App: probeApp, Available: available}
	if available {
		for _, ch := range model.Channels() {
			cc, enabled := app.Channels[ch]
			pc := &apiv1.ProbeChannel{Channel: string(ch), Enabled: enabled}
			providers, err := rt.Store.EnabledProviders(ctx, ch)
			if err != nil {
				return nil, s.fail(ctx, "probe providers", err)
			}
			for i, p := range providers {
				if i == 0 {
					pc.Provider = &p.ID
				}
				pc.ProviderLabels = append(pc.ProviderLabels, p.Label)
			}
			if cc.DefaultSender != nil {
				pc.Sender = &cc.DefaultSender.Raw
			}
			out.Channels = append(out.Channels, pc)
		}
	}
	return connect.NewResponse(out), nil
}

// probeMessage uses the enqueue contract's field names; it is the body Submit validates and hashes.
type probeMessage struct {
	Channel string   `json:"channel"`
	To      []string `json:"to"`
	Subject string   `json:"subject,omitempty"`
	Text    string   `json:"text,omitempty"`
	Body    string   `json:"body,omitempty"`
}

// sourceIP is X-Forwarded-For's first address, as the UI server forwards the browser's, else the peer's host.
func sourceIP(h http.Header, peer string) string {
	first, _, _ := strings.Cut(h.Get(headerForwardedFor), ",")
	if a, err := netip.ParseAddr(strings.TrimSpace(first)); err == nil {
		return a.String()
	}
	host, _, err := net.SplitHostPort(peer)
	if err != nil {
		return peer
	}
	return host
}

// submitRefusal is Submit's failure as the legacy probe answered it, by HTTP status: 422 with its field, 429 with its
// window and delay, 503 with its delay, 403, 409 and 413 refused by name, anything else internal.
func submitRefusal(f *enqueue.Failure) error {
	switch f.Status {
	case http.StatusUnprocessableEntity, http.StatusBadRequest:
		return rpc.Refuse(connect.CodeInvalidArgument, f.Code, rpc.WithField(f.Field))
	case http.StatusTooManyRequests:
		return rpc.Refuse(connect.CodeResourceExhausted, f.Code, rpc.WithQuota(f.Window), rpc.WithRetryAfter(f.RetryAfter))
	case http.StatusServiceUnavailable:
		return rpc.Refuse(connect.CodeUnavailable, f.Code, rpc.WithRetryAfter(f.RetryAfter))
	case http.StatusConflict:
		return rpc.Refuse(connect.CodeFailedPrecondition, f.Code)
	case http.StatusForbidden:
		return rpc.Refuse(connect.CodePermissionDenied, f.Code)
	case http.StatusRequestEntityTooLarge:
		return rpc.Refuse(connect.CodeInvalidArgument, f.Code)
	}
	return rpc.Refuse(connect.CodeInternal, errProbeInternal)
}

// SendProbe keeps the legacy probe: app ops, namespace probe, the caller's Idempotency-Key, today's error names. It
// logs only the outcome, the channel and the request id; a store failure adds its cause class.
func (s *Service) SendProbe(ctx context.Context, req *connect.Request[apiv1.SendProbeRequest]) (*connect.Response[apiv1.SendProbeResponse], error) {
	rt, err := s.runtime()
	if err != nil {
		return nil, err
	}
	ch := model.Channel(req.Msg.GetChannel())
	if !ch.Valid() {
		s.log.InfoContext(ctx, "probe", "status", errInvalidChannel)
		return nil, rpc.Refuse(connect.CodeInvalidArgument, errInvalidChannel, rpc.WithField("channel"))
	}
	refuse := func(err error, status string) error {
		s.log.InfoContext(ctx, "probe", "status", status, "channel", string(ch))
		return err
	}
	app, ok := rt.Config.Apps[probeApp]
	if !ok {
		return nil, refuse(rpc.Refuse(connect.CodeFailedPrecondition, errProbeAppMissing), errProbeAppMissing)
	}
	exp := req.Msg.GetExpectedProvider()
	if exp == nil {
		return nil, refuse(rpc.Refuse(connect.CodeInvalidArgument, errProviderRequired, rpc.WithField("expected_provider")), errProviderRequired)
	}
	providers, err := rt.Store.EnabledProviders(ctx, ch)
	if err != nil {
		return nil, s.fail(ctx, "probe providers", err)
	}
	if exp.Name == nil && len(providers) > 0 ||
		exp.Name != nil && !slices.ContainsFunc(providers, func(p store.Provider) bool { return p.ID == *exp.Name }) {
		return nil, refuse(rpc.Refuse(connect.CodeFailedPrecondition, errProviderMismatch), errProviderMismatch)
	}
	msg := probeMessage{Channel: string(ch), To: []string{req.Msg.GetTo()}}
	if ch == model.ChannelEmail {
		msg.Subject, msg.Text = probeSubject, probeText
	} else {
		msg.Body = probeText
	}
	body, err := json.Marshal(msg)
	if err != nil {
		return nil, s.internal(ctx, "probe body", err)
	}
	res, fail := enqueue.SubmitNamespaced(ctx, rt.Store, rt.Clock.Now(), &app, probeNamespace,
		req.Header().Get(headerIdempotencyKeys), body, sourceIP(req.Header(), req.Peer().Addr))
	if fail != nil {
		if fail.Cause != "" {
			s.log.ErrorContext(ctx, "probe store failure", "cause", fail.Cause)
		}
		return nil, refuse(submitRefusal(fail), fail.Code)
	}
	s.log.InfoContext(ctx, "probe", "status", "accepted", "channel", string(ch), "request_id", res.Result.RequestID,
		"duplicate", res.Result.Duplicate)
	return connect.NewResponse(&apiv1.SendProbeResponse{RequestId: res.Result.RequestID, MessageIds: res.Result.MessageIDs,
		Duplicate: res.Result.Duplicate, Held: res.Held}), nil
}
