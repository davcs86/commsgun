// Command record-goldens records the goldens and legacy fixtures in process from this commit's packages (README.md).
package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/davcs86/commsgun/api/tools/record-goldens/golden"
)

func main() {
	selfTest := flag.Bool("self-test", false, "record twice into a temp dir and require identical output")
	testdata := flag.String("testdata", "../testdata", "the repository's testdata directory")
	flag.Parse()
	if err := run(*selfTest, *testdata); err != nil {
		fmt.Fprintln(os.Stderr, "record-goldens:", err)
		os.Exit(1)
	}
}

func run(selfTest bool, testdata string) error {
	rev, err := cleanRevision()
	if err != nil {
		return err
	}
	if !selfTest {
		if err := os.RemoveAll(filepath.Join(testdata, "goldens")); err != nil {
			return err
		}
		if err := recordAll(testdata, rev); err != nil {
			return err
		}
		fmt.Printf("recorded %d goldens and %d fixtures from %s\n", len(corpus()), len(fixtures), rev)
		return nil
	}
	tmp, err := os.MkdirTemp("", "record-goldens-self-test-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	a, b := filepath.Join(tmp, "a"), filepath.Join(tmp, "b")
	for _, d := range []string{a, b} {
		if err := recordAll(d, rev); err != nil {
			return err
		}
	}
	n, err := compareTrees(filepath.Join(a, "goldens"), filepath.Join(b, "goldens"))
	if err != nil {
		return err
	}
	m, err := compareTrees(filepath.Join(a, "legacy"), filepath.Join(b, "legacy"))
	if err != nil {
		return err
	}
	fmt.Printf("self-test: two recordings match: %d golden files byte-identical; %d legacy files identical "+
		"(databases by logical checksum, every password hash verified)\n", n, m)
	return nil
}

// recordAll writes dir/goldens/** (with SOURCE) and dir/legacy/*.db with logical.sha256.
func recordAll(dir, rev string) error {
	seen := map[string]bool{}
	for _, k := range corpus() {
		path := filepath.Join(dir, "goldens", k.family, k.name+".json")
		if seen[path] {
			return fmt.Errorf("duplicate case %s/%s", k.family, k.name)
		}
		seen[path] = true
		raw, err := golden.Run(k.family, &k.g, golden.Options{})
		if err != nil {
			return fmt.Errorf("%s/%s: %w", k.family, k.name, err)
		}
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(path, raw, 0o644); err != nil {
			return err
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "goldens", "SOURCE"), []byte(source(rev)), 0o644); err != nil {
		return err
	}
	return writeFixtures(filepath.Join(dir, "legacy"))
}

func source(rev string) string {
	return "commit " + rev + "\n" +
		"recorded in process by api/tools/record-goldens from this commit's api/internal packages (Phase 5b OQ-1);\n" +
		"no image, no container. The preparatory commit on release/legacy changes only platform-tenant.yml,\n" +
		".github/workflows/ci.yml and README.md, so its api/ code is this commit's.\n" +
		"preparatory commit release/legacy 3f87991ee22a72110b9846a5598a545ed93f3f0e; its images:\n" +
		"ghcr.io/davcs86/commsgun-api@sha256:26ab6897c9adffa854739c00ca3da957f695f69fe15e65911cab8aa65b4ab9b2\n" +
		"ghcr.io/davcs86/commsgun-ui@sha256:8bff717647dfc55edf7f850389d9c19b49feb7d045f353df742e63cde09633ad\n" +
		"T0 " + golden.T0.Format("2006-01-02T15:04:05.000Z07:00") + "\n"
}

// cleanRevision is HEAD, refused when the code the goldens describe (tests aside) differs from it.
func cleanRevision() (string, error) {
	out, err := exec.Command("git", "rev-parse", "HEAD").Output()
	if err != nil {
		return "", fmt.Errorf("git rev-parse HEAD: %w", err)
	}
	rev := strings.TrimSpace(string(out))
	top, err := exec.Command("git", "rev-parse", "--show-toplevel").Output()
	if err != nil {
		return "", err
	}
	root := strings.TrimSpace(string(top))
	cmd := exec.Command("git", "status", "--porcelain", "--", "api/internal", "api/cmd", "api/go.mod", "api/go.sum",
		":(exclude,glob)**/*_test.go")
	cmd.Dir = root
	dirty, err := cmd.Output()
	if err != nil {
		return "", err
	}
	if len(dirty) > 0 {
		return "", fmt.Errorf("non-test code under api/internal or api/cmd, or go.mod, differs from HEAD; record from a clean commit")
	}
	return rev, nil
}

// compareTrees requires the same file names and contents; a .db compares by golden.LogicalSum instead of bytes.
func compareTrees(a, b string) (int, error) {
	var names []string
	err := filepath.WalkDir(a, func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			rel, _ := filepath.Rel(a, p)
			names = append(names, rel)
		}
		return err
	})
	if err != nil {
		return 0, err
	}
	var other int
	err = filepath.WalkDir(b, func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			other++
		}
		return err
	})
	if err != nil {
		return 0, err
	}
	if other != len(names) {
		return 0, fmt.Errorf("%s holds %d files, %s %d", a, len(names), b, other)
	}
	for _, n := range names {
		pa, pb := filepath.Join(a, n), filepath.Join(b, n)
		if filepath.Ext(n) == ".db" {
			sa, err := golden.LogicalSum(pa)
			if err != nil {
				return 0, err
			}
			sb, err := golden.LogicalSum(pb)
			if err != nil {
				return 0, err
			}
			if sa != sb {
				return 0, fmt.Errorf("%s: logical checksums differ", n)
			}
			if err := verifyPasswords(pa); err != nil {
				return 0, err
			}
			continue
		}
		ra, err := os.ReadFile(pa)
		if err != nil {
			return 0, err
		}
		rb, err := os.ReadFile(pb)
		if err != nil {
			return 0, fmt.Errorf("%s: missing from the second recording", n)
		}
		if !bytes.Equal(ra, rb) {
			return 0, fmt.Errorf("%s: the two recordings differ", n)
		}
	}
	return len(names), nil
}
