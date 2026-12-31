package daemon

import (
	"context"
	"net"
	"time"

	"github.com/lithix-src/aetherrf/internal/guest"
	"github.com/lithix-src/aetherrf/internal/logs"
	"github.com/lithix-src/aetherrf/internal/station"
)

const lookAtLinks = time.Second

// serveGuests opens the port for links while one is in use, and closes it with the last one. What
// leads there from the internet then finds nobody.
func serveGuests(ctx context.Context, address string, st *station.Station, log *logs.Log) {
	var shut context.CancelFunc
	var closed chan struct{}
	tick := time.NewTicker(lookAtLinks)
	defer tick.Stop()
	for ctx.Err() == nil {
		st.EndOldLinks(ctx)
		switch in := st.LinkInUse(); {
		case in && shut == nil:
			var open context.Context
			open, shut = context.WithCancel(ctx)
			closed = make(chan struct{})
			go func() {
				defer close(closed)
				serveNetwork(open, "links", func(ctx context.Context) (net.Listener, error) {
					return new(net.ListenConfig).Listen(ctx, "tcp", address)
				}, guest.Handler(st), log)
			}()
		case !in && shut != nil:
			shut()
			<-closed
			shut = nil
		}
		select {
		case <-ctx.Done():
		case <-tick.C:
		}
	}
	if shut != nil {
		shut()
		<-closed
	}
}
