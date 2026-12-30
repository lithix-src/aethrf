package journal

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
)

const (
	keyOtherStations = "other_stations"
	mostStations     = 8
)

// OtherStation is another station of the owner, and the login that reads there. Nothing that it
// answers is ever in this journal.
type OtherStation struct {
	ID, Name, Address, Fingerprint, Login string
	Added                                 int64
}

// ID tells this journal from every other one. It is also in every cursor.
func (r *Reader) ID() string { return r.id }

// OtherStations lists them in the order in which they were added.
func (r *Reader) OtherStations(ctx context.Context) ([]OtherStation, error) {
	return otherStations(ctx, r.db)
}

func otherStations(ctx context.Context, q rowQuerier) (out []OtherStation, err error) {
	raw, err := text(ctx, q, keyOtherStations)
	if err != nil || raw == "" {
		return nil, err
	}
	return out, json.Unmarshal([]byte(raw), &out)
}

// PutOtherStation adds one, or changes the one with its ID, and returns it as it is kept.
func (j *Journal) PutOtherStation(ctx context.Context, now time.Time, by authority.Attribution, next OtherStation) (OtherStation, error) {
	err := j.write(ctx, now, func(w writer) error {
		all, err := otherStations(ctx, w.tx)
		if err != nil {
			return err
		}
		kind := "other_station.changed"
		if i := slices.IndexFunc(all, func(s OtherStation) bool { return s.ID == next.ID }); i >= 0 {
			next.Added = all[i].Added
			if all[i] == next {
				return nil
			}
			all[i] = next
		} else {
			if len(all) >= mostStations {
				return authority.WrongState(fmt.Sprintf("a station knows at most %d others", mostStations))
			}
			next.Added, kind = now.UnixMilli(), "other_station.added"
			all = append(all, next)
		}
		return w.otherStations(all, by, kind, next)
	})
	return next, err
}

// RemoveOtherStation forgets one, with its login.
func (j *Journal) RemoveOtherStation(ctx context.Context, now time.Time, by authority.Attribution, id string) error {
	return j.write(ctx, now, func(w writer) error {
		all, err := otherStations(ctx, w.tx)
		if err != nil {
			return err
		}
		i := slices.IndexFunc(all, func(s OtherStation) bool { return s.ID == id })
		if i < 0 {
			return ErrNotFound
		}
		gone := all[i]
		return w.otherStations(slices.Delete(all, i, i+1), by, "other_station.removed", gone)
	})
}

func (w writer) otherStations(all []OtherStation, by authority.Attribution, event string, about OtherStation) error {
	if err := w.exec(setMetaSQL, keyOtherStations, marshal(all)); err != nil {
		return err
	}
	return w.event(event, ref{who: by}, map[string]any{"other_id": about.ID, "name": about.Name})
}
