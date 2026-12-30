package toolservers

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/lithix-src/aetherrf/internal/config"
)

const (
	keysFile = "tool-keys.json"
	reserve  = 5 * time.Second // For ending a connection.
)

// kept is a token with the only address that it is for.
type kept struct {
	URL   string `json:"url"`
	Token string `json:"token"`
}

// keys are the tokens. They are in no journal, because copies of that are given away.
type keys struct {
	path string
	mu   sync.Mutex
	byID map[string]kept
}

func openKeys(dir string) (*keys, error) {
	k := &keys{path: filepath.Join(dir, keysFile), byID: map[string]kept{}}
	raw, err := os.ReadFile(k.path)
	if errors.Is(err, fs.ErrNotExist) {
		return k, nil
	}
	if err != nil {
		return k, err
	}
	if json.Unmarshal(raw, &k.byID) != nil { // The error could quote a token.
		return k, fmt.Errorf("%s cannot be read. Delete it, and type the tokens again", k.path)
	}
	return k, nil
}

func (k *keys) of(s Server) config.Secret {
	k.mu.Lock()
	defer k.mu.Unlock()
	if one := k.byID[s.Name]; one.URL == s.URL {
		return config.Secret(one.Token)
	}
	return ""
}

func (k *keys) all() (out []string) {
	k.mu.Lock()
	defer k.mu.Unlock()
	for _, one := range k.byID {
		if len(one.Token) >= 8 { // A shorter one is a word that may stand in any text.
			out = append(out, one.Token)
		}
	}
	return out
}

// set writes a new file beside the old one, so that a power cut leaves one of them.
func (k *keys) set(s Server, token config.Secret) error {
	k.mu.Lock()
	defer k.mu.Unlock()
	next := maps.Clone(k.byID)
	delete(next, s.Name)
	if token != "" {
		next[s.Name] = kept{s.URL, string(token)}
	}
	if maps.Equal(next, k.byID) {
		return nil
	}
	raw, err := json.Marshal(next)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(k.path+".new", os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	_, err = f.Write(raw)
	if err := errors.Join(err, f.Sync(), f.Close()); err != nil {
		return err
	}
	if err := os.Rename(k.path+".new", k.path); err != nil {
		return err
	}
	k.byID = next
	return nil
}
