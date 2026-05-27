// Package nimbus is a batteries-included, cohesive Go client for Google Cloud.
//
// It favours normalized construction with sensible defaults — nimbus.New(ctx)
// just works — authenticating against the developer's existing local gcloud
// credentials (no Application Default Credentials, no environment changes; see
// GcloudTokenSource), and exposes typed primitives that are friendlier than
// parsing `gcloud` CLI text: one call returns structured, queryable data.
//
// Today nimbus covers Cloud SQL (the primitive most needed by pleme-io
// tooling). It is structured so additional services slot in under the same
// Client without changing how callers authenticate or construct it.
package nimbus

import (
	"context"
	"fmt"
	"sync"

	"golang.org/x/oauth2"
	monitoring "google.golang.org/api/monitoring/v3"
	"google.golang.org/api/option"
	"google.golang.org/api/sqladmin/v1"
)

// Client is an authenticated handle onto a Google Cloud project. Construct it
// with New; reach services through its accessors (e.g. SQL).
type Client struct {
	project string
	ts      oauth2.TokenSource
	sql     *sqladmin.Service

	mu  sync.Mutex
	mon *monitoring.Service // lazily created (Cloud Monitoring, for metrics)
}

type config struct {
	project string
	ts      oauth2.TokenSource
}

// Option customizes Client construction. The zero-option call is the supported,
// batteries-included path; options are for overrides.
type Option func(*config)

// WithProject sets the target project explicitly. Without it, New falls back to
// the gcloud CLI's configured project (DefaultProject).
func WithProject(project string) Option {
	return func(c *config) { c.project = project }
}

// WithTokenSource overrides how the client authenticates. The default is
// GcloudTokenSource (the local gcloud user credentials).
func WithTokenSource(ts oauth2.TokenSource) Option {
	return func(c *config) { c.ts = ts }
}

// New constructs a Client with sensible defaults: gcloud-user-credential auth
// and the gcloud-configured project. Pass options to override either.
func New(ctx context.Context, opts ...Option) (*Client, error) {
	cfg := config{ts: GcloudTokenSource()}
	for _, fn := range opts {
		fn(&cfg)
	}
	if cfg.project == "" {
		cfg.project = DefaultProject()
	}
	if cfg.project == "" {
		return nil, fmt.Errorf("nimbus: no project set — pass WithProject or set one via `gcloud config set project`")
	}
	svc, err := sqladmin.NewService(ctx, option.WithTokenSource(cfg.ts))
	if err != nil {
		return nil, fmt.Errorf("nimbus: init cloud sql admin service: %w", err)
	}
	return &Client{project: cfg.project, ts: cfg.ts, sql: svc}, nil
}

// Project returns the project this client targets.
func (c *Client) Project() string { return c.project }

// SQL returns the Cloud SQL primitive surface.
func (c *Client) SQL() *SQL { return &SQL{c: c} }
