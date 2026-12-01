package proton_api_bridge

import (
	"context"
	"errors"

	"github.com/rclone/Proton-API-Bridge/common"
	"github.com/rclone/go-proton-api"
)

var (
	// ErrNoVolume is returned for an account that has never used
	// Proton Drive: there is no volume, and so no share, to work with
	// until the account's first visit to Proton Drive creates them.
	ErrNoVolume = errors.New("this Proton account has no Proton Drive yet: open https://drive.proton.me in a web browser once to set it up, then sign in again")

	// ErrNoActiveVolume is returned when the account has volumes and
	// none of them is active, as after a password reset that left the
	// files locked.
	ErrNoActiveVolume = errors.New("the Proton Drive of this account is locked or not active: open https://drive.proton.me in a web browser to unlock it, then sign in again")
)

// findMainShare returns the share at the root of the account's files
// ("My files"): the main share of an active volume.
//
// Upstream took the share of the last active volume and asked for it
// whatever the outcome. An account that has never used Proton Drive
// has no volume, so the share asked for had an empty ID: the request
// became one for "/drive/shares/", which Proton answers with a
// redirect to plain HTTP, and rclone reported that it refuses to
// follow such a redirect. That case, and that of volumes none of
// which is active, now get an error that says what to do.
//
// An account can also have more than one active volume: photos live
// on a volume of their own, whose share is of another type. Each
// active volume's share is therefore looked at by itself, and the
// first main share wins, one flagged as primary before one that is
// not. The list of all shares (GET /drive/shares), in which upstream
// then looked for the share once more, is not asked for.
func findMainShare(ctx context.Context, volumes []proton.Volume, getShare func(ctx context.Context, shareID string) (*proton.Share, error), logger common.Logger) (*proton.Share, error) {
	var (
		found    *proton.Share
		firstErr error
		active   int
	)
	for i := range volumes {
		volume := &volumes[i]
		if volume.State != proton.VolumeStateActive || volume.Share.ShareID == "" {
			continue
		}
		active++
		share, err := getShare(ctx, volume.Share.ShareID)
		if err != nil {
			if ctx.Err() != nil {
				return nil, err
			}
			// The share of a volume that is not ours to read
			// must not keep us from the one that is
			logger.Debugf("volume %d: can't get its share: %v", i, err)
			if firstErr == nil {
				firstErr = err
			}
			continue
		}
		if share.Type != proton.ShareTypeMain {
			logger.Debugf("volume %d: skipping its share of type %d", i, share.Type)
			continue
		}
		if share.Flags&proton.PrimaryShare != 0 {
			return share, nil
		}
		if found == nil {
			found = share
		}
	}
	if found != nil {
		return found, nil
	}
	if firstErr != nil {
		return nil, firstErr
	}
	states := make([]proton.VolumeState, len(volumes))
	for i := range volumes {
		states[i] = volumes[i].State
	}
	logger.Errorf("no main share among %d volumes (%d active, states %v)", len(volumes), active, states)
	switch {
	case len(volumes) == 0:
		return nil, ErrNoVolume
	case active == 0:
		return nil, ErrNoActiveVolume
	}
	return nil, ErrMainSharePreconditionsFailed
}
