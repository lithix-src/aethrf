package bands

// Television is one channel, as it is transmitted. What a television shows can be another number.
type Television struct {
	Number   int
	MiddleHz int64
}

// WidthTelevisionHz is how wide a channel is.
const WidthTelevisionHz = 6 * mhz

// TelevisionAt returns the channel that a frequency is in. Channels 2 to 36 are the ones that
// stations in the United States use.
func TelevisionAt(hz int64) (Television, bool) {
	for _, b := range []struct {
		fromHz, toHz int64
		first        int
	}{{54 * mhz, 72 * mhz, 2}, {76 * mhz, 88 * mhz, 5}, {174 * mhz, 216 * mhz, 7}, {470 * mhz, 608 * mhz, 14}} {
		if hz >= b.fromHz && hz < b.toHz {
			n := (hz - b.fromHz) / WidthTelevisionHz
			return Television{b.first + int(n), b.fromHz + n*WidthTelevisionHz + WidthTelevisionHz/2}, true
		}
	}
	return Television{}, false
}
