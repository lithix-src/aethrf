package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/bands"
	"github.com/lithix-src/aetherrf/internal/channels"
	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/journal"
	"github.com/lithix-src/aetherrf/internal/profile"
)

const (
	defaultChannels = 8
	mostChannels    = 50
	longestName     = 40
)

// channels lists the broadcasts that arrive here or are kept.
func (s *Server) channels(r *http.Request) (any, error) {
	p := query(r, "type", "limit")
	limit := p.integer("limit", defaultChannels, 1, mostChannels)
	only := bands.Type(p.values.Get("type"))
	if p.values.Has("type") && !slices.ContainsFunc(channels.Kinds, func(k channels.Kind) bool { return k.Type == only }) {
		p.fail("type must be tv_broadcast, fm_broadcast or weather_radio")
	}
	if p.err != nil {
		return nil, p.err
	}
	ctx, l := r.Context(), s.source.Live()
	antennas, err := s.antennas(ctx)
	if err != nil {
		return nil, err
	}
	since := []journal.Since{}
	for _, one := range l.Radios {
		since = append(since, journal.Since{ReceiverID: one.ID, MS: max(antennas[one.ID].SinceMS, l.NowMS-channels.Days*24*time.Hour.Milliseconds())})
	}
	tries, err := s.journal.Played(ctx, since)
	if err != nil {
		return nil, err
	}
	kept, err := s.journal.KeptChannels(ctx)
	if err != nil {
		return nil, err
	}
	duties, err := s.journal.Duties(ctx)
	if err != nil {
		return nil, err
	}
	kinds := []object{}
	for _, k := range channels.Kinds {
		if only != "" && k.Type != only {
			continue
		}
		looks, err := s.looksAt(ctx, k, since)
		if err != nil {
			return nil, err
		}
		here := func(hz int64) bool { _, ok := k.At(hz); return ok }
		all, looked := k.List(looks, filter(tries, func(t channels.Try) bool { return here(t.Hz) }), filter(kept, func(c channels.Kept) bool { return here(c.Hz) }), l.NowMS)
		kinds = append(kinds, s.kindOfChannel(k, all, looked, limit, l, s.renewed(k, duties)))
	}
	return object{"as_of": journal.Stamp(l.NowMS), "kinds": kinds}, nil
}

func filter[T any](all []T, keep func(T) bool) []T {
	return slices.DeleteFunc(slices.Clone(all), func(one T) bool { return !keep(one) })
}

// looksAt reads the scans that decide about a kind.
func (s *Server) looksAt(ctx context.Context, k channels.Kind, since []journal.Since) ([]channels.Look, error) {
	scans, err := s.journal.Scans(ctx, since, k.Ranges)
	if err != nil {
		return nil, err
	}
	out := []channels.Look{}
	for _, one := range k.Newest(scans) {
		o, err := s.journal.Observation(ctx, one.ObservationID)
		if err != nil {
			return nil, err
		}
		var sp evidence.Spectrum
		if k.Type == bands.TVBroadcast {
			sp, err = s.journal.Spectrum(ctx, one.ObservationID)
			if errors.Is(err, journal.ErrSpectrumExpired) {
				continue // Retention was faster.
			}
			if err != nil {
				return nil, err
			}
		}
		out = append(out, channels.Look{Scan: one, Seen: k.Seen(o.Signals, sp)})
	}
	return out, nil
}

// renewed is how often a schedule looks at most of the channels of a kind, or 0.
func (s *Server) renewed(k channels.Kind, duties []journal.Duty) time.Duration {
	main, _ := s.profile(k.Recipes[0])
	out := time.Duration(0)
	for _, d := range duties {
		p, ok := s.profile(d.ProfileID)
		if d.State != "active" || !ok || p.Sweep == nil || p.ID == profile.LookCloser || !k.Useful(channels.Scan{StartHz: p.Sweep.StartHz, StopHz: p.Sweep.StopHz, BinHz: float64(p.Sweep.BinWidthHz)}) {
			continue
		}
		covered := min(p.Sweep.StopHz, main.Sweep.StopHz) - max(p.Sweep.StartHz, main.Sweep.StartHz)
		if every := time.Duration(d.CadenceMS) * time.Millisecond; covered*2 > main.Sweep.StopHz-main.Sweep.StartHz && (out == 0 || every < out) {
			out = every
		}
	}
	return out
}

func (s *Server) kindOfChannel(k channels.Kind, all []channels.Channel, looked int64, limit int, l Live, every time.Duration) object {
	offered, unreadable, more, here, before := []object{}, []object{}, 0, 0, 0
	for _, c := range all {
		if c.State == channels.Unreadable && !c.Kept {
			unreadable = append(unreadable, channelJSON(k, c))
			continue
		}
		switch c.State {
		case channels.Here:
			here++
		case channels.Missed, channels.Old:
			before++
		}
		if len(offered) >= limit && !c.Kept {
			more++
			continue
		}
		offered = append(offered, channelJSON(k, c))
	}
	class := profile.BroadcastAudio
	if k.Type == bands.TVBroadcast {
		class = profile.BroadcastTV
	}
	out := object{
		"type": k.Type, "title": k.Title, "can_play": slices.Contains(l.Classes(), class), "look_with": k.Recipes,
		"channels": offered, "more": more, "unreadable": unreadable, "summary": inShort(here, before, looked, l.NowMS),
	}
	if looked != 0 {
		out["looked_at"] = journal.Stamp(looked)
	}
	if every > 0 {
		out["looks_every_seconds"] = every.Seconds()
	}
	return out
}

func inShort(here, before int, looked, now int64) string {
	if looked == 0 {
		return "Nobody has looked in the last 7 days with this antenna, so it is not known what arrives."
	}
	ago := " The station last looked " + roughly(time.Duration(max(now-looked, 0))*time.Millisecond) + " ago."
	switch {
	case here > 0 && before > 0:
		return fmt.Sprintf("%s here now, and %d arrived shortly before.", count(here, "arrives", "arrive"), before) + ago
	case here > 0:
		return count(here, "arrives", "arrive") + " here now." + ago
	case before > 0:
		return count(before, "arrived", "arrived") + " here before, and may be gone." + ago
	}
	return "None stood out. That does not mean that nothing is there." + ago
}

func channelJSON(k channels.Kind, c channels.Channel) object {
	out := object{"frequency_hz": c.Hz, "title": mhz(c.Hz) + " MHz", "kept": c.Kept, "received": c.Received, "state": c.State}
	if k.Type == bands.TVBroadcast {
		tv, _ := bands.TelevisionAt(c.Hz)
		out["channel"], out["title"] = tv.Number, "Channel "+strconv.Itoa(tv.Number)
	}
	set(out, "name", c.Name)
	set(out, "sent_name", c.SentName)
	programs := []object{}
	for _, p := range c.Programs {
		one := object{"number": p.Number}
		set(one, "channel", p.Channel)
		set(one, "name", p.Name)
		programs = append(programs, one)
	}
	if len(programs) > 0 {
		out["programs"] = programs
	}
	set(out, "observation_id", c.ObservationID)
	set(out, "receiver_id", c.ReceiverID)
	if c.AboveDB > 0 {
		out["above_noise_db"] = c.AboveDB
	}
	if c.SeenAt != 0 {
		out["seen_at"] = journal.Stamp(c.SeenAt)
	}
	return out
}

// tuned reads the channel that a path is about.
func tuned(r *http.Request) (int64, error) {
	hz, err := strconv.ParseInt(r.PathValue("frequency_hz"), 10, 64)
	if err == nil {
		if _, at, ok := channels.Of(hz); ok {
			return at, nil
		}
	}
	return 0, invalid("frequency_hz must be in a television channel from 2 to 36, or that of an FM station or a NOAA weather channel")
}

func (o operations) keepChannel(r *http.Request, p authority.Principal) (any, error) {
	hz, err := tuned(r)
	if err != nil {
		return nil, err
	}
	var b struct {
		Name *string `json:"name"`
	}
	if err := decode(r, &b); err != nil {
		return nil, err
	}
	c := channels.Kept{Hz: hz}
	if b.Name != nil {
		if c.Name = strings.TrimSpace(*b.Name); c.Name == "" || utf8.RuneCountInString(*b.Name) > longestName {
			return nil, invalid("name must have 1 to %d characters", longestName)
		}
	}
	if err := o.control.KeepChannel(r.Context(), p, c); err != nil {
		return nil, err
	}
	return &reply{status: http.StatusNoContent}, nil
}

func (o operations) forgetChannel(r *http.Request, p authority.Principal) (any, error) {
	hz, err := tuned(r)
	if err != nil {
		return nil, err
	}
	if err := o.control.ForgetChannel(r.Context(), p, hz); err != nil {
		return nil, err
	}
	return &reply{status: http.StatusNoContent}, nil
}
