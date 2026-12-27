package golden

import (
	"bufio"
	"bytes"
	"context"
	"crypto/tls"
	"database/sql"
	"encoding/hex"
	"fmt"
	"io"
	"net"
	"net/http"
	"reflect"
	"slices"
	"sort"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

// ioTimeout bounds every read and write of a case; no case waits on a timer of its own.
const ioTimeout = 15 * time.Second

// Run executes g's setup and request against a fresh harness and returns the golden as observed, encoded and
// normalised: the recorder writes these bytes, and a replay compares them with the file.
func Run(family string, g *Golden, opts Options) (raw []byte, err error) {
	h, err := start(opts)
	if err != nil {
		return nil, err
	}
	defer func() {
		if cerr := h.close(); cerr != nil && err == nil {
			raw, err = nil, cerr
		}
	}()
	out := &Golden{Request: g.Request, Response: g.Response}
	for i, a := range g.Setup {
		got, err := h.apply(a)
		if err != nil {
			return nil, fmt.Errorf("setup[%d]: %w", i, err)
		}
		out.Setup = append(out.Setup, got)
	}
	before, err := snapshot(h.dbPath())
	if err != nil {
		return nil, err
	}
	switch family {
	case "enqueue", "health":
		if out.Response, err = h.http(g.Request); err != nil {
			return nil, err
		}
	case "smtp":
		replies, err := h.smtp(g.Request)
		if err != nil {
			return nil, err
		}
		out.Response = &Response{Replies: replies}
	case "resend":
		if out.Request, err = h.resendSend(g.Response); err != nil {
			return nil, err
		}
	default:
		return nil, fmt.Errorf("unknown family %q", family)
	}
	after, err := snapshot(h.dbPath())
	if err != nil {
		return nil, err
	}
	if family != "health" {
		stored, err := diff(before, after)
		if err != nil {
			return nil, err
		}
		out.Stored = &stored
	} else if !reflect.DeepEqual(before, after) {
		return nil, fmt.Errorf("a health request wrote rows")
	}
	ids, err := idPlaceholders(h.dbPath())
	if err != nil {
		return nil, err
	}
	encoded, err := Marshal(out)
	if err != nil {
		return nil, err
	}
	return normalise(encoded, ids)
}

func (h *harness) apply(a Action) (Action, error) {
	switch {
	case a.Exchange != nil:
		resp, err := h.http(a.Exchange.Request)
		return Action{Exchange: &Exchange{Request: a.Exchange.Request, Response: resp}}, err
	case a.AdvanceMS != 0:
		h.clk.Advance(time.Duration(a.AdvanceMS) * time.Millisecond)
	case a.TickWorker:
		if err := h.w.Tick(context.Background()); err != nil {
			return a, err
		}
	case a.CloseDB:
		if err := h.closeDB(); err != nil {
			return a, err
		}
	case a.FillQueue != 0:
		return a, h.fillQueue(a.FillQueue)
	case a.HoldSessions != 0:
		return a, h.holdSessions(a.HoldSessions)
	default:
		return a, fmt.Errorf("empty action")
	}
	return a, nil
}

func (h *harness) http(r *Request) (*Response, error) { return Send(h.enqAddr, r) }

// Send writes r to addr over one TCP connection exactly as recorded (net/http's client would normalise some of it)
// and reads one response. Every response header but Date is kept, names lower-cased.
func Send(addr string, r *Request) (*Response, error) {
	body, err := Expand(r.expandRepeat(r.Body))
	if err != nil {
		return nil, err
	}
	var b bytes.Buffer
	fmt.Fprintf(&b, "%s %s HTTP/1.1\r\nhost: commsgun.test\r\n", r.Method, r.Path)
	names := make([]string, 0, len(r.Headers))
	for k := range r.Headers {
		names = append(names, k)
	}
	sort.Strings(names)
	for _, k := range names {
		v, err := Expand(r.Headers[k])
		if err != nil {
			return nil, err
		}
		fmt.Fprintf(&b, "%s: %s\r\n", k, v)
	}
	if _, ok := r.Headers["content-length"]; !ok && (body != "" || r.Method == http.MethodPost) {
		fmt.Fprintf(&b, "content-length: %d\r\n", len(body))
	}
	b.WriteString("\r\n" + body)

	conn, err := net.DialTimeout("tcp", addr, ioTimeout)
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(ioTimeout))
	if _, err := conn.Write(b.Bytes()); err != nil {
		return nil, err
	}
	if r.CloseWrite {
		if err := conn.(*net.TCPConn).CloseWrite(); err != nil {
			return nil, err
		}
	}
	resp, err := http.ReadResponse(bufio.NewReader(conn), nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	out := &Response{Status: resp.StatusCode, Headers: map[string]string{}, Body: string(raw)}
	for k, vs := range resp.Header {
		if k != "Date" {
			out.Headers[lower(k)] = joinValues(vs)
		}
	}
	return out, nil
}

// smtp plays r.Commands on one connection; the markers <connect> and <tls> and the replies <eof> and
// <handshake failed> are as tools/record-goldens/README.md describes.
func (h *harness) smtp(r *Request) ([]string, error) {
	var conn net.Conn
	var rd *bufio.Reader
	defer func() {
		if conn != nil {
			conn.Close()
		}
	}()
	var replies []string
	for i, c := range r.Commands {
		if conn == nil && c != "<connect>" {
			return nil, fmt.Errorf("command %d before <connect>", i)
		}
		var rep string
		var err error
		switch c {
		case "<connect>":
			if conn, err = net.DialTimeout("tcp", h.smtpAddr, ioTimeout); err != nil {
				return nil, err
			}
			_ = conn.SetDeadline(time.Now().Add(ioTimeout))
			rd = bufio.NewReader(conn)
			rep = readReply(rd)
		case "<tls>":
			cfg := &tls.Config{ServerName: SMTPServerName, RootCAs: h.roots}
			tc := tls.Client(conn, cfg)
			if err := tc.Handshake(); err != nil {
				rep = "<handshake failed>"
			} else {
				conn, rd = tc, bufio.NewReader(tc)
				rep = "<" + tls.VersionName(tc.ConnectionState().Version) + ">"
			}
		default:
			cmd, err := Expand(r.expandRepeat(c))
			if err != nil {
				return nil, err
			}
			if _, err := io.WriteString(conn, cmd); err != nil {
				return nil, fmt.Errorf("command %d: %w", i, err)
			}
			rep = readReply(rd)
		}
		replies = append(replies, rep)
	}
	return replies, nil
}

// readReply reads one SMTP reply, every line of a multi-line one, as sent.
func readReply(rd *bufio.Reader) string {
	var b strings.Builder
	for {
		line, err := rd.ReadString('\n')
		b.WriteString(line)
		if err != nil {
			b.WriteString("<eof>")
			return b.String()
		}
		if len(line) < 4 || line[3] != '-' {
			return b.String()
		}
	}
}

// holdSessions opens n plaintext sessions (greeting and EHLO, which is when go-smtp asks for a session) and keeps them
// open until the case ends.
func (h *harness) holdSessions(n int) error {
	for range n {
		conn, err := net.DialTimeout("tcp", h.smtpAddr, ioTimeout)
		if err != nil {
			return err
		}
		h.held = append(h.held, conn)
		_ = conn.SetDeadline(time.Now().Add(ioTimeout))
		rd := bufio.NewReader(conn)
		if rep := readReply(rd); !strings.HasPrefix(rep, "220 ") {
			return fmt.Errorf("held session greeting %q", rep)
		}
		if _, err := io.WriteString(conn, "EHLO hold.example\r\n"); err != nil {
			return err
		}
		if rep := readReply(rd); !strings.HasPrefix(rep, "250") {
			return fmt.Errorf("held session EHLO %q", rep)
		}
	}
	return nil
}

// resendSend ticks the worker once with the stand-in answering resp, and returns the one request it received.
func (h *harness) resendSend(resp *Response) (*Request, error) {
	h.resend.mu.Lock()
	h.resend.resp = resp
	h.resend.mu.Unlock()
	if err := h.w.Tick(context.Background()); err != nil {
		return nil, err
	}
	h.resend.mu.Lock()
	defer h.resend.mu.Unlock()
	if len(h.resend.got) != 1 {
		return nil, fmt.Errorf("resend received %d requests, want 1", len(h.resend.got))
	}
	return h.resend.got[0], nil
}

// tables are the ones a request, a DATA or a send can write; the account tables are the admin API's.
var tables = []string{"requests", "messages", "attempts", "rate_counters", "provider_pauses"}

type tableRows struct {
	order []int64
	rows  map[int64]map[string]any
}

// addedColumns are the kit store's columns the legacy schema lacks, which the goldens do not cover.
var addedColumns = map[string][]string{"messages": {"pinned_until"}, "attempts": {"provider"}}

// snapshot reads every row of tables through a read-only connection of its own, so it works after close_db.
func snapshot(path string) (map[string]tableRows, error) {
	db, err := sql.Open("sqlite", "file:"+path+"?mode=ro")
	if err != nil {
		return nil, err
	}
	defer db.Close()
	out := map[string]tableRows{}
	for _, t := range tables {
		rows, err := db.Query(`SELECT rowid AS golden_rowid, * FROM ` + t + ` ORDER BY rowid`)
		if err != nil {
			return nil, err
		}
		tr := tableRows{rows: map[int64]map[string]any{}}
		cols, _ := rows.Columns()
		for rows.Next() {
			vals := make([]any, len(cols))
			ptrs := make([]any, len(cols))
			for i := range vals {
				ptrs[i] = &vals[i]
			}
			if err := rows.Scan(ptrs...); err != nil {
				rows.Close()
				return nil, err
			}
			row := map[string]any{}
			for i, c := range cols[1:] {
				if !slices.Contains(addedColumns[t], c) {
					row[c] = cell(vals[i+1])
				}
			}
			id := vals[0].(int64)
			tr.order = append(tr.order, id)
			tr.rows[id] = row
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return nil, err
		}
		out[t] = tr
	}
	return out, nil
}

// cell renders a BLOB as "hex:<lower-case hex>"; integers, text and NULL stay as they are.
func cell(v any) any {
	if b, ok := v.([]byte); ok {
		return "hex:" + hex.EncodeToString(b)
	}
	return v
}

// diff returns the rows after holds that before did not, or held differently; a deleted row is an error, since no
// case is expected to delete one.
func diff(before, after map[string]tableRows) (Stored, error) {
	out := Stored{}
	for _, t := range tables {
		b, a := before[t], after[t]
		for _, id := range b.order {
			if _, ok := a.rows[id]; !ok {
				return nil, fmt.Errorf("%s: a row was deleted", t)
			}
		}
		for _, id := range a.order {
			if old, ok := b.rows[id]; !ok || !reflect.DeepEqual(old, a.rows[id]) {
				out[t] = append(out[t], a.rows[id])
			}
		}
	}
	return out, nil
}

// idPlaceholders names every request and message id the case's database holds, numbered by rowid per kind.
func idPlaceholders(path string) (map[string]string, error) {
	db, err := sql.Open("sqlite", "file:"+path+"?mode=ro")
	if err != nil {
		return nil, err
	}
	defer db.Close()
	out := map[string]string{}
	for _, k := range []struct{ table, kind string }{{"requests", "request_id"}, {"messages", "message_id"}} {
		rows, err := db.Query(`SELECT id FROM ` + k.table + ` ORDER BY rowid`)
		if err != nil {
			return nil, err
		}
		n := 0
		for rows.Next() {
			var id string
			if err := rows.Scan(&id); err != nil {
				rows.Close()
				return nil, err
			}
			n++
			out[id] = fmt.Sprintf("{{%s:%d}}", k.kind, n)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func lower(s string) string { return strings.ToLower(s) }

func joinValues(vs []string) string { return strings.Join(vs, ", ") }
