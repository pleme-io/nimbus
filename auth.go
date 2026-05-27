package nimbus

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"golang.org/x/oauth2"
)

const (
	// defaultTokenTimeout bounds the gcloud token fetch so a wedged refresh
	// fails fast instead of hanging the caller.
	defaultTokenTimeout = 20 * time.Second
	// tokenLifetime is how long a fetched user token is treated as valid before
	// a refresh. gcloud does not report expiry; user tokens last ~1h, so we
	// refresh comfortably early.
	tokenLifetime = 50 * time.Minute
)

// GcloudTokenSource returns an oauth2.TokenSource backed by the local gcloud
// CLI's active user account — the credentials a developer already has from
// `gcloud auth login`. It needs no Application Default Credentials setup and
// changes nothing in the environment; tokens are cached and refreshed
// automatically.
//
// Why not ADC (the SDK default)? ADC requires a separate
// `gcloud auth application-default login`, and in many corporate / VPN setups
// its refresh stalls — whereas the user token the developer already holds just
// works. This source is the batteries-included default for nimbus.
func GcloudTokenSource() oauth2.TokenSource {
	return oauth2.ReuseTokenSource(nil, &gcloudTokenSource{timeout: defaultTokenTimeout})
}

type gcloudTokenSource struct{ timeout time.Duration }

func (g *gcloudTokenSource) Token() (*oauth2.Token, error) {
	ctx, cancel := context.WithTimeout(context.Background(), g.timeout)
	defer cancel()
	out, err := exec.CommandContext(ctx, "gcloud", "auth", "print-access-token").Output()
	if err != nil {
		if ctx.Err() != nil {
			return nil, fmt.Errorf("nimbus: gcloud token fetch timed out after %s: %w", g.timeout, ctx.Err())
		}
		return nil, fmt.Errorf("nimbus: `gcloud auth print-access-token` failed (is gcloud installed and `gcloud auth login` done?): %w", withStderr(err))
	}
	tok := strings.TrimSpace(string(out))
	if tok == "" {
		return nil, errors.New("nimbus: gcloud returned an empty access token")
	}
	return &oauth2.Token{AccessToken: tok, TokenType: "Bearer", Expiry: time.Now().Add(tokenLifetime)}, nil
}

// DefaultProject returns the gcloud CLI's configured project, or "" if none is
// set / gcloud is unavailable. Best-effort: callers should prefer an explicit
// WithProject when they know the target.
func DefaultProject() string {
	ctx, cancel := context.WithTimeout(context.Background(), defaultTokenTimeout)
	defer cancel()
	out, err := exec.CommandContext(ctx, "gcloud", "config", "get-value", "project").Output()
	if err != nil {
		return ""
	}
	p := strings.TrimSpace(string(out))
	if p == "(unset)" {
		return ""
	}
	return p
}

// withStderr enriches an exec error with the command's stderr when present.
func withStderr(err error) error {
	var ee *exec.ExitError
	if errors.As(err, &ee) && len(ee.Stderr) > 0 {
		return fmt.Errorf("%w: %s", err, strings.TrimSpace(string(ee.Stderr)))
	}
	return err
}
