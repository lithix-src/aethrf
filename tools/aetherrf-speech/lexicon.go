package main

import (
	"bufio"
	"os"
	"strings"
	"unicode"
)

// lexicon has the words that the voices can speak. They leave out every other word without a
// sound, so those are taken apart into words that they know, or spelled.
type lexicon struct{ words map[string]bool }

func readLexicon(path string) (*lexicon, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	l := &lexicon{map[string]bool{}}
	lines := bufio.NewScanner(f)
	lines.Buffer(nil, 1<<20)
	for lines.Scan() {
		word, _, ok := strings.Cut(lines.Text(), " || ") // Of the quick voice, where a line may have several words.
		if !ok {
			word, _, ok = strings.Cut(lines.Text(), " ")
		}
		if ok && !strings.Contains(word, " ") {
			l.words[word] = true
		}
	}
	return l, lines.Err()
}

// known writes a text with words of the list only.
func (l *lexicon) known(text string) string {
	var out, word strings.Builder
	end := func() {
		if word.Len() > 0 {
			out.WriteString(l.word(word.String()))
			word.Reset()
		}
	}
	for _, r := range text {
		switch {
		case unicode.IsLetter(r) || r == '\'':
			word.WriteRune(r)
		case r == '-':
			end()
			out.WriteRune(' ')
		default:
			end()
			out.WriteRune(r)
		}
	}
	end()
	return out.String()
}

func (l *lexicon) word(w string) string {
	w = strings.Trim(w, "'")
	low := strings.ToLower(w)
	if w == "" || l.words[low] {
		return w
	}
	if s, ok := strings.CutSuffix(low, "'s"); ok && l.words[s] {
		return s + "s"
	}
	if parts := l.split(low, 3); parts != nil {
		return strings.Join(parts, " ")
	}
	return strings.Join(strings.Split(strings.ToUpper(strings.ReplaceAll(w, "'", "")), ""), " ")
}

// split finds up to `most` known words of 3 letters or more that make up w, the longest first.
func (l *lexicon) split(w string, most int) []string {
	if l.words[w] {
		return []string{w}
	}
	if most < 2 {
		return nil
	}
	for n := len(w) - 3; n >= 3; n-- {
		if l.words[w[:n]] {
			if rest := l.split(w[n:], most-1); rest != nil {
				return append([]string{w[:n]}, rest...)
			}
		}
	}
	return nil
}
