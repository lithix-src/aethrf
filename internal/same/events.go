package same

import "strings"

// Kind sorts events by what they ask of people. The values are part of the contract.
type Kind string

// Kinds.
const (
	Warning   Kind = "warning"   // It is there, or about to be.
	Watch     Kind = "watch"     // It may come.
	Statement Kind = "statement" // News about it.
	Emergency Kind = "emergency" // Something else that people have to know now.
	Test      Kind = "test"      // Nothing is happening.
	Message   Kind = "message"   // For the people who run the system.
)

// Kinds lists them all.
func Kinds() []Kind { return []Kind{Warning, Watch, Statement, Emergency, Test, Message} }

type event struct {
	title string
	kind  Kind
}

// events are those of 47 CFR 11.31 and of https://www.weather.gov/nwr/eventcodes.
var events = map[string]event{
	"ADR": {"Administrative Message", Message},
	"AVA": {"Avalanche Watch", Watch},
	"AVW": {"Avalanche Warning", Warning},
	"BLU": {"Blue Alert", Emergency},
	"BZW": {"Blizzard Warning", Warning},
	"CAE": {"Child Abduction Emergency", Emergency},
	"CDW": {"Civil Danger Warning", Warning},
	"CEM": {"Civil Emergency Message", Emergency},
	"CFA": {"Coastal Flood Watch", Watch},
	"CFW": {"Coastal Flood Warning", Warning},
	"DMO": {"Practice/Demo Warning", Test},
	"DSW": {"Dust Storm Warning", Warning},
	"EAN": {"National Emergency Message", Emergency},
	"EQW": {"Earthquake Warning", Warning},
	"EVI": {"Evacuation Immediate", Emergency},
	"EWW": {"Extreme Wind Warning", Warning},
	"FFA": {"Flash Flood Watch", Watch},
	"FFS": {"Flash Flood Statement", Statement},
	"FFW": {"Flash Flood Warning", Warning},
	"FLA": {"Flood Watch", Watch},
	"FLS": {"Flood Statement", Statement},
	"FLW": {"Flood Warning", Warning},
	"FRW": {"Fire Warning", Warning},
	"HLS": {"Hurricane Statement", Statement},
	"HMW": {"Hazardous Materials Warning", Warning},
	"HUA": {"Hurricane Watch", Watch},
	"HUW": {"Hurricane Warning", Warning},
	"HWA": {"High Wind Watch", Watch},
	"HWW": {"High Wind Warning", Warning},
	"LAE": {"Local Area Emergency", Emergency},
	"LEW": {"Law Enforcement Warning", Warning},
	"MEP": {"Missing and Endangered Persons", Emergency},
	"NIC": {"National Information Center", Statement},
	"NMN": {"Network Message Notification", Message},
	"NPT": {"Nationwide Test", Test},
	"NUW": {"Nuclear Power Plant Warning", Warning},
	"RHW": {"Radiological Hazard Warning", Warning},
	"RMT": {"Required Monthly Test", Test},
	"RWT": {"Required Weekly Test", Test},
	"SMW": {"Special Marine Warning", Warning},
	"SPS": {"Special Weather Statement", Statement},
	"SPW": {"Shelter in Place Warning", Warning},
	"SQW": {"Snow Squall Warning", Warning},
	"SSA": {"Storm Surge Watch", Watch},
	"SSW": {"Storm Surge Warning", Warning},
	"SVA": {"Severe Thunderstorm Watch", Watch},
	"SVR": {"Severe Thunderstorm Warning", Warning},
	"SVS": {"Severe Weather Statement", Statement},
	"TOA": {"Tornado Watch", Watch},
	"TOE": {"911 Telephone Outage Emergency", Emergency},
	"TOR": {"Tornado Warning", Warning},
	"TRA": {"Tropical Storm Watch", Watch},
	"TRW": {"Tropical Storm Warning", Warning},
	"TSA": {"Tsunami Watch", Watch},
	"TSW": {"Tsunami Warning", Warning},
	"VOW": {"Volcano Warning", Warning},
	"WSA": {"Winter Storm Watch", Watch},
	"WSW": {"Winter Storm Warning", Warning},
}

// eventOf names an event. One that is not in the table is sorted by its last letter, which is
// how such codes are made, and its title says that it is not known.
func eventOf(code string) event {
	if e, ok := events[code]; ok {
		return e
	}
	for end, e := range map[string]event{
		"W": {"Unknown Warning", Warning}, "A": {"Unknown Watch", Watch},
		"E": {"Unknown Emergency", Emergency}, "S": {"Unknown Statement", Statement}, "T": {"Unknown Test", Test},
	} {
		if strings.HasSuffix(code, end) {
			return event{e.title + " (" + code + ")", e.kind}
		}
	}
	return event{"Unknown Message (" + code + ")", Message}
}

// senders are who can have a message sent.
var senders = map[string]string{
	"WXR": "National Weather Service",
	"CIV": "Civil authorities",
	"EAS": "A broadcaster or cable system",
	"PEP": "National Public Warning System",
}
