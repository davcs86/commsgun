package golden

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"fmt"
	"io"
	"log/slog"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/emersion/go-smtp"

	"github.com/davcs86/commsgun/api/internal/clock"
	"github.com/davcs86/commsgun/api/internal/config"
	"github.com/davcs86/commsgun/api/internal/constants"
	"github.com/davcs86/commsgun/api/internal/enqueue"
	"github.com/davcs86/commsgun/api/internal/health"
	"github.com/davcs86/commsgun/api/internal/model"
	"github.com/davcs86/commsgun/api/internal/provider"
	"github.com/davcs86/commsgun/api/internal/store"
	"github.com/davcs86/commsgun/api/internal/submission"
	"github.com/davcs86/commsgun/api/internal/worker"
)

// Options lets the replay test in package main serve its own notFound instead of NotFoundReplica.
type Options struct {
	NotFound http.HandlerFunc
}

// NotFoundReplica is main.go's notFound (cmd/commsgun-api/main.go:35,189-193), which package main does not export.
func NotFoundReplica(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNotFound)
	_, _ = io.WriteString(w, `{"error":"not_found"}`+"\n")
}

// harness is one case's process: a fresh store under a temp dir, the fake clock at T0, the enqueue listener wired
// as main.go:92-97, the SMTP listener as main.go:121, and a worker whose Resend client points at a stand-in.
type harness struct {
	dir       string
	clk       *clock.Fake
	st        *store.Store
	stClosed  bool
	w         *worker.Worker
	enqAddr   string
	smtpAddr  string
	roots     *x509.CertPool
	resend    *ResendStub
	resendSrv *httptest.Server
	httpSrv   *http.Server
	smtpSrv   *smtp.Server
	held      []net.Conn
	serveDone sync.WaitGroup
}

func start(opts Options) (h *harness, err error) {
	h = &harness{clk: clock.NewFake(T0)}
	defer func() {
		if err != nil {
			h.close()
		}
	}()
	if h.dir, err = os.MkdirTemp("", "commsgun-golden-"); err != nil {
		return h, err
	}
	cfg, err := config.Load(env)
	if err != nil {
		return h, err
	}
	if h.st, err = store.Open(h.dir); err != nil {
		return h, err
	}
	if err = h.st.ClearWindowPauses(context.Background()); err != nil {
		return h, err
	}
	log := slog.New(slog.NewJSONHandler(io.Discard, nil))

	h.resend = &ResendStub{}
	h.resendSrv = httptest.NewServer(h.resend)
	hc := &http.Client{Timeout: constants.HTTPClientTimeout}
	email := cfg.Providers[model.ChannelEmail]
	providers := map[worker.InstanceKey]provider.Provider{
		{Channel: model.ChannelEmail, ID: email.ID}: provider.NewResend(cfg.ResendAPIKey, hc, h.resendSrv.URL),
	}
	// Backoff's jitter draws from rnd; a fixed 0.5 is no jitter.
	if h.w, err = worker.New(h.st, providers, cfg, h.clk, log, func() float64 { return 0.5 }); err != nil {
		return h, err
	}

	notFound := opts.NotFound
	if notFound == nil {
		notFound = NotFoundReplica
	}
	hh := health.Handler(h.st, h.w.LastTick, h.clk, cfg.Providers)
	mux := http.NewServeMux()
	mux.Handle("/v1/messages", enqueue.NewHandler(cfg, h.st, h.clk, log))
	mux.Handle("/healthz", hh)
	mux.Handle("/healthz/backlog", hh)
	mux.HandleFunc("/", notFound)
	h.httpSrv = &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: constants.ReadHeaderTimeout,
		ReadTimeout:       constants.ReadTimeout,
		WriteTimeout:      constants.WriteTimeout,
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return h, err
	}
	h.enqAddr = ln.Addr().String()
	h.serveDone.Add(1)
	go func() { defer h.serveDone.Done(); _ = h.httpSrv.Serve(ln) }()

	cert, roots, err := newPKI()
	if err != nil {
		return h, err
	}
	h.roots = roots
	h.smtpSrv = submission.NewServer(cfg, h.st, h.clk, log, &tls.Config{Certificates: []tls.Certificate{cert}})
	sln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return h, err
	}
	h.smtpAddr = sln.Addr().String()
	h.serveDone.Add(1)
	go func() { defer h.serveDone.Done(); _ = h.smtpSrv.Serve(sln) }()
	return h, nil
}

func (h *harness) close() {
	for _, c := range h.held {
		c.Close()
	}
	if h.httpSrv != nil {
		h.httpSrv.Close()
	}
	if h.smtpSrv != nil {
		h.smtpSrv.Close()
	}
	h.serveDone.Wait()
	if h.resendSrv != nil {
		h.resendSrv.Close()
	}
	if h.st != nil && !h.stClosed {
		h.st.Close()
	}
	if h.dir != "" {
		os.RemoveAll(h.dir)
	}
}

func (h *harness) DBPath() string { return filepath.Join(h.dir, "commsgun.db") }

func (h *harness) FillQueue(n int) error { return EnqueueFill(h.st, h.clk.Now(), n) }

// EnqueueFill queues n messages (a multiple of 10) through st at now as an app the config does not name: the
// fill_queue action.
func EnqueueFill(st *store.Store, now time.Time, n int) error {
	if n%constants.MaxRecipients != 0 {
		return fmt.Errorf("fill_queue %d is not a multiple of %d", n, constants.MaxRecipients)
	}
	for i := range n / constants.MaxRecipients {
		rcpts := make([]string, constants.MaxRecipients)
		for j := range rcpts {
			rcpts[j] = fmt.Sprintf("fill-%d-%d@golden.example", i, j)
		}
		key := fmt.Sprintf("fill-%d", i)
		_, err := st.Enqueue(context.Background(), now, store.EnqueueInput{
			App: "fill", Channel: model.ChannelEmail, IdempotencyKey: key, BodyHash: sha256.Sum256([]byte(key)),
			Recipients: rcpts, Sender: opsSender, Subject: "fill", Text: "fill",
			ExpiresAt: now.Add(constants.MaxSendWindow), SourceIP: "127.0.0.1",
			PerMinute: constants.MaxQueueDepth, PerDay: constants.MaxQueueDepth, Provider: "resend",
		})
		if err != nil {
			return err
		}
	}
	return nil
}

// ResendStub stands in for api.resend.com: it records each request and answers with the golden's response. The
// in-process harness serves it over httptest; the image replay serves it over TLS as api.resend.com.
type ResendStub struct {
	mu   sync.Mutex
	got  []*Request
	resp *Response
}

func (s *ResendStub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	s.mu.Lock()
	defer s.mu.Unlock()
	s.got = append(s.got, &Request{Method: r.Method, Path: r.RequestURI, Headers: receivedHeaders(r), Body: string(body)})
	if s.resp == nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	for k, v := range s.resp.Headers {
		w.Header().Set(k, v)
	}
	w.WriteHeader(s.resp.Status)
	_, _ = io.WriteString(w, s.resp.Body)
}

// SetResponse sets the answer to the requests that follow and forgets the ones received.
func (s *ResendStub) SetResponse(resp *Response) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.resp, s.got = resp, nil
}

// Received counts the requests since SetResponse.
func (s *ResendStub) Received() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.got)
}

// One returns the one request received since SetResponse, or an error when there were more or none.
func (s *ResendStub) One() (*Request, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.got) != 1 {
		return nil, fmt.Errorf("resend received %d requests, want 1", len(s.got))
	}
	return s.got[0], nil
}

// redactedBearer stands for Resend's key in a recorded Authorization header; the stub checks the key first.
const redactedBearer = "Bearer {{resend_api_key}}"

func receivedHeaders(r *http.Request) map[string]string {
	out := map[string]string{}
	for k, vs := range r.Header {
		out[lower(k)] = joinValues(vs)
	}
	if v, ok := out["authorization"]; ok {
		if v == "Bearer "+ResendAPIKey {
			out["authorization"] = redactedBearer
		} else {
			out["authorization"] = "{{unexpected}}"
		}
	}
	return out
}

func newPKI() (tls.Certificate, *x509.CertPool, error) {
	var zero tls.Certificate
	caKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return zero, nil, err
	}
	now := time.Now()
	ca := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "commsgun golden CA"},
		NotBefore: now.Add(-time.Hour), NotAfter: now.Add(time.Hour),
		IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign}
	caDER, err := x509.CreateCertificate(rand.Reader, ca, ca, &caKey.PublicKey, caKey)
	if err != nil {
		return zero, nil, err
	}
	caCert, err := x509.ParseCertificate(caDER)
	if err != nil {
		return zero, nil, err
	}
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return zero, nil, err
	}
	leaf := &x509.Certificate{SerialNumber: big.NewInt(2), Subject: pkix.Name{CommonName: SMTPServerName},
		DNSNames: []string{SMTPServerName}, NotBefore: now.Add(-time.Hour), NotAfter: now.Add(time.Hour),
		KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}
	der, err := x509.CreateCertificate(rand.Reader, leaf, caCert, &key.PublicKey, caKey)
	if err != nil {
		return zero, nil, err
	}
	roots := x509.NewCertPool()
	roots.AddCert(caCert)
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}, roots, nil
}
