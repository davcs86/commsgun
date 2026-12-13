//go:build linux && amd64

// Command image-replay replays testdata/goldens against the API image (Phase 5b OQ-1): the goldens were recorded in
// process from the preparatory commit's packages, and this shows the image built from that commit answers the same
// bytes. It runs inside a container of the image, as the image's user, and starts the image's own /commsgun-api
// afresh for each case under a fake wall clock (clock.go). scripts/image-goldens.sh runs it; tools/record-goldens/README.md describes it.
package main

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"flag"
	"fmt"
	"math/big"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/davcs86/commsgun/api/internal/constants"
	"github.com/davcs86/commsgun/api/internal/store"
	"github.com/davcs86/commsgun/api/tools/record-goldens/golden"
)

const (
	enqueueAddr = "127.0.0.1:9200"
	smtpAddr    = "127.0.0.1:9203"
	// resendHost is where the API sends email (provider/resend.go defaultResendURL); docker run maps it to 127.0.0.1.
	resendHost = "api.resend.com"

	// quietFor is a silence of the API's wall clock long enough that a tick of the worker and the poller (a few
	// milliseconds of work) has ended.
	quietFor  = 300 * time.Millisecond
	waitLimit = 15 * time.Second
)

func init() {
	// The child installs its seccomp filter on this thread and execs from it (clock.go).
	if len(os.Args) > 1 && os.Args[1] == childArg {
		runtime.LockOSThread()
	}
}

func main() {
	if len(os.Args) == 3 && os.Args[1] == childArg {
		execUnderFakeClock(os.Args[2])
	}
	goldensDir := flag.String("goldens", "/goldens", "testdata/goldens, mounted")
	api := flag.String("api", "/commsgun-api", "the image's API binary")
	dataDir := flag.String("data", "/data", "the image's DATA_DIR, emptied before each case")
	only := flag.String("run", "", "replay only the cases whose family/name contains this")
	flag.Parse()
	r, err := newReplayer(*api, *dataDir)
	if err != nil {
		fmt.Fprintln(os.Stderr, "image-replay:", err)
		os.Exit(2)
	}
	os.Exit(r.replayAll(*goldensDir, *only))
}

// skipReason names why a case cannot be driven against a container, or is empty.
func skipReason(g *golden.Golden) string {
	for _, a := range g.Setup {
		if a.CloseDB {
			return "close_db: the recorder calls Store.Close inside the API process; nothing outside the process can close its *sql.DB"
		}
	}
	return ""
}

type replayer struct {
	api, dataDir string
	env          []string
	roots        *x509.CertPool
	resend       *golden.ResendStub
}

func newReplayer(api, dataDir string) (*replayer, error) {
	dir, err := os.MkdirTemp("", "image-replay-")
	if err != nil {
		return nil, err
	}
	pki, err := newPKI(dir)
	if err != nil {
		return nil, err
	}
	r := &replayer{api: api, dataDir: dataDir, roots: pki.roots, resend: &golden.ResendStub{}}
	// The image's environment, then golden/config.go's three variables, the SMTP listener as the manifest and
	// scripts/smoke.sh set it, and a trust store holding only the stand-in's CA.
	r.env = append(os.Environ(),
		"COMMSGUN_CONFIG="+golden.ConfigJSON(),
		"RESEND_API_KEY="+golden.ResendAPIKey,
		"ADMIN_API_TOKEN="+golden.AdminAPIToken,
		"SMTP_ADDR=:9203",
		"SMTP_TLS_CERT_FILE="+pki.certFile,
		"SMTP_TLS_KEY_FILE="+pki.keyFile,
		"SSL_CERT_FILE="+pki.caFile,
	)
	ln, err := net.Listen("tcp", "127.0.0.1:443")
	if err != nil {
		return nil, fmt.Errorf("the Resend stand-in: %w", err)
	}
	srv := &http.Server{Handler: r.resend, ReadHeaderTimeout: waitLimit,
		TLSConfig: &tls.Config{Certificates: []tls.Certificate{pki.cert}, NextProtos: []string{"http/1.1"}}}
	go func() { _ = srv.ServeTLS(ln, "", "") }()
	return r, nil
}

func (r *replayer) replayAll(dir, only string) int {
	var ok, failed, skipped, total int
	for _, family := range golden.Families {
		files, err := golden.Files(dir, family)
		if err != nil || len(files) == 0 {
			fmt.Printf("FAIL no %s goldens in %s (%v)\n", family, dir, err)
			return 1
		}
		for _, file := range files {
			name := family + "/" + strings.TrimSuffix(filepath.Base(file), ".json")
			total++
			if only != "" && !strings.Contains(name, only) {
				continue
			}
			g, err := golden.Read(file)
			if err != nil {
				fmt.Printf("FAIL %s: %v\n", name, err)
				failed++
				continue
			}
			if reason := skipReason(g); reason != "" {
				fmt.Printf("skip %s: %s\n", name, reason)
				skipped++
				continue
			}
			want, err := os.ReadFile(file)
			if err == nil {
				err = r.replay(family, g, want)
			}
			if err != nil {
				fmt.Printf("FAIL %s: %v\n", name, err)
				failed++
				continue
			}
			fmt.Printf("ok   %s\n", name)
			ok++
		}
	}
	fmt.Printf("image replay: %d of %d goldens reproduced byte for byte, %d skipped, %d failed\n", ok, total, skipped, failed)
	if failed > 0 || ok == 0 {
		return 1
	}
	return 0
}

func (r *replayer) replay(family string, g *golden.Golden, want []byte) (err error) {
	c, err := r.start()
	if err != nil {
		return err
	}
	defer func() {
		logs := c.close()
		if gerr := c.clk.Err(); gerr != nil {
			err = errors.Join(err, fmt.Errorf("fake clock: %w", gerr))
		}
		if err != nil {
			err = fmt.Errorf("%w\n--- API output ---\n%s", err, logs)
		}
	}()
	got, err := golden.RunOn(family, g, c)
	if err != nil {
		return err
	}
	if !bytes.Equal(got, want) {
		return fmt.Errorf("not reproduced: %s", firstDifference(got, want))
	}
	return nil
}

// imageCase is one case's API process: the image's binary under the fake clocks, with an empty DATA_DIR.
type imageCase struct {
	r    *replayer
	cmd  *exec.Cmd
	clk  *fakeClocks
	out  *lineLog
	held []net.Conn
}

func (r *replayer) start() (*imageCase, error) {
	if err := emptyDir(r.dataDir); err != nil {
		return nil, err
	}
	clk, err := newFakeClocks(golden.T0)
	if err != nil {
		return nil, err
	}
	c := &imageCase{r: r, clk: clk, out: newLineLog()}
	if c.cmd, err = startUnderFakeClock(r.api, r.env, c.clk, c.out); err != nil {
		c.clk.close()
		return nil, err
	}
	// run() starts the worker, the poller and the sweep after it logs its listeners; each runs once at once, on the
	// empty database, and then waits for a timer that the frozen monotonic clock does not reach.
	err = c.out.waitListening(3, waitLimit)
	if err == nil {
		err = errors.Join(c.clk.Quiet(quietFor, waitLimit), c.clk.Err())
	}
	if err != nil {
		return nil, fmt.Errorf("%w\n--- API output ---\n%s", err, c.close())
	}
	return c, nil
}

func (c *imageCase) DBPath() string { return filepath.Join(c.r.dataDir, "commsgun.db") }

func (c *imageCase) HTTP(req *golden.Request) (*golden.Response, error) {
	return golden.Send(enqueueAddr, req)
}

func (c *imageCase) SMTP(req *golden.Request) ([]string, error) {
	return golden.PlaySMTP(smtpAddr, c.r.roots, req)
}

func (c *imageCase) HoldSessions(n int) error {
	conns, err := golden.HoldSMTPSessions(smtpAddr, n)
	c.held = append(c.held, conns...)
	return err
}

func (c *imageCase) Advance(d time.Duration) { c.clk.AdvanceWall(d) }

// TickWorker moves the monotonic clock by one WorkerTick, so the worker's ticker fires once and it runs one tick at
// the fake wall time (the poller's ticker, started with it, fires too and finds nothing to poll). It returns once
// both have read the clock and the API has gone quiet.
func (c *imageCase) TickWorker() error {
	before := c.clk.WallReads()
	c.clk.AdvanceMono(constants.WorkerTick)
	deadline := time.Now().Add(waitLimit)
	for c.clk.WallReads() < before+2 {
		if time.Now().After(deadline) {
			return fmt.Errorf("the worker did not tick within %v", waitLimit)
		}
		time.Sleep(5 * time.Millisecond)
	}
	return c.clk.Quiet(quietFor, waitLimit)
}

// ResendSend is TickWorker with the stand-in answering resp.
func (c *imageCase) ResendSend(resp *golden.Response) (*golden.Request, error) {
	c.r.resend.SetResponse(resp)
	if err := c.TickWorker(); err != nil {
		return nil, err
	}
	return c.r.resend.One()
}

func (c *imageCase) CloseDB() error { return errors.New("close_db cannot be driven against the image") }

// FillQueue writes through the store package on the API's database in the shared DATA_DIR, at the fake time, as the
// recorder does (golden.EnqueueFill).
func (c *imageCase) FillQueue(n int) error {
	st, err := store.Open(c.r.dataDir)
	if err != nil {
		return err
	}
	return errors.Join(golden.EnqueueFill(st, c.clk.Wall(), n), st.Close())
}

// close kills the API and returns its output.
func (c *imageCase) close() string {
	for _, conn := range c.held {
		conn.Close()
	}
	if c.cmd != nil {
		_ = c.cmd.Process.Kill()
		_ = c.cmd.Wait()
	}
	c.clk.close()
	return c.out.String()
}

func emptyDir(dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if err := os.RemoveAll(filepath.Join(dir, e.Name())); err != nil {
			return err
		}
	}
	return nil
}

// lineLog keeps the API's output and counts its "listening" lines.
type lineLog struct {
	mu        sync.Mutex
	buf       bytes.Buffer
	partial   []byte
	listening int
}

func newLineLog() *lineLog { return &lineLog{} }

func (l *lineLog) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.buf.Write(p)
	l.partial = append(l.partial, p...)
	for {
		i := bytes.IndexByte(l.partial, '\n')
		if i < 0 {
			return len(p), nil
		}
		if bytes.Contains(l.partial[:i], []byte(`"msg":"listening"`)) {
			l.listening++
		}
		l.partial = l.partial[i+1:]
	}
}

func (l *lineLog) waitListening(n int, limit time.Duration) error {
	deadline := time.Now().Add(limit)
	for time.Now().Before(deadline) {
		l.mu.Lock()
		got := l.listening
		l.mu.Unlock()
		if got >= n {
			return nil
		}
		time.Sleep(10 * time.Millisecond)
	}
	return fmt.Errorf("the API did not log %d listeners within %v", n, limit)
}

func (l *lineLog) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.buf.String()
}

type pki struct {
	cert                      tls.Certificate
	roots                     *x509.CertPool
	caFile, certFile, keyFile string
}

// newPKI makes a CA and one certificate for the SMTP listener's name and the Resend stand-in's. The API checks the
// stand-in's at the fake time and this program checks the SMTP one at the real time, so it is valid at both.
func newPKI(dir string) (*pki, error) {
	from := golden.T0.Add(-24 * time.Hour)
	if now := time.Now().Add(-time.Hour); now.Before(from) {
		from = now
	}
	until := time.Now().Add(24 * time.Hour)
	caKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, err
	}
	ca := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "commsgun image-replay CA"},
		NotBefore: from, NotAfter: until, IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign}
	caDER, err := x509.CreateCertificate(rand.Reader, ca, ca, &caKey.PublicKey, caKey)
	if err != nil {
		return nil, err
	}
	caCert, err := x509.ParseCertificate(caDER)
	if err != nil {
		return nil, err
	}
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, err
	}
	leaf := &x509.Certificate{SerialNumber: big.NewInt(2), Subject: pkix.Name{CommonName: golden.SMTPServerName},
		DNSNames: []string{golden.SMTPServerName, resendHost}, NotBefore: from, NotAfter: until,
		KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}
	der, err := x509.CreateCertificate(rand.Reader, leaf, caCert, &key.PublicKey, caKey)
	if err != nil {
		return nil, err
	}
	keyDER, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		return nil, err
	}
	p := &pki{
		cert:     tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key},
		roots:    x509.NewCertPool(),
		caFile:   filepath.Join(dir, "ca.pem"),
		certFile: filepath.Join(dir, "cert.pem"),
		keyFile:  filepath.Join(dir, "key.pem"),
	}
	p.roots.AddCert(caCert)
	for _, f := range []struct {
		path, typ string
		der       []byte
	}{{p.caFile, "CERTIFICATE", caDER}, {p.certFile, "CERTIFICATE", der}, {p.keyFile, "EC PRIVATE KEY", keyDER}} {
		if err := os.WriteFile(f.path, pem.EncodeToMemory(&pem.Block{Type: f.typ, Bytes: f.der}), 0o600); err != nil {
			return nil, err
		}
	}
	return p, nil
}

func firstDifference(got, want []byte) string {
	g, w := strings.Split(string(got), "\n"), strings.Split(string(want), "\n")
	for i := 0; i < len(g) || i < len(w); i++ {
		var a, b string
		if i < len(g) {
			a = g[i]
		}
		if i < len(w) {
			b = w[i]
		}
		if a != b {
			return "line " + strconv.Itoa(i+1) + "\n got: " + clip(a) + "\nwant: " + clip(b)
		}
	}
	return "lengths differ"
}

func clip(s string) string {
	if len(s) > 300 {
		return s[:300] + "…"
	}
	return s
}
