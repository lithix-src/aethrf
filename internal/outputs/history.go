package outputs

// Change is one step in the history of the list.
type Change struct {
	Revision int // Counts up from 1 without a hole.
	What     What
	Outputs  []string // Their names. A removed one is only here.
	Detail   string   // What a service has to know about it.
}

// What happened to outputs.
type What string

// Kinds of change.
const (
	Added   What = "added"
	Changed What = "changed"
	Removed What = "removed"
)

// History has a new line at its end whenever a service has to do something to keep up: for a new
// output, a new way to get one, or a rule for showing it. A released line is never edited.
var History = []Change{
	{1, Added, []string{
		"record", "highlights", "changes", "snapshot", "frequency", "answer", "map", "spectrum", "waterfall", "level", "activity",
		"messages", "sound", "signals", "coverage", "events",
	}, "The first list. Stations without /v1/outputs have most of these too."},
	{2, Added, []string{"station_text"}, "What FM stations say about themselves. It is in station_text of a record, and live in station_text of each status line."},
	{3, Added, []string{"video"}, "Television with its sound, live and as an MP4 file. The names of the programs are in television of a record, and live in television of each status line."},
	{4, Added, []string{"pictures"}, "Pictures that the space station sends on a few announced days, live as they grow and as PNG files. Signals names the band, and only two frequencies in it have pictures."},
	{5, Changed, []string{"video"}, "While no program is shown, no_picture in television says why: no station, one that cannot be read, or one that is closed. Show the reason where the picture would be."},
	{6, Changed, []string{"map", "spectrum", "waterfall", "level", "activity", "messages", "sound", "station_text", "video", "pictures"}, "How to have a new one made: start in /v1/outputs has the recipes and frequencies for each class in made_by, and whether your login may."},
	{7, Changed, []string{"video"}, "too_slow in television says that the station's computer cannot keep up, so the picture stops at times. recording_empty says that no picture came while someone recorded."},
	{8, Added, []string{"alerts"}, "Warnings and tests of NOAA weather radio as text. They are in alerts of a record, and live in alerts of each status line within seconds."},
	{9, Changed, []string{"sound", "video"}, "Several can be live at once, also from one radio. GET /v1/together says what fits. Each is a job with its own stream, and reception_id joins those that were received together. Let people hear one at a time."},
	{10, Changed, []string{"video"}, "Two television channels side by side can be live from one radio. The second job says make_room, which stops the first channel of the same caller for about a second. interrupted in television has the times."},
	{11, Changed, []string{"answer"}, "Answers and texts of agents can be kept with a record, in GET /v1/observations/{observation_id}/interpretations. They are no evidence. They need only observe to be read, and are there without a model, too."},
	{12, Changed, []string{"sound", "video"}, "An owner can delete one. Its state is then deleted, its file answers 410 with audio_deleted or video_deleted, and the event recording.deleted names it. Delete your copy too, and do not offer it any more."},
	{13, Changed, []string{"answer"}, "The local agent may use tools of the owner's own. calls in a turn has each one, and a source from there has tool_server: this station measured none of it. One that is waiting is sent with POST /v1/discussions/{discussion_id}/calls/{number}, only after a person saw its arguments."},
	{14, Changed, []string{"answer"}, "An action can be control, such as louder or mute, for what plays in your player. You get it only if page in the question says what plays. listen can have name and program: put program into tune. GET /v1/page describes what the station's page can show and do."},
	{15, Changed, []string{"answer"}, "An action can be refresh: look again at everything that arrives here. Carry it out with POST /v1/refresh, which needs submit and the finder's recipes, and follow it in round of GET /v1/refresh."},
}

// Revision is the number of the newest change.
func Revision() int { return History[len(History)-1].Revision }

// Since returns what came after a revision, oldest first. It is empty for one that is not
// known yet, as when a station went back to an earlier version.
func Since(revision int) []Change {
	var out []Change
	for _, c := range History {
		if c.Revision > revision {
			out = append(out, c)
		}
	}
	return out
}
