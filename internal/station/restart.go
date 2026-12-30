package station

import (
	"context"
	"errors"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/journal"
	"github.com/lithix-src/aetherrf/internal/logs"
	"github.com/lithix-src/aetherrf/internal/radios"
	"github.com/lithix-src/aetherrf/internal/receiver"
)

// restartWait is how long a restarted radio may stay away while someone waits for the answer.
// Browsers wait for 20 s.
const restartWait = 15 * time.Second

// RestartReceiver implements api.Control. The radio counts as not settled meanwhile, so that
// nothing starts on it.
func (s *Station) RestartReceiver(ctx context.Context, p authority.Principal, id string) (*evidence.Fault, error) {
	var r *radio
	var rx receiver.Restarter
	var serial string
	var others []string
	err := s.do(ctx, p, func(disk context.Context, now time.Time) error {
		if r = s.radio(id); r == nil {
			return journal.ErrNotFound
		}
		var can bool
		rx, can = r.rx.(receiver.Restarter)
		switch {
		case !can || r.kind != radios.HackRF:
			return authority.WrongState("only a real HackRF that is connected to this computer can be restarted; unplug this one and plug it in again")
		case s.held:
			return authority.WrongState("the owner holds the receiver; release it first")
		case r.serial == "":
			return authority.WrongState("the station does not know this radio yet; let it make one observation first")
		case !r.free():
			return authority.WrongState("this radio is working or restarting; let it finish, or stop it first")
		}
		if err := s.journal.RestartedRadio(disk, now, p.Attribution, id); err != nil {
			return err
		}
		s.log.Write(logs.ReceiverRestarted, logs.Fields{ReceiverID: id})
		serial, others = r.serial, s.others(r)
		r.settledAt = time.Now().Add(restartWait + receiverGrace)
		return nil
	})
	if err != nil {
		return nil, err
	}
	// It goes on if the caller leaves, because the radio was told already.
	wait, cancel := context.WithTimeout(context.WithoutCancel(ctx), restartWait)
	defer cancel()
	err = rx.Restart(wait, serial, others)
	select {
	case s.commands <- func(context.Context) { r.settledAt = time.Now() }:
	case <-s.done:
	}
	var left *evidence.Fault
	if err != nil && !errors.As(err, &left) {
		left = &evidence.Fault{Kind: evidence.ReceiverUnavailable, Reason: evidence.ReasonAdapterError, Detail: err.Error()}
	}
	return left, nil
}
