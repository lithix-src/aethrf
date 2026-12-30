//go:build !amd64

package vector

const wide = false

func filterWide(*float32, *complex64, int) complex64 { panic("not on this processor") }

func mulWide(_, _, _ *complex64, _ int) { panic("not on this processor") }

func turnWide(*complex64, *[4]complex64, complex64, int) { panic("not on this processor") }

func learnWide(_, _, _ *complex64, _ *float32, _ float32, _ int) { panic("not on this processor") }

func firstWide(_, _, _, _, _ *complex64, _, _ int) { panic("not on this processor") }

func stageWide(_, _, _ *complex64, _, _ int) { panic("not on this processor") }
