package main

import (
	"bufio"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// The test map (plan Task 9) and the legacy test ids it must account for, generated from 8298d23 as the map says.
const (
	repoRoot        = "../../.."
	legacyTestsFile = repoRoot + "/testdata/legacy-tests.txt"
	testMapFile     = repoRoot + "/docs/test-map.md"
	kitModule       = "github.com/davcs86/homelab-tenant-kit/go"
)

var (
	// A section of rows: "### `path` (count)".
	mapSection = regexp.MustCompile("^#{2,3} `([^`]+)` \\((\\d+)\\)$")
	// A code span, `x` or `` x `` (for text holding a backtick).
	codeSpan  = regexp.MustCompile("`` (.+?) ``|`([^`]+)`")
	goRef     = regexp.MustCompile(`^((?:api|kit/go)/\S+_test\.go)::(Test\w+)(/.*)?$`)
	uiRef     = regexp.MustCompile(`^(ui/\S+\.ts)::(.+)$`)
	goldenRef = regexp.MustCompile(`^goldens/(\S+\.json)$`)
	mapKinds  = map[string]bool{"kept": true, "moved": true, "renamed": true, "rewritten": true, "replaced": true,
		"dropped": true, "gap": true}
)

// mapRow is one row of the map: the legacy test, its kind, its new home and the note.
type mapRow struct {
	id, kind, home, note string
	line                 int
}

// TestTestMapCoversEveryLegacyTest: docs/test-map.md has exactly one row for each id in testdata/legacy-tests.txt and
// none for anything else; every row has a kind, a new home and, when it is replaced, dropped or a gap, a note; and
// every test it cites exists: a Go test's file declares it (here or in the kit module go.mod pins), a UI test's file
// holds its title, and a golden is on disk. Gap rows are logged.
func TestTestMapCoversEveryLegacyTest(t *testing.T) {
	legacy := readLines(t, legacyTestsFile)
	want := map[string]bool{}
	for _, id := range legacy {
		if id == "" || want[id] {
			t.Errorf("%s: empty or repeated id %q", legacyTestsFile, id)
		}
		want[id] = true
	}
	if len(want) == 0 {
		t.Fatalf("%s lists no tests", legacyTestsFile)
	}

	rows := readMap(t)
	seen := map[string]int{}
	files := &citedFiles{t: t}
	for _, r := range rows {
		seen[r.id]++
		if !want[r.id] {
			t.Errorf("test-map.md:%d: %s is not a legacy test", r.line, r.id)
		}
		if !mapKinds[r.kind] {
			t.Errorf("test-map.md:%d: %s has kind %q", r.line, r.id, r.kind)
		}
		if strings.TrimSpace(r.home) == "" {
			t.Errorf("test-map.md:%d: %s has no new home", r.line, r.id)
		}
		if (r.kind == "replaced" || r.kind == "dropped" || r.kind == "gap") && strings.TrimSpace(r.note) == "" {
			t.Errorf("test-map.md:%d: %s is %s without a basis", r.line, r.id, r.kind)
		}
		if r.kind == "gap" {
			t.Logf("gap: %s", r.id)
		}
		for _, cell := range []string{r.home, r.note} {
			for _, ref := range codeSpans(cell) {
				if err := files.check(ref); err != "" {
					t.Errorf("test-map.md:%d: %s cites %s: %s", r.line, r.id, ref, err)
				}
			}
		}
	}
	for _, id := range legacy {
		if seen[id] != 1 {
			t.Errorf("%s has %d rows in test-map.md, want 1", id, seen[id])
		}
	}
}

// readMap returns the rows of each "### `path` (n)" section, checking that each has n rows.
func readMap(t *testing.T) []mapRow {
	t.Helper()
	var rows []mapRow
	section, count, inSection, start := "", 0, 0, 0
	closeSection := func() {
		if section != "" && inSection != count {
			t.Errorf("test-map.md:%d: section %s has %d rows, its heading says %d", start, section, inSection, count)
		}
		section = ""
	}
	for i, line := range readLines(t, testMapFile) {
		if strings.HasPrefix(line, "#") {
			closeSection()
			if m := mapSection.FindStringSubmatch(line); m != nil {
				section, start, inSection = m[1], i+1, 0
				count, _ = strconv.Atoi(m[2])
			}
			continue
		}
		if section == "" || !strings.HasPrefix(line, "|") || strings.HasPrefix(line, "|---") {
			continue
		}
		cells := strings.Split(strings.TrimSuffix(strings.TrimPrefix(line, "|"), "|"), "|")
		for j := range cells {
			cells[j] = strings.TrimSpace(cells[j])
		}
		if len(cells) != 4 {
			t.Errorf("test-map.md:%d: %d cells, want 4", i+1, len(cells))
			continue
		}
		if cells[0] == "Legacy test" {
			continue
		}
		name, ok := wholeSpan(cells[0])
		if !ok {
			t.Errorf("test-map.md:%d: the legacy test %q is not one code span", i+1, cells[0])
			continue
		}
		inSection++
		rows = append(rows, mapRow{id: section + "::" + name, kind: cells[1], home: cells[2], note: cells[3], line: i + 1})
	}
	closeSection()
	return rows
}

// wholeSpan returns the text of a cell that is exactly one code span.
func wholeSpan(cell string) (string, bool) {
	if strings.HasPrefix(cell, "`` ") && strings.HasSuffix(cell, " ``") && len(cell) > 6 {
		return cell[3 : len(cell)-3], true
	}
	if len(cell) > 2 && strings.HasPrefix(cell, "`") && strings.HasSuffix(cell, "`") && !strings.Contains(cell[1:len(cell)-1], "`") {
		return cell[1 : len(cell)-1], true
	}
	return "", false
}

func codeSpans(cell string) []string {
	var out []string
	for _, m := range codeSpan.FindAllStringSubmatch(cell, -1) {
		out = append(out, m[1]+m[2])
	}
	return out
}

// citedFiles reads the files the map cites, once each.
type citedFiles struct {
	t      *testing.T
	kitDir string
	read   map[string]string
}

// check returns why ref, a code span of the map, is not a test or golden that exists; "" when it is, or when ref
// names no test.
func (c *citedFiles) check(ref string) string {
	if m := goRef.FindStringSubmatch(ref); m != nil {
		src, err := c.file(m[1])
		if err != "" {
			return err
		}
		if !regexp.MustCompile(`(?m)^func ` + m[2] + `\(`).MatchString(src) {
			return "no func " + m[2] + " in " + m[1]
		}
		return ""
	}
	if m := uiRef.FindStringSubmatch(ref); m != nil {
		src, err := c.file(m[1])
		if err != "" {
			return err
		}
		title := m[2]
		if i := strings.LastIndex(title, " › "); i >= 0 {
			title = title[i+len(" › "):]
		}
		for _, spelled := range []string{title, strings.ReplaceAll(title, "'", `\'`), strings.ReplaceAll(title, `"`, `\"`)} {
			if strings.Contains(src, spelled) {
				return ""
			}
		}
		return "no title " + strconv.Quote(title) + " in " + m[1]
	}
	if m := goldenRef.FindStringSubmatch(ref); m != nil {
		if _, err := os.Stat(filepath.Join(repoRoot, "testdata", "goldens", m[1])); err != nil {
			return err.Error()
		}
	}
	return ""
}

func (c *citedFiles) file(path string) (string, string) {
	if c.read == nil {
		c.read = map[string]string{}
	}
	if src, ok := c.read[path]; ok {
		return src, ""
	}
	full := filepath.Join(repoRoot, path)
	if rest, ok := strings.CutPrefix(path, "kit/go/"); ok {
		full = filepath.Join(c.kit(), rest)
	}
	b, err := os.ReadFile(full)
	if err != nil {
		return "", err.Error()
	}
	c.read[path] = string(b)
	return c.read[path], ""
}

// kit is the directory of the kit module go.mod pins.
func (c *citedFiles) kit() string {
	if c.kitDir == "" {
		cmd := exec.Command("go", "list", "-m", "-f", "{{.Dir}}", kitModule)
		cmd.Dir = repoRoot
		out, err := cmd.Output()
		if err != nil || strings.TrimSpace(string(out)) == "" {
			c.t.Fatalf("go list -m %s: %v", kitModule, err)
		}
		c.kitDir = strings.TrimSpace(string(out))
	}
	return c.kitDir
}

func readLines(t *testing.T, path string) []string {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var lines []string
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 1<<20)
	for sc.Scan() {
		lines = append(lines, sc.Text())
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	return lines
}
