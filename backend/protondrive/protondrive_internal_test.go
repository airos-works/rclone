package protondrive

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"testing"

	"github.com/rclone/go-proton-api"
	"github.com/rclone/rclone/fs"
	"github.com/rclone/rclone/fs/fshttp"
	"github.com/rclone/rclone/lib/rest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var protonDriveAppVersionPattern = regexp.MustCompile(`(?i)^external-drive(-[a-z_]+)+@[0-9]+\.[0-9]+\.[0-9]+(\.[0-9]+)?-((stable|beta|RC|alpha)(([.-]?\d+)*)?)?([.-]?dev)?(\+.*)?$`)

func TestProtonDriveAppVersionFromRcloneVersion(t *testing.T) {
	testCases := []struct {
		name          string
		rcloneVersion string
		want          string
	}{
		{
			name:          "release",
			rcloneVersion: "v1.73.5",
			want:          "external-drive-rclone@1.73.5-stable",
		},
		{
			name:          "dev build",
			rcloneVersion: "v1.74.0-DEV",
			want:          "external-drive-rclone@1.74.0-dev",
		},
		{
			name:          "beta build with extra metadata",
			rcloneVersion: "v1.74.0-beta.9519.990f33f2a.fix-protondrive-sdk-2026",
			want:          "external-drive-rclone@1.74.0-beta.9519+990f33f2a.fix-protondrive-sdk-2026",
		},
		{
			name:          "beta build with unsanitized branch name",
			rcloneVersion: "v1.74.0-beta.9519.990f33f2a.fix/protondrive-sdk-2026",
			want:          "external-drive-rclone@1.74.0-beta.9519+990f33f2a.fix-protondrive-sdk-2026",
		},
		{
			name:          "distribution build of a release",
			rcloneVersion: "v1.76.0-airos",
			want:          "external-drive-rclone@1.76.0-stable+airos",
		},
		{
			name:          "invalid version falls back to stable",
			rcloneVersion: "not-a-version",
			want:          "external-drive-rclone@1.0.0-stable",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			got := protonDriveAppVersionFromRcloneVersion(testCase.rcloneVersion)

			if got != testCase.want {
				t.Fatalf("unexpected app version: got %q, want %q", got, testCase.want)
			}
			if !protonDriveAppVersionPattern.MatchString(got) {
				t.Fatalf("app version %q does not match Proton pattern", got)
			}
		})
	}
}

func TestShouldRetry(t *testing.T) {
	ctx := context.Background()
	cancelledCtx, cancel := context.WithCancel(ctx)
	cancel()

	apiErr := func(status int, code proton.Code) error {
		return &proton.APIError{Status: status, Code: code, Message: "test"}
	}

	for _, tc := range []struct {
		name      string
		ctx       context.Context
		err       error
		wantRetry bool
	}{
		{"nil error", ctx, nil, false},
		{"cancelled context", cancelledCtx, errors.New("some error"), false},
		{"permanent validation error Code=200501 Status=422 (not retried)", ctx, apiErr(422, 200501), false},
		{"transient storage block error Code=200501 Status=500 (retried)", ctx, apiErr(500, 200501), true},
		{"server error Status=500", ctx, apiErr(500, 0), true},
		{"server error Status=502", ctx, apiErr(502, 0), true},
		{"server error Status=504", ctx, apiErr(504, 0), true},
		{"server error Status=503 (handled by SDK, not retried here)", ctx, apiErr(503, 0), false},
		{"rate limit Status=429 (handled by SDK, not retried here)", ctx, apiErr(429, 0), false},
		{"client error Status=400", ctx, apiErr(400, 0), false},
		{"client error Status=404", ctx, apiErr(404, 0), false},
		{"wrapped API error retried via errors.As", ctx, fmt.Errorf("wrapped: %w", apiErr(500, 0)), true},
		{"non-API error falls back to fserrors.ShouldRetry", ctx, errors.New("plain error"), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gotRetry, _ := shouldRetry(tc.ctx, tc.err)
			assert.Equal(t, tc.wantRetry, gotRetry)
		})
	}
}

// redirectedRequest returns the request an http.Client would make
// when a request for from is answered with a redirect to to.
func redirectedRequest(t *testing.T, from, to string) *http.Request {
	first, err := http.NewRequest("GET", from, nil)
	require.NoError(t, err)
	next, err := http.NewRequest("GET", to, nil)
	require.NoError(t, err)
	next.Response = &http.Response{Request: first}
	return next
}

func TestUpgradeHTTPSDowngrade(t *testing.T) {
	for _, tc := range []struct {
		name string
		from string
		to   string
		want string // "" when the request must be left alone
	}{
		{"same host, default ports", "https://drive-api.proton.me/drive/shares?ShowAll=1", "http://drive-api.proton.me/drive/shares", "https://drive-api.proton.me/drive/shares"},
		{"query is kept", "https://drive-api.proton.me/a", "http://drive-api.proton.me/b?x=1", "https://drive-api.proton.me/b?x=1"},
		{"explicit port 80", "https://drive-api.proton.me/a", "http://drive-api.proton.me:80/a", "https://drive-api.proton.me/a"},
		{"host case", "https://Drive-API.proton.me/a", "http://drive-api.proton.me/a", "https://drive-api.proton.me/a"},
		{"same explicit port", "https://localhost:8443/a", "http://localhost:8443/a", "https://localhost:8443/a"},
		{"default port keeps the port of the origin", "https://localhost:8443/a", "http://localhost/a", "https://localhost:8443/a"},
		{"IPv6", "https://[::1]:8443/a", "http://[::1]:8443/a", "https://[::1]:8443/a"},
		{"other host", "https://drive-api.proton.me/a", "http://example.com/a", ""},
		{"subdomain", "https://drive-api.proton.me/a", "http://evil.drive-api.proton.me/a", ""},
		{"other port", "https://drive-api.proton.me/a", "http://drive-api.proton.me:8080/a", ""},
		{"HTTPS redirect", "https://drive-api.proton.me/a", "https://drive-api.proton.me/b", ""},
		{"HTTP all along", "http://localhost/a", "http://localhost/b", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := redirectedRequest(t, tc.from, tc.to)
			got := upgradeHTTPSDowngrade(req)
			if tc.want == "" {
				assert.Nil(t, got)
				return
			}
			require.NotNil(t, got)
			assert.Equal(t, tc.want, got.URL.String())
			// The caller's request is not changed
			assert.Equal(t, tc.to, req.URL.String())
		})
	}

	// A request that is not a redirect is never touched
	first, err := http.NewRequest("GET", "http://localhost/a", nil)
	require.NoError(t, err)
	assert.Nil(t, upgradeHTTPSDowngrade(first))
}

// TestHTTPSUpgradeTransport plays Proton's redirect from HTTPS to
// plain HTTP on the same host and checks that the request arrives,
// with its credentials, without a plaintext hop, and that a redirect
// to plain HTTP elsewhere is still refused.
func TestHTTPSUpgradeTransport(t *testing.T) {
	ctx, ci := fs.AddConfig(context.Background())
	ci.InsecureSkipVerify = true

	var plainRequests int
	plain := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		plainRequests++
		_, _ = io.WriteString(w, "plain")
	}))
	defer plain.Close()

	var secure *httptest.Server
	secure = httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u, err := url.Parse(secure.URL)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		switch {
		case r.URL.Path == "/drive/shares" && r.URL.RawQuery != "":
			http.Redirect(w, r, "http://"+u.Host+"/drive/shares", http.StatusFound)
		case r.URL.Path == "/drive/shares":
			_, _ = io.WriteString(w, "shares for "+r.Header.Get("Authorization"))
		case r.URL.Path == "/elsewhere":
			http.Redirect(w, r, plain.URL+"/drive/shares", http.StatusFound)
		default:
			http.NotFound(w, r)
		}
	}))
	defer secure.Close()

	client := &http.Client{Transport: httpsUpgradeTransport{fshttp.NewTransport(ctx)}}

	get := func(path string) (*http.Response, error) {
		req, err := http.NewRequestWithContext(ctx, "GET", secure.URL+path, nil)
		require.NoError(t, err)
		req.Header.Set("Authorization", "Bearer token")
		return client.Do(req)
	}

	resp, err := get("/drive/shares?ShowAll=1")
	require.NoError(t, err)
	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	require.NoError(t, resp.Body.Close())
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Equal(t, "shares for Bearer token", string(body))

	_, err = get("/elsewhere")
	require.Error(t, err)
	assert.ErrorIs(t, err, rest.ErrHTTPSDowngrade)
	assert.Equal(t, 0, plainRequests)

	// Without the wrapper the same-host redirect is refused: this is
	// what the wrapper is for.
	bare := &http.Client{Transport: fshttp.NewTransport(ctx)}
	req, err := http.NewRequestWithContext(ctx, "GET", secure.URL+"/drive/shares?ShowAll=1", nil)
	require.NoError(t, err)
	_, err = bare.Do(req)
	require.Error(t, err)
	assert.ErrorIs(t, err, rest.ErrHTTPSDowngrade)
}
