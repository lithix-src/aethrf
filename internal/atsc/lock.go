package atsc

// lock searches for a station in the first samples. It throws them away, as only what comes
// after them is read.
func (d *Decoder) lock() bool {
	need := int(float64(window+2*block)*d.rate/SymbolRate) + 2*reach
	if len(d.samples) < need {
		return false
	}
	if silent := appears(d.samples[:need]); silent > 0 {
		d.samples = d.samples[:copy(d.samples, d.samples[silent:])]
		return false
	}
	off, clean := findPilot(d.samples[:need], d.rate)
	give := func() bool {
		d.samples = d.samples[:copy(d.samples, d.samples[need:])]
		return false
	}
	d.tries++
	if clean < 20 {
		return give()
	}
	d.pilots++
	x := make([]complex64, window+block)
	d.carrier.osc.step = -(pilotHz + off) / SymbolRate
	run := func(ppm float64) {
		d.front = newResampler(d.rate)
		d.front.step *= 1 + ppm*1e-6
		d.front.next(d.samples, x)
		d.carrier = startCarrier(x, d.carrier.osc.step)
		d.carrier.run(x)
	}
	run(0)
	ppm, _, clean := findClock(x)
	if clean < 5 {
		return give()
	}
	run(ppm)
	_, at, _ := findClock(x)
	// The newest field sync that is whole, with what comes after it.
	last := at + (len(x)-block-known-at)/segment*segment - (field-1)*segment
	start, clean := findField(x[last:], 0)
	if clean < 20 {
		return give()
	}
	start += last
	ppm += drift(x, start)
	run(ppm)
	d.equal = newEqualizer()
	if d.paths == nil {
		d.paths = newPaths(d.front)
	}
	d.equal.learn(answer(x, start, d.paths), 0.02)
	copy(d.equal.x[block:], x[len(x)-block:])
	if d.reader != nil {
		d.state.Right += d.reader.packets.Right
		d.state.Wrong += d.reader.packets.Wrong
	}
	d.at = (len(x) - before - start) % (field * segment)
	d.reader = newReader(d.at)
	d.state.PPM, d.state.Pilot = ppm, off
	d.state.Locks++
	d.symbols, d.seen, d.values, d.late = d.symbols[:0], d.seen[:0], d.values[:0], 0
	d.locked, d.missed, d.noise = true, 3, 1 // It has to prove itself: two field syncs that do not fit end it.
	return true
}

// appears returns how many samples to leave out if a station came on the air within x: what is
// worked out from half a window is not good enough to hold on to it.
func appears(x []complex64) int {
	const parts = 16
	long := len(x) / parts
	power := func(part int) (sum float32) {
		for _, v := range x[part*long:][:long] {
			sum += square(v)
		}
		return sum
	}
	for now, part := power(parts-1), parts-2; part >= 0; part-- {
		if 4*power(part) < now {
			return (part + 2) * long // The next one can begin in silence too.
		}
	}
	return 0
}
