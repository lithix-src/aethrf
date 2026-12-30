package api

import (
	"context"
	"net/http"

	"github.com/lithix-src/aetherrf/internal/authority"
)

// mediaState says whether recorded sound or video is still there, and if not, who removed it.
func mediaState(expired, deleted bool) string {
	switch {
	case deleted:
		return "deleted"
	case expired:
		return "expired"
	}
	return "available"
}

func (o operations) deleteRecording(r *http.Request, p authority.Principal) (any, error) {
	return deleteMedia(r, p, r.PathValue("recording_id"), o.control.DeleteRecording)
}

func (o operations) deleteVideo(r *http.Request, p authority.Principal) (any, error) {
	return deleteMedia(r, p, r.PathValue("video_id"), o.control.DeleteVideo)
}

func deleteMedia(r *http.Request, p authority.Principal, id string, f func(context.Context, authority.Principal, string) error) (any, error) {
	if q := query(r); q.err != nil {
		return nil, q.err
	}
	if err := f(r.Context(), p, id); err != nil {
		return nil, err
	}
	return &reply{status: http.StatusNoContent}, nil
}
