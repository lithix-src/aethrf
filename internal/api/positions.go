package api

import (
	"net/http"
	"time"

	"github.com/lithix-src/aetherrf/internal/bands"
	"github.com/lithix-src/aetherrf/internal/journal"
)

const (
	maxPositionsWindow     = 7 * 24 * time.Hour
	defaultPositionsWindow = time.Hour
)

// placed lists the kinds of sender that say where they are, with the name of one of them.
var placed = map[string]string{bands.ReadAircraft: "aircraft", bands.ReadShips: "ship"}

// positions says where aircraft and ships were, from records only.
func (s *Server) positions(r *http.Request) (any, error) {
	p := query(r, "from", "to", "kind", "limit")
	to := time.UnixMilli(s.source.Live().NowMS)
	if t := p.time("to", false); t != nil {
		to = *t
	}
	from := to.Add(-defaultPositionsWindow)
	if t := p.time("from", false); t != nil {
		from = *t
	}
	kinds := []string{bands.ReadAircraft, bands.ReadShips}
	if p.values.Has("kind") {
		kinds = []string{p.values.Get("kind")}
		if placed[kinds[0]] == "" {
			p.fail("kind must be aircraft or ships")
		}
	}
	limit := p.integer("limit", 500, 1, 1000)
	if p.err != nil {
		return nil, p.err
	}
	if !from.Before(to) {
		return nil, invalid("from must be before to")
	}
	if to.Sub(from) > maxPositionsWindow {
		return nil, &problem{Status: http.StatusBadRequest, Code: "window_too_large", Detail: "the window may span at most 7 days"}
	}
	found, looked, err := s.journal.Positions(r.Context(), kinds, from.UnixMilli(), to.UnixMilli())
	if err != nil {
		return nil, err
	}
	shown := found[:min(limit, len(found))]
	items := make([]object, 0, len(shown))
	for _, one := range shown {
		items = append(items, object{"kind": one.Kind, "observation_id": one.ObservationID, placed[one.Kind]: one.Data})
	}
	about := object{}
	for kind, l := range looked {
		o := object{"records": l.Records, "senders": l.Senders, "with_position": l.Placed}
		if l.Records > 0 {
			o["last_ended_at"] = journal.Stamp(l.LastEnded)
		}
		about[kind] = o
	}
	return object{
		"mode": s.cfg.Mode, "from": journal.Stamp(from.UnixMilli()), "to": journal.Stamp(to.UnixMilli()),
		"positions": items, "omitted": len(found) - len(shown), "looked": about,
	}, nil
}
