package station

import (
	"context"
	"path/filepath"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/finder"
	"github.com/lithix-src/aetherrf/internal/journal"
	"github.com/lithix-src/aetherrf/internal/logs"
	"github.com/lithix-src/aetherrf/internal/radiolink"
	"github.com/lithix-src/aetherrf/internal/radios"
)

func (s *Station) openRadioKeys() {
	var err error
	at := filepath.Dir(journal.Path(s.opts.Config.DataDir, s.opts.Config.Mode))
	if s.links, err = radiolink.OpenKeys(at); err != nil {
		s.log.Write(logs.RadioKeysLost, logs.Fields{Err: err}) // The other radios work without them.
	}
}

// keyOf is the key of a radio on another computer, if it has one.
func (s *Station) keyOf(r *radio) (none radios.Key) {
	if r.kind.Remote() {
		return s.links.Of(r.serial)
	}
	return none
}

// putRadio keeps a radio and its key, or neither. Without a new key the old one stays.
func (s *Station) putRadio(ctx context.Context, now time.Time, p authority.Principal, m *journal.Radio, key radios.Key, antenna *finder.Antenna) error {
	if !m.Kind.Remote() {
		return s.journal.PutRadio(ctx, now, p.Attribution, *m, antenna)
	}
	old := s.links.Of(m.Serial)
	m.Protected, m.NewKey = old.Given() || key.Given(), key.Given() && key != old
	if m.NewKey {
		if err := s.links.Set(m.Serial, key); err != nil {
			return err
		}
	}
	err := s.journal.PutRadio(ctx, now, p.Attribution, *m, antenna)
	if err != nil && m.NewKey {
		_ = s.links.Set(m.Serial, old) // It is for an address that the station does not use.
	}
	return err
}
