package testkit

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"testing"
)

// Key is one that a phone or browser would guard with a fingerprint. This one asks nobody.
type Key struct {
	t       testing.TB
	private *ecdsa.PrivateKey
	id      []byte
}

// NewKey makes a P-256 key.
func NewKey(t testing.TB) *Key {
	t.Helper()
	private, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return &Key{t: t, private: private, id: []byte(rand.Text())}
}

// Public is the public half, as Android's Keystore gives it.
func (k *Key) Public() string {
	raw, err := x509.MarshalPKIXPublicKey(&k.private.PublicKey)
	if err != nil {
		k.t.Fatal(err)
	}
	return base64.StdEncoding.EncodeToString(raw)
}

func (k *Key) sign(data []byte) []byte {
	sum := sha256.Sum256(data)
	out, err := ecdsa.SignASN1(rand.Reader, k.private, sum[:])
	if err != nil {
		k.t.Fatal(err)
	}
	return out
}

// Sign signs a text as an app does.
func (k *Key) Sign(text string) string {
	return base64.StdEncoding.EncodeToString(k.sign([]byte(text)))
}

// What a browser says about the person who used a passkey.
const (
	present  = 0x01
	verified = 0x04
	attested = 0x40
)

func seen(kind, origin, challenge string) []byte {
	raw, err := json.Marshal(map[string]any{"type": kind, "challenge": challenge, "origin": origin, "crossOrigin": false})
	if err != nil {
		panic(err) // Only texts get here.
	}
	return raw
}

func (k *Key) about(address string, flags byte) []byte {
	sum := sha256.Sum256([]byte(address))
	return append(append(sum[:], flags), 0, 0, 0, 0)
}

func url64(raw []byte) string { return base64.RawURLEncoding.EncodeToString(raw) }

// Made is a new passkey as a browser gives it, for the name address of a page at origin.
func (k *Key) Made(address, origin, challenge string) map[string]any {
	at, err := k.private.PublicKey.Bytes() // 4, then x and y.
	if err != nil {
		k.t.Fatal(err)
	}
	cose := append([]byte{0xa5, 0x01, 0x02, 0x03, 0x26, 0x20, 0x01, 0x21, 0x58, 32}, at[1:33]...)
	cose = append(append(cose, 0x22, 0x58, 32), at[33:]...)
	about := append(k.about(address, present|verified|attested), make([]byte, 16)...)
	about = binary.BigEndian.AppendUint16(about, uint16(len(k.id)))
	about = append(append(about, k.id...), cose...)
	object := append([]byte("\xa3\x63fmt\x64none\x67attStmt\xa0\x68authData\x59"), byte(len(about)>>8), byte(len(about)))
	return k.credential(map[string]any{
		"clientDataJSON": url64(seen("webauthn.create", origin, challenge)), "attestationObject": url64(append(object, about...)),
	})
}

// Used is a signature with a passkey as a browser gives it. Without checked, nobody showed a finger or typed a PIN.
func (k *Key) Used(address, origin, challenge string, checked bool) map[string]any {
	flags := byte(present)
	if checked {
		flags |= verified
	}
	about, client := k.about(address, flags), seen("webauthn.get", origin, challenge)
	sum := sha256.Sum256(client)
	return k.credential(map[string]any{
		"clientDataJSON": url64(client), "authenticatorData": url64(about), "signature": url64(k.sign(append(about, sum[:]...))),
	})
}

func (k *Key) credential(response map[string]any) map[string]any {
	return map[string]any{"id": url64(k.id), "rawId": url64(k.id), "type": "public-key", "clientExtensionResults": map[string]any{}, "response": response}
}
