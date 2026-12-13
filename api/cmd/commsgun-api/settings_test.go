package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
)

// TestMain gives this package's serve tests the settings serve needs to start, as the smoke and the end-to-end run
// give them from scripts/smoke-contract.sh: SMOKE_ENV, each entry unless the environment sets it, and SMOKE_SERVICES
// (name:class), each added to testServiceKeys with a test key of its class.
func TestMain(m *testing.M) {
	for _, setting := range contract("SMOKE_ENV") {
		name, value, ok := strings.Cut(setting, "=")
		if !ok || name == "" {
			fail("SMOKE_ENV in scripts/smoke-contract.sh has an entry that is not NAME=value")
		}
		if _, set := os.LookupEnv(name); !set {
			if err := os.Setenv(name, value); err != nil {
				fail(err.Error())
			}
		}
	}
	services := contract("SMOKE_SERVICES")
	if len(services) > 0 {
		keys := map[string]struct {
			Key   string `json:"key"`
			Class string `json:"class"`
		}{}
		if testServiceKeys != "" {
			if err := json.Unmarshal([]byte(testServiceKeys), &keys); err != nil {
				fail("testServiceKeys: " + err.Error())
			}
		}
		for _, service := range services {
			name, class, ok := strings.Cut(service, ":")
			if _, taken := keys[name]; !ok || name == "" || taken {
				fail("SMOKE_SERVICES in scripts/smoke-contract.sh has an entry that is not name:class of a new name")
			}
			keys[name] = struct {
				Key   string `json:"key"`
				Class string `json:"class"`
			}{Key: "test-service-key-0123456789abcdef-" + name, Class: class}
		}
		b, err := json.Marshal(keys)
		if err != nil {
			fail(err.Error())
		}
		testServiceKeys = string(b)
	}
	os.Exit(m.Run())
}

// contract is the bash array name in scripts/smoke-contract.sh, empty when the contract sets none.
func contract(name string) []string {
	cmd := exec.Command("bash", "-c", name+`=(); . scripts/smoke-contract.sh && printf '%s\0' "${`+name+`[@]}"`)
	cmd.Dir = "../../.."
	out, err := cmd.Output()
	if err != nil {
		fail(fmt.Sprintf("%s could not be read from scripts/smoke-contract.sh: %v", name, err))
	}
	if len(out) == 0 {
		return nil
	}
	return strings.Split(strings.TrimSuffix(string(out), "\x00"), "\x00")
}

func fail(msg string) {
	fmt.Fprintln(os.Stderr, msg)
	os.Exit(1)
}
