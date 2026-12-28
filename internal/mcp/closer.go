package mcp

import (
	"github.com/lithix-src/aetherrf/internal/bands"
	"github.com/lithix-src/aetherrf/internal/profile"
)

// closer suggests a look at the strongest signal of a scan that the band table has no name
// for, unless the scan was such a look itself.
func (c *call) closer(o observation) {
	if o.Signals == nil || o.Profile.ID == profile.LookCloser || !c.mayScan(profile.LookCloser) {
		return
	}
	var best signal
	for _, s := range *o.Signals {
		if s.Type == string(bands.Unknown) && s.AboveDB > best.AboveDB {
			best = s
		}
	}
	if best.FrequencyHz == 0 {
		return
	}
	scan := newScan(profile.LookCloser)
	scan["range"] = profile.Around(best.FrequencyHz)
	c.suggest("aetherrf_submit_scan", scan, "Look closer at "+megahertz(best.FrequencyHz)+", the strongest signal in it that has no name.")
}
