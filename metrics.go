package nimbus

import (
	"context"
	"fmt"
	"time"

	monitoring "google.golang.org/api/monitoring/v3"
	"google.golang.org/api/option"
)

// monitoring lazily builds the Cloud Monitoring service (shares the client's
// token source) — created on first use so callers that never read metrics pay
// nothing for it.
func (c *Client) monitoring(ctx context.Context) (*monitoring.Service, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.mon != nil {
		return c.mon, nil
	}
	svc, err := monitoring.NewService(ctx, option.WithTokenSource(c.ts))
	if err != nil {
		return nil, fmt.Errorf("nimbus: init cloud monitoring service: %w", err)
	}
	c.mon = svc
	return c.mon, nil
}

// ReplicaLag returns a read replica's current replication lag in seconds, read
// from Cloud Monitoring (cloudsql.googleapis.com/database/replication/
// replica_lag) — the live signal the instance resource does not carry. ok is
// false when no recent point is reported (e.g. a freshly created replica whose
// metrics have not yet populated), which callers treat as "not ready".
func (s *SQL) ReplicaLag(ctx context.Context, name string) (seconds int, ok bool, err error) {
	svc, err := s.c.monitoring(ctx)
	if err != nil {
		return 0, false, err
	}
	now := time.Now()
	filter := fmt.Sprintf(
		`metric.type="cloudsql.googleapis.com/database/replication/replica_lag" AND resource.labels.database_id="%s:%s"`,
		s.c.project, name)
	resp, err := svc.Projects.TimeSeries.List("projects/"+s.c.project).
		Filter(filter).
		IntervalStartTime(now.Add(-5 * time.Minute).Format(time.RFC3339)).
		IntervalEndTime(now.Format(time.RFC3339)).
		Context(ctx).Do()
	if err != nil {
		return 0, false, fmt.Errorf("nimbus: replica lag for %s: %w", name, err)
	}
	// Points are returned newest-first; take the most recent reported value.
	for _, ts := range resp.TimeSeries {
		for _, p := range ts.Points {
			if p.Value == nil {
				continue
			}
			switch {
			case p.Value.Int64Value != nil:
				return int(*p.Value.Int64Value), true, nil
			case p.Value.DoubleValue != nil:
				return int(*p.Value.DoubleValue), true, nil
			}
		}
	}
	return 0, false, nil
}
