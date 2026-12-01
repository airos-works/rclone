package proton_api_bridge

import (
	"context"

	"github.com/rclone/Proton-API-Bridge/common"
	"github.com/rclone/go-proton-api"
)

// findMainShare returns the share at the root of the account's files
// ("My files"): the main share of an active volume.
//
// An account can have more than one active volume: photos live on a
// volume of their own, whose share is of another type. Each active
// volume's share is therefore looked at by itself, and the first main
// share wins, one flagged as primary before one that is not. Nothing
// here depends on the list of all shares (GET /drive/shares): for
// some accounts Proton answers that request with a redirect which
// drops its "ShowAll" parameter, and the list that comes back has no
// main share in it.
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
	logger.Errorf("no main share among %d volumes (%d active)", len(volumes), active)
	return nil, ErrMainSharePreconditionsFailed
}
