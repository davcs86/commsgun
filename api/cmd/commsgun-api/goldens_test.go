package main

import (
	"bufio"
	"bytes"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/davcs86/commsgun/api/tools/record-goldens/golden"
)

// The goldens and fixtures recorded from this commit (testdata/goldens/SOURCE; api/tools/record-goldens).
const (
	goldensDir = "../../../testdata/goldens"
	legacyDir  = "../../../testdata/legacy"
)

// TestEveryGoldenReproduced replays each golden on a fresh in-process server serving this package's notFound and
// requires the recorded file byte for byte after the recorder's normalisation (tools/record-goldens/README.md).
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
				got, err := golden.Run(family, g, golden.Options{NotFound: notFound})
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

// routingGoldens answer the same whatever the clock and the store hold, so run itself must reproduce them: this
// holds the harness's enqueue mux and notFound to main.go's.
var routingGoldens = []string{
	"enqueue/method_not_allowed", "enqueue/not_found_unknown_path", "enqueue/not_found_messages_subpath",
	"health/healthz_ok", "health/healthz_method_not_allowed", "health/healthz_trailing_slash_not_found",
	"health/backlog_ok_empty", "health/backlog_method_not_allowed",
}

func TestRoutingGoldensReproducedByRun(t *testing.T) {
	p := start(t, nil)
	waitHealthy(t, p.enq)
	for _, name := range routingGoldens {
		t.Run(name, func(t *testing.T) {
			g, err := golden.Read(filepath.Join(goldensDir, name+".json"))
			if err != nil {
				t.Fatal(err)
			}
			got, err := golden.Send(p.enq, g.Request)
			if err != nil {
				t.Fatal(err)
			}
			gotJSON, _ := golden.Marshal(&golden.Golden{Response: got})
			wantJSON, _ := golden.Marshal(&golden.Golden{Response: g.Response})
			if !bytes.Equal(gotJSON, wantJSON) {
				t.Errorf("run answers differently: %s", firstDifference(gotJSON, wantJSON))
			}
		})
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
