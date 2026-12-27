package golden

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// T0 is the fake clock's reading when each case starts: mid-minute and mid-day, so both windows' Retry-After are
// neither whole nor zero.
var T0 = time.Date(2026, 12, 12, 10, 20, 30, 250_000_000, time.UTC)

// SMTPServerName is the name on the submission listener's certificate; the client checks it.
const SMTPServerName = "smtp.commsgun.test"

// ResendAPIKey and the app keys are obvious test values; outputs are checked to hold none of them.
const (
	ResendAPIKey = "re_test_golden_not_a_real_key_0000000000"
	wrongKey     = "golden-test-wrong-key-not-a-secret-000000"

	credentialsKey = "golden-test-credentials-key-not-a-secret"
)

// app is one COMMSGUN_CONFIG app, and its SERVICE_KEYS entry (Key, class smtp when SMTP); each exists for the cases its
// comment names.
type app struct {
	ID       string         `json:"id"`
	Key      string         `json:"-"`
	SMTP     bool           `json:"smtp_submission,omitempty"`
	Window   int            `json:"send_window_seconds,omitempty"`
	Channels map[string]any `json:"channels"`
}

func email(perMinute, perDay int, senders []string, def string) map[string]any {
	c := map[string]any{"per_minute": perMinute, "per_day": perDay, "senders": senders}
	if def != "" {
		c["default_sender"] = def
	}
	return c
}

const (
	goldenSender   = "Golden Alerts <alerts@golden.example>"
	opsSender      = "ops@golden.example"
	autheliaSender = "Authelia <authelia@golden.example>"
)

func key(id string) string { return "golden-test-key-" + id + strings.Repeat("0", 32) }

var apps = []app{
	// the HTTP corpus: both channels, two senders, a default
	{ID: "golden", Key: key("golden"), Channels: map[string]any{
		"email": email(100, 1000, []string{goldenSender, opsSender}, goldenSender),
		"sms":   map[string]any{"per_minute": 100, "per_day": 1000}}},
	// sender_required and channel_not_allowed: no default sender, no sms
	{ID: "nodefault", Key: key("nodefault"), Channels: map[string]any{
		"email": email(100, 1000, []string{opsSender}, "")}},
	// 429 minute and too_many_recipients_for_limit
	{ID: "minute", Key: key("minute"), Channels: map[string]any{
		"email": email(1, 100, []string{opsSender}, opsSender)}},
	// 429 day
	{ID: "day", Key: key("day"), Channels: map[string]any{
		"email": email(10, 2, []string{opsSender}, opsSender)}},
	// SMTP submission as the edge sets it for authelia (send_window_seconds 3600); refused on HTTP
	{ID: "authelia", Key: key("authelia"), SMTP: true, Window: 3600, Channels: map[string]any{
		"email": email(100, 1000, []string{autheliaSender}, autheliaSender)}},
	// SMTP RCPT beyond per_minute
	{ID: "smtp-pm2", Key: key("smtp-pm2"), SMTP: true, Channels: map[string]any{
		"email": email(2, 1000, []string{autheliaSender}, autheliaSender)}},
	// SMTP rate_limited (day)
	{ID: "smtp-pd1", Key: key("smtp-pd1"), SMTP: true, Channels: map[string]any{
		"email": email(100, 1, []string{autheliaSender}, autheliaSender)}},
}

// ConfigJSON is COMMSGUN_CONFIG for every case: Resend for email, no SMS provider (messages are held).
func ConfigJSON() string {
	raw, err := json.Marshal(map[string]any{
		"apps":      apps,
		"providers": map[string]any{"email": map[string]any{"name": "resend", "per_minute": 100, "per_day": 1000}, "sms": nil},
	})
	if err != nil {
		panic(err)
	}
	return string(raw)
}

// ServiceKeysJSON is SERVICE_KEYS for every case: each app's key, class smtp for an smtp_submission app, else app.
func ServiceKeysJSON() string {
	keys := map[string]map[string]string{}
	for _, a := range apps {
		class := "app"
		if a.SMTP {
			class = "smtp"
		}
		keys[a.ID] = map[string]string{"key": a.Key, "class": class}
	}
	raw, err := json.Marshal(keys)
	if err != nil {
		panic(err)
	}
	return string(raw)
}

func env(k string) string {
	return map[string]string{
		"COMMSGUN_CONFIG": ConfigJSON(),
		"SERVICE_KEYS":    ServiceKeysJSON(),
		"RESEND_API_KEY":  ResendAPIKey,
		"CREDENTIALS_KEY": credentialsKey,
	}[k]
}

func secrets() []string {
	out := []string{ResendAPIKey, credentialsKey, wrongKey}
	for _, a := range apps {
		out = append(out, a.Key)
	}
	return out
}

func appKey(id string) (string, error) {
	if id == "wrong" {
		return wrongKey, nil
	}
	for _, a := range apps {
		if a.ID == id {
			return a.Key, nil
		}
	}
	return "", fmt.Errorf("no app %q", id)
}

// Expand fills the credential placeholders a golden may hold instead of a key:
// {{key:<app>|wrong}} is that app's key; {{plain:<authzid>:<user>:<app>|wrong}} is AUTH PLAIN's base64 response.
func Expand(s string) (string, error) {
	var b strings.Builder
	for {
		i := strings.Index(s, "{{")
		if i < 0 {
			b.WriteString(s)
			return b.String(), nil
		}
		j := strings.Index(s[i:], "}}")
		if j < 0 {
			b.WriteString(s)
			return b.String(), nil
		}
		inner := s[i+2 : i+j]
		kind, arg, _ := strings.Cut(inner, ":")
		var val string
		switch kind {
		case "key":
			k, err := appKey(arg)
			if err != nil {
				return "", err
			}
			val = k
		case "plain":
			parts := strings.Split(arg, ":")
			if len(parts) != 3 {
				return "", fmt.Errorf("plain placeholder needs authzid:user:app")
			}
			k, err := appKey(parts[2])
			if err != nil {
				return "", err
			}
			val = base64.StdEncoding.EncodeToString([]byte(parts[0] + "\x00" + parts[1] + "\x00" + k))
		default:
			b.WriteString(s[:i+j+2])
			s = s[i+j+2:]
			continue
		}
		b.WriteString(s[:i] + val)
		s = s[i+j+2:]
	}
}
