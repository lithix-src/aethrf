package radiolink

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/lithix-src/aetherrf/internal/radios"
)

// Identity is what makes a computer the one that a key was made for. It never expires: a new one
// is made only if someone wants the old key to stop working.
type Identity struct {
	private ed25519.PrivateKey
	secret  [32]byte
}

// NewIdentity makes one at random.
func NewIdentity() (id Identity, err error) {
	if _, id.private, err = ed25519.GenerateKey(rand.Reader); err == nil {
		_, err = rand.Read(id.secret[:])
	}
	return id, err
}

// LoadIdentity reads the identity in a file, and makes one if there is no such file.
func LoadIdentity(file string) (id Identity, made bool, err error) {
	raw, err := os.ReadFile(file)
	if errors.Is(err, fs.ErrNotExist) {
		if id, err = NewIdentity(); err != nil {
			return id, false, err
		}
		if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
			return id, false, err
		}
		return id, true, writeWhole(file, []byte(hex.EncodeToString(append(id.private.Seed(), id.secret[:]...))+"\n"))
	}
	if err != nil {
		return id, false, err
	}
	both, err := hex.DecodeString(strings.TrimSpace(string(raw)))
	if err != nil || len(both) != ed25519.SeedSize+len(id.secret) { // The error could quote it.
		return id, false, fmt.Errorf("%s is damaged. Delete it to make a new key, and give that to the station", file)
	}
	id.private = ed25519.NewKeyFromSeed(both[:ed25519.SeedSize])
	copy(id.secret[:], both[ed25519.SeedSize:])
	return id, false, nil
}

// Key is what the station needs to use the radio.
func (id Identity) Key() radios.Key {
	k := radios.Key{Secret: id.secret}
	copy(k.Computer[:], id.private[ed25519.SeedSize:])
	return k
}

// certificate only carries the public key. Nobody reads its name or its dates.
func (id Identity) certificate() (tls.Certificate, error) {
	form := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "aetherrf share-radio"},
		NotBefore: time.Unix(0, 0), NotAfter: time.Date(9999, 1, 1, 0, 0, 0, 0, time.UTC),
	}
	raw, err := x509.CreateCertificate(rand.Reader, form, form, id.private.Public(), id.private)
	return tls.Certificate{Certificate: [][]byte{raw}, PrivateKey: id.private}, err
}

// writeWhole leaves the old file or the new one, also if the power goes meanwhile. Only this user can read it.
func writeWhole(path string, raw []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".*")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(f.Name()) }()
	_, err = f.Write(raw)
	if err := errors.Join(err, f.Sync(), f.Close()); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}
