package main

import (
	"bytes"
	"encoding/binary"
	"math"
)

func samples(raw []byte) []float32 {
	out := make([]float32, len(raw)/2)
	for i := range out {
		out[i] = float32(int16(binary.LittleEndian.Uint16(raw[2*i:]))) / 32768
	}
	return out
}

// level brings a quiet voice to a usual loudness. A phone on the table is far from the mouth.
func level(s []float32) []float32 {
	loudest := 0.0
	for _, v := range s {
		loudest = max(loudest, math.Abs(float64(v)))
	}
	if loudest < 0.003 || loudest > 0.3 { // Silence stays silence.
		return s
	}
	for i := range s {
		s[i] *= float32(0.5 / loudest)
	}
	return s
}

func encode(s []float32, rate int) []byte {
	var out bytes.Buffer
	put := func(v any) { _ = binary.Write(&out, binary.LittleEndian, v) }
	size := uint32(len(s) * 2)
	out.WriteString("RIFF")
	put(36 + size)
	out.WriteString("WAVEfmt ")
	put([]uint32{16, 1 | 1<<16, uint32(rate), uint32(rate * 2), 2 | 16<<16})
	out.WriteString("data")
	put(size)
	pcm := make([]int16, len(s))
	for i, v := range s {
		pcm[i] = int16(max(-1, min(1, v)) * 32767)
	}
	put(pcm)
	return out.Bytes()
}
