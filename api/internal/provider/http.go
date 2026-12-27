package provider

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptrace"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/davcs86/commsgun/api/internal/constants"
	"github.com/davcs86/commsgun/api/internal/model"
)

// answer is a provider's whole response; body is nil when it is longer than ProviderResponseMaxBytes.
type answer struct {
	status int
	header http.Header
	body   []byte
}

func (a answer) ok() bool { return a.status >= 200 && a.status < 300 }

// exchange sends req and reads its answer. Without an answer it returns the send's result: unsure once the request
// went out, since the provider may have acted on it.
func exchange(ctx context.Context, hc *http.Client, req *http.Request) (answer, *SendResult) {
	var sent atomic.Bool
	req = req.WithContext(httptrace.WithClientTrace(req.Context(), &httptrace.ClientTrace{WroteHeaders: func() { sent.Store(true) }}))
	resp, err := hc.Do(req)
	if err != nil {
		if isTimeout(ctx, err) {
			return answer{}, &SendResult{Outcome: Retryable, ErrorType: model.ErrTimeout, Message: "request timed out", Unsure: sent.Load()}
		}
		return answer{}, &SendResult{Outcome: Retryable, ErrorType: model.ErrNetwork, Message: "network error", Unsure: sent.Load()}
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, constants.ProviderResponseMaxBytes+1))
	if err != nil {
		if isTimeout(ctx, err) {
			return answer{}, &SendResult{Outcome: Retryable, ErrorType: model.ErrTimeout, Status: resp.StatusCode, Message: "response timed out", Unsure: true}
		}
		return answer{}, &SendResult{Outcome: Retryable, ErrorType: model.ErrNetwork, Status: resp.StatusCode, Message: "network error reading response", Unsure: true}
	}
	if len(raw) > constants.ProviderResponseMaxBytes {
		raw = nil
	}
	return answer{resp.StatusCode, resp.Header, raw}, nil
}

// noID is a 2xx that names no message: probably accepted, but nothing proves it.
func noID(status int) SendResult {
	return SendResult{Outcome: Retryable, ErrorType: model.ErrProviderUnavailable, Status: status, Message: "2xx response without an id", Unsure: true}
}

// unavailable is a 408 or 5xx; a gateway's 502 or 504 does not say what the provider behind it did.
func unavailable(status int) SendResult {
	return SendResult{Outcome: Retryable, ErrorType: model.ErrProviderUnavailable,
		Unsure: status == http.StatusBadGateway || status == http.StatusGatewayTimeout}
}

func errStatus(failed SendResult) error {
	if failed.Status != 0 {
		return errors.New("status response unreadable")
	}
	return errors.New("status request failed")
}

func parseRetryAfter(v string) time.Duration {
	n, err := strconv.ParseInt(strings.TrimSpace(v), 10, 64)
	if err != nil || n <= 0 {
		return constants.RateLimitDefaultPause
	}
	return ratePause(n)
}

// ratePause is seconds as a pause, at most RateLimitMaxPause.
func ratePause(seconds int64) time.Duration {
	if seconds > int64(constants.RateLimitMaxPause/time.Second) {
		return constants.RateLimitMaxPause
	}
	return time.Duration(seconds) * time.Second
}

func isTimeout(ctx context.Context, err error) bool {
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return true
	}
	var ne net.Error
	return errors.As(err, &ne) && ne.Timeout()
}
