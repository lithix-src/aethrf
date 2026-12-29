// Package research searches a few places on the internet for the local agent, and only those
// that an owner turned on. Only the words of a search leave the station.
package research

import (
	"encoding/json"
	"errors"
	"html"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"

	"github.com/lithix-src/aetherrf/internal/config"
)

// Service is a place to search.
type Service struct {
	ID, Title string
	// Address is what the station asks, and people is where a person can do the same.
	Address, people string
	NeedsToken      bool
	// Keeps is false if the terms do not allow keeping what was found.
	Keeps bool
	ask   func(query string) string
	read  func(body []byte) ([]Page, error)
}

// Page is one result.
type Page struct {
	Title string `json:"title"`
	URL   string `json:"url"`
	Text  string `json:"text"`
}

const (
	mostPages = 3
	mostText  = 1500 // Characters of one page.
)

// All that are built, in the order of their use. The first ones need no token.
func All() []Service {
	return []Service{
		{
			ID: config.Wikipedia, Title: "Wikipedia", Address: "https://en.wikipedia.org/w/api.php", people: "https://en.wikipedia.org/w/index.php?search=", Keeps: true,
			ask: func(q string) string {
				return url.Values{
					"action": {"query"}, "format": {"json"}, "formatversion": {"2"}, "generator": {"search"}, "gsrsearch": {q}, "gsrlimit": {"3"},
					"prop": {"extracts|info"}, "exintro": {"1"}, "explaintext": {"1"}, "exlimit": {"3"}, "inprop": {"url"},
				}.Encode()
			},
			read: readWikipedia,
		},
		{
			ID: config.Brave, Title: "Brave Search", Address: "https://api.search.brave.com/res/v1/web/search", people: "https://search.brave.com/search?q=", NeedsToken: true,
			ask:  func(q string) string { return url.Values{"q": {q}, "count": {"3"}}.Encode() },
			read: readBrave,
		},
	}
}

// Again is where a person can search for the same.
func (s Service) Again(query string) string { return s.people + url.QueryEscape(query) }

func (s Service) headers(agent string, token config.Secret) http.Header {
	h := http.Header{"User-Agent": {agent}, "Accept": {"application/json"}}
	if s.NeedsToken {
		h.Set("X-Subscription-Token", string(token))
	}
	return h
}

var errOther = errors.New("not the answer of a search")

type article struct {
	Title   string `json:"title"`
	Index   int    `json:"index"`
	Extract string `json:"extract"`
	URL     string `json:"fullurl"`
}

func readWikipedia(body []byte) ([]Page, error) {
	var a struct {
		Complete *json.RawMessage `json:"batchcomplete"`
		Query    struct {
			Pages []article `json:"pages"`
		} `json:"query"`
	}
	if err := json.Unmarshal(body, &a); err != nil || a.Complete == nil && len(a.Query.Pages) == 0 {
		return nil, errors.Join(errOther, err)
	}
	slices.SortStableFunc(a.Query.Pages, func(x, y article) int { return x.Index - y.Index })
	var out []Page
	for _, p := range a.Query.Pages {
		out = append(out, Page{p.Title, p.URL, p.Extract})
	}
	return tidied(out), nil
}

func readBrave(body []byte) ([]Page, error) {
	var a struct {
		Type string `json:"type"`
		Web  struct {
			Results []struct {
				Title       string `json:"title"`
				URL         string `json:"url"`
				Description string `json:"description"`
			} `json:"results"`
		} `json:"web"`
	}
	if err := json.Unmarshal(body, &a); err != nil || a.Type != "search" {
		return nil, errors.Join(errOther, err)
	}
	var out []Page
	for _, p := range a.Web.Results {
		out = append(out, Page{p.Title, p.URL, p.Description})
	}
	return tidied(out), nil
}

var tag = regexp.MustCompile(`<[^<>]*>`)

// tidied leaves plain text, and only what says something.
func tidied(in []Page) (out []Page) {
	plain := func(s string, most int) string {
		r := []rune(strings.Join(strings.Fields(html.UnescapeString(tag.ReplaceAllString(s, ""))), " "))
		return string(r[:min(len(r), most)])
	}
	for _, p := range in {
		p.Title, p.Text = plain(p.Title, 200), plain(p.Text, mostText)
		if u, err := url.Parse(p.URL); err != nil || u.Scheme != "https" && u.Scheme != "http" || len(p.URL) > 500 {
			p.URL = ""
		}
		if p.Text != "" && len(out) < mostPages {
			out = append(out, p)
		}
	}
	return out
}
