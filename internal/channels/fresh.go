package channels

import "slices"

// Fresh returns the channels that the newest look at them shows, and neither of the two before. compared is
// false if no channel was looked at three times by the same radio, so that nothing can be new. looks come newest first.
func (k Kind) Fresh(looks []Look) (out []int64, compared bool) {
	for _, hz := range k.all() {
		by := map[string][]bool{}
		for _, l := range looks {
			if k.covers(l.Scan, hz) && len(by[l.ReceiverID]) < looksThatCount {
				_, seen := l.Seen[hz]
				by[l.ReceiverID] = append(by[l.ReceiverID], seen)
			}
		}
		fresh, before := false, false
		for _, seen := range by {
			if len(seen) < looksThatCount {
				before = before || slices.Contains(seen, true)
				continue
			}
			compared = true
			fresh = fresh || seen[0]
			before = before || slices.Contains(seen[1:], true)
		}
		if fresh && !before {
			out = append(out, hz)
		}
	}
	return out, compared
}
