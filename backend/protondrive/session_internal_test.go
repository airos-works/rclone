package protondrive

import (
	"errors"
	"fmt"
	"net"
	"testing"

	"github.com/rclone/go-proton-api"
)

func TestSessionRejected(t *testing.T) {
	for _, test := range []struct {
		err  error
		want bool
	}{
		{&net.OpError{Op: "dial", Err: errors.New("network is unreachable")}, false},
		{fmt.Errorf("init: %w", &proton.APIError{Status: 429}), false},
		{fmt.Errorf("init: %w", &proton.APIError{Status: 503}), false},
		{fmt.Errorf("init: %w", &proton.APIError{Status: 401}), true},
		{fmt.Errorf("init: %w", &proton.APIError{Status: 422}), true},
		{errors.New("failed to refresh auth, de-auth: 422"), true},
		{errors.New("failed to refresh auth, server issues: 503"), false},
	} {
		if got := sessionRejected(test.err); got != test.want {
			t.Errorf("sessionRejected(%v) = %v, want %v", test.err, got, test.want)
		}
	}
}
