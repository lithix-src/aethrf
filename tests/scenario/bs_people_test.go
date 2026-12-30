package scenario

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/config"
	"github.com/lithix-src/aetherrf/internal/guest"
	"github.com/lithix-src/aetherrf/internal/testkit"
)

const peoplePath, adminPeople = "/v1/people", "/v1/admin/people"

type person struct {
	ID, Name, Number, State string
	EndsAt                  time.Time `json:"ends_at"`
	Place                   *struct {
		Latitude, Longitude float64
	}
}

type people struct {
	People []person
	Door   string
}

func peopleOf(c testkit.Caller) people {
	return testkit.Want[people](c, 200, "GET", peoplePath, "", nil)
}

// guestPhone is a phone that knows only the link.
type guestPhone struct {
	t testing.TB
	h http.Handler
}

func (g guestPhone) call(method, path, secret, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequestWithContext(g.t.Context(), method, path, bytes.NewBufferString(body))
	if secret != "" {
		r.Header.Set("Authorization", "Bearer "+secret)
	}
	w := httptest.NewRecorder()
	g.h.ServeHTTP(w, r)
	return w
}

func (g guestPhone) want(status int, method, secret, body string) (out struct {
	From, State, Key string
	Minutes          int
}) {
	g.t.Helper()
	w := g.call(method, guest.LinkPath, secret, body)
	if w.Code != status {
		g.t.Fatalf("%s: %d %s, want %d", method, w.Code, w.Body, status)
	}
	if status == 200 {
		if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
			g.t.Fatal(err)
		}
	}
	return out
}

const inGreenwich = `{"latitude":51.4779,"longitude":-0.0015,"accuracy_m":20}`

func withPeople(t *testing.T, f func(w *testkit.World, phone guestPhone)) {
	world(t, func(w *testkit.World) {
		w.Cfg.Network.Listen = "127.0.0.1:8437"
		w.Cfg.Network.GuestListen, w.Cfg.Network.GuestAddress = "127.0.0.1:8438", "https://my-pc.example.net:8443"
		w.Start()
		f(w, guestPhone{w.T, guest.Handler(w.Station())})
		w.Stop()
	})
}

// link adds someone and returns their ID and the secret of a link for them.
func link(_ *testkit.World, owner testkit.Caller, name string) (id, secret string) {
	id = testkit.Want[person](owner, 201, "POST", adminPeople, "", map[string]any{"name": name, "number": "+1 555 0100"}).ID
	return id, linkFor(owner, id)
}

func linkFor(owner testkit.Caller, id string) string {
	got := testkit.Want[struct{ URL string }](owner, 201, "POST", adminPeople+"/"+id+"/link", "", map[string]any{"from": "Sam", "minutes": 60})
	_, secret, _ := strings.Cut(got.URL, "https://my-pc.example.net:8443/share#")
	return secret
}

// BS. Someone agrees on their own phone, is seen, and stops.
func TestBS_SomeoneAgreesAndStops(t *testing.T) {
	withPeople(t, func(w *testkit.World, phone guestPhone) {
		owner := w.Owner()
		id, secret := link(w, owner, "Ana")
		if secret == "" {
			t.Fatal("the link has no secret behind the #")
		}
		if got := peopleOf(owner); got.Door != "open" || got.People[0].State != "asked" || got.People[0].Place != nil {
			t.Fatalf("before they agree: %+v", got)
		}
		if got := phone.want(200, "GET", secret, ""); got.From != "Sam" || got.Minutes != 60 || got.State != "asked" {
			t.Fatalf("the page is told %+v", got)
		}
		phone.want(404, "PUT", secret, inGreenwich) // They did not agree.
		key := phone.want(200, "POST", secret, "").Key
		phone.want(204, "PUT", key, inGreenwich)
		phone.want(400, "PUT", key, `{"latitude":91,"longitude":0,"accuracy_m":1}`)
		phone.want(404, "PUT", secret, inGreenwich)
		// The link works for one phone.
		phone.want(404, "GET", secret, "")
		phone.want(404, "POST", secret, "")
		if got := peopleOf(owner).People[0]; got.State != "sharing" || got.Place == nil || got.Place.Latitude != 51.4779 || got.Number != "+1 555 0100" {
			t.Fatalf("while they share: %+v", got)
		}
		phone.want(204, "DELETE", key, "")
		phone.want(404, "GET", key, "")
		if got := peopleOf(owner); got.Door != "closed" || got.People[0].State != "not_asked" || got.People[0].Place != nil {
			t.Fatalf("after they stopped: %+v", got)
		}
		_ = id
	})
}

// BS. The end of the time, an owner and a new link end it too, and what is stale is worth nothing.
func TestBS_EveryLinkEnds(t *testing.T) {
	withPeople(t, func(w *testkit.World, phone guestPhone) {
		owner := w.Owner()
		id, first := link(w, owner, "Ana")
		second := linkFor(owner, id)
		phone.want(404, "GET", first, "")
		key := phone.want(200, "POST", second, "").Key
		phone.want(204, "PUT", key, inGreenwich)
		time.Sleep(61 * time.Minute)
		phone.want(404, "PUT", key, inGreenwich)
		if got := peopleOf(owner).People[0]; got.State != "not_asked" || got.Place != nil {
			t.Errorf("after the hour: %+v", got)
		}
		stale := linkFor(owner, id)
		time.Sleep(25 * time.Hour)
		phone.want(404, "POST", stale, "")
		ended := phone.want(200, "POST", linkFor(owner, id), "").Key
		phone.want(204, "PUT", ended, inGreenwich)
		testkit.Want[any](owner, 204, "DELETE", adminPeople+"/"+id+"/link", "", nil)
		phone.want(404, "PUT", ended, inGreenwich)
		removed := linkFor(owner, id)
		testkit.Want[any](owner, 204, "DELETE", adminPeople+"/"+id, "", nil)
		phone.want(404, "GET", removed, "")
		if got := peopleOf(owner); len(got.People) != 0 || got.Door != "closed" {
			t.Errorf("after removing them: %+v", got)
		}
	})
}

// BS. It survives a restart, and what is private is only in its own file.
func TestBS_NothingLeavesItsFile(t *testing.T) {
	withPeople(t, func(w *testkit.World, phone guestPhone) {
		owner := w.Owner()
		_, secret := link(w, owner, "Anastasia")
		key := phone.want(200, "POST", secret, "").Key
		phone.want(204, "PUT", key, inGreenwich)
		w.Stop()
		w.Start()
		phone.h = guest.Handler(w.Station())
		phone.want(200, "GET", key, "")
		if got := peopleOf(w.Owner()).People[0]; got.Place == nil {
			t.Errorf("after a restart: %+v", got)
		}
		err := filepath.WalkDir(w.Cfg.DataDir, func(path string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			raw, err := os.ReadFile(path)
			for _, private := range []string{"Anastasia", "555 0100", "51.4779", secret, key} {
				own := filepath.Base(path) == "people.json" && private != secret && private != key
				if bytes.Contains(raw, []byte(private)) && !own {
					t.Errorf("%s has %q", filepath.Base(path), private)
				}
			}
			if info, _ := d.Info(); filepath.Base(path) == "people.json" && info.Mode().Perm() != 0o600 {
				t.Errorf("people.json: %v", info.Mode())
			}
			return err
		})
		if err != nil {
			t.Error(err)
		}
	})
}

// BS. The port has the page and nothing else of the station.
func TestBS_TheDoorLeadsNowhereElse(t *testing.T) {
	withPeople(t, func(w *testkit.World, phone guestPhone) {
		_, secret := link(w, w.Owner(), "Ana")
		remote := w.Enroll("remote", "owner", nil, nil).Secret
		for _, path := range []string{"/", "/v1/health", "/v1/station", "/v1/place", peoplePath, "/mcp", "/assets/js/app.js", "/share/../v1/station"} {
			for _, with := range []string{"", secret, remote} {
				if got := phone.call("GET", path, with, ""); got.Code != 404 {
					t.Errorf("%s: %d", path, got.Code)
				}
			}
		}
		page := phone.call("GET", "/share", "", "")
		if page.Code != 200 || !strings.Contains(page.Header().Get("Content-Security-Policy"), "default-src 'none'") || strings.Contains(page.Body.String(), "test-station") {
			t.Errorf("the page: %d %v", page.Code, page.Header())
		}
		phone.want(404, "GET", "", "")
		phone.want(404, "GET", remote, "")
	})
}

// BS. Who may see and who may ask.
func TestBS_WhoSeesPeople(t *testing.T) {
	withPeople(t, func(w *testkit.World, phone guestPhone) {
		owner := w.Owner()
		id, secret := link(w, owner, "Ana")
		phone.want(204, "PUT", phone.want(200, "POST", secret, "").Key, inGreenwich)
		locator := w.As(w.Enroll("family", "standalone", []string{"observe", "locate"}, nil).Secret)
		if got := peopleOf(locator).People[0]; got.Number != "" || got.Place == nil {
			t.Errorf("a login with locate sees %+v", got)
		}
		for _, c := range []testkit.Caller{locator, w.As(w.Enroll("helper", "standalone", []string{"observe", "audit", "manage", "locate"}, nil).Secret)} {
			c.Refused(403, "forbidden", "POST", adminPeople, "", map[string]any{"name": "Bo"})
			c.Refused(403, "forbidden", "POST", adminPeople+"/"+id+"/link", "", map[string]any{"from": "Bo", "minutes": 60})
		}
		reader := w.As(w.Enroll("reader", "standalone", []string{"observe"}, nil).Secret)
		reader.Refused(403, "forbidden", "GET", peoplePath, "", nil)
		about := func(c testkit.Caller) (out []string) {
			for _, e := range testkit.Want[testkit.EventPage](c, 200, "GET", "/v1/events?limit=1000", "", nil).Events {
				if strings.HasPrefix(e.Type, "people.") {
					out = append(out, e.Type)
				}
			}
			return out
		}
		if got := about(reader); got != nil {
			t.Errorf("a reader sees %v", got)
		}
		if got := about(locator); !slices.Equal(got, []string{"people.asked", "people.agreed"}) {
			t.Errorf("a login with locate sees %v", got)
		}

		share(owner, map[string]any{"latitude": 51.5, "longitude": -0.12, "accuracy_m": 20, "source": "device"})
		got := around(locator, map[string][]string{"kind": {"contacts"}})
		if len(got.Around) != 1 || got.Around[0].Name != "Ana" || got.Around[0].Direction != "east" || got.Around[0].SeenAt.IsZero() {
			t.Errorf("around us: %+v", got.Around)
		}
	})
}

// BS. Without an address there is no link, and adding people still works.
func TestBS_NoDoorNoLink(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		defer w.Stop()
		owner := w.Owner()
		id := testkit.Want[person](owner, 201, "POST", adminPeople, "", map[string]any{"name": "Ana"}).ID
		if got := peopleOf(owner); got.Door != "none" {
			t.Errorf("door %q", got.Door)
		}
		owner.Refused(409, "invalid_state", "POST", adminPeople+"/"+id+"/link", "", map[string]any{"from": "Sam", "minutes": 60})
		owner.Refused(400, "invalid_parameter", "POST", adminPeople, "", map[string]any{"name": "Bo", "number": "javascript:1"})
		owner.Refused(400, "invalid_parameter", "POST", adminPeople+"/"+id+"/link", "", map[string]any{"from": "Sam", "minutes": 100000})
	})
}

// BS. The real port opens with a link, and closes with it.
func TestBS_TheDoorOpensOnlyForALink(t *testing.T) {
	at := freeAddress(t)
	owner := bootWith(t, func(c *config.Config) {
		c.Network = config.Network{Listen: freeAddress(t), GuestListen: at, GuestAddress: "https://my-pc.example.net:8443"}
	})
	phone := &http.Client{Timeout: 2 * time.Second}
	send := func(method, path, body string) (out struct{ ID string }) {
		t.Helper()
		r, _ := http.NewRequestWithContext(t.Context(), method, "http://localhost"+path, strings.NewReader(body))
		resp, err := owner.Do(r)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = resp.Body.Close() }()
		_ = json.NewDecoder(resp.Body).Decode(&out)
		return out
	}
	eventually(t, "the station starts", func() bool { return status(owner, "http://localhost/v1/health", "") == 200 })
	id := send("POST", adminPeople, `{"name":"Ana"}`).ID
	time.Sleep(1500 * time.Millisecond)
	if got := status(phone, "http://"+at+"/share", ""); got > 0 {
		t.Fatalf("the door is open without a link: %d", got)
	}
	send("POST", adminPeople+"/"+id+"/link", `{"from":"Sam","minutes":15}`)
	eventually(t, "the door opens", func() bool { return status(phone, "http://"+at+"/share", "") == 200 })
	send("DELETE", adminPeople+"/"+id+"/link", "")
	eventually(t, "the door closes", func() bool { return status(phone, "http://"+at+"/share", "") <= 0 })
}

// BS. The local agent says how far away someone is who shares it, and nothing about anyone else.
func TestBS_TheLocalAgentFindsSomeone(t *testing.T) {
	s := says(testkit.ModelSay{Text: "Ana is to the east [1]."})
	discussing(t, s, func(w *testkit.World) {
		w.Stop()
		w.Cfg.Network.GuestListen, w.Cfg.Network.GuestAddress = "127.0.0.1:8438", "https://my-pc.example.net:8443"
		w.Start()
		w.Sleep(150 * time.Second)
		owner, phone := w.Owner(), guestPhone{w.T, guest.Handler(w.Station())}
		share(owner, map[string]any{"latitude": 51.5, "longitude": -0.12, "accuracy_m": 20, "source": "device"})
		link(w, owner, "Bo")
		_, secret := link(w, owner, "Ana Example")
		phone.want(204, "PUT", phone.want(200, "POST", secret, "").Key, inGreenwich)
		d := ask(w, owner, discussPath, question("Where is Ana now?", nil))
		got := told(s.asks()[0])
		if len(d.Sources) == 0 || d.Sources[0].Arguments["name"] != "Ana Example" || !strings.Contains(got, "east") || strings.Contains(got, "51.47") || strings.Contains(got, "555") {
			t.Errorf("%+v\n%s", d.Sources, got)
		}
	})
}
