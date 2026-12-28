package highlights

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/lithix-src/aetherrf/internal/bands"
	"github.com/lithix-src/aetherrf/internal/changes"
	"github.com/lithix-src/aetherrf/internal/signals"
)

const (
	mostChanges = 5
	mostUnknown = 3
)

const usual = "the middle level of earlier scans with the same recipe, range, bins, gains and board"

// reach is how far apart the same signal can seem to be in two scans.
func (f *finder) reach(hz int64) int64 {
	return max(bands.At(hz).ApartHz/2, f.Recipe.Sweep.BinWidthHz*3/2)
}

func (f *finder) changes() {
	c := f.Compared
	if c == nil {
		return
	}
	from := func(pointer string) []Source { return []Source{{f.path + "/changes", pointer}} }
	if c.TooFew {
		f.add(Highlight{
			Kind: "usual_unknown", Weight: Context, Basis: Compared, Sources: from("/compared_with"),
			Title:      "Too early to know what is usual",
			Plain:      "The station does not have enough earlier scans like this one, so it calls nothing unusual yet.",
			Technical:  fmt.Sprintf("%d earlier scans were made alike, and it takes %d. Alike means the same recipe, range, bins, gains and board.", c.Scans, changes.Enough),
			CannotTell: "Whether anything here is new.",
			Actions:    []string{scanAgain},
		}, "")
		return
	}
	unexplained, explained := 0, 0
	for i, x := range c.Changes {
		if x.Explained {
			explained++
			continue
		}
		if unexplained++; unexplained <= mostChanges {
			f.change(x, from("/changes/"+strconv.Itoa(i)))
		}
	}
	if n := unexplained - mostChanges; n > 0 {
		f.add(Highlight{
			Kind: "more_changes", Weight: Notable, Basis: Compared, Sources: from("/changes"),
			Title:      count(n, "more change without an explanation", "more changes without an explanation"),
			Plain:      "So many at once are often about the receiving side. The list of changes has all of them.",
			Technical:  fmt.Sprintf("%d unexplained changes. The %d largest are highlighted one by one.", unexplained, mostChanges),
			CannotTell: "What they have in common.",
			Actions:    []string{antenna, scanAgain},
		}, "")
	}
	if explained > 0 {
		f.add(Highlight{
			Kind: "explained_changes", Weight: Context, Basis: Compared, Sources: from("/changes"),
			Title:      count(explained, "change that can be explained", "changes that can be explained"),
			Plain:      "Something is different from usual, and what the station recorded accounts for it. The list of changes says how.",
			Technical:  fmt.Sprintf("Compared with %s, from %d scans.", usual, c.Scans),
			CannotTell: "Who transmitted.",
		}, "")
	}
	f.jumps(c, f.Recipe.ID)
	if len(c.Changes) == 0 && len(c.Swings.Each) == 0 {
		f.add(Highlight{
			Kind: "as_usual", Weight: Context, Basis: Compared, Sources: from("/compared_with"),
			Title:      "As usual",
			Plain:      "This scan looks like the earlier ones.",
			Technical:  fmt.Sprintf("%s as before. Compared with %s, from %d scans. A change counts from 6 dB, or 8 dB with fewer than 4 sweeps.", count(c.Unchanged, "signal is", "signals are"), usual, c.Scans),
			CannotTell: "What happened between the scans. Short signals are easily missed.",
		}, "")
	}
}

func (f *finder) change(x Change, from []Source) {
	h := Highlight{
		Kind: "unexplained_change", Weight: Look, Basis: Compared, Sources: from, Actions: x.Actions, Plain: x.Detail,
		Subject:    string(x.Subject) + " " + string(x.Kind),
		CannotTell: "Why. The station recorded nothing that explains it.",
	}
	was := fmt.Sprintf("%+.1f dB, from %.1f to %.1f dB", x.ChangeDB, x.BeforeDB, x.LevelDB)
	h.Technical = fmt.Sprintf("%s. Compared with %s, from %d scans. Reason: %s.", was, usual, f.Compared.Scans, x.Reason)
	if x.Subject != changes.Signal {
		h.Title = "Most signals changed at once"
		if x.Subject == changes.Background {
			h.Title = "The background noise changed"
		}
		f.add(h, string(x.Subject))
		return
	}
	verb := map[changes.Kind]string{
		changes.Appeared: "New signal at %s", changes.Disappeared: "Signal missing at %s",
		changes.Stronger: "Stronger than usual at %s", changes.Weaker: "Weaker than usual at %s",
	}[x.Kind]
	h.Title = fmt.Sprintf(verb, f.near(x.Hz)) + ", " + probably(x.Hz)
	h.Technical += fmt.Sprintf(" It was there in %d of them.", x.SeenIn)
	h.CannotTell = "Why, and who transmits. The station recorded nothing that explains it."
	h.FrequencyHz, h.reachHz = x.Hz, f.reach(x.Hz)
	f.add(h, apart(x.Hz))
}

func (f *finder) signals() {
	if !f.Examined {
		return
	}
	if len(f.Signals) == 0 {
		f.add(Highlight{
			Kind: "nothing_stood_out", Weight: Context, Basis: Measured, Sources: []Source{f.own("/signals")},
			Title:      "Nothing stands out from the noise",
			Plain:      "No frequency was clearly stronger than the noise around it.",
			Technical:  "No bin was above the noise by the margin: 13 dB for one sweep, 10 dB for 2 or 3, and 8 dB from 4 on.",
			CannotTell: "Whether nothing is there. Short and weak signals, and those that this antenna does not pick up, look the same.",
			Actions:    []string{scanAgain, watchLive, antenna},
		}, "")
		return
	}
	best := 0
	for i, s := range f.Signals {
		if s.LevelDB > f.Signals[best].LevelDB {
			best = i
		}
	}
	at := func(i int) []Source { return []Source{f.own("/signals/" + strconv.Itoa(i))} }
	s := f.Signals[best]
	h := Highlight{
		Kind: "strongest_signal", Weight: Notable, Basis: Measured, Sources: at(best), FrequencyHz: s.Hz, reachHz: f.reach(s.Hz),
		Title:      "Strongest: " + f.near(s.Hz) + ", " + probably(s.Hz),
		Plain:      "This one is received best. " + bands.At(s.Hz).About,
		Technical:  fmt.Sprintf("%s %.1f dB above the noise. Levels are relative, and not in dBm. What it probably is comes from the frequency alone.", level(s), s.AboveDB),
		CannotTell: "Who transmits it, and how far away that is. A weak one nearby and a powerful one far away look the same.",
		Actions:    []string{watchLive, history},
	}
	if _, ok := bands.Channel(s.Hz); ok {
		h.Actions = slices.Insert(h.Actions, 0, listen)
	}
	f.add(h, apart(s.Hz))
	f.unknown(at)
}

func level(s signals.Signal) string { return fmt.Sprintf("Peak at %.1f dB,", s.LevelDB) }

// unknown highlights the strongest signals that the band table cannot name.
func (f *finder) unknown(at func(int) []Source) {
	var found []int
	for i, s := range f.Signals {
		if bands.At(s.Hz).Type == bands.Unknown {
			found = append(found, i)
		}
	}
	slices.SortStableFunc(found, func(a, b int) int {
		if f.Signals[a].AboveDB > f.Signals[b].AboveDB {
			return -1
		}
		return 1
	})
	for _, i := range found[:min(len(found), mostUnknown)] {
		s := f.Signals[i]
		f.add(Highlight{
			Kind: "unknown_signal", Weight: Notable, Basis: BandPlan, Sources: at(i), FrequencyHz: s.Hz, reachHz: f.reach(s.Hz),
			Title:      "No name for " + f.near(s.Hz),
			Plain:      "There is a signal on a frequency that the station's band table does not know.",
			Technical:  fmt.Sprintf("%s %.1f dB above the noise. The band table is short and for one region, so many ordinary uses are missing from it. %s have no entry here.", level(s), s.AboveDB, count(len(found), "signal", "signals")),
			CannotTell: "What it is. It can be ordinary, or come from electronics nearby.",
			Actions:    []string{scanAgain, watchLive, history},
		}, apart(s.Hz))
	}
}

func (f *finder) sound() {
	if len(f.Receptions) == 0 {
		f.add(Highlight{
			Kind: "nothing_recorded", Weight: Context, Basis: Recorded, Sources: []Source{f.own("/playback")},
			Title:      "Nobody recorded the sound",
			Plain:      "Someone listened live and kept no sound, so there is nothing to play.",
			Technical:  "A live session keeps sound only while its recording is on.",
			CannotTell: "What was heard.",
		}, "")
	}
	for i, r := range f.Receptions {
		where := "/recordings/" + strconv.Itoa(i)
		h := Highlight{
			Kind: "station_heard", Weight: Notable, Basis: Received, FrequencyHz: r.FrequencyHz, reachHz: bands.At(r.FrequencyHz).ApartHz / 2,
			Sources: []Source{f.own(where + "/station_heard"), f.own(where + "/snr_db")}, Actions: []string{listen},
			Title:      "A station was heard on " + mhz(r.FrequencyHz),
			Plain:      "There is more than static in this recording.",
			Technical:  fmt.Sprintf("Signal-to-noise ratio %.1f dB.", r.SNRDB),
			CannotTell: "Which station it is. Listen for its name.",
		}
		if r.StereoPilot {
			h.Technical += " The 19 kHz pilot tone was there, which only FM stations with stereo sound send."
		}
		if !r.Heard {
			h.Kind, h.Title = "only_static", "Probably only static on "+mhz(r.FrequencyHz)
			h.Plain = "No station was recognized in this recording."
			h.CannotTell = "Whether a station is there. Another place for the antenna may bring it in."
			h.Actions = []string{listen, antenna}
		}
		f.add(h, strconv.Itoa(i))
	}
	f.stationText()
	f.alerts()
}

// stationText highlights what an FM station says about itself.
func (f *finder) stationText() {
	t := f.StationText
	if !t.Any() {
		return
	}
	h := Highlight{
		Kind: "station_text", Weight: Notable, Basis: SenderSaid, FrequencyHz: f.Recipe.Audio.FrequencyHz, reachHz: bands.At(f.Recipe.Audio.FrequencyHz).ApartHz / 2,
		Sources: []Source{f.own("/station_text")}, Actions: []string{listen},
		Title:      "The station says what it is",
		Plain:      "It sends text for the display of a radio.",
		Technical:  fmt.Sprintf("RDS, %d whole groups, %s.", t.Groups, count(len(t.Texts), "text", "texts")),
		CannotTell: "Whether it is true. Anyone who transmits can send any text.",
	}
	if t.Name != "" {
		h.Title = "The station calls itself “" + t.Name + "”"
	}
	if t.ProgramType != "" {
		h.Plain += " Kind of program: " + t.ProgramType + "."
	}
	if n := len(t.Texts); n > 0 {
		h.Plain += " Its last text: “" + t.Texts[n-1].Text + "”."
	}
	if t.CallSign != "" {
		h.Technical += " Its number " + t.ProgramID + " stands for the call sign " + t.CallSign + ", unless the station sends another number than its own."
	}
	f.add(h, "")
}
