package hackrf

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"os"
	"time"
)

// pulses is one second in which something 300 kHz above the center sends twice, for 50 ms.
func pulses() []byte {
	const rate = 8_000_000
	iq := make([]byte, 2*rate)
	for n := range rate {
		if n%(rate/2) < rate/20 {
			sin, cos := math.Sincos(2 * math.Pi * 300_000 / rate * float64(n%(rate/100)))
			iq[2*n], iq[2*n+1] = byte(int8(60*cos)), byte(int8(60*sin))
		}
	}
	return iq
}

// fakeCode is in what the pretend program prints, and must not come out of the adapter.
const fakeCode = "50691"

// sensors behaves like rtl_433 with samples on its input: it prints a line for every pulse
// that it finds in the middle. Every other one is a remote.
func (f fake) sensors() int {
	in, sent, high, at := bufio.NewReaderSize(os.Stdin, 1<<16), 0, false, time.Unix(0, 0).UTC()
	block := make([]byte, 4*2_500) // 10 ms.
	if f.Sensors == "crash" {
		_, _ = io.ReadFull(in, block)
		fmt.Fprintln(os.Stderr, "it failed near "+fakeCode)
		return 3
	}
	for {
		if _, err := io.ReadFull(in, block); err != nil {
			if f.Sensors == "hang" {
				time.Sleep(time.Minute)
			}
			return 0
		}
		sumI, sumQ := 0.0, 0.0
		for k := 0; k < len(block); k += 4 {
			sumI += float64(int16(binary.LittleEndian.Uint16(block[k:])))
			sumQ += float64(int16(binary.LittleEndian.Uint16(block[k+2:])))
		}
		// Only what is in the middle adds up.
		now := math.Hypot(sumI, sumQ)/float64(len(block)/4) > 0.4*32767
		if now && !high {
			stamp := at.Format("2006-01-02 15:04:05.000000")
			if sent%2 == 0 {
				fmt.Printf("{\"time\" : %q, \"model\" : \"Acurite-Tower\", \"id\" : 7, \"temperature_C\" : 25.4, \"mic\" : \"CHECKSUM\", \"rssi\" : -6.5}\n", stamp)
			} else {
				fmt.Printf("{\"time\" : %q, \"model\" : \"Generic-Remote\", \"id\" : %s, \"cmd\" : 12, \"rssi\" : -6.5}\n", stamp, fakeCode)
			}
			sent++
		}
		high, at = now, at.Add(10*time.Millisecond)
	}
}
