package logs

import (
	"net/url"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

const mostText = 500 // Characters of one field.

var (
	address = regexp.MustCompile(`[a-zA-Z][a-zA-Z0-9+.-]*://[^\s"'<>]+`)
	removed = []struct {
		what *regexp.Regexp
		by   string
	}{
		{regexp.MustCompile(`\brf[a-z]_[a-z0-9]{8,}`), "[secret]"}, // The station's own logins and grants.
		{regexp.MustCompile(`(?i)\b(bearer|basic)\s+[^\s"',;]+`), "[secret]"},
		{regexp.MustCompile(`(?i)\b(key|token|secret|password|passwd|sign-in)(["']?\s*[=:]\s*["']?)[^\s"',;&]+`), "$1$2[secret]"},
		{regexp.MustCompile(`\bsk-[A-Za-z0-9_-]{8,}`), "[secret]"}, // Keys of model servers.
		{regexp.MustCompile(`(/home|/Users|\\Users)([/\\])[^/\\\s:"']+`), "$1$2[name]"},
		{regexp.MustCompile(`-?\d{1,3}\.\d{4,}°?\s*[NS]?\s*[,;/ ]\s*-?\d{1,3}\.\d{4,}`), "[place]"},
		{regexp.MustCompile(`\b(0x)?[0-9a-fA-F]{16,}\b`), "[number]"}, // Serials of boards, and codes.
	}
)

// Clean takes out of a text what must not be in the log: secrets, serial numbers, codes,
// places and names of people's directories. It also makes one line of it, so that nobody can
// write a false entry. It is the second line of defense: do not log such things at all.
func Clean(s string) string {
	if s == "" {
		return s
	}
	s = strings.Join(strings.FieldsFunc(strings.ToValidUTF8(s, "?"), func(r rune) bool {
		return unicode.IsControl(r) || unicode.IsSpace(r) || unicode.Is(unicode.Cf, r)
	}), " ")
	s = address.ReplaceAllStringFunc(s, func(one string) string {
		u, err := url.Parse(one)
		if err != nil || u.Host == "" {
			return "[address]"
		}
		return u.Scheme + "://" + u.Host + u.EscapedPath()
	})
	for _, r := range removed {
		s = r.what.ReplaceAllString(s, r.by)
	}
	if text := []rune(s); len(text) > mostText {
		s = string(text[:mostText]) + "…"
	}
	return s
}

// without takes the word out of s, wherever it is not a part of a longer one.
func without(s, word string) string {
	if word == "" {
		return s
	}
	inWord := func(r rune) bool { return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) }
	var out strings.Builder
	for {
		i := strings.Index(s, word)
		if i < 0 {
			return out.String() + s
		}
		before, _ := utf8.DecodeLastRuneInString(out.String() + s[:i])
		after, _ := utf8.DecodeRuneInString(s[i+len(word):])
		out.WriteString(s[:i])
		if inWord(before) || inWord(after) {
			out.WriteString(word)
		} else {
			out.WriteString("[number]")
		}
		s = s[i+len(word):]
	}
}
