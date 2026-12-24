package scenario

import (
	"slices"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/config"
	"github.com/lithix-src/aetherrf/internal/testkit"
)

type me struct {
	Kind             string
	Name             string
	Local            bool
	ClientID         string `json:"client_id"`
	RunID            string `json:"run_id"`
	Scopes, Profiles []string
}

func whoami(c testkit.Caller) me { return testkit.Want[me](c, 200, "GET", "/v1/me", "", nil) }

func TestUI_ACallerCanAskWhoItIs(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		defer w.Stop()
		if m := whoami(w.Owner()); m.Kind != "owner" || !m.Local || len(m.Scopes) != 6 || !slices.Equal(m.Profiles, []string{"fm_baseline"}) {
			t.Errorf("socket owner %+v", m)
		}
		if m := whoami(w.As(w.Enroll("desk", "owner", nil, nil).Secret)); m.Kind != "owner" || m.Local || m.Name != "desk" || len(m.Scopes) != 6 {
			t.Errorf("remote owner %+v", m)
		}
		viewer := w.Enroll("viewer", "standalone", []string{"observe"}, nil)
		if m := whoami(w.As(viewer.Secret)); m.ClientID != viewer.ID || !slices.Equal(m.Scopes, []string{"observe"}) || len(m.Profiles) != 0 {
			t.Errorf("viewer %+v", m)
		}
		_, broker := w.Broker("agents")
		if m := whoami(w.As(broker.Mint("mint-0001", testkit.ForRun("r1", "observe")).Token)); m.Kind != "agent" || m.RunID != "r1" || m.Name != "" {
			t.Errorf("agent %+v", m)
		}
	})
}

func TestUI_GrantsAreListedUsableFirst(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		defer w.Stop()
		_, broker := w.Broker("agents")
		over := broker.Mint("mint-over", testkit.ForRun("over", "observe"))
		testkit.Want[any](broker, 200, "POST", "/v1/grants/"+over.ID+"/revoke", "", nil)
		short := testkit.ForRun("short", "observe")
		short.TTL = 60
		broker.Mint("mint-short", short)
		broker.Mint("mint-long", testkit.ForRun("long", "submit"))
		runs := func(query string) (out []string) {
			for _, g := range testkit.Want[struct{ Grants []testkit.Grant }](w.Owner(), 200, "GET", "/v1/admin/grants"+query, "", nil).Grants {
				if g.Token != "" {
					t.Error("a listed grant shows its token")
				}
				out = append(out, g.RunID+" "+g.State)
			}
			return out
		}
		if got := runs(""); !slices.Equal(got, []string{"long active", "short active", "over revoked"}) {
			t.Errorf("grants %v", got)
		}
		w.Sleep(2 * time.Minute)
		if got := runs("?limit=2"); len(got) != 2 || got[0] != "long active" {
			t.Errorf("grants later %v", got)
		}
	})
}

func recipe(lna int) map[string]any {
	return map[string]any{
		"title": "Close look", "class": "spectrum_sweep", "max_duration_seconds": 20,
		"spectrum_sweep": map[string]any{
			"start_hz": 97_000_000, "stop_hz": 100_000_000, "bin_width_hz": 25_000, "sweeps": 4,
			"gains": map[string]any{"lna_gain_db": lna, "vga_gain_db": 20, "amp_enabled": false, "bias_tee_enabled": false},
		},
	}
}

type listed struct{ ID, Title, Source string }

func recipes(w *testkit.World) []listed {
	return testkit.Get[struct{ Profiles []listed }](w, "/v1/profiles", nil).Profiles
}

func TestUI_CustomRecipeWorksLikeAnyOther(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		defer func() { w.Stop() }()
		owner := w.Owner()
		const path = "/v1/admin/profiles/close_look"
		if p := testkit.Want[listed](owner, 200, "PUT", path, "", recipe(16)); p.Source != "api" {
			t.Errorf("saved %+v", p)
		}
		w.Stop()
		w.Start()
		if got := recipes(w); !slices.Equal(got, []listed{{"fm_baseline", "FM baseline", "config"}, {"close_look", "Close look", "api"}}) {
			t.Fatalf("after a restart: %+v", got)
		}
		j := owner.Submit("close-0001", testkit.Scan{ProfileID: "close_look", StartWithin: 60})
		w.Sleep(20 * time.Second)
		if j = owner.Job(j.ID); j.State != "succeeded" {
			t.Fatalf("job %+v", j)
		}
		if o := w.Observations()[0]; o.Profile.ID != "close_look" || o.ConfigSource != "profile_default" {
			t.Errorf("observation %+v", o)
		}
		testkit.Want[listed](owner, 200, "PUT", path, "", recipe(24))
		if code, _ := owner.Call("DELETE", path, "", nil); code != 204 {
			t.Errorf("delete answered %d", code)
		}
		owner.Refused(404, "not_found", "DELETE", path, "", nil)
		if len(recipes(w)) != 1 || len(w.Events("recipe.saved")) != 2 || len(w.Events("recipe.removed")) != 1 {
			t.Errorf("recipes %+v events %+v", recipes(w), w.Events())
		}
		if o := w.Observations(); len(o) != 1 || o[0].Profile.ID != "close_look" {
			t.Error("removing a recipe removed history")
		}
	})
}

func TestUI_ARecipeInUseDoesNotChange(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		defer w.Stop()
		owner := w.Owner()
		const path, dutyPath = "/v1/admin/profiles/close_look", "/v1/admin/duties/close"
		owner.Refused(409, "invalid_state", "PUT", "/v1/admin/profiles/fm_baseline", "", recipe(16))
		owner.Refused(409, "invalid_state", "DELETE", "/v1/admin/profiles/fm_baseline", "", nil)

		testkit.Want[any](owner, 200, "PUT", path, "", recipe(16))
		testkit.Want[any](owner, 200, "PUT", dutyPath, "", map[string]any{"profile_id": "close_look", "cadence_seconds": 600})
		owner.Refused(409, "invalid_state", "PUT", path, "", recipe(24))
		owner.Refused(409, "invalid_state", "DELETE", path, "", nil)
		testkit.Want[any](owner, 200, "PUT", path, "", recipe(16)) // The same again is not a change.
		if code, _ := owner.Call("DELETE", dutyPath, "", nil); code != 204 {
			t.Fatalf("delete duty: %d", code)
		}
		w.Sleep(20 * time.Second)

		w.Rx.Took = 25 * time.Second
		w.Sleep(time.Minute - 15*time.Second) // The FM duty is running now.
		owner.Submit("waiting-1", testkit.Scan{ProfileID: "close_look", StartWithin: 600})
		owner.Refused(409, "invalid_state", "PUT", path, "", recipe(24))
	})
}

func TestUI_ImpossibleRecipesAreRefused(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		defer w.Stop()
		bad := recipe(16)
		bad["max_duration_seconds"] = 0
		extra := recipe(16)
		extra["id"] = "other"
		for name, body := range map[string]any{"gain between steps": recipe(17), "no time": bad, "unknown field": extra, "empty": map[string]any{}} {
			if code, _ := w.Owner().Call("PUT", "/v1/admin/profiles/x", "", body); code != 400 {
				t.Errorf("%s: %d, want 400", name, code)
			}
		}
	})
}

func TestUI_TheConfigWinsOverACustomRecipe(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		testkit.Want[any](w.Owner(), 200, "PUT", "/v1/admin/profiles/close_look", "", recipe(16))
		w.Stop()
		w.Cfg.Profiles = append(w.Cfg.Profiles, testkit.FM("close_look"))
		w.Start()
		defer w.Stop()
		if got := recipes(w); len(got) != 2 || got[1].Source != "config" || got[1].Title != "FM baseline" {
			t.Errorf("recipes %+v", got)
		}
	})
}

func TestUI_AdvancedControlsAreOffUntilSomeoneTurnsThemOn(t *testing.T) {
	world(t, func(w *testkit.World) {
		shown := func() bool {
			return testkit.Get[struct {
				UI struct {
					Advanced bool `json:"advanced_rf_controls"`
				}
			}](w, "/v1/admin/configuration", nil).UI.Advanced
		}
		w.Start()
		if shown() {
			t.Error("on by default")
		}
		reader := w.As(w.Enroll("reader", "standalone", []string{"observe"}, nil).Secret)
		on := map[string]bool{"advanced_rf_controls": true}
		reader.Refused(403, "forbidden", "PUT", "/v1/admin/ui-settings", "", on)
		testkit.Want[any](w.Owner(), 200, "PUT", "/v1/admin/ui-settings", "", on)
		w.Stop()
		w.Start()
		if !shown() {
			t.Error("forgotten after a restart")
		}
		w.Stop()
		// An edit to the config is newer than the API's change.
		w.Cfg.UI = config.UI{AdvancedRFControls: true}
		w.Start()
		testkit.Want[any](w.Owner(), 200, "PUT", "/v1/admin/ui-settings", "", map[string]bool{"advanced_rf_controls": false})
		if shown() {
			t.Error("still on after it was turned off")
		}
		w.Stop()
		w.Cfg.UI = config.UI{}
		w.Start()
		defer w.Stop()
		if shown() {
			t.Error("on again")
		}
	})
}
