package bands

// Television is one channel, as it is transmitted. What a television shows can be another number.
type Television struct {
	Number   int
	MiddleHz int64
}

// WidthTelevisionHz is how wide a channel is.
const WidthTelevisionHz = 6 * mhz

// LastTelevisionChannel is the highest one that is still used.
const LastTelevisionChannel = 36

// The channels are in four pieces.
var television = []struct {
	fromHz, toHz int64
	first        int
}{{54 * mhz, 72 * mhz, 2}, {76 * mhz, 88 * mhz, 5}, {174 * mhz, 216 * mhz, 7}, {470 * mhz, 608 * mhz, 14}}

// TelevisionAt returns the channel that a frequency is in. Channels 2 to 36 are the ones that
// stations in the United States use.
func TelevisionAt(hz int64) (Television, bool) {
	for _, b := range television {
		if hz >= b.fromHz && hz < b.toHz {
			n := (hz - b.fromHz) / WidthTelevisionHz
			return Television{b.first + int(n), b.fromHz + n*WidthTelevisionHz + WidthTelevisionHz/2}, true
		}
	}
	return Television{}, false
}

// TelevisionChannel returns the channel with a number.
func TelevisionChannel(number int) (Television, bool) {
	for _, b := range television {
		if number >= b.first {
			if c, ok := TelevisionAt(b.fromHz + int64(number-b.first)*WidthTelevisionHz); ok && c.Number == number {
				return c, true
			}
		}
	}
	return Television{}, false
}

// TelevisionRanges are the first and the last frequency of each piece.
func TelevisionRanges() [][2]int64 {
	out := make([][2]int64, len(television))
	for i, b := range television {
		out[i] = [2]int64{b.fromHz, b.toHz - 1}
	}
	return out
}
