package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
)

// TestMain gives this package's serve tests the settings serve needs to start: scripts/smoke-contract.sh's SMOKE_ENV,
// as the smoke and the end-to-end run give them, each unless the environment sets it.
func TestMain(m *testing.M) {
	cmd := exec.Command("bash", "-c", `. scripts/smoke-contract.sh && printf '%s\0' "${SMOKE_ENV[@]}"`)
	cmd.Dir = "../../.."
	out, err := cmd.Output()
	if err != nil {
		fmt.Fprintf(os.Stderr, "SMOKE_ENV could not be read from scripts/smoke-contract.sh: %v\n", err)
		os.Exit(1)
	}
	for _, setting := range strings.Split(strings.TrimSuffix(string(out), "\x00"), "\x00") {
		name, value, ok := strings.Cut(setting, "=")
		if !ok || name == "" {
			fmt.Fprintln(os.Stderr, "SMOKE_ENV in scripts/smoke-contract.sh has an entry that is not NAME=value")
			os.Exit(1)
		}
		if _, set := os.LookupEnv(name); !set {
			if err := os.Setenv(name, value); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
		}
	}
	os.Exit(m.Run())
}
