package speech

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
)

const header = 44

// MostBytes is the size of the longest sound that is taken, with room for notes in the file.
const MostBytes = Longest*Rate*2 + 4096

// Encode makes a WAV file of mono samples.
func Encode(samples []int16, rate int) []byte {
	var out bytes.Buffer
	size := uint32(len(samples) * 2) //nolint:gosec // Seconds of sound.
	out.WriteString("RIFF")
	put := func(v any) { _ = binary.Write(&out, binary.LittleEndian, v) }
	put(header - 8 + size)
	out.WriteString("WAVEfmt ")
	put(uint32(16))
	put([2]uint16{1, 1})
	put([2]uint32{uint32(rate), uint32(rate * 2)}) //nolint:gosec // A constant.
	put([2]uint16{2, 16})
	out.WriteString("data")
	put(size)
	put(samples)
	return out.Bytes()
}

// Check says how many seconds of sound a WAV file has, or why the station does not take it. It
// returns only the sound with a header of its own, so nothing else in the file goes on.
func Check(raw []byte) (wav []byte, seconds float64, err error) {
	if len(raw) < 12 || string(raw[:4]) != "RIFF" || string(raw[8:12]) != "WAVE" {
		return nil, 0, errors.New("it is no WAV file")
	}
	format := false
	for at := 12; at+8 <= len(raw); {
		name, size := string(raw[at:at+4]), int(binary.LittleEndian.Uint32(raw[at+4:]))
		at += 8
		if size > len(raw)-at {
			return nil, 0, errors.New("the file is cut off")
		}
		body := raw[at : at+size]
		at += size + size%2
		switch name {
		case "fmt ":
			if size < 16 || binary.LittleEndian.Uint16(body) != 1 || binary.LittleEndian.Uint16(body[2:]) != 1 ||
				binary.LittleEndian.Uint32(body[4:]) != Rate || binary.LittleEndian.Uint16(body[14:]) != 16 {
				return nil, 0, fmt.Errorf("it must be 16-bit PCM, mono, with %d samples per second", Rate)
			}
			format = true
		case "data":
			samples := make([]int16, size/2)
			for i := range samples {
				samples[i] = int16(binary.LittleEndian.Uint16(body[2*i:])) //nolint:gosec // The same bits.
			}
			seconds = float64(len(samples)) / Rate
			if !format || seconds == 0 || seconds > Longest {
				return nil, 0, fmt.Errorf("it must have up to %d seconds of sound", Longest)
			}
			return Encode(samples, Rate), seconds, nil
		}
	}
	return nil, 0, errors.New("there is no sound in it")
}
