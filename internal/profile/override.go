package profile

// Overrides are settings that replace a profile's own for a single job.
type Overrides struct {
	Gains      *Gains `json:"gains,omitempty"`
	BinWidthHz int64  `json:"bin_width_hz,omitempty"`
}

// With returns a copy of p with the overrides applied, or why the result is impossible.
// p itself does not change.
func (p Profile) With(o Overrides) (Profile, error) {
	if p.Sweep != nil {
		sweep := *p.Sweep
		if o.Gains != nil {
			sweep.Gains = *o.Gains
		}
		if o.BinWidthHz != 0 {
			sweep.BinWidthHz = o.BinWidthHz
		}
		p.Sweep = &sweep
	}
	return p, p.Validate()
}
