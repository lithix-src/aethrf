package testkit

import (
	"bytes"
	"crypto/sha256"
	_ "embed" // For the archive below.
	"encoding/hex"
	"net/http"
	"strings"
	"sync/atomic"
	"time"

	"github.com/lithix-src/aetherrf/internal/voices"
)

// tiny is made with: tar -cjf tiny.tar.bz2 tiny, where tiny has model.onnx, tokens.txt and extra.txt.
//
//go:embed testdata/tiny.tar.bz2
var tiny []byte

const voiceHost, voiceFiles = "github.com", "release-assets.githubusercontent.com"

// VoicePlace stands for the place on the internet that has the voices. As in reality, one host
// sends whoever asks on to another one.
type VoicePlace struct {
	// CutAt ends each answer after so many bytes, if it is not zero.
	CutAt atomic.Int64
	// Down answers every request with 503.
	Down atomic.Bool
	// Wrong gives something else than what was asked for.
	Wrong atomic.Bool
	// Slow is how long each answer takes to begin.
	Slow time.Duration
}

func sum(b []byte) string { s := sha256.Sum256(b); return hex.EncodeToString(s[:]) }

var words = []byte("hello h eh l ow\n")

// VoicePieces are two small ones in the place of the real voices.
func VoicePieces() []voices.Piece {
	return []voices.Piece{
		{Name: "tiny", URL: "https://" + voiceHost + "/tiny.tar.bz2", SHA256: sum(tiny), Bytes: int64(len(tiny)), Disk: 4096, Files: []string{"model.onnx", "tokens.txt"}},
		{Name: "words", URL: "https://" + voiceHost + "/words.txt", SHA256: sum(words), Bytes: int64(len(words)), Disk: 4096, Files: []string{"words.txt"}},
	}
}

// Web is the internet with this place in it.
func (p *VoicePlace) Web() *Web {
	return &Web{Answers: map[string]WebAnswer{voiceHost: {}, voiceFiles: {}}, Instead: p}
}

type cutter struct {
	http.ResponseWriter
	left int64
}

func (c *cutter) Write(b []byte) (int, error) {
	if int64(len(b)) > c.left {
		_, _ = c.ResponseWriter.Write(b[:c.left])
		_ = http.NewResponseController(c.ResponseWriter).Flush()
		panic(http.ErrAbortHandler)
	}
	c.left -= int64(len(b))
	return c.ResponseWriter.Write(b)
}

// ServeHTTP implements http.Handler.
func (p *VoicePlace) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	time.Sleep(p.Slow)
	switch {
	case p.Down.Load():
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	case r.Host == voiceHost:
		w.Header().Set("Location", "https://"+voiceFiles+r.URL.Path+"?key=long")
		w.WriteHeader(http.StatusFound)
		return
	}
	body := map[string][]byte{"/tiny.tar.bz2": tiny, "/words.txt": words}[r.URL.Path]
	if p.Wrong.Load() {
		body = []byte(strings.Repeat("x", len(body)))
	}
	if n := p.CutAt.Load(); n > 0 {
		w = &cutter{w, n}
	}
	http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(body))
}
