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
}
