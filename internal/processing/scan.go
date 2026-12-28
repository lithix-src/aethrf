package processing

import (
	"github.com/lithix-src/aetherrf/internal/bands"
	"github.com/lithix-src/aetherrf/internal/changes"
	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/signals"
	"github.com/lithix-src/aetherrf/internal/spectrum"
)

var sweep = []Step{
	{
		"tune", "Step through the range",
		"The radio looks at one slice of the range after another, each for a moment only.",
		"hackrf_sweep samples at a fixed rate behind a fixed filter and moves on by as much as the rate covers. The gains are those of the recipe, and the tool cannot read them back. With an RTL-SDR, aetherrf-rtl does the same in steps of 2 MHz and with one gain, and stays on each step for longer.",
		"Everything that was sent while the radio looked at another slice.",
		"A short signal is easily missed. A strong transmitter outside of the slice can still disturb it, and show signals that are not there.",
		[]Number{{"Sample rate", spectrum.SampleRateHz, "samples/s"}, {"Filter", spectrum.FilterHz, "Hz"}},
	},
	{
		"measure", "Measure the strength of each frequency",
		"Each slice is divided into narrow bins, and the strength in each bin is measured.",
		"A Fourier transform gives the power per bin. The number of bins is rounded up, so the bin width that is applied differs a little from the one in the recipe.",
		"The signal itself. Only its strength is left, so nobody can hear or read anything in it later.",
		"Two signals closer together than a bin look like one. Levels are relative dB and not calibrated dBm, so they cannot be compared with those of another receiver.",
		[]Number{{"Narrowest bin", profile.MinBinWidthHz, "Hz"}, {"Widest bin", profile.MaxBinWidthHz, "Hz"}},
	},
	{
		"average", "Average the sweeps",
		"If the recipe has several sweeps, each bin keeps its mean strength.",
		"The mean of the power, and not of the dB values. The recipe says how many sweeps.",
		"When within the scan a signal was there.",
		"A signal that was there in only one of many sweeps looks weaker than it was.",
		nil,
	},
	{
		"store", "Store it",
		"Each bin becomes one byte. The spectrum is kept for a limited time, and the record itself for longer.",
		"The levels between the lowest and the highest one are divided into equal steps.",
		"Differences smaller than a step.",
		"After the spectrum has expired, nothing can be compared with this scan any more.",
		[]Number{{"Different levels", spectrum.Codes, "levels"}, {"Smallest step", spectrum.FinestDB, "dB"}},
	},
	{
		"find", "Find what stands out",
		"The usual strength of the empty parts is the noise. A bin that is clearly stronger counts as a signal.",
		"The noise is the median of all bins. In a range over 200 MHz it is judged piece by piece. A stronger bin takes in its neighbors, as far apart as signals in that band normally are. With few sweeps the limit is higher, because noise then varies more.",
		"Signals that are weaker than the limit, or hidden beside a stronger one.",
		"“Nothing stands out” does not mean that nothing is there. If signals fill most of the range, the noise is judged too high.",
		[]Number{{"Limit with 1 sweep", signals.Margin(1), "dB"}, {"Limit with 2 or 3 sweeps", signals.Margin(2), "dB"}, {"Limit from 4 sweeps", signals.Margin(4), "dB"}},
	},
	{
		"name", "Say what it probably is",
		"The station looks up what is normally on that frequency.",
		"From the band table for the " + bands.Region + ", with the basis `band_plan`. Nothing in the signal itself is examined.",
		"Nothing.",
		"It can be something else. Other countries use some bands differently, and a false signal inside the receiver gets a name like any other, except for the lines of its own clock that the station knows.",
		nil,
	},
}

var compared = []Step{
	{
		"choose", "Choose what to compare with",
		"The scan is put next to earlier ones that were made in the same way.",
		"The same recipe, range, bins, gains and board, newest first. With a baseline it is compared with that one record.",
		"Scans with other settings.",
		"With too few earlier scans nobody knows what is usual, and the station says so and calls nothing unusual.",
		[]Number{{"Earlier scans needed", changes.Enough, "scans"}, {"Earlier scans used at most", changes.Most, "scans"}},
	},
	{
		"measure", "Measure the difference",
		"Each signal is compared with its usual strength, and so is the noise.",
		"The level is that of the strongest bin near the signal, and the usual one is the median of the earlier scans. A signal that was there before and still is must also lie outside of 8 of 10 earlier levels.",
		"Small differences.",
		"Levels vary by themselves, with the weather and with people moving near the antenna.",
		[]Number{
			{"Limit for a signal", changes.LeastDB, "dB"}, {"Limit for a signal if either side averages fewer sweeps than needed", changes.LeastFewDB, "dB"},
			{"Sweeps needed for the lower limit", changes.SteadySweeps, "sweeps"}, {"Limit for the noise", changes.BackgroundDB, "dB"},
		},
	},
	{
		"explain", "Explain what can be explained",
		"Other settings, a change of everything at once, a signal that comes and goes, and a band of short signals are explanations. Everything else is marked as not explained.",
		"By fixed rules, from what the station recorded. The reasons are listed in the contract.",
		"Nothing.",
		"An explanation accounts for a change and does not prove its cause. The station never names a cause that it did not record.",
		nil,
	},
	{
		"follow", "Follow levels that jump",
		"A steady signal that becomes much stronger or weaker, stays so, and does it again is pointed out, with how many others did the same.",
		"In bands where signals normally stay on the air. A jump is a move of the median that later scans confirm.",
		"Moves that ended sooner.",
		"A station that switches its power, and a loose plug at the antenna, can look the same. How many others jumped with it says where to look first.",
		[]Number{{"Size of a jump", changes.JumpDB, "dB"}, {"Scans that must stay there", changes.Hold, "scans"}},
	},
}
