package refresh

import "slices"

const (
	// Enough is how many looks before are needed to say what is usual.
	Enough = 5
	// Before is how many looks before count, about one and a half days of them.
	Before = 60

	timesUsual = 2 // Busier is at least this many times the usual number,
	moreAtOnce = 3 // and at least this many more,
	ofTen      = 9 // and more than in this many of 10 looks before.
)

// UsualNumber returns the middle number of the looks before. ok is false while there are too few.
func UsualNumber(before []int) (usual float64, ok bool) {
	if len(before) < Enough {
		return 0, false
	}
	s := slices.Sorted(slices.Values(before))
	n := len(s)
	return float64(s[(n-1)/2]+s[n/2]) / 2, true
}

// Busier says whether now stands out from the looks before. A number that is as high once a day does
// not, once a day of looks is there.
func Busier(now int, before []int) bool {
	usual, ok := UsualNumber(before)
	if !ok || float64(now) < timesUsual*usual || float64(now) < usual+moreAtOnce {
		return false
	}
	less := 0
	for _, n := range before {
		if n < now {
			less++
		}
	}
	return less*10 > len(before)*ofTen
}
