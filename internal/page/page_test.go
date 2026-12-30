package page

import (
	"os"
	"regexp"
	"slices"
	"testing"
)

// The page and this table know the same screens, by the same titles.
func TestThePageHasTheseScreens(t *testing.T) {
	raw, err := os.ReadFile("../ui/static/js/app.js")
	if err != nil {
		t.Fatal(err)
	}
	all := string(raw)
	var there []string
	for _, m := range regexp.MustCompile(`\['([a-z]+)', '([A-Z][a-z]+)', '[a-z]+'\]`).FindAllStringSubmatch(all, -1) {
		there = append(there, m[1])
		if s, ok := Of(m[1]); !ok || s.Title != m[2] {
			t.Errorf("the page calls %s %q, and here it is %+v", m[1], m[2], s)
		}
	}
	names := regexp.MustCompile(`const names = \[\.\.\.menu\.map\(.*?\), (.*?)\];`).FindStringSubmatch(all)
	if len(there) < 10 || names == nil {
		t.Fatalf("app.js looks different: %v %v", there, names)
	}
	for _, m := range regexp.MustCompile(`'(\w+)'`).FindAllStringSubmatch(names[1], -1) {
		there = append(there, m[1])
	}
	for _, s := range Screens {
		if !slices.Contains(there, s.Name) {
			t.Errorf("the page has no screen %s", s.Name)
		}
	}
	if len(there) != len(Screens) {
		t.Errorf("the page has %v", there)
	}
}
