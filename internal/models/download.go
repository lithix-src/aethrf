package models

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/lithix-src/aetherrf/internal/config"
)

const (
	// stalled is how long a download may bring nothing.
	stalled = 30 * time.Second
	hops    = 3
)

// Download reads a large file of the internet, always encrypted, beginning after so many bytes. It
// tells the other side nothing about the station, and follows a few redirects, because hosts of large
// files send everyone on. What arrives is not to be trusted before its checksum was compared. The body
// ends with an error if nothing comes for a while. resumed is false if it begins at the start.
func Download(ctx context.Context, n Network, address string, after int64) (body io.ReadCloser, resumed bool, err error) {
	ctx, cancel := context.WithCancel(ctx)
	idle := time.AfterFunc(stalled, cancel)
	give := func(err error) (io.ReadCloser, bool, error) { idle.Stop(); cancel(); return nil, false, err }
	way := transport(config.Connection{AllowPublic: true}, n, true)
	way.TLSClientConfig = &tls.Config{MinVersion: tls.VersionTLS12, RootCAs: n.Roots()}
	r, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil || r.URL.Scheme != "https" {
		return give(errors.New("the address cannot be used"))
	}
	r.Header.Set("User-Agent", "aetherrf")
	r.Header.Set("Accept-Encoding", "identity")
	if after > 0 {
		r.Header.Set("Range", fmt.Sprintf("bytes=%d-", after))
	}
	resp, err := (&http.Client{Transport: way, CheckRedirect: func(next *http.Request, before []*http.Request) error {
		if len(before) > hops || next.URL.Scheme != "https" {
			return errors.New("it leads elsewhere too often, or without encryption")
		}
		next.Header.Del("Referer")
		return nil
	}}).Do(r)
	if err != nil {
		f := (&Client{}).failure(ctx, err, "the connection broke")
		return give(errors.New(strings.TrimSuffix(f.Detail, ".")))
	}
	switch s := resp.StatusCode; s {
	case http.StatusOK, http.StatusPartialContent:
	default:
		_ = resp.Body.Close()
		return give(fmt.Errorf("the server answers with status %d", s))
	}
	return &watched{ReadCloser: resp.Body, idle: idle, cancel: cancel}, resp.StatusCode == http.StatusPartialContent, nil
}

type watched struct {
	io.ReadCloser
	idle   *time.Timer
	cancel context.CancelFunc
}

func (w *watched) Read(b []byte) (int, error) {
	n, err := w.ReadCloser.Read(b)
	if n > 0 {
		w.idle.Reset(stalled)
	}
	if err != nil && !errors.Is(err, io.EOF) {
		err = errors.New("the connection broke")
	}
	return n, err
}

func (w *watched) Close() error {
	w.idle.Stop()
	w.cancel()
	return w.ReadCloser.Close()
}
