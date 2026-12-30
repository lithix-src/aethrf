package api

import (
	"context"

	"github.com/lithix-src/aetherrf/internal/bands"
	"github.com/lithix-src/aetherrf/internal/dashboard"
)

// usualView is what the first page shows while nobody arranged it. It follows fixed rules over the records: the band
// that the station watches, how things are, and what is worth a look now. `why` is the reason for the last one.
func (s *Server) usualView(ctx context.Context) (view dashboard.View, why string, err error) {
	watched, err := s.watched(ctx)
	if err != nil {
		return view, "", err
	}
	third, why, err := s.worthALook(ctx, watched)
	view.Panels = []dashboard.Panel{watched, {Panel: dashboard.Situation}, third}
	return view, why, err
}

// watched is the band of the first schedule that scans.
func (s *Server) watched(ctx context.Context) (dashboard.Panel, error) {
	out := dashboard.Panel{Panel: dashboard.Spectrum}
	duties, err := s.journal.Duties(ctx)
	if err != nil {
		return out, err
	}
	for _, d := range duties {
		if p, ok := s.profile(d.ProfileID); ok && d.State == "active" && p.Sweep != nil {
			out.FromHz, out.ToHz = p.Sweep.StartHz, p.Sweep.StopHz
			break
		}
	}
	return out, nil
}

// worthALook is the map if someone nearby said where they are, a player if a station can be heard, and what came
// before otherwise.
func (s *Server) worthALook(ctx context.Context, watched dashboard.Panel) (dashboard.Panel, string, error) {
	l := s.source.Live()
	_, looked, err := s.journal.Positions(ctx, []string{bands.ReadAircraft, bands.ReadShips}, l.NowMS-moving.Milliseconds(), l.NowMS+1)
	if err != nil {
		return dashboard.Panel{}, "", err
	}
	planes, ships := looked[bands.ReadAircraft].Placed, looked[bands.ReadShips].Placed
	if planes+ships > 0 {
		out := dashboard.Panel{Panel: dashboard.Map}
		who := "Aircraft and ships"
		switch {
		case ships == 0:
			out.Kind, who = bands.ReadAircraft, "Aircraft"
		case planes == 0:
			out.Kind, who = bands.ReadShips, "Ships"
		}
		return out, who + " said where they are in the last hour.", nil
	}
	hz, err := s.bestBroadcast(ctx, l)
	if err != nil {
		return dashboard.Panel{}, "", err
	}
	if _, missing, err := s.tuner(hz); hz > 0 && err == nil && missing == "" {
		return dashboard.Panel{Panel: dashboard.Tuner, FrequencyHz: hz}, "It is the strongest station in the newest scans that can be played.", nil
	}
	out := watched
	out.Panel = dashboard.Waterfall
	return out, "Nobody nearby said where they are, and no station that can be played was found.", nil
}

// bestBroadcast is the strongest public broadcast with sound in the newest looks, or 0.
func (s *Server) bestBroadcast(ctx context.Context, l Live) (int64, error) {
	looks, err := s.journal.LastLooks(ctx, l.NowMS-lately.Milliseconds(), l.NowMS+1)
	best, above := int64(0), 0.0
	for _, look := range looks {
		for _, f := range look.Signals {
			if hz, ok := bands.Channel(f.Hz); ok && !f.Own && f.AboveDB > above {
				best, above = hz, f.AboveDB
			}
		}
	}
	return best, err
}
