package processing

import (
	"github.com/lithix-src/aetherrf/internal/adsb"
	"github.com/lithix-src/aetherrf/internal/ais"
	"github.com/lithix-src/aetherrf/internal/bands"
	"github.com/lithix-src/aetherrf/internal/demod"
	"github.com/lithix-src/aetherrf/internal/devices"
	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/rds"
)

// beside is how far from the center of the samples the wanted frequency lies.
var beside = Number{"Distance from the center", float64(adsb.FrequencyHz - adsb.CenterHz()), "Hz"}

// receive is how everything but a scan starts.
func receive(what string) Step { return receiveAt(what, demod.RateHz, demod.FilterHz) }

func receiveAt(what string, rateHz, filterHz float64) Step {
	return Step{
		"receive", "Receive around one frequency",
		"The radio stays on " + what + " and does not look anywhere else meanwhile.",
		"aetherrf-rx samples at a fixed rate behind a filter. It tunes a little lower than wanted, because a HackRF hears a false signal at its own center. An RTL-SDR samples slower, with aetherrf-rtl, and its samples are then brought to the same rate, with 1.8 MHz of it filled.",
		"Everything outside of this range. The samples are used at once, and never stored.",
		"If USB is too slow, samples are lost. The record says how often, if the board can count it. Too much gain near a strong transmitter distorts everything.",
		[]Number{{"Sample rate", rateHz, "samples/s"}, {"Filter", filterHz, "Hz"}, beside},
	}
}

var sound = []Step{
	receive("one station"),
	{
		"isolate", "Cut out the station",
		"Everything beside the station is filtered away.",
		"Digital filters, each followed by a lower sample rate: wide for FM radio and narrow for weather radio.",
		"The neighbors of the station.",
		"A strong station close by can still be heard through a weak one.",
		nil,
	},
	{
		"demodulate", "Turn it into sound",
		"In FM the sound is in how the frequency moves. The station measures that and gets the sound.",
		"The phase from one sample to the next, then de-emphasis. The sound is mono, with 16 bits.",
		"Stereo.",
		"Interference turns into noise, and lost samples into a click. Gaps are not filled.",
		[]Number{{"Sound", evidence.AudioRateHz, "samples/s"}},
	},
	{
		"judge", "Judge how well it is received",
		"The station decides whether there is a broadcast or only static.",
		"The strength of an FM carrier is constant and that of noise is not. Comparing the two gives a signal-to-noise ratio, and `station_heard` is true from the limit on.",
		"Nothing.",
		"A weak station can count as static, and a carrier without sound as a station. What is said is never examined.",
		[]Number{{"Limit for a station", demod.HeardDB, "dB"}},
	},
	{
		"text", "Read what an FM station says",
		"Many FM stations send their name, their kind of program and the song as text. The station reads it. Weather radio has none.",
		"RDS: differential BPSK at 1187.5 bit/s on 57 kHz, in blocks of 16 bits with a check of 10. A letter counts after it came twice the same.",
		"Blocks whose check is wrong. Nothing is repaired.",
		"It needs a stronger signal than sound does. The text is what the station claims, and nobody checks it.",
		[]Number{{"Sample rate", rds.RateHz, "samples/s"}},
	},
}

var enough = Number{"Messages before a sender is listed", evidence.EnoughMessages, "messages"}

var aircraft = []Step{
	receive("1090 MHz"),
	{
		"find", "Find messages",
		"Each message starts with four pulses at fixed distances. The station looks for them everywhere in the samples.",
		"A bit takes 1 µs and is a pulse in its first or second half. The preamble must be about twice as strong as the silence in it.",
		"Messages that overlap. Near a busy airport many do.",
		"Aircraft that are far away or behind a hill or building are not heard.",
		[]Number{{"Frequency", adsb.FrequencyHz, "Hz"}},
	},
	{
		"check", "Check them",
		"A message with a mistake in it is thrown away and never repaired.",
		"Formats 11, 17 and 18, the last only if the sender speaks for itself. The 24-bit checksum must be right.",
		"Damaged messages, also if only one bit is wrong.",
		"The checksum proves that a message arrived as it was sent. It does not prove that it is true.",
		[]Number{{"Checksum", adsb.ChecksumBits, "bits"}},
	},
	{
		"collect", "Collect what each aircraft said",
		"Each aircraft is listed with the last value of everything it sent.",
		"By its address. A position needs two messages, an even and an odd one, close together in time.",
		"Earlier values, and so its path. Aircraft with one message are only counted.",
		"A value that was not received is absent. It is never zero and never estimated.",
		[]Number{enough, {"Time between the two halves of a position", adsb.PairTime.Seconds(), "s"}},
	},
}

var ships = []Step{
	receive("both channels of ships at once"),
	{
		"find", "Find messages",
		"Ships send short dashes. The station reads each channel in several ways at once, because it knows neither the exact frequency nor the moment at which a bit starts.",
		"A bit turns the wave a quarter forward or back. The station reads that both as a frequency and as a direction, which is less disturbed by noise. A message lies between two flags.",
		"Messages of two ships that sent at the same time.",
		"A dash that spans a lost sample cannot be read.",
		[]Number{{"Lower channel", bands.ShipMessagesLowHz, "Hz"}, {"Upper channel", bands.ShipMessagesHighHz, "Hz"}, {"Speed", ais.BitHz, "bit/s"}},
	},
	{
		"check", "Check them",
		"A message with a mistake in it is thrown away and never repaired. Messages to one receiver and free text are never read.",
		"Types 1 to 5, 9, 18, 19, 21 and 24. The 16-bit checksum must be right.",
		"Damaged messages, private ones, and other types.",
		"The checksum does not prove that a message is true. Crews type in some of it by hand.",
		[]Number{{"Checksum", ais.ChecksumBits, "bits"}},
	},
	{
		"collect", "Collect what each ship said",
		"Each ship is listed with the last value of everything it sent.",
		"By its number, the MMSI. A position comes in one message, and the name in another that is sent less often.",
		"Earlier values, and so its course over time. Ships with one message are only counted.",
		"A ship at anchor sends rarely, so a short look may miss it or its name.",
		[]Number{enough},
	},
}

var sensors = []Step{
	receive("one of six frequencies"),
	{
		"narrow", "Keep what is near the frequency",
		"Only a narrow part around the frequency is kept, which is a little wider at 915 MHz.",
		"Digital filters and a lower sample rate, which suits the decoder.",
		"Devices that send farther beside the frequency.",
		"A cheap transmitter can be so far off that it is not heard.",
		[]Number{
			{"Kept on either side at least", bands.DevicesWidthHz, "Hz"}, {"Sample rate", demod.NarrowRateHz, "samples/s"},
			{"Sample rate of the wide setting", demod.WideRateHz, "samples/s"}, {"The wide setting is used above", devices.WideAboveHz, "Hz"},
		},
	},
	{
		"decode", "Recognize the device",
		"The program rtl_433 knows how many kinds of devices send, and tries them all.",
		"It gets samples on its standard input, opens no radio and cannot transmit.",
		"Devices that it does not know.",
		"Two kinds of devices can look alike. Without a checksum, a reading can be a mistake.",
		nil,
	},
	{
		"withhold", "Leave out the codes of remotes",
		"The station notes that a remote was pressed and what kind it is, and leaves out its code. What cannot be told apart from a remote is treated like one.",
		"This happens before anything is stored, sent or logged. An owner can register a remote of their own.",
		"The code. It cannot be found again in a record.",
		"The kind may be wrong. Pressing is all that is known, and not what it opened.",
		nil,
	},
	{
		"collect", "Collect what each device said",
		"Repeated messages of one press count once. A sensor is listed with its last values.",
		"A sensor needs a checksum or a second message to be listed, and a remote one press.",
		"Earlier values within the record.",
		"Many sensors send once a minute or less, so a short look misses them.",
		[]Number{{"Time that separates two presses", devices.Apart.Seconds(), "s"}},
	},
}
