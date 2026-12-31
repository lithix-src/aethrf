package hackrf

import (
	"context"
	"io"

	"github.com/lithix-src/aetherrf/internal/profile"
)

// rest switches the amplifier and the bias-tee off while the board does nothing, and says whether
// it did. hackrf_sweep would do it right after its first sweep began. The firmware 2026.01.3 then
// writes to the mixer from an interrupt, maybe in the middle of another write to it. A wrong value
// in the mixer can stay until the board restarts, and it would receive nothing below 2.17 GHz.
//
// With one of them on, the tool still has to say it: old firmware, such as 2021.03.1, switches both
// off when a program opens the board.
func (a *Adapter) rest(ctx context.Context, serial string, g profile.Gains) (bool, error) {
	if g.AmpEnabled || g.BiasTeeEnabled {
		return false, nil
	}
	path, err := a.tool(listenTool)
	if err != nil {
		return false, nil //nolint:nilerr // Scanning works without that program, and then the sweep says it.
	}
	leave, err := a.gate.enter(ctx)
	if err != nil {
		return false, err
	}
	defer leave()
	ctx, cancel := context.WithTimeout(ctx, checkTimeout)
	defer cancel()
	_, err = run(ctx, program{path: path}, func(r io.Reader) error {
		_, err := io.Copy(io.Discard, r)
		return err
	}, "-d", serial, "-o")
	return err == nil, err
}
