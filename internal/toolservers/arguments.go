package toolservers

import (
	"bytes"
	"encoding/json"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/lithix-src/aetherrf/internal/research"
)

const (
	mostWords   = 120   // Characters of one value for a server that gets general words.
	mostWordy   = 600   // Bytes of all of them.
	mostRecords = 16000 // Bytes for a server that gets what was recorded.
)

var (
	whereabouts = regexp.MustCompile(`(?i)^(lat|latitude|lon|lng|long|longitude|position|location|coordinates?|geo|gps)$`)
	inUnits     = regexp.MustCompile(`(?i)freq|hz`)
	exact       = regexp.MustCompile(`\.\d{3,}`)
	uuid        = regexp.MustCompile(`(?i)\b[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}\b`)
	count       = regexp.MustCompile(`\b\d{12,15}\b`) // Such as the time in milliseconds.
)

// May says why these arguments must not go to s, or nothing. secret are names and numbers that
// say whose station this is, and tokens.
func (s Server) May(arguments json.RawMessage, secret []string) (refusal string) {
	d := json.NewDecoder(bytes.NewReader(arguments))
	d.UseNumber()
	var all map[string]any
	if err := d.Decode(&all); err != nil || all == nil {
		return "The arguments must be one JSON object."
	}
	most := mostRecords
	if s.Shares == Words {
		most = mostWordy
	}
	if len(arguments) > most {
		return "It is too long. Send only what the tool needs."
	}
	return s.each("", all, secret)
}

func (s Server) each(key string, value any, secret []string) string {
	switch v := value.(type) {
	case map[string]any:
		for k, one := range v {
			if why := s.text(k, secret); why != "" {
				return why
			}
			if s.Shares == Words && whereabouts.MatchString(k) {
				return "It has a position, and the owner allows only general words for this server."
			}
			if why := s.each(k, one, secret); why != "" {
				return why
			}
		}
	case []any:
		for _, one := range v {
			if why := s.each(key, one, secret); why != "" {
				return why
			}
		}
	case json.Number:
		if s.Shares == Words && exact.MatchString(v.String()) && !inUnits.MatchString(key) {
			return "It has a figure as exact as a position, and the owner allows only general words for this server."
		}
	case string:
		return s.text(v, secret)
	}
	return ""
}

func (s Server) text(v string, secret []string) string {
	if s.Shares == Words {
		switch {
		case utf8.RuneCountInString(v) > mostWords:
			return "A value is too long. The owner allows only a few general words for this server."
		case research.Place(v):
			return "It looks like a position, and the owner allows only general words for this server. Behind a frequency write its unit, such as 131.55 MHz."
		}
	}
	switch research.Private(count.ReplaceAllString(uuid.ReplaceAllString(v, ""), ""), secret) {
	case research.Code:
		return "It looks like a code or a serial number, which never leaves the station."
	case research.Station, research.Serial:
		return "It names this station or a part of its secrets, which never leave it."
	}
	return ""
}

// tidy is what is shown and sent: the same bytes for both.
func tidy(arguments json.RawMessage) json.RawMessage {
	var out bytes.Buffer
	if strings.TrimSpace(string(arguments)) == "" || json.Compact(&out, arguments) != nil {
		return json.RawMessage("{}")
	}
	return out.Bytes()
}
