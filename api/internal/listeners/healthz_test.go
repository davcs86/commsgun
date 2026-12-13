package listeners_test

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/davcs86/commsgun/api/internal/clock"
	"github.com/davcs86/commsgun/api/internal/constants"
	"github.com/davcs86/commsgun/api/internal/listeners"
	"github.com/davcs86/commsgun/api/internal/model"
	"github.com/davcs86/commsgun/api/internal/provider"
	"github.com/davcs86/commsgun/api/internal/service"
	"github.com/davcs86/commsgun/api/internal/service/servicetest"
	"github.com/davcs86/commsgun/api/internal/worker"
)

// TestEnqueueHealthzReportsAStaleWorker: 9200's /healthz answers 200 after a tick and, once the last tick is older than
// constants.WorkerFresh (30 s), 503 naming the worker, byte for byte as the legacy process did.
func TestEnqueueHealthzReportsAStaleWorker(t *testing.T) {
	clk := clock.NewFake(time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC))
	o, err := servicetest.Open(t.TempDir(), env(nil), nil, service.Options{Clock: clk,
		Providers: map[worker.InstanceKey]provider.Provider{{Channel: model.ChannelEmail, ID: "fake"}: provider.NewFake()}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { o.Close() })
	rt := o.Service.Runtime()
	h := listeners.EnqueueHandler(rt, slog.New(slog.NewJSONHandler(io.Discard, nil)))
	healthz := func() (int, string) {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
		return rec.Code, rec.Body.String()
	}
	if err := rt.Worker.Tick(context.Background()); err != nil {
		t.Fatal(err)
	}
	if code, body := healthz(); code != http.StatusOK || body != "{\"status\":\"ok\"}\n" {
		t.Errorf("after a tick: %d %q, want 200 {\"status\":\"ok\"}", code, body)
	}
	clk.Advance(constants.WorkerFresh + time.Second)
	if code, body := healthz(); code != http.StatusServiceUnavailable || body != "{\"reason\":\"worker\",\"status\":\"unavailable\"}\n" {
		t.Errorf("%v after the last tick: %d %q, want 503 naming the worker", constants.WorkerFresh+time.Second, code, body)
	}
}
