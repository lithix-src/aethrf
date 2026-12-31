package main

// voice is one that someone can choose.
type voice struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Group string `json:"group"`
	// number is that of the speaker in the file of Kokoro.
	number int
}

const quick = "quick"

// voices has the usual one first, and in each group those first that its makers rate best:
// https://huggingface.co/hexgrad/Kokoro-82M/blob/main/VOICES.md. All of them use the American list
// of words, so the British ones differ in their voice more than in their accent.
var voices = []voice{
	{"af_heart", "Heart", "American, female", 3},
	{"af_bella", "Bella", "American, female", 2},
	{"af_aoede", "Aoede", "American, female", 1},
	{"af_kore", "Kore", "American, female", 5},
	{"af_sarah", "Sarah", "American, female", 9},
	{"af_nova", "Nova", "American, female", 7},
	{"af_sky", "Sky", "American, female", 10},
	{"af_alloy", "Alloy", "American, female", 0},
	{"af_jessica", "Jessica", "American, female", 4},
	{"af_river", "River", "American, female", 8},
	{"af_nicole", "Nicole, whispering", "American, female", 6},
	{"am_michael", "Michael", "American, male", 16},
	{"am_fenrir", "Fenrir", "American, male", 14},
	{"am_puck", "Puck", "American, male", 18},
	{"am_echo", "Echo", "American, male", 12},
	{"am_eric", "Eric", "American, male", 13},
	{"am_liam", "Liam", "American, male", 15},
	{"am_onyx", "Onyx", "American, male", 17},
	{"am_adam", "Adam", "American, male", 11},
	{"am_santa", "Santa", "American, male", 19},
	{"bf_emma", "Emma", "British, female", 21},
	{"bf_isabella", "Isabella", "British, female", 22},
	{"bf_alice", "Alice", "British, female", 20},
	{"bf_lily", "Lily", "British, female", 23},
	{"bm_george", "George", "British, male", 26},
	{"bm_fable", "Fable", "British, male", 25},
	{"bm_lewis", "Lewis", "British, male", 27},
	{"bm_daniel", "Daniel", "British, male", 24},
	{quick, "Quick", "For a slow computer", 0},
}

// chosen is the voice of that name, and the usual one if there is none.
func chosen(id string) voice {
	for _, v := range voices {
		if v.ID == id {
			return v
		}
	}
	return voices[0]
}
