package main

import (
	"bufio"
	"bytes"
	"context"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/davcs86/commsgun/api/tools/record-goldens/golden"
)

// The goldens and fixtures recorded from this commit (testdata/goldens/SOURCE; api/tools/record-goldens).
const (
	goldensDir = "../../../testdata/goldens"
	legacyDir  = "../../../testdata/legacy"
)

// TestEveryGoldenReproduced replays each golden on a fresh process as serve builds it, through the enqueue and SMTP
// listeners listeners.List returns, and requires the recorded file byte for byte after the recorder's normalisation
// (tools/record-goldens/README.md).
func TestEveryGoldenReproduced(t *testing.T) {
	for _, family := range golden.Families {
		files, err := golden.Files(goldensDir, family)
		if err != nil || len(files) == 0 {
			t.Fatalf("no %s goldens in %s (%v)", family, goldensDir, err)
		}
		for _, file := range files {
			t.Run(family+"/"+strings.TrimSuffix(filepath.Base(file), ".json"), func(t *testing.T) {
				t.Parallel()
				want, err := os.ReadFile(file)
				if err != nil {
					t.Fatal(err)
				}
				g, err := golden.Read(file)
				if err != nil {
					t.Fatal(err)
				}
				got, err := golden.Run(family, g, golden.Options{})
				if err != nil {
					t.Fatal(err)
				}
				if !bytes.Equal(got, want) {
					t.Errorf("not reproduced: %s", firstDifference(got, want))
				}
			})
		}
	}
}

// routingGoldens answer the same whatever the clock and the store hold, so serve itself must reproduce them: this
// holds the harness's wiring to what run builds.
var routingGoldens = []string{
	"enqueue/method_not_allowed", "enqueue/not_found_unknown_path", "enqueue/not_found_messages_subpath",
	"health/healthz_ok", "health/healthz_method_not_allowed", "health/healthz_trailing_slash_not_found",
	"health/backlog_ok_empty", "health/backlog_method_not_allowed",
}

// TestRoutingGoldensReproducedByRun replays routingGoldens against run serve, on 9200 at 127.0.0.1, with the kit
// settings the generated serve tests use and smoke-contract.sh's COMMSGUN_CONFIG (TestMain).
func TestRoutingGoldensReproducedByRun(t *testing.T) {
	env := map[string]string{"AUDIT_KEY": testAuditKey, "SERVICE_KEYS": testServiceKeys, "INTERNAL_API_TOKEN": testInternalToken,
		"OIDC_ISSUER": testIssuer, "DATA_DIR": t.TempDir(), "ENQUEUE_ADDR": "127.0.0.1:9200", "ADMIN_ADDR": "127.0.0.1:9201",
		"SMTP_ADDR": ""}
	getenv := func(k string) string {
		if v := ldapEnv(k); v != "" {
			return v
		}
		if v, ok := env[k]; ok {
			return v
		}
		return os.Getenv(k)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- run(ctx, []string{"serve"}, getenv, nil, io.Discard, io.Discard) }()
	const enq = "127.0.0.1:9200"
	for {
		if res, err := http.Get("http://" + enq + "/healthz"); err == nil {
			_ = res.Body.Close()
			if res.StatusCode == http.StatusOK {
				break
			}
		}
		select {
		case err := <-done:
			t.Fatalf("serve returned before 9200 was healthy: %v", err)
		case <-ctx.Done():
			t.Fatal("9200 was not healthy within 60 s")
		case <-time.After(50 * time.Millisecond):
		}
	}
	for _, name := range routingGoldens {
		t.Run(name, func(t *testing.T) {
			g, err := golden.Read(filepath.Join(goldensDir, name+".json"))
			if err != nil {
				t.Fatal(err)
			}
			got, err := golden.Send(enq, g.Request)
			if err != nil {
				t.Fatal(err)
			}
			gotJSON, _ := golden.Marshal(&golden.Golden{Response: got})
			wantJSON, _ := golden.Marshal(&golden.Golden{Response: g.Response})
			if !bytes.Equal(gotJSON, wantJSON) {
				t.Errorf("serve answers differently: %s", firstDifference(gotJSON, wantJSON))
			}
		})
	}
	// The enqueue listener's paths are not served on the kit API's 9201 (legacy TestEndToEndWithFakeProvider's
	// "enqueue path on admin listener" and "backlog on admin listener").
	for _, path := range []string{"/v1/messages", "/healthz/backlog"} {
		res, err := http.Post("http://127.0.0.1:9201"+path, "application/json", strings.NewReader("{}"))
		if err != nil {
			t.Fatal(err)
		}
		_ = res.Body.Close()
		if res.StatusCode != http.StatusNotFound {
			t.Errorf("POST 9201%s = %d, want 404", path, res.StatusCode)
		}
	}
	cancel()
	if err := <-done; err != nil {
		t.Fatalf("serve: %v", err)
	}
}

// TestLegacyFixturesMatchLogicalSums holds testdata/legacy/*.db to logical.sha256, which the recorder wrote.
func TestLegacyFixturesMatchLogicalSums(t *testing.T) {
	f, err := os.Open(filepath.Join(legacyDir, "logical.sha256"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	listed := map[string]bool{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		sum, name, ok := strings.Cut(sc.Text(), "  ")
		if !ok {
			t.Fatalf("malformed line %q", sc.Text())
		}
		listed[name] = true
		got, err := golden.LogicalSum(filepath.Join(legacyDir, name))
		if err != nil {
			t.Fatal(err)
		}
		if got != sum {
			t.Errorf("%s: logical sum %s, want %s", name, got, sum)
		}
	}
	dbs, _ := filepath.Glob(filepath.Join(legacyDir, "*.db"))
	if len(dbs) == 0 || len(dbs) != len(listed) {
		t.Fatalf("%d fixtures, %d listed", len(dbs), len(listed))
	}
	for _, db := range dbs {
		if !listed[filepath.Base(db)] {
			t.Errorf("%s is not in logical.sha256", filepath.Base(db))
		}
	}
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
