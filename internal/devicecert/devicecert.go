// Package devicecert makes and keeps the certificate of the direct port. The station signs
// it itself, so a browser warns about it once, and its fingerprint tells whether it is the
// right one.
package devicecert

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"io/fs"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"slices"
	"time"
)

const (
	fileName = "direct-port.pem"
	lifetime = 5 * 365 * 24 * time.Hour
	renew    = 30 * 24 * time.Hour
)

// Load returns the certificate for these names. It makes a new one if there is none, if the
// names have changed, or if it would soon end.
func Load(dir string, names []string, now time.Time) (tls.Certificate, error) {
	cert, err := read(dir)
	if err == nil && fits(cert.Leaf, names, now) {
		return cert, nil
	}
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return tls.Certificate{}, err
	}
	if err := create(dir, names, now); err != nil {
		return tls.Certificate{}, err
	}
	return read(dir)
}

// Fingerprint is the SHA-256 of the certificate as a browser shows it, or empty without one.
func Fingerprint(dir string) string {
	cert, err := read(dir)
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(cert.Leaf.Raw)
	return hex.EncodeToString(sum[:])
}

func read(dir string) (tls.Certificate, error) {
	raw, err := os.ReadFile(filepath.Join(dir, fileName))
	if err != nil {
		return tls.Certificate{}, err
	}
	cert, err := tls.X509KeyPair(raw, raw)
	if err != nil {
		return tls.Certificate{}, err
	}
	cert.Leaf, err = x509.ParseCertificate(cert.Certificate[0])
	return cert, err
}

func fits(c *x509.Certificate, names []string, now time.Time) bool {
	ips, hosts := split(names)
	return now.After(c.NotBefore) && now.Add(renew).Before(c.NotAfter) && slices.Equal(c.DNSNames, hosts) &&
		slices.EqualFunc(c.IPAddresses, ips, net.IP.Equal)
}

func split(names []string) (ips []net.IP, hosts []string) {
	for _, n := range names {
		if ip := net.ParseIP(n); ip != nil {
			ips = append(ips, ip)
		} else {
			hosts = append(hosts, n)
		}
	}
	return ips, hosts
}

func create(dir string, names []string, now time.Time) error {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return err
	}
	serial, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 120))
	if err != nil {
		return err
	}
	ips, hosts := split(names)
	// It is no authority: whoever trusts it trusts this station and nothing else.
	form := &x509.Certificate{
		SerialNumber: serial, Subject: pkix.Name{CommonName: "AetherRF station"},
		NotBefore: now.Add(-24 * time.Hour), NotAfter: now.Add(lifetime), BasicConstraintsValid: true,
		KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		IPAddresses: ips, DNSNames: hosts,
	}
	raw, err := x509.CreateCertificate(rand.Reader, form, form, &key.PublicKey, key)
	if err != nil {
		return err
	}
	secret, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		return err
	}
	text := append(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: raw}), pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: secret})...)
	// Whole or not at all, also if the power goes meanwhile. CreateTemp lets only the owner read it.
	f, err := os.CreateTemp(dir, fileName+".*")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(f.Name()) }()
	_, err = f.Write(text)
	if err = errors.Join(err, f.Sync(), f.Close()); err != nil {
		return err
	}
	return os.Rename(f.Name(), filepath.Join(dir, fileName))
}
