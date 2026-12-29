package research

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"sync"
	"time"

	"github.com/lithix-src/aetherrf/internal/config"
	"github.com/lithix-src/aetherrf/internal/models"
)

const mostPause = time.Hour

// Set knows which services are on. It connects only in Search.
type Set struct {
	cfg     config.Research
	agent   string
	network models.Network
	now     func() time.Time

	mu    sync.Mutex
	on    []string
	until map[string]time.Time // When a service that asked for a pause can be asked again.
}

// Open connects to nothing. version goes with each search, as the services ask programs to say
// what they are.
func Open(cfg config.Research, on []string, version string, n models.Network, now func() time.Time) *Set {
	agent := "aetherrf/" + version
	if cfg.Contact != "" {
		agent += " (" + cfg.Contact + ")"
	}
	return &Set{cfg: cfg, agent: agent, network: n, now: now, on: on, until: map[string]time.Time{}}
}

// HasToken says whether a service has what it needs.
func (s *Set) HasToken(id string) bool { return id == config.Brave && s.cfg.BraveToken != "" }

// Put replaces what is on.
func (s *Set) Put(on []string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.on = slices.Clone(on)
}

// On lists the services that can be searched now.
func (s *Set) On() (out []Service) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, one := range All() {
		if slices.Contains(s.on, one.ID) && (!one.NeedsToken || s.HasToken(one.ID)) {
			out = append(out, one)
		}
	}
	return out
}

// Waits says how long a service asked not to be asked again.
func (s *Set) Waits(id string) time.Duration {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.until[id].Sub(s.now())
}

// Search sends one search. The caller has made sure that the query may leave.
func (s *Set) Search(ctx context.Context, one Service, query string) ([]Page, error) {
	body, err := models.Fetch(ctx, s.network, one.Address+"?"+one.ask(query), one.headers(s.agent, s.cfg.BraveToken))
	if f := (*models.Failure)(nil); errors.As(err, &f) && f.Status == 429 {
		wait, _ := strconv.Atoi(f.Wait)
		s.mu.Lock()
		s.until[one.ID] = s.now().Add(min(max(time.Duration(wait)*time.Second, time.Minute), mostPause))
		s.mu.Unlock()
	}
	if err != nil {
		return nil, err
	}
	found, err := one.read(body)
	if err != nil {
		return nil, &models.Failure{Reason: "not_an_api", Detail: "Its answer cannot be understood."}
	}
	return found, nil
}
