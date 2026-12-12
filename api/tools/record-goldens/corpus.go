package main

import (
	"fmt"
	"strings"

	"github.com/davcs86/commsgun/api/tools/record-goldens/golden"
)

// kase is one golden file: <family>/<name>.json. Inputs only; Run fills the answers.
type kase struct {
	family, name string
	g            golden.Golden
}

const defaultBody = `{"channel":"email","to":["rcpt@golden.example"],"subject":"Golden subject","text":"Golden text"}`

// enq is an enqueue request as app with idempotency key k; mods change it.
func enq(app, k, body string, mods ...func(*golden.Request)) *golden.Request {
	r := &golden.Request{Method: "POST", Path: "/v1/messages", Body: body, Headers: map[string]string{
		"content-type":    "application/json",
		"x-commsgun-app":  app,
		"authorization":   "Bearer {{key:" + app + "}}",
		"idempotency-key": k,
	}}
	for _, m := range mods {
		m(r)
	}
	return r
}

func header(k, v string) func(*golden.Request) { return func(r *golden.Request) { r.Headers[k] = v } }
func drop(k string) func(*golden.Request)      { return func(r *golden.Request) { delete(r.Headers, k) } }

func get(path string) *golden.Request    { return &golden.Request{Method: "GET", Path: path} }
func postTo(path string) *golden.Request { return &golden.Request{Method: "POST", Path: path} }

func ex(r *golden.Request) golden.Action {
	return golden.Action{Exchange: &golden.Exchange{Request: r}}
}

func email(fields string) string {
	return `{"channel":"email","to":["rcpt@golden.example"],` + fields + `}`
}

func recipients(n int) string {
	out := make([]string, n)
	for i := range out {
		out[i] = fmt.Sprintf(`"r%d@golden.example"`, i+1)
	}
	return "[" + strings.Join(out, ",") + "]"
}

// enqueueCases: K4 (handler.go:24-45,100-134; validate.go:57-213; submit.go:45-171), K5 and K6 on 9200, K1's 404.
func enqueueCases() []kase {
	c := func(name string, req *golden.Request, setup ...golden.Action) kase {
		return kase{"enqueue", name, golden.Golden{Setup: setup, Request: req}}
	}
	keyChars := strings.Repeat("Az09._:-", 25)
	return []kase{
		// 202 and what it stores
		c("accepted_email_default_sender", enq("golden", "k-accepted", defaultBody)),
		c("accepted_email_every_field", enq("golden", "k-every-field",
			`{"channel":"email","to":["A.Rcpt@golden.example","a.rcpt@golden.example","b.rcpt@golden.example"],`+
				`"from":"Golden Alerts <ALERTS@golden.example>","subject":"Grüße ✓","text":"Golden text",`+
				`"html":"<p>Golden html</p>","reply_to":"Replies <replies@golden.example>",`+
				`"expires_at":"2026-12-12T11:20:30Z"}`)),
		c("accepted_sms_held_no_provider", enq("golden", "k-sms",
			`{"channel":"sms","to":["+15551234567"],"body":"Golden SMS"}`)),
		c("accepted_lowercase_bearer", enq("golden", "k-lower", defaultBody, header("authorization", "bearer {{key:golden}}"))),
		c("accepted_idempotency_key_200", enq("golden", keyChars, defaultBody)),
		c("accepted_xff_first_entry", enq("golden", "k-xff", defaultBody, header("x-forwarded-for", "203.0.113.7, 10.0.0.1"))),
		c("accepted_xff_invalid_falls_back", enq("golden", "k-xff-bad", defaultBody, header("x-forwarded-for", "not-an-ip"))),
		func() kase {
			r := enq("golden", "k-cap", defaultBody+"{{repeat}}")
			r.Repeat = &golden.Repeat{Unit: " ", Times: 262144 - len(defaultBody)}
			return c("accepted_body_at_cap", r)
		}(),
		// idempotency: 200, 409
		c("duplicate_same_body", enq("golden", "k-dup", defaultBody), ex(enq("golden", "k-dup", defaultBody))),
		c("duplicate_reordered_body", enq("golden", "k-dup-order",
			`{ "text": "Golden text", "subject": "Golden subject", "to": ["rcpt@golden.example"], "channel": "email" }`),
			ex(enq("golden", "k-dup-order", defaultBody))),
		c("idempotency_conflict", enq("golden", "k-conflict", email(`"subject":"Other subject","text":"Golden text"`)),
			ex(enq("golden", "k-conflict", defaultBody))),
		// 429
		c("rate_limited_minute", enq("minute", "k-minute-2", defaultBody), ex(enq("minute", "k-minute-1", defaultBody))),
		c("rate_limited_day", enq("day", "k-day-3", defaultBody),
			ex(enq("day", "k-day-1", defaultBody)), ex(enq("day", "k-day-2", defaultBody))),
		// 413, 405, 404
		func() kase {
			r := enq("golden", "k-too-large", "{}{{repeat}}")
			r.Repeat = &golden.Repeat{Unit: " ", Times: 262144 - 2 + 1}
			return c("too_large", r)
		}(),
		c("method_not_allowed", get("/v1/messages")),
		c("not_found_unknown_path", get("/v1/unknown")),
		c("not_found_messages_subpath", get("/v1/messages/")),
		// 401
		c("unauthorized_no_credentials", enq("golden", "k-401", defaultBody, drop("authorization"), drop("x-commsgun-app"))),
		c("unauthorized_wrong_key", enq("golden", "k-401", defaultBody, header("authorization", "Bearer {{key:wrong}}"))),
		c("unauthorized_unknown_app", enq("golden", "k-401", defaultBody, header("x-commsgun-app", "nobody"))),
		c("unauthorized_basic_scheme", enq("golden", "k-401", defaultBody, header("authorization", "Basic {{key:golden}}"))),
		c("unauthorized_smtp_submission_app", enq("authelia", "k-401", defaultBody)),
		// 422 from the idempotency key (submit.go:61-66)
		c("idempotency_key_required", enq("golden", "", defaultBody, drop("idempotency-key"))),
		c("invalid_idempotency_key_charset", enq("golden", "bad key!", defaultBody)),
		c("invalid_idempotency_key_201", enq("golden", keyChars+"A", defaultBody)),
		// 422 from parse (validate.go:62-85, handler.go:106-110)
		c("invalid_json_syntax", enq("golden", "k-422", `{"channel":`)),
		c("invalid_json_trailing_data", enq("golden", "k-422", defaultBody+`{}`)),
		c("invalid_json_wrong_type", enq("golden", "k-422", `{"channel":"email","to":"rcpt@golden.example"}`)),
		c("invalid_json_unreadable_body", func() *golden.Request {
			r := enq("golden", "k-422", `{"channel"`, header("content-length", "100"))
			r.CloseWrite = true
			return r
		}()),
		c("unknown_field", enq("golden", "k-422", email(`"subject":"s","text":"t","cc":["x@golden.example"]`))),
		// 422 from validateRequest (validate.go:87-166)
		c("invalid_channel", enq("golden", "k-422", `{"channel":"fax","to":["rcpt@golden.example"]}`)),
		c("invalid_recipient_count_zero", enq("golden", "k-422", `{"channel":"email","to":[],"subject":"s","text":"t"}`)),
		c("invalid_recipient_count_eleven", enq("golden", "k-422", `{"channel":"email","to":`+recipients(11)+`,"subject":"s","text":"t"}`)),
		c("invalid_recipient_email", enq("golden", "k-422", `{"channel":"email","to":["not-an-address"],"subject":"s","text":"t"}`)),
		c("invalid_recipient_display_name", enq("golden", "k-422", `{"channel":"email","to":["Rcpt <rcpt@golden.example>"],"subject":"s","text":"t"}`)),
		c("invalid_recipient_crlf", enq("golden", "k-422", `{"channel":"email","to":["rcpt@golden.example\r\n"],"subject":"s","text":"t"}`)),
		c("invalid_recipient_sms", enq("golden", "k-422", `{"channel":"sms","to":["5551234567"],"body":"b"}`)),
		c("invalid_expires_at_format", enq("golden", "k-422", email(`"subject":"s","text":"t","expires_at":"tomorrow"`))),
		c("invalid_expires_at_past", enq("golden", "k-422", email(`"subject":"s","text":"t","expires_at":"2026-12-12T10:00:00Z"`))),
		c("invalid_expires_at_beyond_window", enq("golden", "k-422", email(`"subject":"s","text":"t","expires_at":"2026-12-13T10:20:31Z"`))),
		c("too_many_recipients_for_limit", enq("minute", "k-422", `{"channel":"email","to":`+recipients(2)+`,"subject":"s","text":"t"}`)),
		c("invalid_body_sms_empty", enq("golden", "k-422", `{"channel":"sms","to":["+15551234567"],"body":""}`)),
		c("invalid_body_sms_too_long", enq("golden", "k-422", `{"channel":"sms","to":["+15551234567"],"body":"`+strings.Repeat("x", 1601)+`"}`)),
		// 422 from emailContent (validate.go:169-213)
		c("invalid_subject_empty", enq("golden", "k-422", email(`"subject":"","text":"t"`))),
		c("invalid_subject_crlf", enq("golden", "k-422", email(`"subject":"a\r\nb","text":"t"`))),
		c("invalid_subject_too_long", enq("golden", "k-422", email(`"subject":"`+strings.Repeat("é", 999)+`","text":"t"`))),
		c("body_required", enq("golden", "k-422", email(`"subject":"s"`))),
		c("invalid_reply_to_crlf", enq("golden", "k-422", email(`"subject":"s","text":"t","reply_to":"r@golden.example\r\nBcc: x@golden.example"`))),
		c("invalid_reply_to_unparseable", enq("golden", "k-422", email(`"subject":"s","text":"t","reply_to":"not an address"`))),
		c("sender_required", enq("nodefault", "k-422", email(`"subject":"s","text":"t"`))),
		c("sender_not_allowed_unknown", enq("golden", "k-422", email(`"from":"other@golden.example","subject":"s","text":"t"`))),
		c("sender_not_allowed_crlf", enq("golden", "k-422", email(`"from":"ops@golden.example\r\n","subject":"s","text":"t"`))),
		c("sender_not_allowed_unparseable", enq("golden", "k-422", email(`"from":"not an address","subject":"s","text":"t"`))),
		// 403, 503, 500 (submit.go:96-100,117-129)
		c("channel_not_allowed", enq("nodefault", "k-403", `{"channel":"sms","to":["+15551234567"],"body":"b"}`)),
		c("unavailable_queue_full", enq("golden", "k-503", defaultBody), golden.Action{FillQueue: 10000}),
		c("internal_store_closed", enq("golden", "k-500", defaultBody), golden.Action{CloseDB: true}),
	}
}

// healthCases: both probes on 9200 (health.go:21-67), each answer.
func healthCases() []kase {
	c := func(name string, req *golden.Request, setup ...golden.Action) kase {
		return kase{"health", name, golden.Golden{Setup: setup, Request: req}}
	}
	tick := golden.Action{TickWorker: true}
	return []kase{
		c("healthz_ok", get("/healthz"), tick),
		c("healthz_worker_stale", get("/healthz"), tick, golden.Action{AdvanceMS: 30_001}),
		c("healthz_db_closed", get("/healthz"), tick, golden.Action{CloseDB: true}),
		c("healthz_method_not_allowed", postTo("/healthz"), tick),
		c("healthz_trailing_slash_not_found", get("/healthz/"), tick),
		c("backlog_ok_empty", get("/healthz/backlog")),
		c("backlog_over_threshold", get("/healthz/backlog"),
			ex(enq("golden", "k-backlog", defaultBody)), golden.Action{AdvanceMS: 15*60_000 + 1_000}),
		c("backlog_at_threshold", get("/healthz/backlog"),
			ex(enq("golden", "k-backlog", defaultBody)), golden.Action{AdvanceMS: 15 * 60_000}),
		c("backlog_held_not_counted", get("/healthz/backlog"),
			ex(enq("golden", "k-backlog-sms", `{"channel":"sms","to":["+15551234567"],"body":"Golden SMS"}`)),
			golden.Action{AdvanceMS: 16 * 60_000}),
		c("backlog_db_closed", get("/healthz/backlog"), golden.Action{CloseDB: true}),
		c("backlog_method_not_allowed", postTo("/healthz/backlog")),
	}
}

const (
	crlf        = "\r\n"
	autheliaHdr = "From: Authelia <authelia@golden.example>" + crlf
)

// message is a DATA payload with its terminating dot line.
func message(headers, body string) string {
	return headers + crlf + body + crlf + "." + crlf
}

func plainMessage(id, subject, body string) string {
	return message(autheliaHdr+"To: user@golden.example"+crlf+"Subject: "+subject+crlf+"Message-ID: <"+id+">"+crlf, body)
}

// session is a submission up to and including AUTH as app (STARTTLS first, as Authelia does).
func session(app string) []string {
	return []string{"<connect>", "EHLO client.example" + crlf, "STARTTLS" + crlf, "<tls>",
		"EHLO client.example" + crlf, "AUTH PLAIN {{plain::" + app + ":" + app + "}}" + crlf}
}

// send is one transaction: MAIL, one RCPT per recipient, DATA and the payload.
func send(from string, rcpts []string, payload string) []string {
	out := []string{"MAIL FROM:<" + from + ">" + crlf}
	for _, r := range rcpts {
		out = append(out, "RCPT TO:<"+r+">"+crlf)
	}
	return append(out, "DATA"+crlf, payload)
}

func join(parts ...[]string) []string {
	var out []string
	for _, p := range parts {
		out = append(out, p...)
	}
	return out
}

var (
	quit  = []string{"QUIT" + crlf}
	user  = []string{"user@golden.example"}
	from0 = "authelia@golden.example"
)

// smtpCases: K7 on 9203 (server.go:23-181, message.go:35-123), one per reply of spec 12.8.
func smtpCases() []kase {
	c := func(name string, cmds []string, setup ...golden.Action) kase {
		return kase{"smtp", name, golden.Golden{Setup: setup, Request: &golden.Request{Commands: cmds}}}
	}
	ok := plainMessage("golden-1@golden.example", "Golden reset link", "Golden body.")
	multipart := message(autheliaHdr+
		"To: user@golden.example"+crlf+
		"Subject: =?utf-8?q?Gr=C3=BC=C3=9Fe?="+crlf+
		"Reply-To: Support <support@golden.example>"+crlf+
		"Message-ID: <golden-multipart@golden.example>"+crlf+
		"MIME-Version: 1.0"+crlf+
		`Content-Type: multipart/alternative; boundary="b1"`+crlf,
		"--b1"+crlf+
			"Content-Type: text/plain; charset=utf-8"+crlf+
			"Content-Transfer-Encoding: quoted-printable"+crlf+crlf+
			"Gr=C3=BC=C3=9Fe aus dem Golden."+crlf+
			"--b1"+crlf+
			"Content-Type: text/html; charset=utf-8"+crlf+
			"Content-Transfer-Encoding: base64"+crlf+crlf+
			"PHA+R29sZGVuIGh0bWw8L3A+"+crlf+
			"--b1--")
	refused := func(name, payload string) kase {
		return c(name, join(session("authelia"), send(from0, user, payload), quit))
	}
	var eleven []string
	for i := range 10 {
		eleven = append(eleven, send(from0, user, plainMessage(fmt.Sprintf("golden-%d@golden.example", i+1), "s", "b"))...)
	}
	var elevenRcpts []string
	for i := range 11 {
		elevenRcpts = append(elevenRcpts, fmt.Sprintf("r%d@golden.example", i+1))
	}
	oversize := message(autheliaHdr+"Subject: big"+crlf+"Message-ID: <golden-big@golden.example>"+crlf, "{{repeat}}")
	return []kase{
		c("queued_text_plain", join(session("authelia"), send(from0, user, ok), quit)),
		c("queued_multipart_alternative", join(session("authelia"),
			send(from0, []string{"user@golden.example", "other@golden.example"}, multipart), quit)),
		c("duplicate_message_id", join(session("authelia"), send(from0, user, ok), send(from0, user, ok), quit)),
		c("idempotency_conflict_message_id", join(session("authelia"), send(from0, user, ok),
			send(from0, user, plainMessage("golden-1@golden.example", "Golden reset link", "Other body.")), quit)),
		c("mail_before_starttls", []string{"<connect>", "EHLO client.example" + crlf, "MAIL FROM:<" + from0 + ">" + crlf, "QUIT" + crlf}),
		c("auth_before_starttls", []string{"<connect>", "EHLO client.example" + crlf, "AUTH PLAIN {{plain::authelia:authelia}}" + crlf, "QUIT" + crlf}),
		c("mail_before_auth", join(session("authelia")[:5], []string{"MAIL FROM:<" + from0 + ">" + crlf}, quit)),
		c("auth_wrong_key", join(session("authelia")[:5], []string{"AUTH PLAIN {{plain::authelia:wrong}}" + crlf}, quit)),
		c("auth_http_only_app", join(session("authelia")[:5], []string{"AUTH PLAIN {{plain::golden:golden}}" + crlf}, quit)),
		c("auth_identity_mismatch", join(session("authelia")[:5], []string{"AUTH PLAIN {{plain:smtp-pm2:authelia:authelia}}" + crlf}, quit)),
		c("auth_unknown_mechanism", join(session("authelia")[:5], []string{"AUTH LOGIN" + crlf}, quit)),
		c("mail_from_not_allowed", join(session("authelia"), []string{"MAIL FROM:<other@golden.example>" + crlf}, quit)),
		refused("header_from_differs", message("From: Other <other@golden.example>"+crlf+"Subject: s"+crlf+
			"Message-ID: <golden-from@golden.example>"+crlf, "b")),
		c("rcpt_unparseable", join(session("authelia"), []string{"MAIL FROM:<" + from0 + ">" + crlf, "RCPT TO:<not-an-address>" + crlf}, quit)),
		c("rcpt_address_checks", join(session("authelia"), []string{"MAIL FROM:<" + from0 + ">" + crlf,
			"RCPT TO:<user@[192.0.2.1]>" + crlf, "RCPT TO:<a..b@golden.example>" + crlf, "RCPT TO:<user@golden.example.>" + crlf}, quit)),
		c("rcpt_over_app_limit", join(session("smtp-pm2"), []string{"MAIL FROM:<" + from0 + ">" + crlf,
			"RCPT TO:<r1@golden.example>" + crlf, "RCPT TO:<r2@golden.example>" + crlf, "RCPT TO:<r3@golden.example>" + crlf}, quit)),
		func() kase {
			cmds := join(session("authelia"), []string{"MAIL FROM:<" + from0 + ">" + crlf})
			for _, r := range elevenRcpts {
				cmds = append(cmds, "RCPT TO:<"+r+">"+crlf)
			}
			return c("rcpt_eleventh", append(cmds, quit...))
		}(),
		func() kase {
			k := c("data_over_size", join(session("authelia"), send(from0, user, oversize), quit))
			k.g.Request.Repeat = &golden.Repeat{Unit: strings.Repeat("x", 76) + crlf, Times: 262144/78 + 1}
			return k
		}(),
		refused("no_message_id", message(autheliaHdr+"Subject: s"+crlf, "b")),
		refused("duplicate_subject_header", message(autheliaHdr+"Subject: one"+crlf+"Subject: two"+crlf+
			"Message-ID: <golden-dupsubj@golden.example>"+crlf, "b")),
		refused("attachment_multipart_mixed", message(autheliaHdr+"Subject: s"+crlf+
			"Message-ID: <golden-mixed@golden.example>"+crlf+`Content-Type: multipart/mixed; boundary="b2"`+crlf,
			"--b2"+crlf+"Content-Type: text/plain"+crlf+crlf+"b"+crlf+
				"--b2"+crlf+"Content-Type: application/pdf"+crlf+"Content-Disposition: attachment"+crlf+crlf+"x"+crlf+"--b2--")),
		refused("charset_iso_8859_1", message(autheliaHdr+"Subject: s"+crlf+"Message-ID: <golden-latin1@golden.example>"+crlf+
			"Content-Type: text/plain; charset=iso-8859-1"+crlf, "b")),
		refused("bad_reply_to", message(autheliaHdr+"Subject: s"+crlf+"Reply-To: not an address"+crlf+
			"Message-ID: <golden-replyto@golden.example>"+crlf, "b")),
		refused("subject_crlf_encoded", message(autheliaHdr+"Subject: =?utf-8?q?a=0D=0Ab?="+crlf+
			"Message-ID: <golden-subjcrlf@golden.example>"+crlf, "b")),
		refused("subject_too_long", message(autheliaHdr+"Subject: "+strings.Repeat("s", 999)+crlf+
			"Message-ID: <golden-subjlong@golden.example>"+crlf, "b")),
		// no body at all: the blank line after the headers is followed by the terminating dot
		refused("body_required_empty", autheliaHdr+"Subject: s"+crlf+"Message-ID: <golden-empty@golden.example>"+crlf+crlf+"."+crlf),
		refused("body_only_line_break", message(autheliaHdr+"Subject: s"+crlf+"Message-ID: <golden-crlf@golden.example>"+crlf, "")),
		c("rate_limited", join(session("smtp-pd1"),
			send(from0, user, plainMessage("golden-pd1-a@golden.example", "s", "b")),
			send(from0, user, plainMessage("golden-pd1-b@golden.example", "s", "b")), quit)),
		c("eleventh_message_on_connection", join(session("authelia"), eleven,
			[]string{"MAIL FROM:<" + from0 + ">" + crlf}, quit)),
		c("session_cap", []string{"<connect>", "EHLO client.example" + crlf, "QUIT" + crlf}, golden.Action{HoldSessions: 8}),
		c("tls_below_1_2_refused", []string{"<connect>", "EHLO client.example" + crlf, "STARTTLS" + crlf, "<tls1.1>"}),
	}
}

// resendCases: one Resend send per body shape (provider/resend.go:45-73): the worker's request after one enqueue.
func resendCases() []kase {
	answer := func(id string) *golden.Response {
		return &golden.Response{Status: 200, Headers: map[string]string{"content-type": "application/json"}, Body: `{"id":"` + id + `"}`}
	}
	c := func(name, body string) kase {
		return kase{"resend", name, golden.Golden{Setup: []golden.Action{ex(enq("golden", "k-"+name, body))},
			Response: answer("re_golden_" + name)}}
	}
	return []kase{
		c("text_only", email(`"from":"ops@golden.example","subject":"Golden subject","text":"Golden text"`)),
		c("html_only", email(`"subject":"Golden subject","html":"<p>Golden & html</p>"`)),
		c("text_and_html", email(`"subject":"Grüße ✓","text":"Golden text","html":"<p>Golden html</p>"`)),
		c("text_html_reply_to", email(`"subject":"Golden subject","text":"Golden text","html":"<p>Golden html</p>",`+
			`"reply_to":"Replies <replies@golden.example>"`)),
	}
}

func corpus() []kase {
	return join2(enqueueCases(), healthCases(), smtpCases(), resendCases())
}

func join2(parts ...[]kase) []kase {
	var out []kase
	for _, p := range parts {
		out = append(out, p...)
	}
	return out
}
