package atsc

// lock searches for a station in the first samples. It throws them away, as only what comes
// after them is read.
func (d *Decoder) lock() bool {
	need := int(float64(window+2*block)*d.rate/SymbolRate) + 2*reach
	if len(d.samples) < need {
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
	run := func(ppm float64) {
		d.front = newResampler(d.rate)
		d.front.step *= 1 + ppm*1e-6
		d.carrier = carrier{osc: oscillator{step: -(pilotHz + off) / SymbolRate}}
		d.front.next(d.samples, x)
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
	d.equal.learn(answer(x, start, d.front), 0.02)
	copy(d.equal.x[block:], x[len(x)-block:])
	if d.reader != nil {
		d.state.Right += d.reader.packets.Right
		d.state.Wrong += d.reader.packets.Wrong
	}
	d.at = (len(x) - before - start) % (field * segment)
	d.reader = newReader(d.at)
	d.state.PPM, d.state.Pilot = ppm, off
	d.state.Locks++
	d.symbols, d.values, d.late = d.symbols[:0], d.values[:0], 0
	d.locked, d.missed, d.noise = true, 0, 1
	return true
}
