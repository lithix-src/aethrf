package station

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/lithix-src/aetherrf/internal/api"
	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/journal"
)

// Interpret implements api.Control.
func (s *Station) Interpret(ctx context.Context, p authority.Principal, v journal.Interpretation) (out journal.Interpretation, added bool, err error) {
	for i, f := range v.FollowUps {
		if f.Title != "" { // From an answer, for which the station had looked it up.
			continue
		}
		if v.FollowUps[i].Title, err = (talks{s}).Recipe(f.ProfileID, f.Range); err != nil {
			return out, false, authority.Invalid("follow_ups: " + err.Error())
		}
	}
	err = s.do(ctx, p, func(disk context.Context, now time.Time) error {
		v.Who = p.Attribution
		id, isNew, err := s.journal.PutInterpretation(disk, now, v)
		if errors.Is(err, journal.ErrFull) {
			return authority.WrongState("the record has 20 interpretations already. Remove one first")
		}
		if err != nil {
			return err
		}
		added = isNew
		out, err = s.journal.Reader().Interpretation(disk, id)
		return err
	})
	return out, added, err
}

// RemoveInterpretation implements api.Control.
func (s *Station) RemoveInterpretation(ctx context.Context, p authority.Principal, v journal.Interpretation) error {
	return s.do(ctx, p, func(disk context.Context, now time.Time) error {
		return s.journal.RemoveInterpretation(disk, now, p.Attribution, v)
	})
}

// lineage is what led to a job.
type lineage struct {
	parent string
	depth  int
}

// follows finds out what led to a request, and refuses one that does not say it well.
func (s *Station) follows(ctx context.Context, p authority.Principal, r api.JobRequest) (lineage, error) {
	reader := s.journal.Reader()
	if r.InterpretationID != "" {
		if r.ParentJobID != "" {
			return lineage{}, authority.Invalid("interpretation_id sets the parent, so leave parent_job_id out")
		}
		v, err := reader.Interpretation(ctx, r.InterpretationID)
		if errors.Is(err, journal.ErrNotFound) {
			return lineage{}, authority.Invalid("there is no interpretation " + r.InterpretationID)
		}
		if err != nil {
			return lineage{}, err
		}
		if !slices.ContainsFunc(v.FollowUps, func(f journal.FollowUp) bool { return f.Asks(r.ProfileID, r.Overrides) }) {
			return lineage{}, authority.Invalid("the interpretation does not recommend this scan. Request it as recommended, or without interpretation_id")
		}
		o, err := reader.Observation(ctx, v.ObservationID)
		if err != nil {
			return lineage{}, err
		}
		// Whoever reads the record may know its job, so nobody has to see that one.
		parent, err := reader.Job(ctx, o.JobID)
		if errors.Is(err, journal.ErrNotFound) {
			return lineage{depth: 1}, nil
		}
		return lineage{parent.ID, parent.Depth + 1}, err
	}
	if r.ParentJobID == "" {
		return lineage{}, nil
	}
	parent, err := reader.Job(ctx, r.ParentJobID)
	if err != nil && !errors.Is(err, journal.ErrNotFound) {
		return lineage{}, err
	}
	if err != nil || !p.Sees(parent.Who) {
		return lineage{}, authority.Invalid("parent_job_id is not a job that this credential can see")
	}
	return lineage{parent.ID, parent.Depth + 1}, nil
}

// tooDeep is whether a chain of follow-ups has to end here. An owner decides each one, and may go on.
func (s *Station) tooDeep(p authority.Principal, l lineage) bool {
	return p.Kind != authority.Owner && l.depth > s.opts.Config.Policy.FollowUpDepth()
}
