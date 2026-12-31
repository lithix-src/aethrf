// Package station runs the observation station: it schedules standing duties, records
// what happened, and accounts for the time when nothing did.
//
// One goroutine, in Run, owns all scheduling state and is the only one that writes to
// the journal. Each observation runs in a goroutine of its own and reports back on a channel.
package station

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"github.com/lithix-src/aetherrf/internal/api"
	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/config"
	"github.com/lithix-src/aetherrf/internal/devices"
	"github.com/lithix-src/aetherrf/internal/discuss"
	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/journal"
	"github.com/lithix-src/aetherrf/internal/limits"
	"github.com/lithix-src/aetherrf/internal/live"
	"github.com/lithix-src/aetherrf/internal/logs"
	"github.com/lithix-src/aetherrf/internal/mcp"
	"github.com/lithix-src/aetherrf/internal/mesh"
	"github.com/lithix-src/aetherrf/internal/models"
	"github.com/lithix-src/aetherrf/internal/phones"
	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/radiolink"
	"github.com/lithix-src/aetherrf/internal/radios"
	"github.com/lithix-src/aetherrf/internal/receiver"
	"github.com/lithix-src/aetherrf/internal/research"
	"github.com/lithix-src/aetherrf/internal/root"
	"github.com/lithix-src/aetherrf/internal/speech"
	"github.com/lithix-src/aetherrf/internal/toolservers"
	"github.com/lithix-src/aetherrf/internal/voices"
	"github.com/lithix-src/aetherrf/internal/whereabouts"
)

// Options configures a Station.
type Options struct {
	Config config.Config
	// Receiver is the station's first radio, main.
	Receiver receiver.Receiver
	// Host has the others. It defaults to a computer without any.
	Host    receiver.Host
	Version string
	// Logger is the screen. The station also keeps its log next to the journal.
	Logger *slog.Logger
	// Now is the wall clock. It defaults to time.Now.
	Now func() time.Time
	// Outside is how configured connections leave. It defaults to the computer's network.
	Outside models.Network
	// Speech is the program that hears and speaks. Nil is normal.
	Speech speech.Program
	// Voices are what that program needs. Nil means the real ones.
	Voices []voices.Piece
}

// Station owns the radios and the journal.
type Station struct {
	opts     Options
	log      *logs.Log
	lock     *dirLock
	journal  *journal.Journal
	models   *models.Set
	discuss  *discuss.Engine
	research *research.Set
	root     *root.Set
	speech   *speech.Set
	tools    *toolservers.Set
	links    *radiolink.Keys
	place    *whereabouts.Store
	mesh     *mesh.Store
	phones   *phones.Store
	reports  mesh.Pace // Only for the goroutine that owns the station.
	people   *whereabouts.People
	api      *api.Server
	// Other goroutines change the station only by sending a command to Run.
	commands chan func(disk context.Context)
	done     chan struct{}              // Closed when Run returns.
	profiles map[string]profile.Profile // The config's and the custom ones.

	// Owned by the Run goroutine.
	duties       []*duty
	recipes      []profile.Profile // Custom ones, sorted by ID.
	queue        []journal.Queued  // As it is in the journal; see reload.
	stale        bool              // The last reload failed. Try again soon.
	held         bool
	keep         config.Retention
	radios       []*radio             // main first, then the registered ones in their order.
	fresh        refreshing           // Keeps everything that arrives here current.
	search       *search              // For an owner's remote. Nil if there is none.
	mine         []devices.Registered // Remotes that owners registered.
	found        chan struct{}        // Tells Run that the search is over.
	results      chan result
	attendance   chan struct{} // The owner of a live session arrived or left.
	lastWall     time.Time
	lastMono     time.Time
	offlineUntil time.Time
	heldUntil    time.Time
	pausedUntil  time.Time // No waiting job starts before it, because the journal refused one.
	retryAt      time.Time // No waiting job is given up before it.
	unexamined   bool      // Older spectra may not have been searched for signals yet.

	mu   sync.Mutex // Guards live, which the API reads.
	live liveState
}

type duty struct {
	config.Duty
	profile profile.Profile
	next    time.Time
}

type liveState struct {
	sessionID              string
	startedMS, heartbeatMS int64
	radios                 []api.Radio // Like Station.radios. The list is replaced, not changed, when one comes or goes.
	evidenceErr, beatErr   error
	heldSinceMS            int64
	keep                   config.Retention
	recipes                []profile.Profile
	ui                     config.UI
	agentAccess            bool
	limits                 limits.Settings
	movedMS                int64
	refresh                api.Refresh
	viewID                 string                   // Of the view on the first page. Empty for the usual page.
	decoding               int                      // How many decoders are at work.
	sessions               map[string]*live.Session // Of the active jobs that can be watched.
}

// Open locks the data directory, opens the journal, and records how the previous
// session ended. The receiver is not touched until Run.
func Open(ctx context.Context, opts Options) (*Station, error) {
	if opts.Now == nil {
		opts.Now = time.Now
	}
	if opts.Logger == nil {
		opts.Logger = slog.New(slog.NewTextHandler(os.Stderr, nil))
	}
	if opts.Outside == nil {
		opts.Outside = models.Real{}
	}
	if opts.Host == nil {
		opts.Host = noHost{opts.Config.Mode}
	}
	cfg := opts.Config
	if m := opts.Receiver.Mode(); m != cfg.Mode {
		return nil, fmt.Errorf("station mode is %s but its receiver is %s", cfg.Mode, m)
	}
	lock, err := lockDir(cfg.DataDir)
	if err != nil {
		return nil, err
	}
	// Now nobody else writes there. It comes first, because it has to say why nothing else opens.
	log := logs.Open(opts.Logger, filepath.Dir(journal.Path(cfg.DataDir, cfg.Mode)), wall(opts.Now))
	s, err := open(ctx, opts, lock, log)
	if err != nil {
		log.Keep(logs.StationFailed, logs.Fields{Err: err})
		log.Close()
	}
	return s, err
}

func open(ctx context.Context, opts Options, lock *dirLock, log *logs.Log) (*Station, error) {
	cfg := opts.Config
	j, err := journal.Open(ctx, cfg.DataDir, cfg.Mode)
	if err != nil {
		return nil, errors.Join(err, lock.release())
	}
	s := &Station{
		opts: opts, log: log, lock: lock, journal: j, results: make(chan result), attendance: make(chan struct{}, 1),
		commands: make(chan func(context.Context)), found: make(chan struct{}, 1), done: make(chan struct{}), profiles: map[string]profile.Profile{},
	}
	moved, err := j.Reader().Addresses(ctx, cfg.Connections)
	chosen, err2 := j.Reader().ChosenModels(ctx, slices.Concat(withoutThose(cfg.Connections, moved), moved))
	s.models = models.Open(cfg.Connections, moved, chosen, opts.Outside, s.wall, log)
	if err := errors.Join(err, err2); err != nil {
		return nil, errors.Join(fmt.Errorf("load chosen models: %w", err), s.Close())
	}
	if err := s.begin(ctx); err != nil {
		return nil, errors.Join(err, s.Close())
	}
	if err := s.openVoice(ctx); err != nil {
		return nil, errors.Join(fmt.Errorf("load speech: %w", err), s.Close())
	}
	beside := filepath.Dir(journal.Path(cfg.DataDir, cfg.Mode)) // Live and simulated stay apart here too.
	if s.place, err = whereabouts.Open(beside); err != nil {
		return nil, errors.Join(fmt.Errorf("load the place: %w", err), s.Close())
	}
	if s.people, err = whereabouts.OpenPeople(beside); err != nil {
		return nil, errors.Join(fmt.Errorf("load the people: %w", err), s.Close())
	}
	s.forgetOldPlace(ctx)
	if s.mesh, err = mesh.Open(filepath.Join(beside, "mesh")); err != nil {
		return nil, errors.Join(fmt.Errorf("load what other sources found: %w", err), s.Close())
	}
	s.forgetOldFindings(ctx)
	if s.phones, err = phones.Open(filepath.Join(beside, "phones")); err != nil {
		return nil, errors.Join(fmt.Errorf("load what phones are asked for: %w", err), s.Close())
	}
	s.api = api.New(cfg, opts.Version, j.Reader(), s, s, log)
	searchable, err := j.Reader().Research(ctx, cfg.Research.Services)
	if err != nil {
		return nil, errors.Join(fmt.Errorf("load research: %w", err), s.Close())
	}
	s.research = research.Open(cfg.Research, searchable, opts.Version, opts.Outside, s.wall)
	if err := s.openTools(ctx); err != nil {
		return nil, errors.Join(fmt.Errorf("load tool servers: %w", err), s.Close())
	}
	client := func(c models.State) *models.Client { return models.NewClient(c.Connection, opts.Outside) }
	s.discuss = discuss.New(talks{s}, j.Reader(), mcp.NewToolbox(s.api.HandlerAs, log), client, log)
	return s, nil
}

func (s *Station) begin(ctx context.Context) error {
	now := s.wall()
	offlineUntil, err := s.journal.Begin(ctx, now, s.opts.Version)
	if err != nil {
		return fmt.Errorf("begin session: %w", err)
	}
	err = discuss.Recover(ctx, s.journal.Reader(), func(d journal.Discussion) error { return s.journal.PutDiscussion(ctx, now, journal.Request{}, d) })
	if err != nil {
		return fmt.Errorf("end answers: %w", err)
	}
	due, err := s.journal.SyncDuties(ctx, now, s.opts.Config.Duties)
	if err != nil {
		return fmt.Errorf("sync duties: %w", err)
	}
	if err := s.loadProfiles(ctx); err != nil {
		return err
	}
	if err := s.loadRadios(ctx); err != nil {
		return err
	}
	for _, d := range s.opts.Config.Duties {
		p, ok := s.profiles[d.ProfileID]
		if !ok {
			return fmt.Errorf("duty %s uses unknown profile %s", d.ID, d.ProfileID)
		}
		s.duties = append(s.duties, &duty{Duty: d, profile: p, next: due[d.ID]})
	}
	if err := s.loadAPIDuties(ctx, now); err != nil {
		return fmt.Errorf("load duties: %w", err)
	}
	if s.queue, err = s.journal.Reader().Queue(ctx); err != nil {
		return fmt.Errorf("load queue: %w", err)
	}
	if s.live.heldSinceMS, err = s.journal.Reader().HeldSince(ctx); err != nil {
		return fmt.Errorf("load hold: %w", err)
	}
	s.held = s.live.heldSinceMS != 0
	if s.keep, err = s.journal.Reader().Retention(ctx, s.opts.Config.Retention); err != nil {
		return fmt.Errorf("load retention: %w", err)
	}
	s.live.keep = s.keep
	if s.live.ui, err = s.journal.Reader().UI(ctx, s.opts.Config.UI); err != nil {
		return fmt.Errorf("load UI settings: %w", err)
	}
	if s.live.agentAccess, err = s.journal.Reader().AgentAccess(ctx, s.opts.Config.MCP.Enabled); err != nil {
		return fmt.Errorf("load agent access: %w", err)
	}
	if err := s.loadLimits(ctx); err != nil {
		return fmt.Errorf("load limits: %w", err)
	}
	if err := s.loadRoot(ctx); err != nil {
		return fmt.Errorf("load root: %w", err)
	}
	if err := s.loadDevices(ctx); err != nil {
		return fmt.Errorf("load registered devices: %w", err)
	}
	if err := s.loadDashboard(ctx); err != nil {
		return fmt.Errorf("load the dashboard: %w", err)
	}
	if err := s.loadRefresh(ctx); err != nil {
		return fmt.Errorf("load the refresh: %w", err)
	}
	s.showRefresh(now)
	s.offlineUntil, s.lastWall, s.lastMono = offlineUntil, now, time.Now()
	s.live.sessions, s.unexamined = map[string]*live.Session{}, true
	s.newSession(now)
	s.log.Write(logs.StationStarted, logs.Fields{
		Mode: string(s.opts.Config.Mode), Version: s.opts.Version,
		Detail: fmt.Sprintf("%d radios, %d duties and %d waiting jobs. Emergency stop: %t.", len(s.radios), len(s.duties), len(s.queue), s.held),
	})
	return nil
}

func (s *Station) newSession(now time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.live.sessionID = s.journal.SessionID()
	s.live.startedMS, s.live.heartbeatMS = now.UnixMilli(), now.UnixMilli()
}

// Handler serves the owner's local socket. Whoever can reach it is the owner.
func (s *Station) Handler() http.Handler { return s.api.OwnerHandler() }

// NetworkHandler serves the network port. It asks everyone for a credential.
func (s *Station) NetworkHandler() http.Handler { return s.api.NetworkHandler() }

// WithLogin serves something other than the API to callers of the network port who have a
// valid credential.
func (s *Station) WithLogin(h func(w http.ResponseWriter, r *http.Request, p authority.Principal)) http.Handler {
	return s.api.WithLogin(h)
}

// Close releases the journal and the data directory. Call it after Run returns.
func (s *Station) Close() error {
	if s.discuss != nil {
		s.discuss.Close()
	}
	s.models.Close()
	s.log.Close()
	return errors.Join(s.journal.Close(), s.lock.release())
}

// Log is where everything that belongs to this station writes.
func (s *Station) Log() *logs.Log { return s.log }

// wall is the wall clock without Go's monotonic reading, which would hide clock steps.
func (s *Station) wall() time.Time { return wall(s.opts.Now)() }

func wall(now func() time.Time) func() time.Time {
	return func() time.Time { return now().Round(0) }
}

// Live implements api.Source.
func (s *Station) Live() api.Live {
	s.mu.Lock()
	defer s.mu.Unlock()
	l := api.Live{
		NowMS: s.wall().UnixMilli(), SessionID: s.live.sessionID, StartedMS: s.live.startedMS,
		HeartbeatMS: s.live.heartbeatMS, Radios: slices.Clone(s.live.radios),
		HeldSinceMS: s.live.heldSinceMS, Retention: s.live.keep, Recipes: s.live.recipes, UI: s.live.ui, AgentAccess: s.live.agentAccess, Limits: s.live.limits, Decoding: s.live.decoding, DashboardView: s.live.viewID, MovedMS: s.live.movedMS, Refresh: s.live.refresh,
	}
	if err := errors.Join(s.live.evidenceErr, s.live.beatErr); err != nil {
		l.JournalDetail = err.Error()
	}
	return l
}

// noHost is a computer without more radios.
type noHost struct{ mode evidence.Mode }

func (noHost) Connected() ([]radios.Found, error) { return nil, nil }

func (h noHost) Open(radios.Kind, string) receiver.Receiver {
	return receiver.Unavailable{StationMode: h.mode}
}

func (s *Station) update(f func(l *liveState)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	f(&s.live)
}

// evidenceWritten notes whether evidence reached the disk. Only the next successful
// evidence write clears a failure: a heartbeat that works does not bring data back.
func (s *Station) evidenceWritten(err error) {
	if err != nil {
		s.log.Write(logs.JournalWriteFailed, logs.Fields{Doing: "record evidence", Err: err})
	}
	s.update(func(l *liveState) { l.evidenceErr = err })
}
