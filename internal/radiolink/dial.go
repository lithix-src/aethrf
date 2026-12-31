// Package radiolink protects the way to a radio on another computer. rtl_tcp has no login and no
// encryption, so `aetherrf share-radio` stands in front of it there. The station recognizes that
// computer by its public key before it says anything, and then sends a secret. Both are in one key
// that the owner carries from there to here. After that, rtl_tcp's own bytes pass in both
// directions, inside of TLS 1.3.
package radiolink

import (
	"context"
	"crypto/ed25519"
	"crypto/subtle"
	"crypto/tls"
	"errors"
	"io"
	"net"
	"os"
	"time"

	"github.com/lithix-src/aetherrf/internal/radios"
)

// Why there is no link. None of them names an address.
var (
	ErrNoAnswer     = errors.New("nothing answers")
	ErrNotProtected = errors.New("what answers does not protect the link")
	ErrStranger     = errors.New("another computer answers")
	ErrRefused      = errors.New("the secret was refused")
	ErrBusy         = errors.New("another program has the radio")
	ErrNoRadio      = errors.New("rtl_tcp does not run there")
)

// What the other side answers to the secret. Everything else is no answer of share-radio.
const (
	saysYes     = 1
	saysBusy    = 2
	saysNoRadio = 3
	saysNo      = 4
)

// banner is what share-radio says first, before anything is encrypted. The station sends nothing until it has
// read it: rtl_tcp would take whatever comes for commands, and one of them turns on the supply for an
// antenna amplifier.
const banner = protocol + "\n"

const (
	protocol   = "aetherrf-radio/1"
	dialTime   = 3 * time.Second
	answerTime = 6 * time.Second // The other side waits a while for a program that is just ending.
)

// Dial connects to a radio that is shared at an address, a number that was checked before.
func Dial(ctx context.Context, at string, key radios.Key) (net.Conn, error) {
	d := net.Dialer{Timeout: dialTime}
	plain, err := d.DialContext(ctx, "tcp", at)
	if err != nil {
		return nil, ErrNoAnswer
	}
	if err := awaitBanner(ctx, plain); err != nil {
		_ = plain.Close()
		return nil, err
	}
	c := tls.Client(plain, &tls.Config{
		MinVersion: tls.VersionTLS13, NextProtos: []string{protocol},
		// No authority vouches for a computer at home. The key does, and nothing is sent before.
		InsecureSkipVerify: true, //nolint:gosec // VerifyConnection checks more than a name.
		VerifyConnection: func(s tls.ConnectionState) error {
			its, ok := s.PeerCertificates[0].PublicKey.(ed25519.PublicKey)
			if !ok || subtle.ConstantTimeCompare(its, key.Computer[:]) != 1 {
				return ErrStranger
			}
			return nil
		},
	})
	if err := greet(ctx, c, key); err != nil {
		_ = plain.Close()
		return nil, err
	}
	return c, nil
}

func awaitBanner(ctx context.Context, c net.Conn) error {
	defer context.AfterFunc(ctx, func() { _ = c.Close() })()
	if err := c.SetDeadline(time.Now().Add(dialTime)); err != nil {
		return ErrNoAnswer
	}
	said := make([]byte, len(banner))
	if n, err := io.ReadFull(c, said); string(said[:n]) != banner[:n] || errors.Is(err, os.ErrDeadlineExceeded) {
		return ErrNotProtected
	} else if err != nil {
		return ErrNoAnswer
	}
	return c.SetDeadline(time.Time{})
}

func greet(ctx context.Context, c *tls.Conn, key radios.Key) error {
	ctx, cancel := context.WithTimeout(ctx, answerTime)
	defer cancel()
	switch err := c.HandshakeContext(ctx); {
	case errors.Is(err, ErrStranger):
		return ErrStranger
	case err != nil:
		return ErrNotProtected
	}
	end, _ := ctx.Deadline()
	if err := c.SetDeadline(end); err != nil {
		return ErrNoAnswer
	}
	stop := context.AfterFunc(ctx, func() { _ = c.SetDeadline(time.Unix(1, 0)) })
	defer stop()
	var says [1]byte
	if _, err := c.Write(key.Secret[:]); err != nil {
		return ErrNoAnswer
	}
	if _, err := io.ReadFull(c, says[:]); err != nil {
		return ErrNoAnswer
	}
	if err, known := map[byte]error{saysYes: nil, saysBusy: ErrBusy, saysNoRadio: ErrNoRadio, saysNo: ErrRefused}[says[0]]; !known {
		return ErrNotProtected
	} else if err != nil {
		return err
	}
	if !stop() {
		return ErrNoAnswer
	}
	return c.SetDeadline(time.Time{})
}
