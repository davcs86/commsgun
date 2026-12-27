// Package seal encrypts provider credentials for the database with a key derived from CREDENTIALS_KEY.
package seal

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hkdf"
	"crypto/sha256"
	"errors"
	"fmt"
)

// version is the first byte of every sealed value: AES-256-GCM, a random nonce before the ciphertext.
const version = 1

const keyInfo = "commsgun provider credentials v1"

// ErrOpen: the value was sealed under another key or for another place, or is damaged.
var ErrOpen = errors.New("seal: cannot open the credential")

type Key struct{ aead cipher.AEAD }

func New(secret string) (*Key, error) {
	k, err := hkdf.Key(sha256.New, []byte(secret), nil, keyInfo, 32)
	if err != nil {
		return nil, fmt.Errorf("seal: %w", err)
	}
	b, err := aes.NewCipher(k)
	if err != nil {
		return nil, fmt.Errorf("seal: %w", err)
	}
	aead, err := cipher.NewGCMWithRandomNonce(b)
	if err != nil {
		return nil, fmt.Errorf("seal: %w", err)
	}
	return &Key{aead}, nil
}

// Seal encrypts plain for place, the only place Open accepts it from.
func (k *Key) Seal(plain, place string) []byte {
	return k.aead.Seal([]byte{version}, nil, []byte(plain), []byte(place))
}

func (k *Key) Open(sealed []byte, place string) (string, error) {
	if len(sealed) == 0 || sealed[0] != version {
		return "", ErrOpen
	}
	plain, err := k.aead.Open(nil, nil, sealed[1:], []byte(place))
	if err != nil {
		return "", ErrOpen
	}
	return string(plain), nil
}
