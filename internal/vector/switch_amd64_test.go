package vector

import "golang.org/x/sys/cpu"

func hasWide() bool   { return cpu.X86.HasAVX2 && cpu.X86.HasFMA }
func setWide(on bool) { wide = on }
