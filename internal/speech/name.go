package speech

import (
	"regexp"
	"slices"
	"strings"
)

// Named is the ID of the wake word that is the name of the station's agent.
const Named = "name"

var (
	aWord    = regexp.MustCompile(`[A-Za-z']+`)
	greeting = []string{"hey", "hi", "hello", "okay", "ok", "um", "uh", "oh", "ah", "and",
		"hay", "kay", "pay", "okie"} // What it makes of “hey” and “okay”.
)

// called returns where a text goes on after the name, or -1 if it does not begin with it. A program
// that writes down speech does not know how a name is spelled. So what sounds alike counts too.
func called(name, text string) int {
	words := aWord.FindAllStringIndex(text, 6)
	if len(words) == 0 || strings.Trim(text[:words[0][0]], ` ,.“"'`) != "" {
		return -1
	}
	if len(words) > 1 && slices.Contains(greeting, strings.ToLower(text[words[0][0]:words[0][1]])) && !alike(name, text[words[0][0]:words[0][1]]) {
		words = words[1:]
	}
	parts := len(strings.Fields(name))
	for _, n := range []int{parts, parts + 1} {
		if n > len(words) {
			break
		}
		at := words[n-1][1]
		// It may write one word as two, such as “mark coney”. But “Mark, on Sunday” is none.
		if n > parts && everyday(strings.ToLower(text[words[n-1][0]:at])) {
			break
		}
		if alike(name, text[words[0][0]:at]) {
			for at < len(text) && strings.ContainsRune(" ,.!?:;-", rune(text[at])) {
				at++
			}
			return at
		}
	}
	return -1
}

func alike(name, heard string) bool {
	a, b := letters(name), letters(heard)
	if a == b {
		return true
	}
	if everyday(strings.ToLower(heard)) {
		return false
	}
	return len(sounds(a)) > 2 && sounds(a) == sounds(b) && apart(a, b) <= 1+len(a)/4+strings.Count(strings.TrimSpace(heard), " ")
}

func letters(s string) string {
	return strings.Map(func(r rune) rune {
		if r < 'a' || r > 'z' {
			return -1
		}
		return r
	}, strings.ToLower(s))
}

var alikeLetters = strings.NewReplacer("ph", "f", "ck", "k", "th", "0", "sh", "j", "ch", "j", "x", "ks", "q", "k", "z", "s", "ce", "se", "ci", "si", "cy", "sy", "c", "k", "dg", "j", "gh", "")

// sounds keeps the consonants of a word as they sound, and whether it begins with a vowel.
func sounds(s string) string {
	var out []byte
	for i, r := range []byte(alikeLetters.Replace(s)) {
		if strings.IndexByte("aeiouywh", r) >= 0 {
			if i > 0 || r == 'w' || r == 'h' {
				continue
			}
			r = 'a'
		}
		if len(out) == 0 || out[len(out)-1] != r {
			out = append(out, r)
		}
	}
	return string(out)
}

// apart counts the letters that differ.
func apart(a, b string) int {
	row := make([]int, len(b)+1)
	for j := range row {
		row[j] = j
	}
	for i := range len(a) {
		before := row[0]
		row[0] = i + 1
		for j := range len(b) {
			cost := before
			if a[i] != b[j] {
				cost = 1 + min(before, row[j], row[j+1])
			}
			before, row[j+1] = row[j+1], cost
		}
	}
	return row[len(b)]
}

// Request returns what someone wants who called the agent by its name first, and otherwise the text.
func Request(name, text string) string {
	if at := called(name, text); at > 0 && at < len(text) {
		return text[at:]
	}
	return text
}

// everyday says whether many sentences begin with the word, or another device listens to it.
func everyday(word string) bool { return slices.Contains(begins, word) }

var begins = strings.Fields(`a about after again ah all alright also always am an and another any anybody anyone anything are as ask at
	away baby back bad be because been before being best better big both boy boys bring but by bye call can check close come cool could
	dad day dear did dinner do does dog done don't down dude each eat either else even ever every everybody everyone everything
	excuse far feel find fine first five food for four friday from fun game get girl give go god going gone good got great guess guys had
	half happy hard has have he hear heard hello help her here hey hi him his hold home honey hot how hurry hurt hurts i if in into is it
	it's just keep kids know last later leave left let let's like listen little live long look lord lots love lunch ma'am make man many
	map maria mark mary may maybe me mean mine miss mister mom monday money more morning most mother mr mrs much music must my need never
	new news next nice night no nobody none nope not nothing now of off oh ok okay old on once one only open or other our out over
	people perfect phone pick plane play please pretty put quick quiet quite radio rain ready really remember right run same saturday say
	scan see send seven she ship should show since sir sit six so some somebody someone something soon sorry sound speak start station
	stay still stop sunday sure take talk tell ten than thank thanks that that's the their them then there these they thing think
	this those three thursday time to today together tomorrow tonight too try tuesday turn two uh um under until up us very wait
	wake wanna want was watch water we weather wednesday well were what what's when where which while who whose why will wish with
	without women work would wow wrong yeah yep yes yesterday yet you your
	alexa amazon assistant bixby claude computer cortana echo gemini google jarvis siri ziggy`)
