package vector

import "golang.org/x/sys/cpu"

// wide says whether this processor has what wide_amd64.s needs.
var wide = cpu.X86.HasAVX2 && cpu.X86.HasFMA

// Each needs at least one value. All counts are multiples of 4, and of 8 for filterWide.

//go:noescape
func filterWide(taps *float32, x *complex64, n int) complex64

//go:noescape
func mulWide(out, a, b *complex64, n int)

// turnWide leaves the next four turns in w.
//
//go:noescape
func turnWide(x *complex64, w *[4]complex64, by complex64, n int)

//go:noescape
func learnWide(w, seen, e *complex64, weight *float32, rate float32, n int)

// firstWide does the first `done` of n values of each quarter.
//
//go:noescape
func firstWide(dst, src, w1, w2, w3 *complex64, n, done int)

//go:noescape
func stageWide(dst, src, w *complex64, stretch, n int)
