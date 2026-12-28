package discuss

import "testing"

func TestFrequenciesAsPeopleWriteThem(t *testing.T) {
	for text, want := range map[string]string{
		`{"frequency_hz":106312500,"level_db":-31.3}`: `{"frequency_hz":106312500,"frequency_mhz":106.313,"level_db":-31.3}`,
		`{"strongest_hz":94893689}`:                   `{"strongest_hz":94893689,"strongest_mhz":94.894}`,
		`{"frequency_hz":433920000}`:                  `{"frequency_hz":433920000,"frequency_mhz":433.92}`,
		`{"bin_width_hz":1000000,"frequency_hz":0}`:   `{"bin_width_hz":1000000,"frequency_hz":0}`,
	} {
		if got := megahertz(text); got != want {
			t.Errorf("%s", got)
		}
	}
}

func TestThePartOfTheSpectrumHasItsName(t *testing.T) {
	for mhz, name := range map[string]string{"19.999": "HF, shortwave", "161.975": "VHF", "535.16": "UHF", "2455.13": "UHF", "5740": "SHF, microwave"} {
		if got, want := ranges(`{"frequency_mhz":`+mhz+`}`), `{"frequency_mhz":`+mhz+`,"frequency_in":"`+name+`"}`; got != want {
			t.Errorf("%s, want %s", got, want)
		}
	}
}
