package config

import "strings"

// Places on the internet that the station can search.
const (
	Wikipedia = "wikipedia"
	Brave     = "brave"
)

// Research is what the local agent may search on the internet. Nothing is on by default.
type Research struct {
	Services []string
	// Contact goes with each search, if the owner wants that.
	Contact string
	// BraveToken is empty if there is none, which only keeps Brave off.
	BraveToken Secret
}

func (r Research) validate(fail func(format string, args ...any)) {
	seen := map[string]bool{}
	for _, one := range r.Services {
		if one != Wikipedia && one != Brave || seen[one] {
			fail("research: services can have wikipedia and brave, each once, and not %q", one)
		}
		seen[one] = true
	}
	if len(r.Contact) > 100 || strings.ContainsFunc(r.Contact, func(c rune) bool { return c < ' ' || c > '~' || c == '(' || c == ')' }) {
		fail("research: contact must be a web address or an e-mail address")
	}
}
