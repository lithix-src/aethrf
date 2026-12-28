package discuss

import "testing"

func TestTheLastStationThatWasNamed(t *testing.T) {
	d := document{Turns: []Turn{
		{Question: "What stands out?", Parts: []Part{{Text: "The strongest one is at "}, {Text: "101.1 MHz"}, {Text: ", and there is a remote at 433.92 MHz."}}},
		{Question: "let me hear that station"},
	}}
	if got := d.named(); got != 101_100_000 {
		t.Errorf("%d", got)
	}
	if got := wished("let me hear that station"); !got.last || got.do != actListen {
		t.Errorf("%+v", got)
	}
	// The ends of a band are no stations.
	d.Turns = append(d.Turns[:1], Turn{Question: "what can you do?", Parts: []Part{{Text: "I can play FM radio from 87.5 to 107.9 MHz, and 162.4–162.55 MHz."}}}, d.Turns[1])
	if got := d.named(); got != 101_100_000 {
		t.Errorf("%d", got)
	}
}
