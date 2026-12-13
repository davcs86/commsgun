package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/davcs86/commsgun/api/tools/record-goldens/golden"
)

// TestEveryGoldenIsReplayed (plan Task 9): every file under testdata/goldens is a golden one of this package's tests
// replays, so none is recorded and forgotten. TestEveryGoldenReproduced replays golden.Files of each of
// golden.Families; a file in another directory, deeper, or not .json would be skipped, and fails here, as does a
// routingGoldens entry that names no file. SOURCE, the recording's commit, is the one other file.
func TestEveryGoldenIsReplayed(t *testing.T) {
	replayed := map[string]bool{}
	for _, family := range golden.Families {
		files, err := golden.Files(goldensDir, family)
		if err != nil {
			t.Fatal(err)
		}
		if len(files) == 0 {
			t.Errorf("family %s has no goldens in %s", family, goldensDir)
		}
		for _, f := range files {
			replayed[filepath.ToSlash(f)] = true
		}
	}
	var unreplayed []string
	err := filepath.WalkDir(goldensDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		if path == filepath.Join(goldensDir, "SOURCE") {
			return nil
		}
		if !replayed[filepath.ToSlash(path)] {
			unreplayed = append(unreplayed, path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(unreplayed) > 0 {
		t.Errorf("no test replays these files under %s: %v", goldensDir, unreplayed)
	}
	for _, name := range routingGoldens {
		if _, err := os.Stat(filepath.Join(goldensDir, name+".json")); err != nil {
			t.Errorf("routingGoldens names %s, which is not a golden: %v", name, err)
		}
	}
	if n := len(replayed); n != 101 {
		t.Errorf("%d goldens are replayed, want the 101 recorded from 8298d23 (testdata/goldens/SOURCE)", n)
	}
}

// TestDataDirDefaultsToData (legacy TestLoadValid's DATA_DIR default): serve's settings default DATA_DIR to /data,
// where the manifest mounts the volume, and the image sets the same.
func TestDataDirDefaultsToData(t *testing.T) {
	f, ok := reflect.TypeOf(settings{}).FieldByName("DataDir")
	if !ok || f.Tag.Get("env") != "DATA_DIR" || f.Tag.Get("default") != "/data" {
		t.Errorf("settings.DataDir is %v with tag %q, want env DATA_DIR default /data", ok, f.Tag)
	}
	dockerfile, err := os.ReadFile("../../Dockerfile")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(dockerfile), "\nENV DATA_DIR=/data\n") {
		t.Error("api/Dockerfile does not set ENV DATA_DIR=/data")
	}
}
