package api

import (
	"net/http"
	"sync"

	"github.com/lithix-src/aetherrf/internal/authority"
)

// lastUse remembers when each login was last used, so that an owner can see whether an
// agent has connected. It is only in memory: reading must not write to the journal.
type lastUse struct {
	mu sync.Mutex
	at map[string]int64
}

func (l *lastUse) note(clientID string, nowMS int64) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.at == nil {
		l.at = map[string]int64{}
	}
	l.at[clientID] = nowMS
}

func (l *lastUse) of(clientID string) (nowMS int64, ok bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	nowMS, ok = l.at[clientID]
	return nowMS, ok
}

func (o operations) putAgentAccess(r *http.Request, p authority.Principal) (any, error) {
	var b struct {
		MCP *bool `json:"mcp"`
	}
	if err := decode(r, &b); err != nil {
		return nil, err
	}
	f := &fields{}
	on := given(f, "mcp", b.MCP)
	if f.err != nil {
		return nil, f.err
	}
	if err := o.control.SetAgentAccess(r.Context(), p, on); err != nil {
		return nil, err
	}
	return object{"mcp": on}, nil
}
