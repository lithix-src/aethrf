package station

import (
	"context"
	"io"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/logs"
	"github.com/lithix-src/aetherrf/internal/models"
	"github.com/lithix-src/aetherrf/internal/speech"
	"github.com/lithix-src/aetherrf/internal/voices"
)

// openVoice starts nothing. Only Run downloads something, and only if speech is on.
func (s *Station) openVoice(ctx context.Context) error {
	cfg := s.opts.Config
	var store *voices.Store
	if s.opts.Speech != nil && cfg.SpeechDir != "" {
		on, err := s.journal.Reader().Voice(ctx, cfg.SpeechOn)
		if err != nil {
			return err
		}
		pieces := s.opts.Voices
		if pieces == nil {
			pieces = voices.Pieces()
		}
		fetch := func(ctx context.Context, address string, after int64) (io.ReadCloser, bool, error) {
			return models.Download(ctx, s.opts.Outside, address, after)
		}
		store = voices.Open(cfg.SpeechDir, pieces, on, fetch, s.log)
	}
	s.speech = speech.New(s.opts.Speech, store, s.log)
	return nil
}

// SetVoice implements api.Control.
func (s *Station) SetVoice(ctx context.Context, p authority.Principal, on, forget bool) error {
	if !s.speech.CanSwitch() {
		return speech.ErrNoSwitch
	}
	err := s.do(ctx, p, func(disk context.Context, now time.Time) error {
		if err := s.journal.SetVoice(disk, now, p.Attribution, s.opts.Config.SpeechOn, on); err != nil {
			return err
		}
		s.log.Write(logs.VoiceSwitched, logs.Fields{Enabled: &on, ClientID: p.ClientID})
		return nil
	})
	if err != nil {
		return err
	}
	return s.speech.Switch(context.WithoutCancel(ctx), on, forget)
}
