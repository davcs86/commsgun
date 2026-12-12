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
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/davcs86/commsgun/api/internal/clock"
	"github.com/davcs86/commsgun/api/internal/config"
	"github.com/davcs86/commsgun/api/internal/constants"
	"github.com/davcs86/commsgun/api/internal/listeners"
	"github.com/davcs86/commsgun/api/internal/model"
	"github.com/davcs86/commsgun/api/internal/provider"
	"github.com/davcs86/commsgun/api/internal/service"
	"github.com/davcs86/commsgun/api/internal/service/servicetest"
	"github.com/davcs86/commsgun/api/internal/store"
	"github.com/davcs86/commsgun/api/internal/worker"
)

// Options are a replay's; none yet: every case runs on serve's own listeners.
type Options struct{}

// harness is one case's process as serve builds it: the kit's store under a temp dir, migrated; the service opened
// with the fake clock at T0, fixed jitter and a Resend client pointing at a stand-in; and the enqueue and SMTP listeners
// that listeners.List returns, each serving on its own socket.
type harness struct {
	dir      string
	clk      *clock.Fake
	opened   *servicetest.Opened
	dbClosed bool
	st       *store.Store
	w        *worker.Worker
	enqAddr  string
	smtpAddr string
	roots    *x509.CertPool
	resend   *resendStub
	held     []net.Conn
	stop     context.CancelFunc
	served   sync.WaitGroup
	serveErr []error
	mu       sync.Mutex
}

func start(Options) (h *harness, err error) {
	h = &harness{clk: clock.NewFake(T0)}
	defer func() {
		if err != nil {
			_ = h.close()
		}
	}()
	if h.dir, err = os.MkdirTemp("", "commsgun-golden-"); err != nil {
		return h, err
	}
	cert, roots, err := newPKI()
	if err != nil {
		return h, err
	}
	h.roots = roots
	certFile, keyFile, err := writePKI(h.dir, cert)
	if err != nil {
		return h, err
	}
	h.resend = newResendStub()
	hc := &http.Client{Timeout: constants.HTTPClientTimeout}
	cfg, err := config.Load(env)
	if err != nil {
		return h, err
	}
	email := cfg.Providers[model.ChannelEmail]
	opts := service.Options{
		Clock: h.clk,
		// Backoff's jitter draws from Rand; a fixed 0.5 is no jitter.
		Rand: func() float64 { return 0.5 },
		Providers: map[worker.InstanceKey]provider.Provider{
			{Channel: model.ChannelEmail, ID: email.ID}: provider.NewResend(cfg.ResendAPIKey, hc, h.resend.srv.URL),
		},
	}
	getenv := func(k string) string {
		switch k {
		case "SMTP_ADDR":
			return "127.0.0.1:9203"
		case "SMTP_TLS_CERT_FILE":
			return certFile
		case "SMTP_TLS_KEY_FILE":
			return keyFile
		}
		return env(k)
	}
	if h.opened, err = servicetest.Open(filepath.Join(h.dir, "data"), getenv, nil, opts); err != nil {
		return h, err
	}
	rt := h.opened.Service.Runtime()
	h.st, h.w = rt.Store, rt.Worker
	ls, err := listeners.List(h.opened.Service, h.opened.Deps)
	if err != nil {
		return h, err
	}
	ctx, stop := context.WithCancel(context.Background())
	h.stop = stop
	for _, l := range ls {
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			return h, err
		}
		switch l.Name {
		case "enqueue":
			h.enqAddr = ln.Addr().String()
		case "smtp":
			h.smtpAddr = ln.Addr().String()
		}
		h.served.Add(1)
		go func() {
			defer h.served.Done()
			if err := l.Serve(ctx, ln); err != nil {
				h.mu.Lock()
				h.serveErr = append(h.serveErr, fmt.Errorf("listener %s: %w", l.Name, err))
				h.mu.Unlock()
			}
		}()
	}
	return h, nil
}

// close stops the listeners and returns what any of them failed with.
func (h *harness) close() error {
	for _, c := range h.held {
		c.Close()
	}
	if h.stop != nil {
		h.stop()
	}
	h.served.Wait()
	if h.resend != nil {
		h.resend.srv.Close()
	}
	if h.opened != nil && !h.dbClosed {
		h.opened.Close()
	}
	if h.dir != "" {
		os.RemoveAll(h.dir)
	}
	return errors.Join(h.serveErr...)
}

// closeDB closes the kit's store, which the service borrows: the store's next query fails as a lost database would.
func (h *harness) closeDB() error {
	h.dbClosed = true
	return h.opened.Close()
}

func (h *harness) dbPath() string { return filepath.Join(h.dir, "data", "commsgun.db") }

// fillQueue queues n messages (a multiple of 10) through the store as an app the config does not name.
func (h *harness) fillQueue(n int) error {
	if n%constants.MaxRecipients != 0 {
		return fmt.Errorf("fill_queue %d is not a multiple of %d", n, constants.MaxRecipients)
	}
	now := h.clk.Now()
	for i := range n / constants.MaxRecipients {
		rcpts := make([]string, constants.MaxRecipients)
		for j := range rcpts {
			rcpts[j] = fmt.Sprintf("fill-%d-%d@golden.example", i, j)
		}
		key := fmt.Sprintf("fill-%d", i)
		_, err := h.st.Enqueue(context.Background(), now, store.EnqueueInput{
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

// resendStub stands in for api.resend.com: it records each request and answers with the golden's response.
type resendStub struct {
	srv  *httptest.Server
	mu   sync.Mutex
	got  []*Request
	resp *Response
}

func newResendStub() *resendStub {
	s := &resendStub{}
	s.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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
	}))
	return s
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

// writePKI writes cert to dir as the PEM files SMTP_TLS_CERT_FILE and SMTP_TLS_KEY_FILE name.
func writePKI(dir string, cert tls.Certificate) (certFile, keyFile string, err error) {
	keyDER, err := x509.MarshalECPrivateKey(cert.PrivateKey.(*ecdsa.PrivateKey))
	if err != nil {
		return "", "", err
	}
	certFile, keyFile = filepath.Join(dir, "smtp.crt"), filepath.Join(dir, "smtp.key")
	if err := os.WriteFile(certFile, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: cert.Certificate[0]}), 0o600); err != nil {
		return "", "", err
	}
	return certFile, keyFile, os.WriteFile(keyFile, pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER}), 0o600)
}
