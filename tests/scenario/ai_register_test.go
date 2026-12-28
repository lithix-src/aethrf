package scenario

import (
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/radios"
	"github.com/lithix-src/aetherrf/internal/testkit"
)

// AI. A radio has an antenna of its own.
func TestAI_EachRadioHasItsAntenna(t *testing.T) {
	twoRadios(t, func(w *testkit.World, _ *testkit.Receiver) {
		look := testkit.Scan{ProfileID: "find-fm-radio", StartWithin: 60}
		state := func(radio string) (string, string) {
			q := url.Values{"q": {"fm-radio"}}
			if radio != "" {
				q.Set("receiver_id", radio)
			}
			f := testkit.Get[antennaFinder](w, "/v1/finder", q)
			for _, e := range f.Entries {
				if e.ID == "fm-radio" {
					return e.Reception.State, f.Antenna.Name
				}
			}
			t.Fatal("no entry fm-radio")
			return "", ""
		}
		look.ReceiverID = "main"
		w.Owner().Submit("look-0001", look)
		w.Sleep(20 * time.Second)
		if s, _ := state("attic"); s != "not_checked" {
			t.Errorf("attic has not looked, and is %s", s)
		}
		before, _ := state("main")
		body := testkit.RadioRequest(atticBoard, "In the attic")
		body["antenna"] = map[string]any{"name": "Discone"}
		if r := testkit.Want[testkit.RadioState](w.Owner(), 200, "PUT", "/v1/admin/receivers/attic", "", body); r.Antenna.Name != "Discone" || r.Antenna.Assumed {
			t.Errorf("radio %+v", r)
		}
		if after, _ := state("main"); before == "not_checked" || after != before {
			t.Errorf("the antenna of attic changed main from %s to %s", before, after)
		}
		if _, name := state("attic"); name != "Discone" {
			t.Errorf("attic has %s", name)
		}
		if a := w.Radios()[0].Antenna; !a.Assumed {
			t.Errorf("main has %+v", a)
		}
		e := w.Events("antenna.changed")
		if len(e) != 1 || eventData(t, e[0])["receiver_id"] != "attic" {
			t.Errorf("events %+v", e)
		}
		// Another name keeps the antenna.
		if r := w.Register("attic", atticBoard, "Roof"); r.Name != "Roof" || r.Antenna.Name != "Discone" {
			t.Errorf("renamed: %+v", r)
		}
	})
}

// AI. What an ID means never changes, so old records stay true.
func TestAI_AnIDNeverPassesToAnotherRadio(t *testing.T) {
	twoRadios(t, func(w *testkit.World, attic *testkit.Receiver) {
		owner := w.Owner()
		refused := func(code int, id, serial string) {
			t.Helper()
			name := map[int]string{400: "invalid_parameter", 409: "invalid_state"}[code]
			owner.Refused(code, name, "PUT", "/v1/admin/receivers/"+id, "", testkit.RadioRequest(serial, "Other"))
		}
		refused(409, "attic", thirdBoard)
		refused(409, "roof", atticBoard)
		refused(409, "main", thirdBoard)
		refused(400, "roof", "not a serial")
		owner.Refused(409, "invalid_state", "PUT", "/v1/admin/receiver", "", map[string]any{"expected_serial": atticBoard})
		owner.Refused(409, "invalid_state", "DELETE", "/v1/admin/receivers/main", "", nil)
		owner.Refused(404, "not_found", "DELETE", "/v1/admin/receivers/roof", "", nil)

		j := owner.Submit("scan-0001", on("attic"))
		w.Sleep(time.Second)
		owner.Refused(409, "invalid_state", "DELETE", "/v1/admin/receivers/attic", "", nil)
		w.Sleep(10 * time.Second)
		removed := w.Now()
		testkit.Want[any](owner, 204, "DELETE", "/v1/admin/receivers/attic", "", nil)
		w.Sleep(20 * time.Second)
		if r := w.Radios(); len(r) != 1 {
			t.Errorf("radios %+v", r)
		}
		if got := filtered(w, "attic"); len(got) != 1 || got[0].JobID != j.ID {
			t.Errorf("records of a removed radio: %+v", got)
		}
		owner.Refused(400, "invalid_parameter", "POST", "/v1/jobs", "scan-0002", on("attic"))
		refused(409, "attic", thirdBoard)
		w.Register("attic", atticBoard, "Back again")
		w.Sleep(10 * time.Second)
		q := url.Values{"from": {testkit.Stamp(removed)}, "to": {testkit.Stamp(removed.Add(30 * time.Second))}, "receiver_id": {"attic"}}
		wantSegments(t, testkit.Get[testkit.Coverage](w, "/v1/coverage", q),
			seg{"no_record", "receiver_not_registered", 20 * time.Second}, seg{"idle", "", 10 * time.Second})
		types := []string{}
		for _, e := range w.Events("receiver.registered", "receiver.removed") {
			types = append(types, e.Type)
			if d := eventData(t, e); d["receiver_id"] != "attic" || e.ClientID != "owner" {
				t.Errorf("event %+v", e)
			}
		}
		if got := strings.Join(types, " "); got != "receiver.registered receiver.removed receiver.registered" {
			t.Errorf("events %s", got)
		}
		if n := len(attic.Calls()); n != 1 {
			t.Errorf("registering used the radio: %d calls", n)
		}
	})
}

// AI. Looking for radios opens none, and nothing registers itself.
func TestAI_LookingForRadios(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Cfg.Duties = nil
		attic := w.Host.Plug(atticBoard)
		w.Host.PlugOther(radios.Found{Model: "RTL-SDR", Serial: "00000001", USBID: "0bda:2838", Detail: "The station cannot use it yet."})
		w.Start()
		defer w.Stop()
		// Until the first radio is known, the second one could be it.
		w.Owner().Refused(409, "invalid_state", "PUT", "/v1/admin/receivers/attic", "", testkit.RadioRequest(atticBoard, "Attic"))
		w.Owner().Submit("first-0001", fm)
		w.Sleep(10 * time.Second)
		type connected struct {
			Kind, Model, Serial, Detail string
			Usable                      bool
			ReceiverID                  string `json:"receiver_id"`
		}
		look := func() []connected {
			return testkit.Get[struct{ Connected []connected }](w, "/v1/admin/receivers/connected", nil).Connected
		}
		if c := look(); len(c) != 2 || c[0].Serial != atticBoard || !c[0].Usable || c[0].ReceiverID != "" || c[1].Usable || c[1].Kind != "" || c[1].Detail == "" {
			t.Errorf("connected %+v", c)
		}
		if n := len(w.Radios()); n != 1 {
			t.Errorf("%d radios without registering any", n)
		}
		w.Register("attic", atticBoard, "Attic")
		if c := look(); c[0].ReceiverID != "attic" {
			t.Errorf("connected %+v", c)
		}
		if len(attic.Calls()) != 0 || len(w.Rx.Calls()) != 1 {
			t.Error("looking used a radio")
		}
	})
}

// AI. Who may look after the station may register radios. Others cannot.
func TestAI_WhoMayRegister(t *testing.T) {
	twoRadios(t, func(w *testkit.World, _ *testkit.Receiver) {
		manager := w.As(w.Enroll("manager", "standalone", []string{"observe", "audit", "manage"}, []string{"fm_baseline"}).Secret)
		reader := w.As(w.Enroll("reader", "standalone", []string{"observe", "submit"}, []string{"fm_baseline"}).Secret)
		request := testkit.RadioRequest(thirdBoard, "Third")
		reader.Refused(403, "forbidden", "PUT", "/v1/admin/receivers/third", "", request)
		reader.Refused(403, "forbidden", "GET", "/v1/admin/receivers/connected", "", nil)
		testkit.Want[any](reader, 200, "GET", "/v1/receivers", "", nil)
		testkit.Want[testkit.RadioState](manager, 200, "PUT", "/v1/admin/receivers/third", "", request)
		testkit.Want[any](manager, 200, "GET", "/v1/admin/receivers/connected", "", nil)
		if j := reader.Submit("scan-0001", on("attic")); j.ReceiverID != "attic" {
			t.Errorf("job %+v", j)
		}
	})
}

// AI. An estimate is about the radio that would do it.
func TestAI_EstimatesNameTheRadio(t *testing.T) {
	twoRadios(t, func(w *testkit.World, _ *testkit.Receiver) {
		type estimate struct {
			ReceiverID string `json:"receiver_id"`
			Busy       bool   `json:"receiver_busy"`
		}
		ask := func(radio string) estimate {
			q := url.Values{}
			if radio != "" {
				q.Set("receiver_id", radio)
			}
			return testkit.Get[estimate](w, "/v1/profiles/fm_baseline/estimate", q)
		}
		if e := ask(""); e.ReceiverID != "main" || e.Busy {
			t.Errorf("idle: %+v", e)
		}
		w.Owner().Submit("scan-0001", on("main"))
		w.Sleep(time.Second)
		if e := ask(""); e.ReceiverID != "attic" || e.Busy {
			t.Errorf("main is busy: %+v", e)
		}
		if e := ask("main"); e.ReceiverID != "main" || !e.Busy {
			t.Errorf("about main: %+v", e)
		}
		w.Owner().Refused(400, "invalid_parameter", "GET", "/v1/profiles/fm_baseline/estimate?receiver_id=cellar", "", nil)
	})
}

// AI. An agent sees all radios and can choose one.
func TestAI_AnAgentChoosesARadio(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Cfg.Duties, w.Cfg.MCP.Enabled = nil, true
		w.Host.Plug(atticBoard)
		w.Start()
		defer w.Stop()
		type status struct {
			Receivers []struct{ ID, Name, State string }
		}
		_, broker := w.Broker("broker")
		agent := w.Agent(broker.Mint("mint-0001", testkit.ForRun("run-1", "observe", "submit")).Token)
		if s := testkit.Use[status](agent, "aetherrf_get_status", nil); len(s.Receivers) != 0 {
			t.Errorf("one radio needs no list: %+v", s)
		}
		w.Owner().Submit("first-0001", fm)
		w.Sleep(10 * time.Second)
		w.Register("attic", atticBoard, "Attic")
		if s := testkit.Use[status](agent, "aetherrf_get_status", nil); len(s.Receivers) != 2 || s.Receivers[1].ID != "attic" {
			t.Errorf("status %+v", s)
		}
		testkit.Use[any](agent, "aetherrf_submit_scan", map[string]any{"profile_id": "fm_baseline", "receiver_id": "attic", "idempotency_key": "scan-0001"})
		w.Sleep(10 * time.Second)
		if got := filtered(w, "attic"); len(got) != 1 {
			t.Errorf("records of attic: %+v", got)
		}
	})
}

// AI. Everything from before there were several radios belongs to main.
func TestAI_OlderRecordsBelongToMain(t *testing.T) {
	files, err := filepath.Glob(filepath.Join(testkit.Root(), "internal/journal/migrations/000*.sql"))
	if err != nil || len(files) != 9 {
		t.Fatal(files, err)
	}
	world(t, func(w *testkit.World) {
		w.Cfg.Duties = nil
		if err := os.MkdirAll(filepath.Dir(w.JournalPath()), 0o750); err != nil {
			t.Fatal(err)
		}
		for _, f := range files {
			schema, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			if err := w.SQL(string(schema)); err != nil {
				t.Fatal(f, err)
			}
		}
		at := w.Now().Add(-time.Hour)
		err := w.SQL("PRAGMA user_version = "+strconv.Itoa(len(files))+`;
			INSERT INTO station_meta VALUES ('mode', 'hackrf'), ('journal_id', 'old'), ('expected_serial', '`+testkit.Serial+`'), ('first_started_at', ?1);
			INSERT INTO station_sessions (started_at, last_seen_at, ended_at, end_reason, version) VALUES (?1, ?1 + 60000, ?1 + 60000, 'planned_shutdown', 'old');
			INSERT INTO jobs (id, kind, state, profile_id, requested_at, started_at, ended_at, observation_id, client_id)
				VALUES ('job_old', 'commissioned', 'succeeded', 'fm_baseline', ?1, ?1, ?1 + 5000, 'obs_old', 'owner');
			INSERT INTO observations (id, job_id, station_id, hardware_serial, mode, profile_id, profile_json, lna_gain_db, vga_gain_db, amp_enabled, bias_tee_enabled,
				config_source, started_at, ended_at, recorded_at, spectrum_state)
				VALUES ('obs_old', 'job_old', 'test-station', '`+testkit.Serial+`', 'hackrf', 'fm_baseline',
				'{"id":"fm_baseline","class":"spectrum_sweep","max_duration_seconds":30}', 16, 20, 0, 0, 'profile_default', ?1, ?1 + 5000, ?1 + 5000, 'none');
			INSERT INTO coverage_intervals (state, observation_id, started_at, ended_at) VALUES ('observed', 'obs_old', ?1, ?1 + 5000);
			INSERT INTO coverage_intervals (state, reason, started_at, ended_at) VALUES ('hardware_fault', 'device_not_found', ?1 + 5000, ?1 + 60000)`, at.UnixMilli())
		if err != nil {
			t.Fatal(err)
		}
		w.Host.Plug(atticBoard)
		w.Start()
		defer w.Stop()
		if o := testkit.Get[testkit.Observation](w, "/v1/observations/obs_old", nil); o.ReceiverID != "main" || o.ReceiverKind != "hackrf" {
			t.Errorf("old record %+v", o)
		}
		w.Register("attic", atticBoard, "Attic")
		window := func(radio string) testkit.Coverage {
			return testkit.Get[testkit.Coverage](w, "/v1/coverage", url.Values{"from": {testkit.Stamp(at)}, "to": {testkit.Stamp(at.Add(time.Minute))}, "receiver_id": {radio}})
		}
		wantSegments(t, window("main"), seg{"observed", "", 5 * time.Second}, seg{"hardware_fault", "device_not_found", 55 * time.Second})
		wantSegments(t, window("attic"), seg{"no_record", "receiver_not_registered", time.Minute})
		if err := w.SQL(`UPDATE observations SET receiver_id = 'attic'`); err == nil {
			t.Error("a record could be given to another radio")
		}
	})
}
