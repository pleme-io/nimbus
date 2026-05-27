package nimbus

import (
	"context"
	"fmt"
	"strings"

	"google.golang.org/api/googleapi"
	"google.golang.org/api/sqladmin/v1"
)

// SQL is the Cloud SQL primitive surface, reached via Client.SQL.
type SQL struct{ c *Client }

// Instance is a typed Cloud SQL instance — the fields a caller would otherwise
// extract from `gcloud sql instances ... --format=value(...)`, already
// structured. Raw holds the underlying API resource for fields not surfaced
// here.
type Instance struct {
	Name            string
	State           string // RUNNABLE, PENDING_CREATE, FAILED, MAINTENANCE, ...
	DatabaseVersion string // e.g. MYSQL_8_0
	Region          string
	IPs             []string // all assigned addresses, PRIVATE first
	PrimaryIP       string   // the first address (PRIVATE preferred)
	MasterName      string   // short name of the master instance (replicas only)
	ReplicaNames    []string // short names of this instance's replicas

	Raw *sqladmin.DatabaseInstance
}

// IsReplica reports whether the instance is a read replica (has a master).
func (in Instance) IsReplica() bool { return in.MasterName != "" }

// Running reports whether the instance state is RUNNABLE.
func (in Instance) Running() bool { return in.State == "RUNNABLE" }

// Instances is a queryable collection of Cloud SQL instances.
type Instances []Instance

// List returns every Cloud SQL instance in the client's project in a single
// (paginated) API call — far cheaper than one `gcloud describe` per instance.
func (s *SQL) List(ctx context.Context) (Instances, error) {
	var out Instances
	err := s.c.sql.Instances.List(s.c.project).Pages(ctx, func(p *sqladmin.InstancesListResponse) error {
		for _, di := range p.Items {
			out = append(out, newInstance(di))
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("nimbus: list cloud sql instances in %s: %w", s.c.project, err)
	}
	return out, nil
}

// Get fetches a single instance by name. found is false (with nil error) when
// the instance does not exist — the common "is it gone yet?" probe.
func (s *SQL) Get(ctx context.Context, name string) (inst Instance, found bool, err error) {
	di, err := s.c.sql.Instances.Get(s.c.project, name).Context(ctx).Do()
	if isNotFound(err) {
		return Instance{}, false, nil
	}
	if err != nil {
		return Instance{}, false, fmt.Errorf("nimbus: get cloud sql instance %s: %w", name, err)
	}
	return newInstance(di), true, nil
}

// ByName returns the instance with the given name, if present.
func (xs Instances) ByName(name string) (Instance, bool) {
	for _, in := range xs {
		if in.Name == name {
			return in, true
		}
	}
	return Instance{}, false
}

// State returns an instance's state, or "" if it is not in the collection — the
// in-memory equivalent of a describe-state probe.
func (xs Instances) State(name string) string {
	if in, ok := xs.ByName(name); ok {
		return in.State
	}
	return ""
}

// ReadReplicas returns only the instances that are read replicas.
func (xs Instances) ReadReplicas() Instances {
	var out Instances
	for _, in := range xs {
		if in.IsReplica() {
			out = append(out, in)
		}
	}
	return out
}

// WithPrefix returns instances whose name starts with prefix.
func (xs Instances) WithPrefix(prefix string) Instances {
	var out Instances
	for _, in := range xs {
		if strings.HasPrefix(in.Name, prefix) {
			out = append(out, in)
		}
	}
	return out
}

// Names returns the instance names, in order.
func (xs Instances) Names() []string {
	out := make([]string, len(xs))
	for i, in := range xs {
		out[i] = in.Name
	}
	return out
}

func newInstance(di *sqladmin.DatabaseInstance) Instance {
	in := Instance{
		Name:            di.Name,
		State:           di.State,
		DatabaseVersion: di.DatabaseVersion,
		Region:          di.Region,
		ReplicaNames:    shortNames(di.ReplicaNames),
		Raw:             di,
	}
	for _, a := range di.IpAddresses {
		in.IPs = append(in.IPs, a.IpAddress)
	}
	if len(in.IPs) > 0 {
		in.PrimaryIP = in.IPs[0]
	}
	if di.MasterInstanceName != "" {
		in.MasterName = shortName(di.MasterInstanceName)
	}
	return in
}

// shortName strips a "project:instance" qualifier down to the instance name.
func shortName(qualified string) string {
	if i := strings.LastIndex(qualified, ":"); i >= 0 {
		return qualified[i+1:]
	}
	return qualified
}

func shortNames(qualified []string) []string {
	if len(qualified) == 0 {
		return nil
	}
	out := make([]string, len(qualified))
	for i, q := range qualified {
		out[i] = shortName(q)
	}
	return out
}

func isNotFound(err error) bool {
	var ae *googleapi.Error
	if e, ok := err.(*googleapi.Error); ok {
		ae = e
	}
	return ae != nil && ae.Code == 404
}
