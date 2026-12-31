package main

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/lithix-src/aetherrf/internal/radios"
)

func TestShareRadioShowsItsKey(t *testing.T) {
	file := filepath.Join(t.TempDir(), "share-radio.key")
	show := func() string {
		var out strings.Builder
		if err := run([]string{"share-radio", "--listen", "192.168.1.20:1234", "--key-file", file, "--show-key"}, &out); err != nil {
			t.Fatal(err)
		}
		return out.String()
	}
	first := show()
	_, after, _ := strings.Cut(first, "Key ")
	if _, ok := radios.ParseKey(strings.Fields(after)[0]); !ok || !strings.Contains(first, "192.168.1.20:1234") {
		t.Errorf("%s", first)
	}
	if show() != first {
		t.Error("the key changed")
	}
}

func TestShareRadioStaysPrivate(t *testing.T) {
	file := filepath.Join(t.TempDir(), "share-radio.key")
	for _, args := range [][]string{
		{}, {"--listen", "0.0.0.0:1234"}, {"--listen", "8.8.8.8:1234"}, {"--listen", "pi.lan:1234"}, {"--listen", "192.168.1.20"},
		{"--listen", "192.168.1.20:1234", "--radio", "192.168.1.30:1234"}, {"--listen", "192.168.1.20:1234", "more"},
	} {
		if err := run(append([]string{"share-radio", "--key-file", file, "--show-key"}, args...), &strings.Builder{}); err == nil {
			t.Errorf("%v: it goes on", args)
		}
	}
}
