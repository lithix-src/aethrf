package processing

import (
	"github.com/lithix-src/aetherrf/internal/atsc"
	"github.com/lithix-src/aetherrf/internal/bands"
)

var television = []Step{
	receiveAt("one television channel", atsc.RateHz, atsc.FilterHz),
	{
		"find", "Find the station",
		"A television station sends a weak steady tone and a known pattern 41 times a second. The station looks for both, and learns from them how the signal came here.",
		"8VSB as in ATSC 1.0: the pilot, the segment sync and the field sync. They give the frequency, the clock and the echoes.",
		"Stations in the newer format, ATSC 3.0.",
		"A station that is too weak, or an antenna that moves, is not found, or is lost again.",
		[]Number{{"Width of a channel", bands.WidthTelevisionHz, "Hz"}},
	},
	{
		"correct", "Take out echoes and repair mistakes",
		"The signal comes several times, from walls and hills. The station takes the echoes out, and then uses what the sender added to find and repair mistakes.",
		"An adaptive equalizer, a trellis decoder and a Reed-Solomon code, which corrects up to 10 bytes in 207.",
		"Packets that cannot be repaired. Each may be a flaw in the picture.",
		"Below about 15 dB above the noise nothing is right. The step from a perfect picture to none is small.",
		[]Number{{"Bytes that can be corrected in a packet", 10, "bytes"}},
	},
	{
		"choose", "Choose a program",
		"One channel sends several programs. The station takes the one that was asked for, or the first one.",
		"From the lists that the station sends with it: its numbers and names are what the station says about itself.",
		"The other programs. What is encrypted is never opened.",
		"Nobody checks the names.",
		nil,
	},
	{
		"convert", "Make a video that a browser plays",
		"The picture is made at most 720 lines high, and picture and sound are packed again so that every browser plays them.",
		"The program FFmpeg turns MPEG-2 and AC-3 into H.264 and AAC. It gets packets on its standard input, and opens no radio, no file and no network.",
		"Detail above 720 lines, surround sound, captions and other languages.",
		"It takes a good part of a processor. If the computer is too slow, samples are lost, and the record counts them.",
		[]Number{{"Most lines", 720, "lines"}},
	},
}
