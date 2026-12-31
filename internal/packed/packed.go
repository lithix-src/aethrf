// Package packed makes answers smaller for whoever can unpack them, which counts over the
// connection of a phone.
package packed

import (
	"bytes"
	"compress/gzip"
	"net/http"
	"strings"
)

// Worth is the size from which packing an answer saves something.
const Worth = 1024

// Gzip packs body. The level is one of gzip's own.
func Gzip(body []byte, level int) []byte {
	var out bytes.Buffer
	z, err := gzip.NewWriterLevel(&out, level)
	if err != nil {
		panic(err) // Only constants are passed.
	}
	_, _ = z.Write(body) // Memory takes everything.
	_ = z.Close()
	return out.Bytes()
}

// Takes reports whether whoever asks can take a packed answer. A part of a file is always sent as it is.
func Takes(r *http.Request) bool {
	if r.Header.Get("Range") != "" {
		return false
	}
	for one := range strings.SplitSeq(r.Header.Get("Accept-Encoding"), ",") {
		if name, how, _ := strings.Cut(one, ";"); strings.TrimSpace(name) == "gzip" {
			return !strings.HasPrefix(strings.ReplaceAll(how, " ", ""), "q=0")
		}
	}
	return false
}
