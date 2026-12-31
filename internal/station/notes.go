package station

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/journal"
)

// KeepNote implements api.Control and discuss.Station.
func (s *Station) KeepNote(ctx context.Context, p authority.Principal, text string) (n journal.Note, added bool, err error) {
	err = s.do(ctx, p, func(disk context.Context, now time.Time) (err error) {
		n, added, err = s.journal.PutNote(disk, now, journal.Holder(p), text)
		if errors.Is(err, journal.ErrManyNotes) {
			return authority.WrongState(fmt.Sprintf("there are %d notes already. Delete one first", journal.MostNotes))
		}
		return err
	})
	return n, added, err
}

// ChangeNote implements api.Control.
func (s *Station) ChangeNote(ctx context.Context, p authority.Principal, id, text string) (n journal.Note, err error) {
	err = s.do(ctx, p, func(disk context.Context, now time.Time) (err error) {
		n, err = s.journal.ChangeNote(disk, now, journal.Holder(p), id, text)
		return err
	})
	return n, err
}

// ForgetNote implements api.Control and discuss.Station.
func (s *Station) ForgetNote(ctx context.Context, p authority.Principal, id string) error {
	return s.do(ctx, p, func(disk context.Context, now time.Time) error {
		return s.journal.RemoveNote(disk, now, journal.Holder(p), id)
	})
}

// ForgetNotes implements api.Control.
func (s *Station) ForgetNotes(ctx context.Context, p authority.Principal) error {
	return s.do(ctx, p, func(disk context.Context, now time.Time) error {
		return s.journal.RemoveNotes(disk, now, journal.Holder(p))
	})
}
