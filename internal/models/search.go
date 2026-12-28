package models

import (
	"context"
	"net"
	"sync"

	"github.com/lithix-src/aetherrf/internal/config"
)

// Ports are those that each kind of server uses unless someone changed it.
var Ports = map[string]string{Ollama: "11434", LMStudio: "1234", VLLM: "8000", Other: ""}

// Tried is an address and what it answered.
type Tried struct {
	URL    string
	Answer List
}

// hosts are the names under which the station's own computer can be reached. Which one works
// depends on whether the station runs in a container, and in which kind.
func (s *Set) hosts() []string {
	all := []string{"host.docker.internal", "host.rancher-desktop.internal", "127.0.0.1"}
	// With Docker on Linux, and in WSL without a container, it is the way out.
	if a := s.network.Gateway(); a.IsValid() {
		all = append(all, a.String())
	}
	return all
}

// Search asks one address, or without one those where such a server usually is.
func (s *Set) Search(ctx context.Context, program, address string) []Tried {
	var all []Tried
	if address != "" {
		all = []Tried{{URL: address}}
	} else {
		for _, h := range s.hosts() {
			all = append(all, Tried{URL: "http://" + net.JoinHostPort(h, Ports[program]) + "/v1"})
		}
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	defer context.AfterFunc(s.ctx, cancel)()
	var asking sync.WaitGroup
	for i := range all {
		s.mu.Lock()
		conn := s.limited(State{Connection: config.OnPage("search", all[i].URL)}).Connection
		s.mu.Unlock()
		asking.Go(func() { all[i].Answer = NewClient(conn, s.network).Offers(ctx, s.now()) })
	}
	asking.Wait()
	return all
}

// Put adds a connection, or gives it another address. What was known about it is forgotten.
func (s *Set) Put(c config.Connection, model string) State {
	s.mu.Lock()
	defer s.mu.Unlock()
	one := State{Connection: c, Moved: true}
	if model != "" {
		one.Model, one.Chosen = model, true
	}
	i := s.find(c.Name)
	if i < 0 {
		s.all = append(s.all, one)
		return s.limited(one)
	}
	s.end(i)
	s.all[i] = one
	return s.limited(one)
}

// Restore brings back the connection of the configuration, or removes it if that has none.
func (s *Set) Restore(name string, configured *config.Connection) {
	s.mu.Lock()
	defer s.mu.Unlock()
	i := s.find(name)
	if i < 0 {
		return
	}
	s.end(i)
	if configured == nil {
		s.all = append(s.all[:i:i], s.all[i+1:]...)
		return
	}
	s.all[i] = State{Connection: *configured}
}

// end stops a test. The caller holds the lock.
func (s *Set) end(i int) {
	if stop := s.all[i].stop; stop != nil {
		stop()
	}
}
