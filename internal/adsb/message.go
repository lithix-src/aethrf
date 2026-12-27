package adsb

import (
	"math"
	"strings"
)

// Lengths of a message, in bytes.
const (
	short = 7
	long  = 14
)

const (
	generator = 0xFFF409 // Of the checksum.
	// ChecksumBits is how long it is.
	ChecksumBits = 24
)

// checksums holds what each value of the first byte adds.
var checksums = func() (t [256]uint32) {
	for n := range t {
		c := uint32(n) << 16 //nolint:gosec // Below 256.
		for range 8 {
			c <<= 1
			if c&0x1000000 != 0 {
				c ^= 0x1000000 | generator
			}
		}
		t[n] = c
	}
	return t
}()

// sound reports whether the checksum at the end of a message is right.
func sound(m []byte) bool {
	c := uint32(0)
	for _, b := range m[:len(m)-3] {
		c = (c<<8)&0xFFFFFF ^ checksums[byte(c>>16)^b]
	}
	return c == uint32(m[len(m)-3])<<16|uint32(m[len(m)-2])<<8|uint32(m[len(m)-1])
}

// Formats, which are the first five bits. Every other one answers a radar, and hides the
// address in its checksum, so nothing proves that it was received well.
const (
	allCall     = 11 // Only an address.
	transponder = 17
	other       = 18 // The same from something else, such as a ground vehicle.
)

// length returns how many bytes a message with this first byte has, or 0 if it is not one
// that is read.
func length(first byte) int {
	switch first >> 3 {
	case allCall:
		return short
	case transponder:
		return long
	case other:
		// Types 0 and 1 speak for themselves. The others are repeated by a ground station.
		if first&7 <= 1 {
			return long
		}
	}
	return 0
}

func valid(m []byte) bool { return len(m) > 0 && len(m) == length(m[0]) && sound(m) }

// assigned reports whether the address belongs to one aircraft.
func assigned(m []byte) bool { return m[0]>>3 != other || m[0]&7 == 0 }

func address(m []byte) uint32 { return uint32(m[1])<<16 | uint32(m[2])<<8 | uint32(m[3]) }

// payload returns the 56 bits in which an aircraft says something. ok is false if it only
// gives its address.
func payload(m []byte) (p uint64, ok bool) {
	if len(m) != long {
		return 0, false
	}
	for _, b := range m[4:11] {
		p = p<<8 | uint64(b)
	}
	return p, true
}

// bits returns n bits of a payload, the first of which is number from, counted from 0.
func bits(p uint64, from, n int) int { return int(p >> (56 - from - n) & (1<<n - 1)) } //nolint:gosec // At most 17 bits.

const letters = "#ABCDEFGHIJKLMNOPQRSTUVWXYZ##### ###############0123456789######"

// callsign is empty if it has a character that does not exist.
func callsign(p uint64) string {
	var b strings.Builder
	for i := range 8 {
		b.WriteByte(letters[bits(p, 8+6*i, 6)])
	}
	if s := b.String(); !strings.Contains(s, "#") {
		return strings.TrimSpace(s)
	}
	return ""
}

var categories = map[[2]int]string{
	{4, 1}: "light", {4, 2}: "small", {4, 3}: "large", {4, 4}: "high_vortex", {4, 5}: "heavy", {4, 6}: "high_performance", {4, 7}: "rotorcraft",
	{3, 1}: "glider", {3, 2}: "lighter_than_air", {3, 3}: "parachutist", {3, 4}: "ultralight", {3, 6}: "drone", {3, 7}: "space",
	{2, 1}: "emergency_vehicle", {2, 3}: "service_vehicle", {2, 4}: "obstacle", {2, 5}: "obstacle", {2, 6}: "obstacle", {2, 7}: "obstacle",
}

// altitude reads the barometric altitude in feet. An older way to write it, in steps of
// 100 feet, is not read.
func altitude(p uint64) (ft int, ok bool) {
	code := bits(p, 8, 12)
	if code&0x10 == 0 {
		return 0, false
	}
	return (code>>5<<4|code&0xF)*25 - 1000, true
}

// half is one of the two kinds of position message. Either alone fits many places.
type half struct {
	lat, lon float64 // Fractions of a zone.
	at       int64   // Unix milliseconds.
}

func halfOf(p uint64, at int64) (odd bool, h half) {
	const full = 1 << 17
	return bits(p, 21, 1) == 1, half{float64(bits(p, 22, 17)) / full, float64(bits(p, 39, 17)) / full, at}
}

// zones is how many zones of longitude there are at a latitude.
func zones(lat float64) int {
	lat = math.Abs(lat)
	switch {
	case lat < 1e-9:
		return 59
	case lat > 87:
		return 1
	}
	c := math.Cos(math.Pi / 180 * lat)
	return int(2 * math.Pi / math.Acos(1-(1-math.Cos(math.Pi/30))/(c*c)))
}

func mod(a, b float64) float64 { return a - b*math.Floor(a/b) }

// place finds the only position that fits both halves, as of the later one.
func place(even, odd half) (lat, lon float64, ok bool) {
	j := math.Floor(59*even.lat - 60*odd.lat + 0.5)
	latEven, latOdd := 360.0/60*(mod(j, 60)+even.lat), 360.0/59*(mod(j, 59)+odd.lat)
	if latEven >= 270 {
		latEven -= 360
	}
	if latOdd >= 270 {
		latOdd -= 360
	}
	n := zones(latEven)
	if math.Abs(latEven) > 90 || math.Abs(latOdd) > 90 || n != zones(latOdd) {
		return 0, 0, false // It crossed into another zone between the two.
	}
	m := math.Floor(even.lon*float64(n-1) - odd.lon*float64(n) + 0.5)
	lat, last, wide := latEven, even.lon, max(n, 1)
	if odd.at > even.at {
		lat, last, wide = latOdd, odd.lon, max(n-1, 1)
	}
	lon = 360 / float64(wide) * (mod(m, float64(wide)) + last)
	if lon >= 180 {
		lon -= 360
	}
	return lat, lon, true
}

// ground reads the speed over the ground. Some aircraft give the speed through the air
// instead, which is something else and is left out.
func ground(p uint64) (kt, track float64, ok bool) {
	kind, ew, ns := bits(p, 5, 3), bits(p, 14, 10), bits(p, 25, 10)
	if kind != 1 && kind != 2 || ew == 0 || ns == 0 {
		return 0, 0, false
	}
	step := 1.0
	if kind == 2 {
		step = 4 // Faster than sound.
	}
	east, north := step*float64(ew-1), step*float64(ns-1)
	if bits(p, 13, 1) == 1 {
		east = -east
	}
	if bits(p, 24, 1) == 1 {
		north = -north
	}
	return math.Hypot(east, north), mod(math.Atan2(east, north)*180/math.Pi, 360), true
}

// climb reads the vertical rate in feet per minute.
func climb(p uint64) (fpm int, ok bool) {
	n := bits(p, 37, 9)
	if kind := bits(p, 5, 3); n == 0 || kind < 1 || kind > 4 {
		return 0, false
	}
	fpm = 64 * (n - 1)
	if bits(p, 36, 1) == 1 {
		fpm = -fpm
	}
	return fpm, true
}
