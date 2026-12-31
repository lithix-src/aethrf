// Package voices keeps the models that hear and speak. They are not part of AetherRF: the station
// downloads them when an owner turns speech on, and puts them into a directory that it shares with the
// speech program, which has no network.
package voices

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"path"
	"strings"
)

// Piece is one file to download, and what is needed of it.
type Piece struct {
	// Name is the directory that its files go into.
	Name, URL, SHA256 string
	// Bytes is the size of the download, and Disk that of the files.
	Bytes, Disk int64
	// Files are taken out of an archive, without its own directory. Everything else is left out.
	// If URL is no archive, this is its own name.
	Files []string
}

func (p Piece) archive() bool { return strings.HasSuffix(path.Base(p.URL), ".tar.bz2") }

const from = "https://github.com/k2-fsa/sherpa-onnx/releases/download/"

// Pieces are what the program in tools/aetherrf-speech needs. The archives also have espeak-ng-data,
// which has the GPL. Nothing uses it, so it is never taken out. See docs/LICENSING.md.
func Pieces() []Piece {
	return []Piece{
		{
			Name: "moonshine", URL: from + "asr-models/sherpa-onnx-moonshine-base-en-quantized-2026-02-27.tar.bz2",
			SHA256: "43232c1d13013d37317163baec3135bd771a186a4356f28c889bab453bb0e891", Bytes: 111266225, Disk: 141313910,
			Files: []string{"encoder_model.ort", "decoder_model_merged.ort", "tokens.txt", "LICENSE"},
		},
		{
			Name: "kokoro", URL: from + "tts-models/kokoro-multi-lang-v1_0.tar.bz2",
			SHA256: "554078e536e7f426be00f3bda601307dbc26b3baa3607af962abe61fe167c25c", Bytes: 349894751, Disk: 359730446,
			Files: []string{"model.onnx", "voices.bin", "tokens.txt", "lexicon-us-en.txt", "LICENSE"},
		},
		{
			Name: "ljspeech", URL: from + "tts-models/vits-piper-en_US-ljspeech-medium.tar.bz2",
			SHA256: "3dfb4b759d8be032a4903a9538d128b0fda2a06ab1de6cbc2d93a97e2dd83dba", Bytes: 67169893, Disk: 63532964,
			Files: []string{"en_US-ljspeech-medium.onnx", "tokens.txt", "MODEL_CARD"},
		},
		{
			Name: "lexicon", URL: from + "tts-models/lexicon-en-us.txt",
			SHA256: "8b67ae549a465eee78f92ecb74644ad90c3c58ce65f19c68baf85878a10ef73a", Bytes: 6305773, Disk: 6305773,
			Files: []string{"lexicon-en-us.txt"},
		},
	}
}

// version names exactly these pieces, so that the speech program notices others.
func version(all []Piece) string {
	h := sha256.New()
	for _, p := range all {
		_, _ = fmt.Fprintf(h, "%s %s %q\n", p.Name, p.SHA256, p.Files)
	}
	return hex.EncodeToString(h.Sum(nil))
}
