package radiolink

import (
	"context"
	"crypto/subtle"
	"crypto/tls"
	"io"
	"net"
	"time"
)

const (
	helloTime = 5 * time.Second  // For a caller to prove who it is.
	waitTime  = 3 * time.Second  // For the program before to end. rtl_tcp needs a moment as well.
	sendTime  = 10 * time.Second // Samples never pause, so a caller who takes none for so long is gone.
	strangers = 8                // So many callers may be proving who they are at once.
)

// Share gives the radio of an rtl_tcp to whoever has the key, one program at a time.
type Share struct {
	Identity Identity
	Radio    string            // Where rtl_tcp is. It should be reached from this computer only.
	Say      func(what string) // Told about what happens. It gets no key.
}

// Serve goes on until ctx ends, and closes ln.
func (s Share) Serve(ctx context.Context, ln net.Listener) error {
	cert, err := s.Identity.certificate()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	defer context.AfterFunc(ctx, func() { _ = ln.Close() })()
	defer func() { _ = ln.Close() }()
	conf := &tls.Config{MinVersion: tls.VersionTLS13, NextProtos: []string{protocol}, Certificates: []tls.Certificate{cert}, SessionTicketsDisabled: true}
	room, radio := make(chan struct{}, strangers), make(chan struct{}, 1)
	for {
		plain, err := ln.Accept()
		if ctx.Err() != nil {
			return nil
		}
		if err != nil {
			return err
		}
		select {
		case room <- struct{}{}:
		default:
			_ = plain.Close()
			continue
		}
		go func() {
			c := tls.Server(plain, conf)
			defer func() { _ = plain.Close() }()
			defer context.AfterFunc(ctx, func() { _ = plain.Close() })()
			known := s.knows(ctx, c)
			<-room
			if known {
				s.pass(ctx, c, radio)
			}
		}()
	}
}

func (s Share) knows(ctx context.Context, c *tls.Conn) bool {
	from := c.RemoteAddr().String()
	if err := c.SetDeadline(time.Now().Add(helloTime)); err != nil {
		return false
	}
	var secret [32]byte
	if _, err := io.WriteString(c.NetConn(), banner); err != nil {
		return false
	}
	if c.HandshakeContext(ctx) != nil {
		s.Say("refused " + from + ", which does not speak the station's protocol")
		return false
	}
	if _, err := io.ReadFull(c, secret[:]); err != nil {
		s.Say("refused " + from + ", which gave no key") // Also a station that has the key of another computer.
		return false
	}
	if subtle.ConstantTimeCompare(secret[:], s.Identity.secret[:]) != 1 {
		_, _ = c.Write([]byte{saysNo})
		s.Say("refused " + from + ", which has another key")
		return false
	}
	return true
}

// pass connects a caller with the radio until one of them ends.
func (s Share) pass(ctx context.Context, c *tls.Conn, radio chan struct{}) {
	say := func(what byte) bool {
		_ = c.SetDeadline(time.Now().Add(helloTime))
		_, err := c.Write([]byte{what})
		return err == nil && c.SetDeadline(time.Time{}) == nil
	}
	select {
	case radio <- struct{}{}:
		defer func() { <-radio }()
	case <-time.After(waitTime):
		say(saysBusy)
		return
	case <-ctx.Done():
		return
	}
	d := net.Dialer{Timeout: dialTime}
	to, err := d.DialContext(ctx, "tcp", s.Radio)
	if err != nil {
		say(saysNoRadio)
		s.Say("nothing answers at " + s.Radio + ". Is rtl_tcp running there?")
		return
	}
	defer func() { _ = to.Close() }()
	defer context.AfterFunc(ctx, func() { _ = to.Close() })()
	if !say(saysYes) {
		return
	}
	from := c.RemoteAddr().String()
	s.Say("the station uses the radio, from " + from)
	go func() {
		commands(to, c)
		_ = to.Close() // Ends the other direction as well.
	}()
	buf := make([]byte, 64<<10)
	for {
		n, err := to.Read(buf)
		if n > 0 {
			_ = c.SetWriteDeadline(time.Now().Add(sendTime))
			if _, err := c.Write(buf[:n]); err != nil {
				break
			}
		}
		if err != nil {
			break
		}
	}
	s.Say("the station no longer uses it")
}

// commands passes on what the station needs of rtl_tcp: frequency, rate, gain, test mode, and
// switching the automatic gain and the supply for an antenna amplifier off. Anything else ends it.
func commands(to io.Writer, from io.Reader) {
	var one [5]byte
	for {
		if _, err := io.ReadFull(from, one[:]); err != nil {
			return
		}
		switch one[0] {
		case 1, 2, 3, 4, 7:
		case 8, 14:
			if one[1]|one[2]|one[3]|one[4] != 0 {
				return
			}
		default:
			return
		}
		if _, err := to.Write(one[:]); err != nil {
			return
		}
	}
}
