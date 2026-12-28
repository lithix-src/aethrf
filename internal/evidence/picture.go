package evidence

import "time"

// Picture is one that came by radio, line by line.
type Picture struct {
	FrequencyHz   int64
	Number        int    // In its session, from 1.
	Mode          string // How it was sent, such as Robot 36.
	Width, Height int
	StartedAt     time.Time
	Seconds       float64
	Lines         int    // How many were sent until now.
	Received      int    // How many of them arrived. The others are empty.
	StartMissed   bool   // It was being sent already.
	Done          bool   // Nothing more comes.
	Pix           []byte // Red, green, blue and 255, or four zeros for a point that did not arrive.
	PNG           []byte // The whole picture as a file, once it is done.
}
