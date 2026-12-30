package limits

import (
	"fmt"
	"os"
	"runtime"
	"strconv"
	"strings"
)

// Computer is what the station can see of the machine that it runs on, or of the part that a
// container gives it.
type Computer struct {
	Processors int
	Memory     int64 // In bytes, or 0 if it cannot be read.
}

// Measure looks at the computer. It opens a few small files of the system.
func Measure() Computer {
	c := Computer{Processors: runtime.GOMAXPROCS(0)}
	if raw, err := os.ReadFile("/proc/meminfo"); err == nil {
		c.Memory = total(string(raw))
	}
	if raw, err := os.ReadFile("/sys/fs/cgroup/memory.max"); err == nil {
		if most, err := strconv.ParseInt(strings.TrimSpace(string(raw)), 10, 64); err == nil && most > 0 && (c.Memory == 0 || most < c.Memory) {
			c.Memory = most
		}
	}
	return c
}

// total finds the line “MemTotal: 65717692 kB”.
func total(meminfo string) int64 {
	for line := range strings.Lines(meminfo) {
		if f := strings.Fields(line); len(f) == 3 && f[0] == "MemTotal:" {
			kb, _ := strconv.ParseInt(f[1], 10, 64)
			return kb * 1024
		}
	}
	return 0
}

// Model is what the server of a tested model said about it.
type Model struct {
	Name     string
	Memory   int64  // Zero if it was not said.
	Graphics *int64 // How much of it is on the graphics card. Nil if it was not said.
}

// Suggestion is a size that seems to fit, and why.
type Suggestion struct {
	Size    Size
	Reasons []string
}

const (
	fewProcessors = 2
	littleMemory  = 4 << 30
)

// Suggest never says more than was measured. How much memory is left on a graphics card is not
// known to the station, so it says how to find out.
func Suggest(c Computer, m *Model) Suggestion {
	out := Suggestion{Size: Normal}
	because := func(text string, a ...any) { out.Reasons = append(out.Reasons, fmt.Sprintf(text, a...)) }
	switch {
	case m == nil:
		because("No model was tested since the station started. Test yours under Settings, Models, and the station can say more.")
	case m.Memory == 0 || m.Graphics == nil:
		because("The server of %s does not say where the model runs, so the usual values are the safe choice.", m.Name)
	case *m.Graphics >= m.Memory:
		out.Size = Large
		because("%s runs completely on the graphics card, where it takes %s.", m.Name, gigabytes(m.Memory))
		because("The station cannot see how much memory is left there. Test the model again after the change: if a part of it is no longer on the graphics card, go back to normal.")
	case *m.Graphics*2 >= m.Memory:
		because("Only %s of the %s of %s fit on the graphics card. More context would make it slower.", gigabytes(*m.Graphics), gigabytes(m.Memory), m.Name)
	default:
		out.Size = Small
		because("%s runs mostly without a graphics card, so each reply takes long.", m.Name)
	}
	if c.Processors <= fewProcessors {
		out.Size = Small
		because("The station has only %d processors here, which decoders keep busy.", c.Processors)
	}
	if c.Memory > 0 && c.Memory < littleMemory {
		out.Size = Small
		because("The station has only %s of memory here, and recordings are kept in memory until they end.", gigabytes(c.Memory))
	}
	return out
}

func gigabytes(n int64) string { return fmt.Sprintf("%.1f GB", float64(n)/1e9) }
