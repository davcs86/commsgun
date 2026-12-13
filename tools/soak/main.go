// Command soak is the rehearsal's load client (migration spec §7.3): it shares the serving API container's network
// namespace (docker run --network container:<api>), so it reaches only 127.0.0.1, and plays the committed synthetic
// mix (mix.txt) for a while through dummy service keys and synthetic users, then prints what happened by request
// class. It is standard library only, so scripts/soak.sh builds it with no network.
//
//	soak -mix <file> -users <file> -smtp-ca <file> -smtp-name <name> [-duration 2m] [-rate 4] [-workers 4]
//	soak service-keys
//
// The environment holds COMMSGUN_CONFIG (the API's), SERVICE_KEYS (the dummy keys the API was given), and
// INTERNAL_API_TOKEN and OIDC_ISSUER (the API's dummy token and issuer). -users lists the synthetic users the soak
// created with the admin CLI's create-external, one "<role> <username> <subject>" a line; each signs in through the
// kit's CreateOIDCSession with the internal token and the groups that grant the role. Recipients are under the
// reserved .invalid domain and the fictional 555-01xx numbers. service-keys prints, for the COMMSGUN_CONFIG in the
// environment, the SERVICE_KEYS the soak serves with: a fresh dummy key for each app, of class smtp for an
// smtp_submission app and app for the rest (the registry's classes). It prints counts, rates and enumerated outcomes only:
// never a key, token, session or address.
package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/smtp"
	"net/textproto"
	"os"
	"os/signal"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"
)

const (
	enqueueURL = "http://127.0.0.1:9200"
	apiURL     = "http://127.0.0.1:9201"
	smtpAddr   = "127.0.0.1:9203"
	domain     = "soak.invalid"
)

// Outcomes: ok is the answer the class expects; limited is a rate limit the API applied, which a soak at the
// configuration's real limits meets and which fails nothing; anything else is an error, by enumerated kind.
const (
	ok      = "ok"
	limited = "limited"
)

// class is one request class of the mix; as is what it acts as: a service class's key, a role's user, or nothing.
type class struct {
	as  string
	run func(c *client, user *user) (string, error)
}

var classes = map[string]class{
	"enqueue":            {"service:app", (*client).enqueue},
	"enqueue-repeat":     {"service:app", (*client).enqueueRepeat},
	"enqueue-wrong-key":  {"service:app", (*client).enqueueWrongKey},
	"smtp-submit":        {"service:smtp", (*client).smtpSubmit},
	"sign-in":            {"role", (*client).signInOut},
	"dashboard-overview": {"role", rpcRead("GetOverview")},
	"dashboard-stats":    {"role", rpcRead("GetStats")},
	"dashboard-messages": {"role", (*client).messages},
	"dashboard-facets":   {"role", rpcRead("GetFacets")},
	"dashboard-probes":   {"role", rpcRead("ListProbes")},
	"probe-send":         {"role", (*client).probe},
	"health":             {"none", (*client).health},
}

type entry struct {
	name   string
	weight int
	role   string
}

type user struct {
	role, username, subject string
	mu                      sync.Mutex
	session                 string
}

type app struct {
	id       string
	key      string
	channels []string
	senders  []string
}

type client struct {
	http     *http.Client
	token    string
	issuer   string
	prefix   string
	provider *string
	apps     map[string][]app // by service class
	byRole   map[string][]*user
	tls      *tls.Config
	mu       sync.Mutex
	accepted []repeat
	statsMu  sync.Mutex
	stats    map[string]*tally
}

type repeat struct {
	app      app
	key, idk string
	body     []byte
}

type tally struct {
	n, ok, limited int
	errors         map[string]int
	ms             []int64
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "soak:", err)
		os.Exit(1)
	}
}

func run() error {
	if len(os.Args) == 2 && os.Args[1] == "service-keys" {
		return serviceKeys(os.Stdout)
	}
	mixFile := flag.String("mix", "", "the committed mix")
	usersFile := flag.String("users", "", `the synthetic users, "<role> <username> <subject>" a line`)
	caFile := flag.String("smtp-ca", "", "the CA of the dummy SMTP TLS pair")
	smtpName := flag.String("smtp-name", "", "the dummy SMTP TLS pair's server name")
	prefix := flag.String("group-prefix", "commsgun-", "the prefix of the directory groups that grant a role")
	duration := flag.Duration("duration", 2*time.Minute, "how long to play the mix")
	rate := flag.Float64("rate", 4, "requests a second, all classes together")
	workers := flag.Int("workers", 4, "requests in flight at most")
	flag.Parse()
	if *mixFile == "" || *usersFile == "" || *caFile == "" || *smtpName == "" || *rate <= 0 || *workers < 1 {
		return errors.New("usage: soak -mix <file> -users <file> -smtp-ca <file> -smtp-name <name> [-duration d] [-rate r] [-workers n]")
	}
	mix, err := readMix(*mixFile)
	if err != nil {
		return err
	}
	c, err := newClient(*usersFile, *caFile, *smtpName, *prefix)
	if err != nil {
		return err
	}
	for _, e := range mix {
		if err := c.covers(e); err != nil {
			return err
		}
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	// The API serves once its listeners are up; it is given a minute.
	if err := c.ready(ctx, time.Minute); err != nil {
		return err
	}
	// Every synthetic user signs in once before the mix starts, so a refusal there stops the soak at once.
	for _, users := range c.byRole {
		for _, u := range users {
			if _, err := c.session(u, true); err != nil {
				return fmt.Errorf("a synthetic user of role %s could not sign in: %w", u.role, err)
			}
		}
	}
	fmt.Printf("soak: %d classes, %d synthetic users, %.1f requests/s for %s\n", len(mix), c.users(), *rate, *duration)

	total := 0
	for _, e := range mix {
		total += e.weight
	}
	jobs := make(chan entry)
	var wg sync.WaitGroup
	for range *workers {
		wg.Go(func() {
			for e := range jobs {
				c.play(e)
			}
		})
	}
	began := time.Now()
	end := began.Add(*duration)
	tick := time.NewTicker(time.Duration(float64(time.Second) / *rate))
	report := time.NewTicker(time.Minute)
	defer tick.Stop()
	defer report.Stop()
	// Weighted round robin over a shuffled deck, so every class is played in proportion, from the first minute.
	var deck []entry
	skipped := 0
loop:
	for time.Now().Before(end) {
		select {
		case <-ctx.Done():
			break loop
		case <-report.C:
			c.progress(time.Since(began))
		case <-tick.C:
			if len(deck) == 0 {
				deck = shuffle(mix, total)
			}
			select {
			case jobs <- deck[0]:
				deck = deck[1:]
			default:
				skipped++ // every worker busy: the API is slower than the rate
			}
		}
	}
	close(jobs)
	wg.Wait()
	return c.summary(time.Since(began), skipped)
}

func shuffle(mix []entry, total int) []entry {
	deck := make([]entry, 0, total)
	for _, e := range mix {
		for range e.weight {
			deck = append(deck, e)
		}
	}
	for i := len(deck) - 1; i > 0; i-- {
		j := randInt(i + 1)
		deck[i], deck[j] = deck[j], deck[i]
	}
	return deck
}

// readMix reads "<class> <weight> <as>" lines; as is service:<class>, role:<role> or none. Every class the client
// knows must be in the mix, once, so a mix that leaves one out is refused rather than soaking less.
func readMix(path string) ([]entry, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var mix []entry
	seen := map[string]bool{}
	for n, line := range strings.Split(string(b), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		f := strings.Fields(line)
		var w int
		if len(f) != 3 || func() bool { _, err := fmt.Sscan(f[1], &w); return err != nil }() || w < 1 {
			return nil, fmt.Errorf("mix line %d: want <class> <weight ≥ 1> <as>", n+1)
		}
		cl, known := classes[f[0]]
		if !known || seen[f[0]] {
			return nil, fmt.Errorf("mix line %d: %q is not a class, or is listed twice", n+1, f[0])
		}
		seen[f[0]] = true
		e := entry{name: f[0], weight: w}
		switch {
		case cl.as == "role" && strings.HasPrefix(f[2], "role:") && len(f[2]) > len("role:"):
			e.role = strings.TrimPrefix(f[2], "role:")
		case cl.as != "role" && f[2] == cl.as:
		default:
			return nil, fmt.Errorf("mix line %d: %s acts as %s, not %s", n+1, f[0], strings.Replace(cl.as, "role", "role:<role>", 1), f[2])
		}
		mix = append(mix, e)
	}
	for _, name := range sortedKeys(classes) {
		if !seen[name] {
			return nil, fmt.Errorf("the mix leaves out the class %s; every class is played", name)
		}
	}
	return mix, nil
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

func newClient(usersFile, caFile, smtpName, prefix string) (*client, error) {
	// No proxy: the client reaches 127.0.0.1 only.
	c := &client{http: &http.Client{Timeout: 30 * time.Second, Transport: &http.Transport{Proxy: nil}}, token: os.Getenv("INTERNAL_API_TOKEN"),
		issuer: os.Getenv("OIDC_ISSUER"), prefix: prefix, apps: map[string][]app{}, byRole: map[string][]*user{},
		stats: map[string]*tally{}}
	if c.token == "" || c.issuer == "" {
		return nil, errors.New("INTERNAL_API_TOKEN and OIDC_ISSUER are required")
	}
	var cfg struct {
		Apps []struct {
			ID       string `json:"id"`
			Channels map[string]struct {
				Senders []string `json:"senders"`
			} `json:"channels"`
			SMTP bool `json:"smtp_submission"`
		} `json:"apps"`
		Providers map[string]*struct {
			Name string `json:"name"`
		} `json:"providers"`
	}
	if err := json.Unmarshal([]byte(os.Getenv("COMMSGUN_CONFIG")), &cfg); err != nil {
		return nil, errors.New("COMMSGUN_CONFIG is not the API's configuration")
	}
	var keys map[string]struct {
		Key   string `json:"key"`
		Class string `json:"class"`
	}
	if err := json.Unmarshal([]byte(os.Getenv("SERVICE_KEYS")), &keys); err != nil {
		return nil, errors.New("SERVICE_KEYS is not the API's service keys")
	}
	for _, a := range cfg.Apps {
		k, ok := keys[a.ID]
		if !ok {
			return nil, fmt.Errorf("SERVICE_KEYS has no key for the app %s", a.ID)
		}
		x := app{id: a.ID, key: k.Key}
		for _, ch := range sortedKeys(a.Channels) {
			x.channels = append(x.channels, ch)
			x.senders = append(x.senders, a.Channels[ch].Senders...)
		}
		c.apps[k.Class] = append(c.apps[k.Class], x)
	}
	if p := cfg.Providers["email"]; p != nil {
		c.provider = &p.Name
	}
	b, err := os.ReadFile(usersFile)
	if err != nil {
		return nil, err
	}
	for n, line := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		f := strings.Fields(line)
		if len(f) != 3 {
			return nil, fmt.Errorf("users line %d: want <role> <username> <subject>", n+1)
		}
		c.byRole[f[0]] = append(c.byRole[f[0]], &user{role: f[0], username: f[1], subject: f[2]})
	}
	pem, err := os.ReadFile(caFile)
	if err != nil {
		return nil, err
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(pem) {
		return nil, errors.New("the SMTP CA file holds no certificate")
	}
	c.tls = &tls.Config{ServerName: smtpName, RootCAs: pool, MinVersion: tls.VersionTLS12}
	return c, nil
}

// covers refuses a mix entry the settings cannot play: no app of the class, or no synthetic user of the role.
func (c *client) covers(e entry) error {
	cl := classes[e.name]
	switch {
	case e.role != "" && len(c.byRole[e.role]) == 0:
		return fmt.Errorf("the class %s needs a synthetic user of role %s; -users has none", e.name, e.role)
	case strings.HasPrefix(cl.as, "service:") && len(c.apps[strings.TrimPrefix(cl.as, "service:")]) == 0:
		return fmt.Errorf("the class %s needs an app with a key of %s; COMMSGUN_CONFIG and SERVICE_KEYS have none", e.name, cl.as)
	}
	return nil
}

func (c *client) users() int {
	n := 0
	for _, us := range c.byRole {
		n += len(us)
	}
	return n
}

func (c *client) play(e entry) {
	var u *user
	if e.role != "" {
		us := c.byRole[e.role]
		u = us[randInt(len(us))]
	}
	began := time.Now()
	outcome, err := classes[e.name].run(c, u)
	if err != nil {
		outcome = "transport_error"
	}
	c.statsMu.Lock()
	defer c.statsMu.Unlock()
	t := c.stats[e.name]
	if t == nil {
		t = &tally{errors: map[string]int{}}
		c.stats[e.name] = t
	}
	t.n++
	switch outcome {
	case ok:
		t.ok++
		t.ms = append(t.ms, time.Since(began).Milliseconds())
	case limited:
		t.limited++
	default:
		t.errors[outcome]++
	}
}

func (c *client) progress(elapsed time.Duration) {
	c.statsMu.Lock()
	defer c.statsMu.Unlock()
	n, errs := 0, 0
	for _, t := range c.stats {
		n += t.n
		for _, e := range t.errors {
			errs += e
		}
	}
	fmt.Printf("soak: %s: %d requests, %d errors\n", elapsed.Round(time.Second), n, errs)
}

// summary prints a line per class and fails on any error, or on a class without one expected answer.
func (c *client) summary(elapsed time.Duration, skipped int) error {
	c.statsMu.Lock()
	defer c.statsMu.Unlock()
	n, errs := 0, 0
	var failed []string
	fmt.Printf("%-20s %8s %8s %8s %8s %8s %8s\n", "class", "requests", "ok", "limited", "errors", "p50_ms", "p95_ms")
	for _, name := range sortedKeys(classes) {
		t := c.stats[name]
		if t == nil {
			t = &tally{errors: map[string]int{}}
		}
		e := 0
		for _, v := range t.errors {
			e += v
		}
		slices.Sort(t.ms)
		fmt.Printf("%-20s %8d %8d %8d %8d %8d %8d\n", name, t.n, t.ok, t.limited, e, pct(t.ms, 50), pct(t.ms, 95))
		for _, kind := range sortedKeys(t.errors) {
			fmt.Printf("  error %s: %d\n", kind, t.errors[kind])
		}
		n += t.n
		errs += e
		if t.ok == 0 {
			failed = append(failed, name)
		}
	}
	secs := elapsed.Seconds()
	fmt.Printf("soak: %d requests in %s (%.2f/s), %d errors, %d ticks skipped with every worker busy\n",
		n, elapsed.Round(time.Second), float64(n)/secs, errs, skipped)
	if errs > 0 || len(failed) > 0 {
		return fmt.Errorf("%d errors; classes with no expected answer: %v", errs, failed)
	}
	return nil
}

func pct(ms []int64, p int) int64 {
	if len(ms) == 0 {
		return 0
	}
	return ms[(len(ms)-1)*p/100]
}

func randInt(n int) int {
	v, err := rand.Int(rand.Reader, big.NewInt(int64(n)))
	if err != nil {
		panic(err)
	}
	return int(v.Int64())
}

func randHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func pick[T any](s []T) T { return s[randInt(len(s))] }

// --- enqueue (9200) ---------------------------------------------------------------------------------------------

func (c *client) post(url string, header map[string]string, body []byte) (int, []byte, error) {
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	for k, v := range header {
		req.Header.Set(k, v)
	}
	res, err := c.http.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer res.Body.Close()
	b, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	return res.StatusCode, b, err
}

func status(code int) string { return fmt.Sprintf("status_%d", code) }

func enqueueBody(a app) []byte {
	ch := pick(a.channels)
	var m map[string]any
	if ch == "sms" {
		m = map[string]any{"channel": "sms", "to": []string{fmt.Sprintf("+1202555%04d", 100+randInt(100))}, "body": "soak"}
	} else {
		to := []string{"soak-" + randHex(4) + "@" + domain}
		if randInt(2) == 0 {
			to = append(to, "soak-"+randHex(4)+"@"+domain)
		}
		m = map[string]any{"channel": ch, "to": to, "subject": "soak", "text": "soak " + randHex(8)}
	}
	b, _ := json.Marshal(m)
	return b
}

func (c *client) send(a app, key, idk string, body []byte) (int, []byte, error) {
	return c.post(enqueueURL+"/v1/messages", map[string]string{"X-Commsgun-App": a.id, "Authorization": "Bearer " + key,
		"Idempotency-Key": idk}, body)
}

func (c *client) enqueue(*user) (string, error) {
	a := pick(c.apps["app"])
	r := repeat{app: a, key: a.key, idk: "soak-" + randHex(8), body: enqueueBody(a)}
	code, _, err := c.send(a, r.key, r.idk, r.body)
	switch {
	case err != nil:
		return "", err
	case code == http.StatusAccepted:
		c.mu.Lock()
		c.accepted = append(c.accepted, r)
		if len(c.accepted) > 256 {
			c.accepted = c.accepted[1:]
		}
		c.mu.Unlock()
		return ok, nil
	case code == http.StatusTooManyRequests:
		return limited, nil
	}
	return status(code), nil
}

// enqueueRepeat sends an accepted request again: the same app, key and body answer 200 and duplicate.
func (c *client) enqueueRepeat(u *user) (string, error) {
	c.mu.Lock()
	var r *repeat
	if len(c.accepted) > 0 {
		r = &c.accepted[randInt(len(c.accepted))]
	}
	c.mu.Unlock()
	if r == nil {
		return c.enqueue(u)
	}
	code, b, err := c.send(r.app, r.key, r.idk, r.body)
	switch {
	case err != nil:
		return "", err
	case code == http.StatusOK && bytes.Contains(b, []byte(`"duplicate":true`)):
		return ok, nil
	case code == http.StatusTooManyRequests:
		return limited, nil
	case code == http.StatusOK:
		return "not_duplicate", nil
	}
	return status(code), nil
}

// enqueueWrongKey sends with a key that is not the app's: 401, nothing queued.
func (c *client) enqueueWrongKey(*user) (string, error) {
	a := pick(c.apps["app"])
	code, _, err := c.send(a, "wrong-"+randHex(16), "soak-"+randHex(8), enqueueBody(a))
	switch {
	case err != nil:
		return "", err
	case code == http.StatusUnauthorized:
		return ok, nil
	}
	return status(code), nil
}

// --- SMTP submission (9203) -------------------------------------------------------------------------------------

// smtpSubmit submits one message over STARTTLS with the dummy pair, AUTH PLAIN with an smtp-class app's dummy key.
func (c *client) smtpSubmit(*user) (string, error) {
	a := pick(c.apps["smtp"])
	if len(a.senders) == 0 {
		return "no_sender", nil
	}
	s, err := smtp.Dial(smtpAddr)
	if err != nil {
		return "", err
	}
	defer s.Close()
	outcome := func(step string, err error) (string, error) {
		var te *textproto.Error
		if errors.As(err, &te) {
			if te.Code == 421 || te.Code == 450 || te.Code == 451 || te.Code == 452 {
				return limited, nil
			}
			return fmt.Sprintf("smtp_%s_%d", step, te.Code), nil
		}
		return "", err
	}
	if err := s.Hello("client." + domain); err != nil {
		return outcome("ehlo", err)
	}
	if err := s.StartTLS(c.tls); err != nil {
		return outcome("starttls", err)
	}
	// net/smtp's PLAIN checks the name it dialled, after TLS.
	if err := s.Auth(smtp.PlainAuth("", a.id, a.key, "127.0.0.1")); err != nil {
		return outcome("auth", err)
	}
	from := pick(a.senders)
	if i := strings.LastIndex(from, "<"); i >= 0 {
		from = strings.TrimSuffix(from[i+1:], ">")
	}
	rcpt := "soak-" + randHex(4) + "@" + domain
	if err := s.Mail(from); err != nil {
		return outcome("mail", err)
	}
	if err := s.Rcpt(rcpt); err != nil {
		return outcome("rcpt", err)
	}
	w, err := s.Data()
	if err != nil {
		return outcome("data", err)
	}
	msg := strings.Join([]string{"From: <" + from + ">", "To: <" + rcpt + ">", "Subject: soak",
		"Message-ID: <soak-" + randHex(8) + "@" + domain + ">", "Date: " + time.Now().UTC().Format(time.RFC1123Z),
		"Content-Type: text/plain; charset=us-ascii", "", "soak", ""}, "\r\n")
	if _, err := io.WriteString(w, msg); err != nil {
		return "", err
	}
	if err := w.Close(); err != nil {
		return outcome("data", err)
	}
	_ = s.Quit()
	return ok, nil
}

// --- the dashboard's RPCs (9201) --------------------------------------------------------------------------------

// rpc calls a Connect method with JSON, as the UI server does: the internal token, and the user's session if any.
func (c *client) rpc(method, session string, body any, header map[string]string) (int, []byte, error) {
	b, err := json.Marshal(body)
	if err != nil {
		return 0, nil, err
	}
	h := map[string]string{"Authorization": "Bearer " + c.token, "Connect-Protocol-Version": "1"}
	if session != "" {
		h["X-Session-Token"] = session
	}
	for k, v := range header {
		h[k] = v
	}
	return c.post(apiURL+"/"+method, h, b)
}

// session returns u's session, signing in through CreateOIDCSession (the internal token, the issuer, the subject
// and the groups that grant the role) when u has none or fresh is set.
func (c *client) session(u *user, fresh bool) (string, error) {
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.session != "" && !fresh {
		return u.session, nil
	}
	token, outcome, err := c.signIn(u)
	if err != nil {
		return "", err
	}
	if outcome != ok {
		return "", errors.New(outcome)
	}
	u.session = token
	return token, nil
}

func (c *client) signIn(u *user) (string, string, error) {
	code, b, err := c.rpc("tenantkit.identity.v1.SessionService/CreateOIDCSession", "", map[string]any{
		"issuer": c.issuer, "subject": u.subject, "username": u.username, "groups": []string{c.prefix + u.role},
	}, nil)
	if err != nil {
		return "", "", err
	}
	if code != http.StatusOK {
		return "", status(code), nil
	}
	var res struct {
		SessionToken string `json:"sessionToken"`
	}
	if json.Unmarshal(b, &res) != nil || res.SessionToken == "" {
		return "", "no_session_token", nil
	}
	return res.SessionToken, ok, nil
}

// signInOut signs a synthetic user in and out again, as a browser's sign-in and sign-out do through the UI server.
func (c *client) signInOut(u *user) (string, error) {
	token, outcome, err := c.signIn(u)
	if err != nil || outcome != ok {
		return outcome, err
	}
	code, _, err := c.rpc("tenantkit.identity.v1.SessionService/SignOut", "", map[string]string{"sessionToken": token}, nil)
	switch {
	case err != nil:
		return "", err
	case code != http.StatusOK:
		return "sign_out_" + status(code), nil
	}
	return ok, nil
}

// call calls a dashboard method as u, signing in again once if the session has ended.
func (c *client) call(u *user, method string, body any, header map[string]string) (int, []byte, error) {
	for attempt := 0; ; attempt++ {
		s, err := c.session(u, false)
		if err != nil {
			return 0, nil, err
		}
		code, b, err := c.rpc("commsgun.v1.CommsgunService/"+method, s, body, header)
		if err != nil || code != http.StatusUnauthorized || attempt > 0 {
			return code, b, err
		}
		u.mu.Lock()
		if u.session == s {
			u.session = ""
		}
		u.mu.Unlock()
	}
}

func rpcRead(method string) func(c *client, u *user) (string, error) {
	return func(c *client, u *user) (string, error) {
		code, _, err := c.call(u, method, map[string]any{}, nil)
		switch {
		case err != nil:
			return "", err
		case code == http.StatusOK:
			return ok, nil
		}
		return status(code), nil
	}
}

// messages lists the newest messages, then reads the first one listed, as the dashboard's list and detail do.
func (c *client) messages(u *user) (string, error) {
	code, b, err := c.call(u, "ListMessages", map[string]any{}, nil)
	if err != nil {
		return "", err
	}
	if code != http.StatusOK {
		return status(code), nil
	}
	var res struct {
		Items []struct {
			ID string `json:"id"`
		} `json:"items"`
	}
	if json.Unmarshal(b, &res) != nil {
		return "bad_list", nil
	}
	if len(res.Items) == 0 {
		return ok, nil
	}
	code, _, err = c.call(u, "GetMessage", map[string]string{"id": res.Items[0].ID}, nil)
	switch {
	case err != nil:
		return "", err
	case code == http.StatusOK:
		return ok, nil
	}
	return "get_" + status(code), nil
}

// probe sends the dashboard's probe: email to a synthetic address, naming the provider the configuration has.
func (c *client) probe(u *user) (string, error) {
	expected := map[string]any{}
	if c.provider != nil {
		expected["name"] = *c.provider
	}
	code, _, err := c.call(u, "SendProbe", map[string]any{"channel": "email", "to": "probe-" + randHex(4) + "@" + domain,
		"expectedProvider": expected}, map[string]string{"Idempotency-Key": "soak-probe-" + randHex(8)})
	switch {
	case err != nil:
		return "", err
	case code == http.StatusOK:
		return ok, nil
	case code == http.StatusTooManyRequests:
		return limited, nil
	}
	return status(code), nil
}

// ready waits for 9200's /healthz to answer 200.
func (c *client) ready(ctx context.Context, wait time.Duration) error {
	end := time.Now().Add(wait)
	for {
		res, err := c.http.Get(enqueueURL + "/healthz")
		if err == nil {
			_ = res.Body.Close()
			if res.StatusCode == http.StatusOK {
				return nil
			}
		}
		if time.Now().After(end) {
			return fmt.Errorf("the API's /healthz did not answer 200 within %s", wait)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(500 * time.Millisecond):
		}
	}
}

// --- the platform's probes ----------------------------------------------------------------------------------------

// health asks what the platform's probes ask on 9200: /healthz answers 200, and /healthz/backlog 200 or, with a
// backlog, 503.
func (c *client) health(*user) (string, error) {
	for _, p := range []struct {
		path string
		want []int
	}{{"/healthz", []int{200}}, {"/healthz/backlog", []int{200, 503}}} {
		res, err := c.http.Get(enqueueURL + p.path)
		if err != nil {
			return "", err
		}
		_, _ = io.Copy(io.Discard, io.LimitReader(res.Body, 1<<16))
		_ = res.Body.Close()
		if !slices.Contains(p.want, res.StatusCode) {
			return strings.ReplaceAll(strings.TrimPrefix(p.path, "/"), "/", "_") + "_" + status(res.StatusCode), nil
		}
	}
	return ok, nil
}

// serviceKeys writes a SERVICE_KEYS value for COMMSGUN_CONFIG: one fresh random key per app, by its class.
func serviceKeys(w io.Writer) error {
	var cfg struct {
		Apps []struct {
			ID   string `json:"id"`
			SMTP bool   `json:"smtp_submission"`
		} `json:"apps"`
	}
	if err := json.Unmarshal([]byte(os.Getenv("COMMSGUN_CONFIG")), &cfg); err != nil || len(cfg.Apps) == 0 {
		return errors.New("COMMSGUN_CONFIG is not the API's configuration")
	}
	type key struct {
		Key   string `json:"key"`
		Class string `json:"class"`
	}
	keys := map[string]key{}
	for _, a := range cfg.Apps {
		k := key{Key: randHex(24), Class: "app"}
		if a.SMTP {
			k.Class = "smtp"
		}
		keys[a.ID] = k
	}
	b, err := json.Marshal(keys)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "%s\n", b)
	return err
}
