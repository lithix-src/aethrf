package hackrf

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"sync"
	"syscall"

	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/radiolink"
	"github.com/lithix-src/aetherrf/internal/radios"
)

// program is one that does the work, with the protected link to its radio if it has one.
type program struct {
	path string
	link *os.File // The program's end, its file 3.
	end  func()
}

// done closes the link. It can be called for any program, and twice.
func (p program) done() {
	if p.end != nil {
		p.end()
	}
}

// linked connects a program with a radio on another computer through TLS. The program gets one end
// of a pair of sockets, so there is no port here that somebody else could connect to.
func linked(ctx context.Context, path, at string, key radios.Key) (program, error) {
	far, err := radiolink.Dial(ctx, at, key)
	if err != nil {
		if ctx.Err() != nil {
			return program{}, ctx.Err()
		}
		return program{}, diagnoseLink(err)
	}
	near, its, err := pair()
	if err != nil {
		_ = far.Close()
		return program{}, err
	}
	var both sync.WaitGroup
	hangUp := func() { _, _ = far.Close(), near.Close() }
	both.Go(func() { defer hangUp(); _, _ = io.Copy(near, far) })
	both.Go(func() { defer hangUp(); _, _ = io.Copy(far, near) })
	return program{path: path, link: its, end: sync.OnceFunc(func() {
		hangUp()
		_ = its.Close()
		both.Wait()
	})}, nil
}

func pair() (ours net.Conn, its *os.File, err error) {
	fds, err := syscall.Socketpair(syscall.AF_UNIX, syscall.SOCK_STREAM|syscall.SOCK_CLOEXEC|syscall.SOCK_NONBLOCK, 0)
	if err != nil {
		return nil, nil, fmt.Errorf("connect the program: %w", err)
	}
	one, its := os.NewFile(uintptr(fds[0]), "link"), os.NewFile(uintptr(fds[1]), "link")
	defer func() { _ = one.Close() }() // FileConn has a copy.
	if ours, err = net.FileConn(one); err != nil {
		_ = its.Close()
		return nil, nil, fmt.Errorf("connect the program: %w", err)
	}
	return ours, its, nil
}

// diagnoseLink makes a fault of why there is no link. Without protection the station does not go on.
func diagnoseLink(err error) error {
	for _, known := range []struct {
		err            error
		reason, detail string
	}{
		{radiolink.ErrNoAnswer, evidence.ReasonSourceUnreachable, "Nothing answers there. Check that the other computer is on, that share-radio runs there, and that the station has a network."},
		{radiolink.ErrNoRadio, evidence.ReasonSourceUnreachable, "The other computer answers, but rtl_tcp does not run there. Start it, and check that its RTL-SDR is plugged in."},
		{radiolink.ErrBusy, evidence.ReasonDeviceBusy, "Another program that has the key uses this radio. share-radio serves one at a time."},
		{radiolink.ErrNotProtected, evidence.ReasonNotTrusted, "What answers there does not protect the link, so the station sent nothing. Start share-radio there. rtl_tcp alone is not enough for a radio with a key."},
		{radiolink.ErrStranger, evidence.ReasonNotTrusted, "Another computer answers there than the one of the key, so the station sent nothing. If you made a new key there, enter it under Settings, Radios. If not, find out what has this address now."},
		{radiolink.ErrRefused, evidence.ReasonNotTrusted, "It is the right computer, but it does not take this key. Enter the one that share-radio shows there, under Settings, Radios."},
	} {
		if errors.Is(err, known.err) {
			return unavailable(known.reason, known.detail)
		}
	}
	return err
}
