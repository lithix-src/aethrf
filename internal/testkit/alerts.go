package testkit

import "time"

// Alert is a message that weather radio sent.
type Alert struct {
	Event, Title, Kind, Sender, Station, Header string
	SentBy                                      string `json:"sent_by"`
	Areas                                       []struct{ Code, Title string }
	Issued                                      time.Time `json:"issued_at"`
	Until                                       time.Time
	Received                                    time.Time  `json:"received_at"`
	Ended                                       *time.Time `json:"ended_at"`
	Copies                                      int
	Confirmed                                   bool
}
