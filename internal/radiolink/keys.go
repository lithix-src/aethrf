package radiolink

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"sync"

	"github.com/lithix-src/aetherrf/internal/radios"
)

const keysFile = "radio-keys.json"

// Keys are the ones of the station, by the address that each is for. They are in no journal,
// because copies of that are given away.
type Keys struct {
	path string
	mu   sync.Mutex
	at   map[string]string
}

// OpenKeys reads them from a directory that only the station can read. With an error there are none.
func OpenKeys(dir string) (*Keys, error) {
	k := &Keys{path: filepath.Join(dir, keysFile), at: map[string]string{}}
	raw, err := os.ReadFile(k.path)
	if errors.Is(err, fs.ErrNotExist) {
		return k, nil
	}
	if err != nil {
		return k, err
	}
	at := map[string]string{}
	if json.Unmarshal(raw, &at) != nil { // The error could quote a key.
		return k, fmt.Errorf("%s cannot be read", keysFile)
	}
	k.at = at
	return k, nil
}

// Of returns the key for an address. It is empty if there is none.
func (k *Keys) Of(address string) radios.Key {
	k.mu.Lock()
	defer k.mu.Unlock()
	one, _ := radios.ParseKey(k.at[address])
	return one
}

// Set keeps a key for an address, or forgets it if the key is empty.
func (k *Keys) Set(address string, key radios.Key) error {
	k.mu.Lock()
	defer k.mu.Unlock()
	next := maps.Clone(k.at)
	delete(next, address)
	if key.Given() {
		next[address] = key.Reveal()
	}
	if maps.Equal(next, k.at) {
		return nil
	}
	raw, err := json.Marshal(next)
	if err == nil {
		err = writeWhole(k.path, raw)
	}
	if err == nil {
		k.at = next
	}
	return err
}
