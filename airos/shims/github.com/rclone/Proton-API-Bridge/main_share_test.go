package proton_api_bridge

import (
	"context"
	"errors"
	"testing"

	"github.com/rclone/go-proton-api"
)

type testLogger struct{ t *testing.T }

func (l testLogger) Errorf(format string, v ...any) { l.t.Logf("ERROR "+format, v...) }
func (l testLogger) Warnf(format string, v ...any)  { l.t.Logf("WARN "+format, v...) }
func (l testLogger) Debugf(format string, v ...any) { l.t.Logf("DEBUG "+format, v...) }

func testVolume(shareID string, state proton.VolumeState) proton.Volume {
	return proton.Volume{
		VolumeID: "volume-" + shareID,
		State:    state,
		Share:    proton.VolumeShare{ShareID: shareID, LinkID: "link-" + shareID},
	}
}

func testShare(shareID string, shareType proton.ShareType, flags proton.ShareFlags) *proton.Share {
	return &proton.Share{ShareMetadata: proton.ShareMetadata{
		ShareID: shareID,
		LinkID:  "link-" + shareID,
		Type:    shareType,
		Flags:   flags,
	}}
}

func TestFindMainShare(t *testing.T) {
	const photos = proton.ShareType(4)
	errDenied := errors.New("not allowed")

	shares := map[string]*proton.Share{
		"main":     testShare("main", proton.ShareTypeMain, proton.PrimaryShare),
		"main2":    testShare("main2", proton.ShareTypeMain, proton.PrimaryShare),
		"flagless": testShare("flagless", proton.ShareTypeMain, proton.NoFlags),
		"flags3":   testShare("flags3", proton.ShareTypeMain, proton.PrimaryShare|2),
		"photos":   testShare("photos", photos, proton.PrimaryShare),
		"device":   testShare("device", proton.ShareTypeDevice, proton.NoFlags),
		"locked":   testShare("locked", proton.ShareTypeMain, proton.PrimaryShare),
	}
	var asked []string
	getShare := func(ctx context.Context, shareID string) (*proton.Share, error) {
		asked = append(asked, shareID)
		if shareID == "denied" {
			return nil, errDenied
		}
		share, ok := shares[shareID]
		if !ok {
			return nil, errors.New("no such share")
		}
		return share, nil
	}

	active, locked := proton.VolumeStateActive, proton.VolumeStateLocked
	for _, tc := range []struct {
		name    string
		volumes []proton.Volume
		want    string
		wantErr error
	}{
		{"one volume", []proton.Volume{testVolume("main", active)}, "main", nil},
		{"photos volume last", []proton.Volume{testVolume("main", active), testVolume("photos", active)}, "main", nil},
		{"photos volume first", []proton.Volume{testVolume("photos", active), testVolume("main", active)}, "main", nil},
		{"locked volume is not used", []proton.Volume{testVolume("locked", locked), testVolume("main", active)}, "main", nil},
		{"primary before one without the flag", []proton.Volume{testVolume("flagless", active), testVolume("main", active)}, "main", nil},
		{"without the flag when there is no other", []proton.Volume{testVolume("photos", active), testVolume("flagless", active)}, "flagless", nil},
		{"other flag bits", []proton.Volume{testVolume("flags3", active)}, "flags3", nil},
		{"first of two main shares", []proton.Volume{testVolume("main", active), testVolume("main2", active)}, "main", nil},
		{"unreadable volume beside ours", []proton.Volume{testVolume("denied", active), testVolume("main", active)}, "main", nil},
		{"only an unreadable volume", []proton.Volume{testVolume("denied", active)}, "", errDenied},
		{"photos only", []proton.Volume{testVolume("photos", active)}, "", ErrMainSharePreconditionsFailed},
		{"device only", []proton.Volume{testVolume("device", active)}, "", ErrMainSharePreconditionsFailed},
		{"locked only", []proton.Volume{testVolume("locked", locked)}, "", ErrNoActiveVolume},
		{"volume without a share", []proton.Volume{testVolume("", active)}, "", ErrNoActiveVolume},
		{"no volumes", nil, "", ErrNoVolume},
		{"empty list of volumes", []proton.Volume{}, "", ErrNoVolume},
	} {
		t.Run(tc.name, func(t *testing.T) {
			asked = nil
			defer func() {
				for _, id := range asked {
					if id == "" {
						t.Errorf("asked for a share without an ID")
					}
				}
			}()
			got, err := findMainShare(context.Background(), tc.volumes, getShare, testLogger{t})
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("got error %v, want %v", err, tc.wantErr)
				}
				if got != nil {
					t.Fatalf("got share %q with an error", got.ShareID)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.ShareID != tc.want {
				t.Fatalf("got share %q, want %q", got.ShareID, tc.want)
			}
			for _, id := range asked {
				if id == "locked" {
					t.Fatalf("asked for the share of a locked volume")
				}
			}
		})
	}

	// A cancelled sign-in ends at once, with its own error
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := findMainShare(ctx, []proton.Volume{testVolume("denied", active), testVolume("main", active)}, getShare, testLogger{t})
	if !errors.Is(err, errDenied) {
		t.Fatalf("got error %v after cancel, want the request's own", err)
	}
}
