package bands

// PicturesHz are where the International Space Station sends pictures: the newer one first. Both
// belong to radio amateurs, and the station opens them for these pictures alone.
var PicturesHz = []int64{437_550 * kHz, 145_800 * kHz}

// PicturesWidthHz is how far from there they can arrive. The space station is fast, which shifts
// them by up to 10 kHz, and a receiver can be off by some kHz.
const PicturesWidthHz = 15 * kHz

// PicturesAt returns the frequency of pictures that one is about.
func PicturesAt(hz int64) (int64, bool) {
	for _, at := range PicturesHz {
		if hz >= at-PicturesWidthHz && hz <= at+PicturesWidthHz {
			return at, true
		}
	}
	return 0, false
}
