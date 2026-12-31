package radios

import (
	"crypto/ed25519"
	"encoding/base64"
	"strings"
)

// Key opens a radio on another computer that is shared with `aetherrf share-radio`. Half of it says
// how to recognize that computer, and the other half is a secret that it asks for.
type Key struct {
	Computer [ed25519.PublicKeySize]byte
	Secret   [32]byte
}

const keyMark = "rfr_"

// ParseKey reads a key as share-radio prints it.
func ParseKey(s string) (k Key, ok bool) {
	text, found := strings.CutPrefix(strings.TrimSpace(s), keyMark)
	raw, err := base64.RawURLEncoding.Strict().DecodeString(text)
	if !found || err != nil || len(raw) != len(k.Computer)+len(k.Secret) {
		return Key{}, false
	}
	copy(k.Computer[:], raw)
	copy(k.Secret[:], raw[len(k.Computer):])
	return k, true
}

// Given says whether there is a key at all.
func (k Key) Given() bool { return k != Key{} }

// Reveal returns the text for ParseKey. Everything else that prints a key shows none of it.
func (k Key) Reveal() string {
	return keyMark + base64.RawURLEncoding.EncodeToString(append(k.Computer[:], k.Secret[:]...))
}

// String and GoString keep a key out of messages and logs.
func (k Key) String() string { return "[key]" }

// GoString is for %#v.
func (k Key) GoString() string { return "[key]" }
