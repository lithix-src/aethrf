// Package aistest makes samples of ship messages for tests, as a HackRF would deliver them.
// It is not a transmitter: the result only ever goes to a decoder.
package aistest

import (
	"math"
	"math/rand/v2"
)

const (
	rate      = 8_000_000
	baud      = 9600
	deviation = 2400
	// offset is how far above the center the middle between the two channels is.
	offset  = 300_000
	channel = 25_000 // From the middle to either channel.
	perBit  = rate / float64(baud)
)

// Bits reads the payload of an !AIVDM sentence: six bits for each character. fill is how
// many bits at its end do not count.
func Bits(payload string, fill int) []byte {
	var out []byte
	for _, c := range []byte(payload) {
		v := c - 48
		if v > 40 {
			v -= 8
		}
		for bit := 5; bit >= 0; bit-- {
			out = append(out, v>>bit&1)
		}
	}
	return out[:len(out)-fill]
}

// Message is one transmission.
type Message struct {
	Bits      []byte
	Upper     bool    // On the upper of the two channels.
	Off       float64 // How far the sender and the receiver disagree, in Hz.
	Amplitude float64 // Of 128. 0 is silence.
}

// Data returns a message with its checksum in the order in which its bits are sent.
func Data(message []byte) []byte {
	for len(message)%8 != 0 {
		message = append(message[:len(message):len(message)], 0)
	}
	var data []byte // In the order in which they are sent: each byte with its last bit first.
	crc := uint16(0xffff)
	send := func(b byte) {
		for bit := range 8 {
			data = append(data, b>>bit&1)
		}
	}
	for at := 0; at < len(message); at += 8 {
		var b byte
		for _, v := range message[at : at+8] {
			b = b<<1 | v
		}
		send(b)
		crc ^= uint16(b)
		for range 8 {
			if crc&1 != 0 {
				crc = crc>>1 ^ 0x8408
			} else {
				crc >>= 1
			}
		}
	}
	crc = ^crc
	send(byte(crc))
	send(byte(crc >> 8))
	return data
}

// frame returns the line levels: training, flag, message with its checksum, flag.
func frame(message []byte) []float64 {
	var line []byte
	for k := range 24 {
		line = append(line, byte(k%2))
	}
	flag := []byte{0, 1, 1, 1, 1, 1, 1, 0}
	line = append(line, flag...)
	ones := 0
	for _, v := range Data(message) {
		line = append(line, v)
		if ones++; v == 0 {
			ones = 0
		}
		if ones == 5 { // So that no message contains a flag.
			line, ones = append(line, 0), 0
		}
	}
	line = append(append(line, flag...), 0, 0)
	level, out := 1.0, make([]float64, 0, len(line))
	for _, v := range line {
		if v == 0 { // A 0 is a change, and a 1 is none.
			level = -level
		}
		out = append(out, level)
	}
	return out
}

// IQ returns signed bytes, I and Q in turn, with each message in a slot of its own of 60 ms.
// noise is the standard deviation of I and of Q.
func IQ(messages []Message, noise float64, random *rand.Rand) []byte {
	const slot = rate * 60 / 1000
	out := make([]byte, 0, 2*slot*len(messages))
	for _, m := range messages {
		levels := frame(m.Bits)
		start, phase := int(perBit*(4+random.Float64())), 2*math.Pi*random.Float64()
		at := float64(offset - channel)
		if m.Upper {
			at = offset + channel
		}
		// Two moving means of most of a bit come close to the rounding that the standard asks for.
		soft := smooth(smooth(levels, start, slot), 0, slot)
		for n := range slot {
			i, q := 0.0, 0.0
			phase = math.Mod(phase+2*math.Pi*(at+m.Off+deviation*soft[n])/rate, 2*math.Pi)
			if n >= start && n < start+int(perBit*float64(len(levels))) {
				i, q = m.Amplitude*math.Cos(phase), m.Amplitude*math.Sin(phase)
			}
			out = append(out, sample(i+noise*random.NormFloat64()), sample(q+noise*random.NormFloat64()))
		}
	}
	return out
}

// smooth returns the moving mean over 0.6 of a bit. Given levels per bit rather than per
// sample, it first spreads them out from start.
func smooth(in []float64, start, n int) []float64 {
	if len(in) != n {
		wide := make([]float64, n)
		for k := range wide {
			if bit := int(float64(k-start) / perBit); k >= start && bit < len(in) {
				wide[k] = in[bit]
			}
		}
		in = wide
	}
	const half = int(perBit * 0.3)
	out, sum := make([]float64, n), 0.0
	for k := -half; k < n; k++ {
		if k+half < n {
			sum += in[k+half]
		}
		if k-half-1 >= 0 {
			sum -= in[k-half-1]
		}
		if k >= 0 {
			out[k] = sum / float64(2*half+1)
		}
	}
	return out
}

func sample(v float64) byte { return byte(int8(max(-128, min(127, math.Round(v))))) }
