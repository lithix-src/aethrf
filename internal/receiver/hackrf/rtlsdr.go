package hackrf

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/lithix-src/aetherrf/internal/adsb"
	"github.com/lithix-src/aetherrf/internal/demod"
	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/radios"
	"github.com/lithix-src/aetherrf/internal/receiver"
	"github.com/lithix-src/aetherrf/internal/spectrum"
)

// tunerTool does everything that the station does with an RTL-SDR. Its source is in
// tools/aetherrf-rtl.
const tunerTool = "aetherrf-rtl"

// tunerRows is how it prints a scan.
var tunerRows = shape{rowHz: spectrum.TunerStepHz, rateHz: spectrum.TunerRateHz, stepHz: spectrum.TunerStepHz, took: spectrum.TunerDwell}

// NewRTLSDR returns an adapter for an RTL-SDR. It does not touch the hardware. Television is not
// among its classes: a channel is 6 MHz wide, and this radio receives 2.4 MHz at once.
func NewRTLSDR(o Options) *Adapter {
	a := New(o)
	a.kind, a.classes = radios.RTLSDR, nil
	if _, err := a.tool(tunerTool); err == nil {
		a.classes = []profile.Class{profile.SpectrumSweep, profile.BroadcastAudio, profile.ISSPictures, profile.AviationADSB, profile.MaritimeAIS}
		if _, err := a.tool(sensorTool); err == nil {
			a.classes = append(a.classes, profile.ISMSensors)
		}
	}
	return a
}

// tunerArgs says which radio and which gain. The program takes the closest step that the tuner has.
func (a *Adapter) tunerArgs(serial string, g profile.Gains) []string {
	where := a.at.String()
	if a.protected {
		where = "fd:3" // What linked connected.
	}
	gain := []string{"-g", strconv.Itoa(10 * (g.LNAGainDB + g.VGAGainDB)), "-p", flag(g.BiasTeeEnabled && !a.kind.Remote())}
	if a.kind.Remote() {
		return append([]string{"-t", where}, gain...)
	}
	return append([]string{"-d", serial}, gain...)
}

func (a *Adapter) tunerSweepArgs(serial string, s profile.Sweep) []string {
	return append(a.tunerArgs(serial, s.Gains),
		"-r", fmt.Sprintf("%d:%d", s.StartHz/1_000_000, s.StopHz/1_000_000),
		"-n", strconv.Itoa(spectrum.PlanTuner(s, false).FFTBins))
}

// tunerSweep makes one pass where a HackRF makes several sweeps.
func (a *Adapter) tunerSweep(ctx context.Context, what program, serial string, s profile.Sweep, progress func(int)) (evidence.Evidence, error) {
	passes := spectrum.Passes(s)
	return a.counted(ctx, what, serial, s, passes, 0, func(done int) {
		if progress != nil {
			progress(min(done*spectrum.SweepsPerPass, s.Sweeps))
		}
	}, append(a.tunerSweepArgs(serial, s), "-N", strconv.Itoa(passes)))
}

var (
	tunerGain = regexp.MustCompile(`(?m)^Tuner gain: (-?\d+) tenths of a dB$`)
	notTuned  = "PLL not locked"
)

// applied returns the gains that a radio had. A HackRF does not say, so it is what it was told.
func (a *Adapter) applied(asked profile.Gains, out output) (profile.Gains, error) {
	if !a.kind.Tuner() {
		return asked, nil
	}
	if strings.Contains(out.stderr, notTuned) {
		return profile.Gains{}, unavailable(evidence.ReasonAdapterError, "The tuner of this RTL-SDR does not reach all of these frequencies. Use another radio for them.")
	}
	m := tunerGain.FindStringSubmatch(out.stderr)
	if m == nil {
		return profile.Gains{}, fmt.Errorf("it did not say which gain it used")
	}
	tenths, err := strconv.Atoi(m[1])
	return profile.Gains{Tuner: true, TunerTenthsDB: tenths, BiasTeeEnabled: asked.BiasTeeEnabled && !a.kind.Remote()}, err
}

// tunerCenter is where to tune for a decoder that expects a HackRF at centerHz, and how much
// higher that is. Aircraft need all of the bandwidth, so there it is their own frequency.
func tunerCenter(centerHz int64) (hz int64, up int) {
	if centerHz == adsb.CenterHz() {
		return adsb.FrequencyHz, adsb.FrequencyHz - int(centerHz)
	}
	return centerHz, 0
}

// within shows a stream only what an RTL-SDR received.
type within struct {
	receiver.Stream
	low, high int64
}

func (w within) Spectrum(s evidence.Spectrum) {
	if part := spectrum.Cut(s, w.low, w.high); len(part.Data) > 0 {
		w.Stream.Spectrum(part)
	}
}

// find checks that exactly one radio has the serial. It asks the system and opens none.
func (a *Adapter) find(serial string) (string, error) {
	found, err := receiver.OnUSB(a.opts.Root)
	if err != nil {
		return "", err
	}
	found = radios.Doubtful(found)
	i := slices.IndexFunc(found, func(f radios.Found) bool { return f.Kind == radios.RTLSDR && f.Serial == serial })
	if i < 0 {
		detail := "RTL-SDR " + serial + " was not found. Check that it is plugged in."
		if a.inWSL() {
			detail += " On Windows, `usbipd list` must show it as Attached. If it does not, run `usbipd attach --wsl --busid BUSID --auto-attach`."
		}
		return "", hardware(evidence.ReasonDeviceNotFound, detail)
	}
	if found[i].Detail != "" {
		return "", unavailable(evidence.ReasonDeviceAmbiguous, found[i].Detail)
	}
	return serial, nil
}

// diagnoseTuner makes a fault of what the program said, and otherwise of whether the radio is there.
func (a *Adapter) diagnoseTuner(serial string, failure error, began bool) error {
	said := failure.Error()
	switch {
	case strings.Contains(said, "rtlsdr_open() failed: -3"), strings.Contains(said, "not allowed to ask"):
		return unavailable(evidence.ReasonAccessDenied,
			"The RTL-SDR is connected, but the station may not open it. Install its udev rule (Ubuntu's package rtl-sdr has it), add the station's user to the group plugdev, and plug the radio in again.")
	case strings.Contains(said, "rtlsdr_open() failed: "):
		return unavailable(evidence.ReasonDeviceBusy,
			"The RTL-SDR is in use by another program, or by the system's TV driver. Close that program. If there is none, keep the driver dvb_usb_rtl28xxu from loading: docs/RECEIVERS.md says how.")
	}
	if _, err := a.find(serial); err != nil {
		if f, ok := err.(*evidence.Fault); ok && began && f.Reason == evidence.ReasonDeviceNotFound { //nolint:errorlint // It comes straight from find.
			f.Reason, f.Detail = evidence.ReasonUSBDisconnected, "The RTL-SDR disappeared while it was measuring. "+f.Detail
		}
		return err
	}
	return hardware(evidence.ReasonToolFailure, "The RTL-SDR is still connected, but measuring failed: "+said)
}

// widened prepares a decoder for the samples of an RTL-SDR.
func (a *Adapter) widened(centerHz int64, d sink) (hz int64, to sink) {
	if !a.kind.Tuner() {
		return centerHz, d
	}
	hz, up := tunerCenter(centerHz)
	return hz, newWiden(d, up)
}

// shown is a request whose watchers see no more than the radio receives.
func (a *Adapter) shown(req receiver.Request, centerHz int64) receiver.Request {
	if a.kind.Tuner() && req.Stream != nil {
		hz, _ := tunerCenter(centerHz)
		req.Stream = within{req.Stream, hz - keptHz, hz + keptHz}
	}
	return req
}

// rateHz is how many samples a radio sends in a second.
func (a *Adapter) rateHz() int64 {
	if a.kind.Tuner() {
		return spectrum.TunerRateHz
	}
	return demod.RateHz
}
