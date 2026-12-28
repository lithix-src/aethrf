package profile

import (
	"encoding/json"
	"errors"
	"fmt"
)

// Default gains. The amp and bias-tee default to off.
const (
	DefaultLNAGainDB = 16
	DefaultVGAGainDB = 20
)

// Gains is the full front-end state that provenance has to record. Recipes always have the gains
// of a HackRF. Only what was applied can be those of a Tuner.
type Gains struct {
	LNAGainDB      int  `json:"lna_gain_db"`
	VGAGainDB      int  `json:"vga_gain_db"`
	AmpEnabled     bool `json:"amp_enabled"`
	BiasTeeEnabled bool `json:"bias_tee_enabled"`

	// Tuner means that the radio has one gain, TunerTenthsDB, and neither of the above but the
	// bias-tee.
	Tuner         bool `json:"-"`
	TunerTenthsDB int  `json:"-"`
}

// TotalDB is all of it together. An RTL-SDR gets the step of its tuner that is closest.
func (g Gains) TotalDB() float64 {
	if g.Tuner {
		return float64(g.TunerTenthsDB) / 10
	}
	return float64(g.LNAGainDB + g.VGAGainDB)
}

// String names the settings as people write them.
func (g Gains) String() string {
	onOff := map[bool]string{true: "on", false: "off"}
	if g.Tuner {
		return fmt.Sprintf("tuner gain %.1f dB, bias-tee %s", g.TotalDB(), onOff[g.BiasTeeEnabled])
	}
	return fmt.Sprintf("LNA %d dB, VGA %d dB, amplifier %s, bias-tee %s", g.LNAGainDB, g.VGAGainDB, onOff[g.AmpEnabled], onOff[g.BiasTeeEnabled])
}

// MarshalJSON writes only the settings that the radio has.
func (g Gains) MarshalJSON() ([]byte, error) {
	if g.Tuner {
		return json.Marshal(struct {
			DB      float64 `json:"tuner_gain_db"`
			BiasTee bool    `json:"bias_tee_enabled"`
		}{g.TotalDB(), g.BiasTeeEnabled})
	}
	type plain Gains
	return json.Marshal(plain(g))
}

// Validate reports gains the hardware cannot apply exactly.
func (g Gains) Validate() []error {
	if g.Tuner {
		if g.TunerTenthsDB < -100 || g.TunerTenthsDB > 600 || g.LNAGainDB != 0 || g.VGAGainDB != 0 || g.AmpEnabled {
			return []error{errors.New("no tuner has these gains")}
		}
		return nil
	}
	var errs []error
	if g.LNAGainDB < 0 || g.LNAGainDB > maxLNAGainDB || g.LNAGainDB%lnaStepDB != 0 {
		errs = append(errs, fmt.Errorf("lna_gain_db %d must be 0 to %d in steps of %d", g.LNAGainDB, maxLNAGainDB, lnaStepDB))
	}
	if g.VGAGainDB < 0 || g.VGAGainDB > maxVGAGainDB || g.VGAGainDB%vgaStepDB != 0 {
		errs = append(errs, fmt.Errorf("vga_gain_db %d must be 0 to %d in steps of %d", g.VGAGainDB, maxVGAGainDB, vgaStepDB))
	}
	return errs
}
