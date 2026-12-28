package evidence

// Alert is a message that weather radio sent, such as a warning or its weekly test, in the form
// in which the API shows it.
type Alert struct {
	Event      string `json:"event"`
	Title      string `json:"title"`
	Kind       string `json:"kind"`
	SentBy     string `json:"sent_by"`
	Sender     string `json:"sender,omitempty"`
	Station    string `json:"station"`
	Areas      []Area `json:"areas"`
	IssuedAt   string `json:"issued_at"`
	Until      string `json:"until"`
	ReceivedAt string `json:"received_at"`
	EndedAt    string `json:"ended_at,omitempty"`
	Copies     int    `json:"copies"`
	Confirmed  bool   `json:"confirmed"`
	Header     string `json:"header"`
}

// Area is a county, a state or a part of the sea.
type Area struct {
	Code  string `json:"code"`
	Title string `json:"title"`
}
