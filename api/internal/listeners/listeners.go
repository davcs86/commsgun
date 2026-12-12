// Package listeners holds commsgun's own listeners, which serve starts after migrations beside the kit's.
package listeners

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"

	"github.com/davcs86/homelab-tenant-kit/go/app"

	"github.com/davcs86/commsgun/api/internal/constants"
	"github.com/davcs86/commsgun/api/internal/enqueue"
	"github.com/davcs86/commsgun/api/internal/health"
	"github.com/davcs86/commsgun/api/internal/service"
	"github.com/davcs86/commsgun/api/internal/submission"
)

// List returns the listeners serve starts: their names and ports must equal tenantkit.yaml's listeners, or serve
// refuses to start. Both serve from the runtime tasks.List opened: enqueue on 9200 (K1-K6) and SMTP submission on 9203
// (K7), which serve leaves off while SMTP_ADDR is unset. It reads the SMTP TLS files here, so a bad pair refuses
// start-up before any server starts.
func List(svc *service.Service, d app.Deps) ([]app.Listener, error) {
	smtp, err := SMTP(svc, d.Getenv, d.Log)
	if err != nil {
		return nil, err
	}
	return []app.Listener{
		{Name: "enqueue", Port: 9200, Serve: Enqueue(svc, d.Log)},
		{Name: "smtp", Port: 9203, Serve: smtp},
	}, nil
}

// runtime is what tasks.List opened; serve opens it before any listener starts.
func runtime(svc *service.Service) (*service.Runtime, error) {
	if rt := svc.Runtime(); rt != nil {
		return rt, nil
	}
	return nil, errors.New("listeners: the service is not open; tasks.List opens it")
}

// errNotFound is 9200's answer to any other path.
const errNotFound = `{"error":"not_found"}` + "\n"

// NotFound answers a path 9200 does not serve.
func NotFound(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNotFound)
	_, _ = io.WriteString(w, errNotFound)
}

// EnqueueHandler is 9200's routes: the enqueue endpoint, the two health answers, and NotFound for the rest.
func EnqueueHandler(rt *service.Runtime, log *slog.Logger) http.Handler {
	hh := health.Handler(rt.Store, rt.Worker.LastTick, rt.Clock, rt.Config.Providers)
	mux := http.NewServeMux()
	mux.Handle("/v1/messages", enqueue.NewHandler(rt.Config, rt.Store, rt.Clock, log))
	mux.Handle("/healthz", hh)
	mux.Handle("/healthz/backlog", hh)
	mux.HandleFunc("/", NotFound)
	return mux
}

// Enqueue serves EnqueueHandler with commsgun's own timeouts, which the kit's HTTP listeners do not set.
func Enqueue(svc *service.Service, log *slog.Logger) func(context.Context, net.Listener) error {
	return func(ctx context.Context, ln net.Listener) error {
		rt, err := runtime(svc)
		if err != nil {
			return err
		}
		srv := &http.Server{
			Handler:           EnqueueHandler(rt, log),
			ReadHeaderTimeout: constants.ReadHeaderTimeout,
			ReadTimeout:       constants.ReadTimeout,
			WriteTimeout:      constants.WriteTimeout,
		}
		return serveUntil(ctx, func() error { return srv.Serve(ln) }, srv.Shutdown, srv.Close, log, "http")
	}
}

// SMTP serves the submission listener with SMTP_TLS_CERT_FILE and SMTP_TLS_KEY_FILE, read here, once. While SMTP_ADDR
// is unset serve leaves the listener off and never calls it; config refuses the TLS files then.
func SMTP(svc *service.Service, getenv func(string) string, log *slog.Logger) (func(context.Context, net.Listener) error, error) {
	if getenv("SMTP_ADDR") == "" {
		return func(context.Context, net.Listener) error { return errors.New("smtp: SMTP_ADDR is unset") }, nil
	}
	cert, err := tls.LoadX509KeyPair(getenv("SMTP_TLS_CERT_FILE"), getenv("SMTP_TLS_KEY_FILE"))
	if err != nil {
		return nil, fmt.Errorf("SMTP_TLS_CERT_FILE, SMTP_TLS_KEY_FILE: %w", err)
	}
	return func(ctx context.Context, ln net.Listener) error {
		rt, err := runtime(svc)
		if err != nil {
			return err
		}
		srv := submission.NewServer(rt.Config, rt.Store, rt.Clock, log, &tls.Config{Certificates: []tls.Certificate{cert}})
		return serveUntil(ctx, func() error { return srv.Serve(ln) }, srv.Shutdown, srv.Close, log, "smtp")
	}, nil
}

// serveUntil runs serve until ctx ends, then shuts it down within constants.ShutdownTimeout, closing what is still
// open after that. A return of serve before then is the listener's failure.
func serveUntil(ctx context.Context, serve func() error, shutdown func(context.Context) error, closeNow func() error, log *slog.Logger, kind string) error {
	done := make(chan error, 1)
	go func() { done <- serve() }()
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
	}
	sctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), constants.ShutdownTimeout)
	defer cancel()
	err := shutdown(sctx)
	if err != nil {
		log.Warn(kind+" shutdown timed out; closing open connections", "timeout_ms", constants.ShutdownTimeout.Milliseconds())
		err = errors.Join(err, closeNow())
	}
	<-done
	return err
}
