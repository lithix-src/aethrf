package main

import (
	"bytes"
	"encoding/binary"
	"math"
	"slices"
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

const (
	frame  = 320 // 20 ms at 16 kHz.
	margin = 8   // Frames kept on either side, because words begin and end quietly.
)

// loudPart leaves out what is much quieter than the voice before and after it. It returns nothing if
// that is hardly anything, or everything is equally loud.
func loudPart(s []float32) []float32 {
	loud := make([]float64, len(s)/frame)
	for i := range loud {
		for _, x := range s[i*frame : (i+1)*frame] {
			loud[i] += float64(x) * float64(x)
		}
	}
	if len(loud) == 0 {
		return nil
	}
	sorted := slices.Sorted(slices.Values(loud))
	enough := sorted[len(sorted)*9/10] / 16 // A quarter as loud, in power.
	counts := func(p float64) bool { return p > enough }
	first := slices.IndexFunc(loud, counts)
	slices.Reverse(loud)
	last := slices.IndexFunc(loud, counts)
	if first < 0 {
		return nil
	}
	from, to := max(0, first-margin), len(loud)-max(0, last-margin)
	if from+len(loud)-to < 5 {
		return nil
	}
	return s[from*frame : to*frame]
}
