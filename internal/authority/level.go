package authority

import "slices"

// Level is a named set of scopes, from least to most.
type Level struct {
	Name   string
	Scopes []Scope // Sorted.
}

// Levels are what an owner can choose with one word. Each contains the one before it.
// The last holds every scope but live, which an owner always gives by name, and is still
// less than an owner.
var Levels = []Level{
	{"read", []Scope{Observe}},
	{"operate", []Scope{Cancel, Observe, Submit}},
	{"manage", []Scope{Audit, Cancel, Manage, Observe, Submit}},
	{"full", []Scope{Audit, Cancel, Manage, Observe, OverrideRFParams, Submit}},
}

// LevelScopes returns the scopes of a level, or false if there is no such level.
func LevelScopes(name string) ([]Scope, bool) {
	for _, l := range Levels {
		if l.Name == name {
			return slices.Clone(l.Scopes), true
		}
	}
	return nil, false
}

// LevelOf names the level that consists of exactly these sorted scopes, or "".
func LevelOf(scopes []Scope) string {
	for _, l := range Levels {
		if slices.Equal(l.Scopes, scopes) {
			return l.Name
		}
	}
	return ""
}
