# How the station gets its results

The steps from the antenna to a record, what each one loses, and what can go wrong. Back to the
[README](../README.md). This page is written by `task docs:bands` from `internal/processing`, the
same table that `GET /v1/processing` and the agents' tool `aetherrf_read_processing` use. Do not
edit it here. Its numbers are the constants of the program.

[Look things up](LOOKUP.md) shows how to ask for it.

## Scan a range

How a scan becomes a spectrum with named signals. In the API: `spectrum_sweep`.

### Scan a range: 1. Step through the range

The radio looks at one slice of the range after another, each for a moment only.

- **Technical:** hackrf_sweep samples at a fixed rate behind a fixed filter and moves on by as much as the rate covers. The gains are those of the recipe, and the tool cannot read them back. With an RTL-SDR, aetherrf-rtl does the same in steps of 2 MHz and with one gain, and stays on each step for longer.
- **Lost:** Everything that was sent while the radio looked at another slice.
- **Can go wrong:** A short signal is easily missed. A strong transmitter outside of the slice can still disturb it, and show signals that are not there.
- **Numbers:** Sample rate: 20 million samples/s. Filter: 15 MHz

### Scan a range: 2. Measure the strength of each frequency

Each slice is divided into narrow bins, and the strength in each bin is measured.

- **Technical:** A Fourier transform gives the power per bin. The number of bins is rounded up, so the bin width that is applied differs a little from the one in the recipe.
- **Lost:** The signal itself. Only its strength is left, so nobody can hear or read anything in it later.
- **Can go wrong:** Two signals closer together than a bin look like one. Levels are relative dB and not calibrated dBm, so they cannot be compared with those of another receiver.
- **Numbers:** Narrowest bin: 10 kHz. Widest bin: 1 MHz

### Scan a range: 3. Average the sweeps

If the recipe has several sweeps, each bin keeps its mean strength.

- **Technical:** The mean of the power, and not of the dB values. The recipe says how many sweeps.
- **Lost:** When within the scan a signal was there.
- **Can go wrong:** A signal that was there in only one of many sweeps looks weaker than it was.

### Scan a range: 4. Store it

Each bin becomes one byte. The spectrum is kept for a limited time, and the record itself for longer.

- **Technical:** The levels between the lowest and the highest one are divided into equal steps.
- **Lost:** Differences smaller than a step.
- **Can go wrong:** After the spectrum has expired, nothing can be compared with this scan any more.
- **Numbers:** Different levels: 255 levels. Smallest step: 0.05 dB

### Scan a range: 5. Find what stands out

The usual strength of the empty parts is the noise. A bin that is clearly stronger counts as a signal.

- **Technical:** The noise is the median of all bins. In a range over 200 MHz it is judged piece by piece. A stronger bin takes in its neighbors, as far apart as signals in that band normally are. With few sweeps the limit is higher, because noise then varies more.
- **Lost:** Signals that are weaker than the limit, or hidden beside a stronger one.
- **Can go wrong:** “Nothing stands out” does not mean that nothing is there. If signals fill most of the range, the noise is judged too high.
- **Numbers:** Limit with 1 sweep: 13 dB. Limit with 2 or 3 sweeps: 10 dB. Limit from 4 sweeps: 8 dB

### Scan a range: 6. Say what it probably is

The station looks up what is normally on that frequency.

- **Technical:** From the band table for the United States, with the basis `band_plan`. Nothing in the signal itself is examined.
- **Lost:** Nothing.
- **Can go wrong:** It can be something else. Other countries use some bands differently, and a false signal inside the receiver gets a name like any other, except for the lines of its own clock that the station knows.

## Listen to a broadcast

How FM radio and weather radio become sound. In the API: `broadcast_audio`.

### Listen to a broadcast: 1. Receive around one frequency

The radio stays on one station and does not look anywhere else meanwhile.

- **Technical:** aetherrf-rx samples at a fixed rate behind a filter. It tunes a little lower than wanted, because a HackRF hears a false signal at its own center. An RTL-SDR samples slower, with aetherrf-rtl, and its samples are then brought to the same rate, with 1.8 MHz of it filled.
- **Lost:** Everything outside of this range. The samples are used at once, and never stored.
- **Can go wrong:** If USB is too slow, samples are lost. The record says how often, if the board can count it. Too much gain near a strong transmitter distorts everything.
- **Numbers:** Sample rate: 8 million samples/s. Filter: 6 MHz. Distance from the center: 300 kHz

### Listen to a broadcast: 2. Cut out the station

Everything beside the station is filtered away.

- **Technical:** Digital filters, each followed by a lower sample rate: wide for FM radio and narrow for weather radio.
- **Lost:** The neighbors of the station.
- **Can go wrong:** A strong station close by can still be heard through a weak one.

### Listen to a broadcast: 3. Turn it into sound

In FM the sound is in how the frequency moves. The station measures that and gets the sound.

- **Technical:** The phase from one sample to the next, then de-emphasis. The sound is mono, with 16 bits.
- **Lost:** Stereo.
- **Can go wrong:** Interference turns into noise, and lost samples into a click. Gaps are not filled.
- **Numbers:** Sound: 32000 samples/s

### Listen to a broadcast: 4. Judge how well it is received

The station decides whether there is a broadcast or only static.

- **Technical:** The strength of an FM carrier is constant and that of noise is not. Comparing the two gives a signal-to-noise ratio, and `station_heard` is true from the limit on.
- **Lost:** Nothing.
- **Can go wrong:** A weak station can count as static, and a carrier without sound as a station. What is said is never examined.
- **Numbers:** Limit for a station: 10 dB

### Listen to a broadcast: 5. Read what an FM station says

Many FM stations send their name, their kind of program and the song as text. The station reads it. Weather radio has none.

- **Technical:** RDS: differential BPSK at 1187.5 bit/s on 57 kHz, in blocks of 16 bits with a check of 10. A letter counts after it came twice the same.
- **Lost:** Blocks whose check is wrong. Nothing is repaired.
- **Can go wrong:** It needs a stronger signal than sound does. The text is what the station claims, and nobody checks it.
- **Numbers:** Sample rate: 320000 samples/s

## Watch television

How a television channel becomes a picture with sound. In the API: `broadcast_tv`.

### Watch television: 1. Receive around one frequency

The radio stays on one television channel and does not look anywhere else meanwhile.

- **Technical:** aetherrf-rx samples at a fixed rate behind a filter. It tunes a little lower than wanted, because a HackRF hears a false signal at its own center. An RTL-SDR samples slower, with aetherrf-rtl, and its samples are then brought to the same rate, with 1.8 MHz of it filled.
- **Lost:** Everything outside of this range. The samples are used at once, and never stored.
- **Can go wrong:** If USB is too slow, samples are lost. The record says how often, if the board can count it. Too much gain near a strong transmitter distorts everything.
- **Numbers:** Sample rate: 12 million samples/s. Filter: 7 MHz. Distance from the center: 300 kHz

### Watch television: 2. Find the station

A television station sends a weak steady tone and a known pattern 41 times a second. The station looks for both, and learns from them how the signal came here.

- **Technical:** 8VSB as in ATSC 1.0: the pilot, the segment sync and the field sync. They give the frequency, the clock and the echoes.
- **Lost:** Stations in the newer format, ATSC 3.0.
- **Can go wrong:** A station that is too weak, or an antenna that moves, is not found, or is lost again.
- **Numbers:** Width of a channel: 6 MHz

### Watch television: 3. Take out echoes and repair mistakes

The signal comes several times, from walls and hills. The station takes the echoes out, and then uses what the sender added to find and repair mistakes.

- **Technical:** An adaptive equalizer, a trellis decoder and a Reed-Solomon code, which corrects up to 10 bytes in 207.
- **Lost:** Packets that cannot be repaired. Each may be a flaw in the picture.
- **Can go wrong:** Below about 15 dB above the noise nothing is right. The step from a perfect picture to none is small.
- **Numbers:** Bytes that can be corrected in a packet: 10 bytes

### Watch television: 4. Choose a program

One channel sends several programs. The station takes the one that was asked for, or the first one.

- **Technical:** From the lists that the station sends with it: its numbers and names are what the station says about itself.
- **Lost:** The other programs. What is encrypted is never opened.
- **Can go wrong:** Nobody checks the names.

### Watch television: 5. Make a video that a browser plays

The picture is made at most 720 lines high, and picture and sound are packed again so that every browser plays them.

- **Technical:** The program FFmpeg turns MPEG-2 and AC-3 into H.264 and AAC. It gets packets on its standard input, and opens no radio, no file and no network.
- **Lost:** Detail above 720 lines, surround sound, captions and other languages.
- **Can go wrong:** It takes a good part of a processor. If the computer is too slow, samples are lost, and the record counts them.
- **Numbers:** Most lines: 720 lines

## Receive pictures

How a tone from the space station becomes a picture. In the API: `iss_sstv`.

### Receive pictures: 1. Receive around one frequency

The radio stays on one of the two frequencies on which the space station sends pictures and does not look anywhere else meanwhile.

- **Technical:** aetherrf-rx samples at a fixed rate behind a filter. It tunes a little lower than wanted, because a HackRF hears a false signal at its own center. An RTL-SDR samples slower, with aetherrf-rtl, and its samples are then brought to the same rate, with 1.8 MHz of it filled.
- **Lost:** Everything outside of this range. The samples are used at once, and never stored.
- **Can go wrong:** If USB is too slow, samples are lost. The record says how often, if the board can count it. Too much gain near a strong transmitter distorts everything.
- **Numbers:** Sample rate: 8 million samples/s. Filter: 6 MHz. Distance from the center: 300 kHz

### Receive pictures: 2. Follow the space station

The space station flies past at 28,000 km/h, so its frequency falls while it passes. The station looks for the strongest signal all the time and follows it.

- **Technical:** The peak of a Fourier transform, then a narrow filter around it and an FM discriminator.
- **Lost:** Everything beside the signal.
- **Can go wrong:** Another strong signal close by can be followed instead.
- **Numbers:** Farthest from the frequency: 15 kHz

### Receive pictures: 3. Find a picture

A picture is sent as a tone. Before each one comes a short signal that says which kind of picture follows. If that was missed, the station finds the rhythm of the lines instead.

- **Technical:** The VIS code of slow-scan television, or the 1200 Hz pulses between lines. Known are Robot 36, PD 120 and PD 180.
- **Lost:** Speech and all other sound: it is not kept, played or sent on.
- **Can go wrong:** A picture of another kind is not recognized.

### Receive pictures: 4. Draw it line by line

The pitch of the tone is the brightness: low is dark and high is bright. The colors come after it, and each line is drawn as it arrives.

- **Technical:** 1500 Hz is black and 2300 Hz is white, as brightness and two color differences. When it ends, a line is fitted through all pulses and the picture is drawn again without slant.
- **Lost:** Lines in which no signal arrived stay empty. Nothing is filled in.
- **Can go wrong:** With a weak signal the colors have grain, and the pulses are too few to correct a slant.
- **Numbers:** Black: 1.5 kHz. White: 2.3 kHz

## Read aircraft

How pulses on 1090 MHz become a list of aircraft. In the API: `aviation_adsb`.

### Read aircraft: 1. Receive around one frequency

The radio stays on 1090 MHz and does not look anywhere else meanwhile.

- **Technical:** aetherrf-rx samples at a fixed rate behind a filter. It tunes a little lower than wanted, because a HackRF hears a false signal at its own center. An RTL-SDR samples slower, with aetherrf-rtl, and its samples are then brought to the same rate, with 1.8 MHz of it filled.
- **Lost:** Everything outside of this range. The samples are used at once, and never stored.
- **Can go wrong:** If USB is too slow, samples are lost. The record says how often, if the board can count it. Too much gain near a strong transmitter distorts everything.
- **Numbers:** Sample rate: 8 million samples/s. Filter: 6 MHz. Distance from the center: 300 kHz

### Read aircraft: 2. Find messages

Each message starts with four pulses at fixed distances. The station looks for them everywhere in the samples.

- **Technical:** A bit takes 1 µs and is a pulse in its first or second half. The preamble must be about twice as strong as the silence in it.
- **Lost:** Messages that overlap. Near a busy airport many do.
- **Can go wrong:** Aircraft that are far away or behind a hill or building are not heard.
- **Numbers:** Frequency: 1090 MHz

### Read aircraft: 3. Check them

A message with a mistake in it is thrown away and never repaired.

- **Technical:** Formats 11, 17 and 18, the last only if the sender speaks for itself. The 24-bit checksum must be right.
- **Lost:** Damaged messages, also if only one bit is wrong.
- **Can go wrong:** The checksum proves that a message arrived as it was sent. It does not prove that it is true.
- **Numbers:** Checksum: 24 bits

### Read aircraft: 4. Collect what each aircraft said

Each aircraft is listed with the last value of everything it sent.

- **Technical:** By its address. A position needs two messages, an even and an odd one, close together in time.
- **Lost:** Earlier values, and so its path. Aircraft with one message are only counted.
- **Can go wrong:** A value that was not received is absent. It is never zero and never estimated.
- **Numbers:** Messages before a sender is listed: 2 messages. Time between the two halves of a position: 10 s

## Read ships

How dashes on two channels become a list of ships. In the API: `maritime_ais`.

### Read ships: 1. Receive around one frequency

The radio stays on both channels of ships at once and does not look anywhere else meanwhile.

- **Technical:** aetherrf-rx samples at a fixed rate behind a filter. It tunes a little lower than wanted, because a HackRF hears a false signal at its own center. An RTL-SDR samples slower, with aetherrf-rtl, and its samples are then brought to the same rate, with 1.8 MHz of it filled.
- **Lost:** Everything outside of this range. The samples are used at once, and never stored.
- **Can go wrong:** If USB is too slow, samples are lost. The record says how often, if the board can count it. Too much gain near a strong transmitter distorts everything.
- **Numbers:** Sample rate: 8 million samples/s. Filter: 6 MHz. Distance from the center: 300 kHz

### Read ships: 2. Find messages

Ships send short dashes. The station reads each channel in several ways at once, because it knows neither the exact frequency nor the moment at which a bit starts.

- **Technical:** A bit turns the wave a quarter forward or back. The station reads that both as a frequency and as a direction, which is less disturbed by noise. A message lies between two flags.
- **Lost:** Messages of two ships that sent at the same time.
- **Can go wrong:** A dash that spans a lost sample cannot be read.
- **Numbers:** Lower channel: 161.975 MHz. Upper channel: 162.025 MHz. Speed: 9600 bit/s

### Read ships: 3. Check them

A message with a mistake in it is thrown away and never repaired. Messages to one receiver and free text are never read.

- **Technical:** Types 1 to 5, 9, 18, 19, 21 and 24. The 16-bit checksum must be right.
- **Lost:** Damaged messages, private ones, and other types.
- **Can go wrong:** The checksum does not prove that a message is true. Crews type in some of it by hand.
- **Numbers:** Checksum: 16 bits

### Read ships: 4. Collect what each ship said

Each ship is listed with the last value of everything it sent.

- **Technical:** By its number, the MMSI. A position comes in one message, and the name in another that is sent less often.
- **Lost:** Earlier values, and so its course over time. Ships with one message are only counted.
- **Can go wrong:** A ship at anchor sends rarely, so a short look may miss it or its name.
- **Numbers:** Messages before a sender is listed: 2 messages

## Read sensors and remotes

How short bursts become readings of sensors and presses of remotes. In the API: `ism_sensors`.

### Read sensors and remotes: 1. Receive around one frequency

The radio stays on one of six frequencies and does not look anywhere else meanwhile.

- **Technical:** aetherrf-rx samples at a fixed rate behind a filter. It tunes a little lower than wanted, because a HackRF hears a false signal at its own center. An RTL-SDR samples slower, with aetherrf-rtl, and its samples are then brought to the same rate, with 1.8 MHz of it filled.
- **Lost:** Everything outside of this range. The samples are used at once, and never stored.
- **Can go wrong:** If USB is too slow, samples are lost. The record says how often, if the board can count it. Too much gain near a strong transmitter distorts everything.
- **Numbers:** Sample rate: 8 million samples/s. Filter: 6 MHz. Distance from the center: 300 kHz

### Read sensors and remotes: 2. Keep what is near the frequency

Only a narrow part around the frequency is kept, which is a little wider at 915 MHz.

- **Technical:** Digital filters and a lower sample rate, which suits the decoder.
- **Lost:** Devices that send farther beside the frequency.
- **Can go wrong:** A cheap transmitter can be so far off that it is not heard.
- **Numbers:** Kept on either side at least: 90 kHz. Sample rate: 250000 samples/s. Sample rate of the wide setting: 1 million samples/s. The wide setting is used above: 800 MHz

### Read sensors and remotes: 3. Recognize the device

The program rtl_433 knows how many kinds of devices send, and tries them all.

- **Technical:** It gets samples on its standard input, opens no radio and cannot transmit.
- **Lost:** Devices that it does not know.
- **Can go wrong:** Two kinds of devices can look alike. Without a checksum, a reading can be a mistake.

### Read sensors and remotes: 4. Leave out the codes of remotes

The station notes that a remote was pressed and what kind it is, and leaves out its code. What cannot be told apart from a remote is treated like one.

- **Technical:** This happens before anything is stored, sent or logged. An owner can register a remote of their own.
- **Lost:** The code. It cannot be found again in a record.
- **Can go wrong:** The kind may be wrong. Pressing is all that is known, and not what it opened.

### Read sensors and remotes: 5. Collect what each device said

Repeated messages of one press count once. A sensor is listed with its last values.

- **Technical:** A sensor needs a checksum or a second message to be listed, and a remote one press.
- **Lost:** Earlier values within the record.
- **Can go wrong:** Many sensors send once a minute or less, so a short look misses them.
- **Numbers:** Time that separates two presses: 0.7 s

## Compare scans

How the station decides what changed, and what it can explain. In the API: `changes`.

### Compare scans: 1. Choose what to compare with

The scan is put next to earlier ones that were made in the same way.

- **Technical:** The same recipe, range, bins, gains and board, newest first. With a baseline it is compared with that one record.
- **Lost:** Scans with other settings.
- **Can go wrong:** With too few earlier scans nobody knows what is usual, and the station says so and calls nothing unusual.
- **Numbers:** Earlier scans needed: 12 scans. Earlier scans used at most: 200 scans

### Compare scans: 2. Measure the difference

Each signal is compared with its usual strength, and so is the noise.

- **Technical:** The level is that of the strongest bin near the signal, and the usual one is the median of the earlier scans. A signal that was there before and still is must also lie outside of 8 of 10 earlier levels.
- **Lost:** Small differences.
- **Can go wrong:** Levels vary by themselves, with the weather and with people moving near the antenna.
- **Numbers:** Limit for a signal: 6 dB. Limit for a signal if either side averages fewer sweeps than needed: 8 dB. Sweeps needed for the lower limit: 4 sweeps. Limit for the noise: 4 dB

### Compare scans: 3. Explain what can be explained

Other settings, a change of everything at once, a signal that comes and goes, and a band of short signals are explanations. Everything else is marked as not explained.

- **Technical:** By fixed rules, from what the station recorded. The reasons are listed in the contract.
- **Lost:** Nothing.
- **Can go wrong:** An explanation accounts for a change and does not prove its cause. The station never names a cause that it did not record.

### Compare scans: 4. Follow levels that jump

A steady signal that becomes much stronger or weaker, stays so, and does it again is pointed out, with how many others did the same.

- **Technical:** In bands where signals normally stay on the air. A jump is a move of the median that later scans confirm.
- **Lost:** Moves that ended sooner.
- **Can go wrong:** A station that switches its power, and a loose plug at the antenna, can look the same. How many others jumped with it says where to look first.
- **Numbers:** Size of a jump: 10 dB. Scans that must stay there: 3 scans
