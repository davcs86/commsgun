// Package golden runs one golden case against commsgun's own packages in process: the recorder fills a case's
// outputs from it, and the replay test compares a recorded file with a fresh run.
package golden

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// Families are the goldens' directories, one per wire.
var Families = []string{"enqueue", "health", "smtp", "resend"}

// Golden is one case: the actions before it, the request, the answer and the rows it wrote; the per-family meaning of
// request and response is in tools/record-goldens/README.md.
type Golden struct {
	Setup    []Action  `json:"setup,omitempty"`
	Request  *Request  `json:"request"`
	Response *Response `json:"response"`
	Stored   *Stored   `json:"stored,omitempty"`
}

// Action is one step before the request, applied in order; exactly one field is set.
type Action struct {
	Exchange     *Exchange `json:"exchange,omitempty"`
	AdvanceMS    int64     `json:"advance_ms,omitempty"`
	TickWorker   bool      `json:"tick_worker,omitempty"`
	CloseDB      bool      `json:"close_db,omitempty"`
	FillQueue    int       `json:"fill_queue,omitempty"`
	HoldSessions int       `json:"hold_smtp_sessions,omitempty"`
}

// Exchange is an enqueue request made during setup, with the answer it must get.
type Exchange struct {
	Request  *Request  `json:"request"`
	Response *Response `json:"response"`
}

// Request is sent as written, after placeholders (Expand) and {{repeat}} are filled in.
type Request struct {
	Method     string            `json:"method,omitempty"`
	Path       string            `json:"path,omitempty"`
	Headers    map[string]string `json:"headers,omitempty"`
	Body       string            `json:"body,omitempty"`
	Repeat     *Repeat           `json:"repeat,omitempty"`
	CloseWrite bool              `json:"close_write,omitempty"`
	Commands   []string          `json:"commands,omitempty"`
}

// Repeat replaces the one {{repeat}} in a body or command with Unit written Times times.
type Repeat struct {
	Unit  string `json:"unit"`
	Times int    `json:"times"`
}

type Response struct {
	Status  int               `json:"status,omitempty"`
	Headers map[string]string `json:"headers,omitempty"`
	Body    string            `json:"body,omitempty"`
	Replies []string          `json:"replies,omitempty"`
}

// Stored maps a table to the rows the request inserted or changed, in rowid order.
type Stored map[string][]map[string]any

const repeatMarker = "{{repeat}}"

func (r *Request) expandRepeat(s string) string {
	if r.Repeat == nil {
		return s
	}
	return strings.Replace(s, repeatMarker, strings.Repeat(r.Repeat.Unit, r.Repeat.Times), 1)
}

// Marshal is the one encoding of a golden file: two-space indent, no HTML escaping, a final newline.
func Marshal(g *Golden) ([]byte, error) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(g); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

func Read(path string) (*Golden, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var g Golden
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	dec.UseNumber()
	if err := dec.Decode(&g); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return &g, nil
}

// Files lists dir/<family>/*.json by name.
func Files(dir, family string) ([]string, error) {
	files, err := filepath.Glob(filepath.Join(dir, family, "*.json"))
	sort.Strings(files)
	return files, err
}

var (
	uuidPattern = regexp.MustCompile(`[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}`)
	datePattern = regexp.MustCompile(`(?i)"date"`)
)

// normalise replaces each id the case's database holds with its placeholder, numbered by rowid per kind, and refuses
// output that still holds a UUID, a Date header or a secret.
func normalise(raw []byte, ids map[string]string) ([]byte, error) {
	out := string(raw)
	for id, ph := range ids {
		out = strings.ReplaceAll(out, id, ph)
	}
	if m := uuidPattern.FindString(out); m != "" {
		return nil, fmt.Errorf("unnormalised id in output")
	}
	if datePattern.MatchString(out) {
		return nil, fmt.Errorf("a date header in output")
	}
	for _, s := range secrets() {
		if strings.Contains(out, s) {
			return nil, fmt.Errorf("a secret in output")
		}
	}
	return []byte(out), nil
}
