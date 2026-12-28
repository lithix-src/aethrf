package processing

import "github.com/lithix-src/aetherrf/internal/bands"

var pictures = []Step{
	receive("one of the two frequencies on which the space station sends pictures"),
	{
		"follow", "Follow the space station",
		"The space station flies past at 28,000 km/h, so its frequency falls while it passes. The station looks for the strongest signal all the time and follows it.",
		"The peak of a Fourier transform, then a narrow filter around it and an FM discriminator.",
		"Everything beside the signal.",
		"Another strong signal close by can be followed instead.",
		[]Number{{"Farthest from the frequency", bands.PicturesWidthHz, "Hz"}},
	},
	{
		"find", "Find a picture",
		"A picture is sent as a tone. Before each one comes a short signal that says which kind of picture follows. If that was missed, the station finds the rhythm of the lines instead.",
		"The VIS code of slow-scan television, or the 1200 Hz pulses between lines. Known are Robot 36, PD 120 and PD 180.",
		"Speech and all other sound: it is not kept, played or sent on.",
		"A picture of another kind is not recognized.",
		nil,
	},
	{
		"draw", "Draw it line by line",
		"The pitch of the tone is the brightness: low is dark and high is bright. The colors come after it, and each line is drawn as it arrives.",
		"1500 Hz is black and 2300 Hz is white, as brightness and two color differences. When it ends, a line is fitted through all pulses and the picture is drawn again without slant.",
		"Lines in which no signal arrived stay empty. Nothing is filled in.",
		"With a weak signal the colors have grain, and the pulses are too few to correct a slant.",
		[]Number{{"Black", 1500, "Hz"}, {"White", 2300, "Hz"}},
	},
}
