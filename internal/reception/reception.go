// Package reception says which public broadcasts one radio can receive at the same time. A radio
// takes in a piece of the spectrum, and everything in that piece can be read at once. The package
// is pure: it knows no radio and starts nothing.
package reception

import (
	"github.com/lithix-src/aetherrf/internal/bands"
	"github.com/lithix-src/aetherrf/internal/demod"
	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/radios"
)

// Reason says why a broadcast does not fit. Empty means that it does.
type Reason string

// Reasons, as the contract has them.
const (
	NotABroadcast Reason = "not_a_broadcast"
	TooFarApart   Reason = "too_far_apart"
	ReceiverLine  Reason = "receiver_line" // The radio has a false signal at the frequency that it is tuned to.
	OtherGain     Reason = "other_gain"
	EndsSoon      Reason = "ends_soon"
	NoDecoder     Reason = "decoders_at_once"
	Busy          Reason = "receiver_busy"
	Unable        Reason = "adapter_unavailable"
	Held          Reason = "emergency_stop"
)

// How far from its center a radio receives well. Of a HackRF it is what its 6 MHz filter lets
// through, and of an RTL-SDR what is left at its 2.4 million samples a second.
const (
	reachHackRF = demod.FilterHz / 2
	reachRTLSDR = 900_000
)

// Broadcast is something that a radio can be asked for.
type Broadcast struct {
	Class profile.Class
	Hz    int64 // For television the middle of the channel.
}

// At returns the public broadcast at a frequency.
func At(hz int64) (Broadcast, bool) {
	if bands.Playable(hz) {
		return Broadcast{profile.BroadcastAudio, hz}, true
	}
	if c, ok := bands.TelevisionAt(hz); ok {
		return Broadcast{profile.BroadcastTV, c.MiddleHz}, true
	}
	return Broadcast{}, false
}

// Of returns the broadcast that a recipe asks for.
func Of(p profile.Profile) (Broadcast, bool) {
	switch {
	case p.Audio != nil:
		return Broadcast{p.Class, p.Audio.FrequencyHz}, true
	case p.TV != nil:
		return Broadcast{p.Class, p.TV.FrequencyHz}, true
	}
	return Broadcast{}, false
}

// half is how much of the spectrum it needs on either side.
func (b Broadcast) half() int64 {
	switch {
	case b.Class == profile.BroadcastTV:
		return bands.WidthTelevisionHz / 2
	case bands.At(b.Hz).Type == bands.FMBroadcast:
		return 150_000
	}
	return 25_000
}

// span is what it needs a radio to receive.
func (b Broadcast) span() (low, high int64) {
	if b.Class == profile.BroadcastTV {
		return b.Hz - b.half(), b.Hz + b.half()
	}
	return b.Hz, b.Hz
}

// Piece is what a radio takes in for its first broadcast and whatever joins it.
type Piece struct {
	Class    profile.Class
	CenterHz int64 // Where it is tuned.
	// A broadcast between these two fits, if it does not lie on the center.
	FromHz, ToHz int64
}

// Around returns the piece for the first broadcast.
func Around(kind radios.Kind, b Broadcast) Piece {
	p := Piece{Class: b.Class, CenterHz: demod.CenterHz(b.Hz)}
	if b.Class == profile.BroadcastTV {
		p.FromHz, p.ToHz = b.span() // The whole filter is needed for one channel.
		return p
	}
	reach := int64(reachHackRF)
	if kind == radios.RTLSDR {
		reach = reachRTLSDR
	}
	p.FromHz, p.ToHz = p.CenterHz-reach+b.half(), p.CenterHz+reach-b.half()
	return p
}

// Fits says why a broadcast cannot be received in the piece, or nothing if it can.
func (p Piece) Fits(b Broadcast) Reason {
	away := max(b.Hz-p.CenterHz, p.CenterHz-b.Hz)
	switch {
	case b.Class != p.Class, b.Hz < p.FromHz, b.Hz > p.ToHz:
		return TooFarApart
	case b.Class == profile.BroadcastTV:
		if low, high := b.span(); low < p.FromHz || high > p.ToHz {
			return TooFarApart // It is another channel.
		}
	case away < b.half():
		return ReceiverLine
	}
	return ""
}

// Beside returns the piece that holds a television channel and the one right beside it. What the
// radio receives now is in have. ok is false if they are not neighbors, or if there are more of them.
func Beside(kind radios.Kind, have []Broadcast, b Broadcast) (p Piece, ok bool) {
	if kind != radios.HackRF || b.Class != profile.BroadcastTV || len(have) == 0 {
		return p, false
	}
	one := have[0]
	for _, other := range have {
		if other != one || other.Class != profile.BroadcastTV {
			return p, false
		}
	}
	if one.Hz-b.Hz != bands.WidthTelevisionHz && b.Hz-one.Hz != bands.WidthTelevisionHz {
		return p, false // The same one, or something else lies in between.
	}
	low, _ := Broadcast{b.Class, min(one.Hz, b.Hz)}.span()
	return Piece{Class: b.Class, CenterHz: (one.Hz + b.Hz) / 2, FromHz: low, ToHz: low + 2*bands.WidthTelevisionHz}, true
}
