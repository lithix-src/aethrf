package main

import "math"

func simplified(all [][]point, tolerance float64) [][]point {
	out := make([][]point, 0, len(all))
	for _, line := range all {
		out = append(out, simplify(line, tolerance))
	}
	return out
}

// simplify leaves out points that are closer than tolerance to the line without them
// (Douglas and Peucker). The ends stay, so that lines that met still do.
func simplify(line []point, tolerance float64) []point {
	if len(line) < 3 {
		return line
	}
	a, b := line[0], line[len(line)-1]
	far, at := 0.0, 0
	for i := 1; i < len(line)-1; i++ {
		if d := distance(line[i], a, b); d > far {
			far, at = d, i
		}
	}
	if far <= tolerance {
		return []point{a, b}
	}
	left := simplify(line[:at+1], tolerance)
	return append(left[:len(left)-1:len(left)-1], simplify(line[at:], tolerance)...)
}

func distance(p, a, b point) float64 {
	dx, dy := b[0]-a[0], b[1]-a[1]
	if long := dx*dx + dy*dy; long > 0 {
		t := math.Max(0, math.Min(1, ((p[0]-a[0])*dx+(p[1]-a[1])*dy)/long))
		a = point{a[0] + t*dx, a[1] + t*dy}
	}
	return math.Hypot(p[0]-a[0], p[1]-a[1])
}

// side is one edge of a tile: what is on the wrong side of it is cut away.
type side struct {
	axis int
	at   float64
	sign float64 // 1 keeps what is above, and -1 what is below.
}

func (s side) inside(p point) bool { return s.sign*(p[s.axis]-s.at) >= 0 }

func (s side) cross(a, b point) point {
	t := (s.at - a[s.axis]) / (b[s.axis] - a[s.axis])
	p := point{a[0] + t*(b[0]-a[0]), a[1] + t*(b[1]-a[1])}
	p[s.axis] = s.at
	return p
}

// cut returns the parts inside a square, as x, y and then steps from its southwest corner.
func cut(all [][]point, west, south, size float64, per int, closed bool) [][]int {
	sides := []side{{0, west, 1}, {0, west + size, -1}, {1, south, 1}, {1, south + size, -1}}
	var out [][]int
	for _, line := range all {
		if outside(line, sides) {
			continue
		}
		parts := [][]point{line}
		for _, s := range sides {
			var next [][]point
			for _, part := range parts {
				if closed {
					next = append(next, s.ring(part))
				} else {
					next = append(next, s.line(part)...)
				}
			}
			parts = next
		}
		for _, part := range parts {
			if steps := inSteps(part, west, south, per, closed); steps != nil {
				out = append(out, steps)
			}
		}
	}
	return out
}

func outside(line []point, sides []side) bool {
	for _, s := range sides {
		some := false
		for _, p := range line {
			some = some || s.inside(p)
		}
		if !some {
			return true
		}
	}
	return false
}

// ring cuts an area. Where it leaves and comes back, the edge of the tile closes it.
func (s side) ring(line []point) []point {
	var out []point
	for i, p := range line {
		before := line[(i+len(line)-1)%len(line)]
		if s.inside(p) != s.inside(before) {
			out = append(out, s.cross(before, p))
		}
		if s.inside(p) {
			out = append(out, p)
		}
	}
	return out
}

// line cuts a line, which can fall into several parts.
func (s side) line(line []point) [][]point {
	var out [][]point
	var now []point
	for i, p := range line {
		in := s.inside(p)
		if i > 0 && in != s.inside(line[i-1]) {
			now = append(now, s.cross(line[i-1], p))
			if !in {
				out, now = append(out, now), nil
			}
		}
		if in {
			now = append(now, p)
		}
	}
	return append(out, now)
}

// inSteps rounds to units and leaves out what became too small to see.
func inSteps(line []point, west, south float64, per int, closed bool) []int {
	var out []int
	x, y := 0, 0
	for _, p := range line {
		nx, ny := units(p[0]-west, per), units(p[1]-south, per)
		if len(out) > 0 && nx == x && ny == y {
			continue
		}
		out = append(out, nx-x, ny-y)
		x, y = nx, ny
	}
	if len(out) < 4 || closed && len(out) < 6 {
		return nil
	}
	return out
}
