package listeners_test

import (
	"bufio"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"io"
	"log/slog"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/davcs86/homelab-tenant-kit/go/app"

	"github.com/davcs86/commsgun/api/internal/listeners"
	"github.com/davcs86/commsgun/api/internal/service"
	"github.com/davcs86/commsgun/api/internal/service/servicetest"
)

const (
	appKey  = "app-key-0123456789abcdef0123456789abcdef"
	smtpKey = "smtp-key-0123456789abcdef0123456789abcdef"
	config  = `{"apps":[` +
		`{"id":"web","channels":{"email":{"per_minute":10,"per_day":100,"senders":["w@example.com"],"default_sender":"w@example.com"}}},` +
		`{"id":"relay","smtp_submission":true,"channels":{"email":{"per_minute":10,"per_day":100,"senders":["r@example.com"],"default_sender":"r@example.com"}}}],` +
		`"providers":{"email":{"name":"fake","per_minute":60,"per_day":100},"sms":null}}`
	keys = `{"web":{"key":"` + appKey + `","class":"app"},"relay":{"key":"` + smtpKey + `","class":"smtp"}}`
)

// env is a serve environment with both apps keyed; with adds or overrides variables.
func env(with map[string]string) func(string) string {
	e := map[string]string{"COMMSGUN_CONFIG": config, "SERVICE_KEYS": keys, "COMMSGUN_ALLOW_FAKE": "1",
		"CREDENTIALS_KEY": strings.Repeat("k", 32)}
	for k, v := range with {
		e[k] = v
	}
	return func(k string) string { return e[k] }
}

func open(t *testing.T, getenv func(string) string) *servicetest.Opened {
	t.Helper()
	o, err := servicetest.Open(t.TempDir(), getenv, nil, service.Options{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { o.Close() })
	return o
}

// TestListIsEnqueueAndSMTP holds List to tenantkit.yaml's listeners: enqueue on 9200 and smtp on 9203, nothing else;
// with SMTP_ADDR unset it still returns smtp, which serve leaves off.
func TestListIsEnqueueAndSMTP(t *testing.T) {
	o := open(t, env(nil))
	ls, err := listeners.List(o.Service, o.Deps)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]int{"enqueue": 9200, "smtp": 9203}
	if len(ls) != len(want) {
		t.Fatalf("List returned %d listeners, want %d", len(ls), len(want))
	}
	for _, l := range ls {
		if port, ok := want[l.Name]; !ok || l.Port != port || l.Serve == nil || l.Handler != nil {
			t.Errorf("listener %q on %d (Serve %t, Handler %t); want exactly %v, each a Serve", l.Name, l.Port, l.Serve != nil, l.Handler != nil, want)
		}
		delete(want, l.Name)
	}
}

// TestStartRefusals: serve refuses to start, naming the app and never a key, when COMMSGUN_CONFIG and SERVICE_KEYS
// differ, when a class disagrees with smtp_submission, when the config still holds a key, and when a TLS file is set
// without SMTP_ADDR.
func TestStartRefusals(t *testing.T) {
	for name, tc := range map[string]struct {
		with map[string]string
		want string
	}{
		"app without a key": {map[string]string{"SERVICE_KEYS": `{"relay":{"key":"` + smtpKey + `","class":"smtp"}}`}, `app "web"`},
		"key without an app": {map[string]string{"SERVICE_KEYS": strings.TrimSuffix(keys, "}") +
			`,"ops":{"key":"` + appKey + `-ops","class":"app"}}`}, `service "ops"`},
		"smtp app keyed as app": {map[string]string{"SERVICE_KEYS": `{"web":{"key":"` + appKey + `","class":"app"},` +
			`"relay":{"key":"` + smtpKey + `","class":"app"}}`}, `app "relay"`},
		"a key in the config":        {map[string]string{"COMMSGUN_CONFIG": strings.Replace(config, `{"id":"web",`, `{"id":"web","key":"`+appKey+`",`, 1)}, "(web).key"},
		"TLS cert without SMTP_ADDR": {map[string]string{"SMTP_TLS_CERT_FILE": "/c"}, "SMTP_TLS_CERT_FILE"},
		"TLS key without SMTP_ADDR":  {map[string]string{"SMTP_TLS_KEY_FILE": "/k"}, "SMTP_TLS_KEY_FILE"},
	} {
		t.Run(name, func(t *testing.T) {
			o, err := servicetest.Open(t.TempDir(), env(tc.with), nil, service.Options{})
			if err == nil {
				o.Close()
				t.Fatal("serve's service opened, want a refusal")
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Errorf("refusal %q does not name %q", err, tc.want)
			}
			for _, k := range []string{appKey, smtpKey} {
				if strings.Contains(err.Error(), k) {
					t.Errorf("refusal %q holds a key", err)
				}
			}
		})
	}
}

// TestSMTPRefusesBelowTLS12: the kit-served SMTP listener negotiates TLS 1.2 and refuses TLS 1.1 at STARTTLS.
func TestSMTPRefusesBelowTLS12(t *testing.T) {
	dir := t.TempDir()
	certFile, keyFile, roots := writePKI(t, dir)
	o := open(t, env(map[string]string{"SMTP_ADDR": "127.0.0.1:9203", "SMTP_TLS_CERT_FILE": certFile, "SMTP_TLS_KEY_FILE": keyFile}))
	ls, err := listeners.List(o.Service, o.Deps)
	if err != nil {
		t.Fatal(err)
	}
	var serve func(context.Context, net.Listener) error
	for _, l := range ls {
		if l.Name == "smtp" {
			serve = l.Serve
		}
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- serve(ctx, ln) }()
	t.Cleanup(func() {
		cancel()
		if err := <-done; err != nil {
			t.Errorf("smtp listener at shutdown: %v", err)
		}
	})

	starttls := func(minV, maxV uint16) error {
		c, err := net.DialTimeout("tcp", ln.Addr().String(), 5*time.Second)
		if err != nil {
			t.Fatal(err)
		}
		defer c.Close()
		_ = c.SetDeadline(time.Now().Add(10 * time.Second))
		r := bufio.NewReader(c)
		read := func() string {
			var all string
			for {
				line, err := r.ReadString('\n')
				if err != nil {
					t.Fatalf("read: %v (so far %q)", err, all)
				}
				all += line
				if len(line) < 4 || line[3] != '-' {
					return all
				}
			}
		}
		read()
		for _, cmd := range []string{"EHLO client.test", "STARTTLS"} {
			if _, err := c.Write([]byte(cmd + "\r\n")); err != nil {
				t.Fatal(err)
			}
			if got := read(); !strings.HasPrefix(got, "2") {
				t.Fatalf("%s: %q", cmd, got)
			}
		}
		tc := tls.Client(c, &tls.Config{RootCAs: roots, ServerName: "smtp.test", MinVersion: minV, MaxVersion: maxV})
		return tc.Handshake()
	}
	if err := starttls(tls.VersionTLS12, tls.VersionTLS12); err != nil {
		t.Fatalf("TLS 1.2 handshake: %v", err)
	}
	if err := starttls(tls.VersionTLS10, tls.VersionTLS11); err == nil {
		t.Fatal("TLS 1.1 handshake succeeded")
	}
}

// TestListenersStopWithinTheKitsBudget: with a client that stalls on each listener, both Serves return before the kit's
// serve gives up on them, and the enqueue client's connection is closed.
func TestListenersStopWithinTheKitsBudget(t *testing.T) {
	certFile, keyFile, _ := writePKI(t, t.TempDir())
	o := open(t, env(map[string]string{"SMTP_ADDR": "127.0.0.1:9203", "SMTP_TLS_CERT_FILE": certFile, "SMTP_TLS_KEY_FILE": keyFile}))
	ls, err := listeners.List(o.Service, o.Deps)
	if err != nil {
		t.Fatal(err)
	}
	addrs, returned := map[string]chan string{}, map[string]chan struct{}{}
	for i, l := range ls {
		addr, done := make(chan string, 1), make(chan struct{})
		addrs[l.Name], returned[l.Name] = addr, done
		ls[i].Host, ls[i].Port = "127.0.0.1", 0
		ls[i].Serve = func(ctx context.Context, ln net.Listener) error {
			defer close(done)
			addr <- ln.Addr().String()
			return l.Serve(ctx, ln)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	stopped := make(chan struct{})
	go func() {
		defer close(stopped)
		_ = app.Run(ctx, app.Spec{Args: []string{"serve"}, Stdout: io.Discard,
			Start: func(context.Context, *slog.Logger) (app.Runtime, error) { return app.Runtime{Listeners: ls}, nil }})
	}()

	// Each stalls once the server has it in hand: a request whose body never comes, and a session that says nothing.
	stall := func(name, send, answer string) net.Conn {
		c, err := net.DialTimeout("tcp", <-addrs[name], 5*time.Second)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { c.Close() })
		_ = c.SetDeadline(time.Now().Add(30 * time.Second))
		if _, err := io.WriteString(c, send); err != nil {
			t.Fatal(err)
		}
		if got, err := bufio.NewReader(c).ReadString('\n'); err != nil || !strings.HasPrefix(got, answer) {
			t.Fatalf("%s answered %q, %v; want %q", name, got, err, answer)
		}
		return c
	}
	enqueue := stall("enqueue", "POST /v1/messages HTTP/1.1\r\nHost: x\r\nContent-Length: 9\r\nExpect: 100-continue\r\n\r\n", "HTTP/1.1 100 ")
	stall("smtp", "", "220 ")

	cancel()
	<-stopped
	for name, done := range returned {
		select {
		case <-done:
		default:
			t.Errorf("listener %s was still stopping when the kit's serve gave up on it", name)
		}
	}
	_ = enqueue.SetReadDeadline(time.Now().Add(time.Second))
	if _, err := io.Copy(io.Discard, enqueue); errors.Is(err, os.ErrDeadlineExceeded) {
		t.Error("the enqueue client's connection is still open after serve stopped")
	}
}

// writePKI writes a CA-signed leaf for smtp.test to dir and returns its files and the CA.
func writePKI(t *testing.T, dir string) (certFile, keyFile string, roots *x509.CertPool) {
	t.Helper()
	caKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	ca := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "listeners test CA"},
		NotBefore: now.Add(-time.Hour), NotAfter: now.Add(time.Hour), IsCA: true, BasicConstraintsValid: true,
		KeyUsage: x509.KeyUsageCertSign}
	caDER, err := x509.CreateCertificate(rand.Reader, ca, ca, &caKey.PublicKey, caKey)
	if err != nil {
		t.Fatal(err)
	}
	caCert, _ := x509.ParseCertificate(caDER)
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	leaf := &x509.Certificate{SerialNumber: big.NewInt(2), Subject: pkix.Name{CommonName: "smtp.test"},
		DNSNames: []string{"smtp.test"}, NotBefore: now.Add(-time.Hour), NotAfter: now.Add(time.Hour),
		KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}
	der, err := x509.CreateCertificate(rand.Reader, leaf, caCert, &key.PublicKey, caKey)
	if err != nil {
		t.Fatal(err)
	}
	keyDER, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	certFile, keyFile = filepath.Join(dir, "server.crt"), filepath.Join(dir, "server.key")
	if err := os.WriteFile(certFile, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(keyFile, pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER}), 0o600); err != nil {
		t.Fatal(err)
	}
	roots = x509.NewCertPool()
	roots.AddCert(caCert)
	return certFile, keyFile, roots
}

// TestSMTPRefusesAnUnreadableCertificate (legacy TestSMTPOnWithCertificate's refusal half): with SMTP_ADDR set, a TLS
// certificate or key that cannot be read refuses start-up before any listener binds, naming the settings.
func TestSMTPRefusesAnUnreadableCertificate(t *testing.T) {
	dir := t.TempDir()
	certFile, keyFile, _ := writePKI(t, dir)
	missing := filepath.Join(dir, "absent.pem")
	for name, files := range map[string][2]string{"certificate": {missing, keyFile}, "key": {certFile, missing}} {
		t.Run(name, func(t *testing.T) {
			o := open(t, env(map[string]string{"SMTP_ADDR": "127.0.0.1:9203", "SMTP_TLS_CERT_FILE": files[0], "SMTP_TLS_KEY_FILE": files[1]}))
			if _, err := listeners.List(o.Service, o.Deps); err == nil || !strings.Contains(err.Error(), "SMTP_TLS_CERT_FILE, SMTP_TLS_KEY_FILE") {
				t.Fatalf("List = %v, want a refusal naming SMTP_TLS_CERT_FILE and SMTP_TLS_KEY_FILE", err)
			}
		})
	}
}
