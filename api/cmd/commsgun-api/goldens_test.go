package main

import (
	"bufio"
	"bytes"
	"io"
	"net/http"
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

// legacyNotFound is the legacy entry point's 404 (e6fd09d main.go:189-193); the not_found goldens hold its bytes.
func legacyNotFound(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNotFound)
	_, _ = io.WriteString(w, `{"error":"not_found"}`+"\n")
}

// TestEveryGoldenReproduced replays each golden on a fresh in-process server serving legacyNotFound and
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
				got, err := golden.Run(family, g, golden.Options{NotFound: legacyNotFound})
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
