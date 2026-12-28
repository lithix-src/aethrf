package limits

// Sizes are the choices for people who do not want to think about single limits.
var Sizes = []Described{
	{Small, "Small", "For a computer without a graphics card that can run models, or a small one. The model reads and writes less and gets more time."},
	{Normal, "Normal", "The usual values. They fit a model of about 9 billion parameters on a graphics card with 12 GB."},
	{Large, "Large", "For a graphics card with 16 GB or more. The model reads more, looks more often and may write longer answers."},
}

// All are the limits, in the order in which people see them.
var All = []Limit{
	{Scans, Agent, "Scans for one question", "How many scans the model may start by itself for one question. It still needs your permission for that question.", Count, 1, 10, [3]int64{2, 3, 5}},
	{Looks, Agent, "Looks the station takes", "How many looks and listens the station itself may take when a question asks what is on the air now.", Count, 1, 4, [3]int64{4, 4, 4}},
	{ScanWait, Agent, "Waiting for a scan", "How long an answer waits for a scan it started, with the time in the queue. After that it goes on without the scan.", Seconds, 60, 3600, [3]int64{600, 600, 600}},
	{Lookups, Agent, "Lookups for one answer", "How often the model may look something up in the station for one answer. More of them take longer and fill its context.", Count, 2, 40, [3]int64{6, 10, 20}},
	{ReplyTokens, Agent, "Length of a reply", "How many tokens the model may write at once, with what it thinks. A token is a piece of a word.", Tokens, 500, 16000, [3]int64{2000, 3000, 6000}},
	{Context, Agent, "Context of the model", "How much text the model can keep in mind at once. More of it needs more memory on the graphics card, and what does not fit there makes answers slow. The station asks Ollama for this much. Other servers have a setting of their own, and the station then uses the smaller of the two.", Tokens, 12288, 131072, [3]int64{12288, 16384, 32768}},
	{Questions, Agent, "Questions in one discussion", "How many questions one discussion can have before a new one has to begin.", Count, 1, 100, [3]int64{10, 20, 40}},
	{ReplySeconds, Agent, "Time for one reply", "How long the station waits for one reply of the model. A model without a graphics card needs minutes. A timeout of a connection in the configuration file comes before it.", Seconds, 10, 1800, [3]int64{600, 120, 120}},
	{AnswerSeconds, Agent, "Time for a whole answer", "How long an answer may take with all its lookups and scans.", Seconds, 60, 7200, [3]int64{3600, 1800, 1800}},

	{LiveSession, Station, "Length of a live view", "How long a live view or live listening may hold a radio before it ends by itself. What it measured is kept.", Seconds, 60, 86400, [3]int64{3600, 3600, 3600}},
	{LiveUnattended, Station, "Live view without watchers", "How long a live view goes on after the last page that watched it is gone.", Seconds, 5, 3600, [3]int64{20, 20, 20}},
	{Recording, Station, "Length of a recording", "How much sound one live session may record. Ten minutes take about 40 MB on the disk, and stay in memory until the session ends.", Seconds, 10, 1800, [3]int64{300, 600, 1800}},
	{VideoRecording, Station, "Length of a recorded video", "How much television one live session may record. Five minutes take up to 200 MB, and stay in memory until the session ends.", Seconds, 10, 600, [3]int64{120, 300, 600}},
	{Decoders, Station, "Decoders at the same time", "How many sounds, videos, pictures and readings of messages the station may make at once, also of one radio. Each keeps a processor busy. Scans do not count, and what does not fit waits its turn.", Count, 1, 8, [3]int64{1, 8, 8}},
	{WaitingEach, Station, "Waiting jobs of one login", "How many scans one login can have in the queue. Another one is declined.", Count, 1, 64, [3]int64{16, 16, 16}},
	{Waiting, Station, "Waiting jobs in total", "How many scans can wait in the queue altogether.", Count, 1, 256, [3]int64{64, 64, 64}},
}
