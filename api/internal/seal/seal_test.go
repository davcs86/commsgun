package seal

import (
	"bytes"
	"errors"
	"testing"
)

const secret = "0123456789abcdef0123456789abcdef"

func key(t *testing.T, s string) *Key {
	t.Helper()
	k, err := New(s)
	if err != nil {
		t.Fatal(err)
	}
	return k
}

func TestSealOpens(t *testing.T) {
	k := key(t, secret)
	a, b := k.Seal("token", "email:a"), k.Seal("token", "email:a")
	if bytes.Equal(a, b) || bytes.Contains(a, []byte("token")) {
		t.Fatal("two seals are equal, or one holds its token")
	}
	for _, sealed := range [][]byte{a, b} {
		if got, err := key(t, secret).Open(sealed, "email:a"); err != nil || got != "token" {
			t.Fatalf("%q, %v", got, err)
		}
	}
}

func TestOpenRefuses(t *testing.T) {
	k := key(t, secret)
	sealed := k.Seal("token", "email:a")
	damaged := bytes.Clone(sealed)
	damaged[len(damaged)-1] ^= 1
	other := bytes.Clone(sealed)
	other[0] = 2
	for name, open := range map[string]func() (string, error){
		"another key":     func() (string, error) { return key(t, secret+"x").Open(sealed, "email:a") },
		"another place":   func() (string, error) { return k.Open(sealed, "email:b") },
		"damaged":         func() (string, error) { return k.Open(damaged, "email:a") },
		"another version": func() (string, error) { return k.Open(other, "email:a") },
		"empty":           func() (string, error) { return k.Open(nil, "email:a") },
		"short":           func() (string, error) { return k.Open(sealed[:5], "email:a") },
	} {
		if got, err := open(); !errors.Is(err, ErrOpen) || got != "" {
			t.Errorf("%s: %q, %v", name, got, err)
		}
	}
}
