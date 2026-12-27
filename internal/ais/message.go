package ais

import (
	"fmt"
	"strings"

	"github.com/lithix-src/aetherrf/internal/evidence"
)

// Kinds of message that are read, with the lengths in bits that each can have. The others are
// meant for one ship, are free text, or say nothing about their sender.
const (
	positionA1, positionA2, positionA3 = 1, 2, 3
	baseStation                        = 4
	voyageData                         = 5
	rescueAircraft                     = 9
	positionB                          = 18
	extendedB                          = 19
	aidToNavigation                    = 21
	staticData                         = 24
)

var lengths = map[int][2]int{
	positionA1: {168, 168}, positionA2: {168, 168}, positionA3: {168, 168}, baseStation: {168, 168}, voyageData: {424, 424}, rescueAircraft: {168, 168},
	positionB: {168, 168}, extendedB: {312, 312}, aidToNavigation: {272, 360}, staticData: {160, 168},
}

// message is one bit in each byte.
type message []byte

func (m message) number(at, n int) int {
	v := 0
	for _, b := range m[at : at+n] {
		v = v<<1 | int(b)
	}
	return v
}

func (m message) signed(at, n int) int {
	v := m.number(at, n)
	if v >= 1<<(n-1) {
		v -= 1 << n
	}
	return v
}

// text reads characters of six bits. An @ ends it.
func (m message) text(at, n int) string {
	var out strings.Builder
	for ; n >= 6; at, n = at+6, n-6 {
		c := m.number(at, 6)
		if c == 0 {
			break
		}
		if c < 32 {
			c += 64
		}
		out.WriteByte(byte(c))
	}
	return strings.TrimSpace(out.String())
}

// known reports whether m is of a kind that is read, and possible.
func (m message) known() bool {
	if len(m) < 38 {
		return false
	}
	l, ok := lengths[m.number(0, 6)]
	sender := m.number(8, 30)
	return ok && len(m) >= l[0] && len(m) <= l[1] && sender > 0 && sender <= 999_999_999
}

// categories are by the first digit of the ship's type, and those of 30 to 59 one by one.
var (
	categories = map[int]string{2: "wing_in_ground", 4: "high_speed", 6: "passenger", 7: "cargo", 8: "tanker", 9: "other"}
	special    = map[int]string{
		30: "fishing", 31: "towing", 32: "towing", 33: "dredging", 34: "diving", 35: "military", 36: "sailing", 37: "pleasure_craft",
		50: "pilot", 51: "search_and_rescue", 52: "tug", 53: "port_tender", 54: "anti_pollution", 55: "law_enforcement", 58: "medical",
	}
	statuses = [16]string{
		0: "under_way_engine", 1: "at_anchor", 2: "not_under_command", 3: "restricted_manoeuvrability", 4: "constrained_by_draught", 5: "moored",
		6: "aground", 7: "fishing", 8: "under_way_sailing", 14: "emergency_active",
	}
)

func category(code int) string {
	if c := special[code]; c != "" {
		return c
	}
	if code >= 100 {
		return ""
	}
	return categories[code/10]
}

// kindOf says what sent m. Beacons of life rafts and persons have numbers of their own.
func kindOf(m message) string {
	switch m.number(8, 30) / 1_000_000 {
	case 970, 972, 974:
		return evidence.EmergencyDevice
	}
	switch m.number(0, 6) {
	case baseStation:
		return evidence.BaseStation
	case rescueAircraft:
		return evidence.RescueAircraft
	case positionB, extendedB, staticData:
		return evidence.ShipClassB
	case aidToNavigation:
		return evidence.AidToNavigation
	}
	return evidence.ShipClassA
}

// learn takes over what one message says. A value that says “not known” changes nothing.
func learn(s *evidence.Ship, m message, at evidence.Moment) {
	s.Kind = kindOf(m)
	switch m.number(0, 6) {
	case positionA1, positionA2, positionA3:
		if status := statuses[m.number(38, 4)]; status != "" {
			s.Status = status
		}
		speed(s, m.number(50, 10), 10)
		place(s, m, 61, at)
		course(s, m.number(116, 12))
		heading(s, m.number(128, 9))
	case baseStation:
		place(s, m, 79, at)
	case voyageData:
		if imo := m.number(40, 30); imo > 0 {
			s.IMO = imo
		}
		words(&s.Callsign, m.text(70, 42))
		words(&s.Name, m.text(112, 120))
		words(&s.Category, category(m.number(232, 8)))
		size(s, m, 240)
		if d := m.number(294, 8); d > 0 {
			s.DraughtM = ptr(float64(d) / 10)
		}
		words(&s.Destination, m.text(302, 120))
	case rescueAircraft:
		speed(s, m.number(50, 10), 1)
		place(s, m, 61, at)
		course(s, m.number(116, 12))
	case positionB, extendedB:
		speed(s, m.number(46, 10), 10)
		place(s, m, 57, at)
		course(s, m.number(112, 12))
		heading(s, m.number(124, 9))
		if m.number(0, 6) == extendedB {
			words(&s.Name, m.text(143, 120))
			words(&s.Category, category(m.number(263, 8)))
			size(s, m, 271)
		}
	case aidToNavigation:
		words(&s.Name, strings.TrimSpace(padded(m.text(43, 120), 20, len(m) > 272)+m.text(272, len(m)-272)))
		place(s, m, 164, at)
		size(s, m, 219)
		s.Virtual = m.number(269, 1) == 1
	case staticData:
		static(s, m)
	}
}

// padded fills a name up to n characters if more follows, so that a space at its end stays.
func padded(name string, n int, more bool) string {
	if !more || len(name) < n-1 {
		return name
	}
	return fmt.Sprintf("%-*s", n, name)
}

// static reads one of the two halves in which small boats send their name and their type.
func static(s *evidence.Ship, m message) {
	switch part := m.number(38, 2); {
	case part == 0:
		words(&s.Name, m.text(40, 120))
	case part == 1 && len(m) == 168:
		words(&s.Category, category(m.number(40, 8)))
		words(&s.Callsign, m.text(90, 42))
		if m.number(8, 30)/10_000_000 != 98 { // A tender gives its mother ship's number there.
			size(s, m, 132)
		}
	}
}

func words(to *string, s string) {
	if s != "" {
		*to = s
	}
}

func speed(s *evidence.Ship, v int, steps float64) {
	if v < 1022 { // 1022 means “at least so much”, and 1023 “not known”.
		s.SpeedKt = ptr(float64(v) / steps)
	}
}

func course(s *evidence.Ship, tenths int) {
	if tenths < 3600 {
		s.CourseDeg = ptr(float64(tenths) / 10)
	}
}

func heading(s *evidence.Ship, deg int) {
	if deg < 360 {
		s.HeadingDeg = &deg
	}
}

// place reads a position, in ten-thousandths of a minute.
func place(s *evidence.Ship, m message, start int, at evidence.Moment) {
	const degree = 600_000
	lon, lat := m.signed(start, 28), m.signed(start+28, 27)
	if lon < -180*degree || lon > 180*degree || lat < -90*degree || lat > 90*degree {
		return
	}
	s.Longitude, s.Latitude, s.PositionAt = ptr(round(float64(lon)/degree, 1e5)), ptr(round(float64(lat)/degree, 1e5)), &at
}

// size adds up the distances from the antenna to the four sides. One that is 0 can mean that
// only the size is known, and not where the antenna is.
func size(s *evidence.Ship, m message, start int) {
	if length := m.number(start, 9) + m.number(start+9, 9); length > 0 {
		s.LengthM = length
	}
	if beam := m.number(start+18, 6) + m.number(start+24, 6); beam > 0 {
		s.BeamM = beam
	}
}
