package nimbus

import "testing"

func sample() Instances {
	return Instances{
		{Name: "auth-db-read-replica-staging", State: "RUNNABLE", PrimaryIP: "10.10.2.4", MasterName: "auth-db-primary-staging-mysql-8"},
		{Name: "auth-db-primary-staging-mysql-8", State: "RUNNABLE", PrimaryIP: "10.10.0.42"},
		{Name: "unified-db-read-replica-staging", State: "PENDING_CREATE", PrimaryIP: "10.10.2.5", MasterName: "unified-db-primary-staging-mysql-8"},
	}
}

func TestByNameAndState(t *testing.T) {
	xs := sample()
	if in, ok := xs.ByName("auth-db-read-replica-staging"); !ok || in.PrimaryIP != "10.10.2.4" {
		t.Errorf("ByName: got %+v ok=%v", in, ok)
	}
	if _, ok := xs.ByName("nope"); ok {
		t.Error("ByName should miss unknown name")
	}
	if got := xs.State("unified-db-read-replica-staging"); got != "PENDING_CREATE" {
		t.Errorf("State = %q", got)
	}
	if got := xs.State("nonexistent"); got != "" {
		t.Errorf("State of missing instance = %q, want empty", got)
	}
}

func TestReplicaQueries(t *testing.T) {
	xs := sample()
	if rr := xs.ReadReplicas(); len(rr) != 2 {
		t.Errorf("ReadReplicas = %d, want 2", len(rr))
	}
	if !xs[0].IsReplica() || xs[1].IsReplica() {
		t.Error("IsReplica classification wrong")
	}
	if !xs[0].Running() || xs[2].Running() {
		t.Error("Running classification wrong")
	}
	if got := xs.WithPrefix("auth-db"); len(got) != 2 {
		t.Errorf("WithPrefix(auth-db) = %d, want 2", len(got))
	}
}

func TestShortName(t *testing.T) {
	cases := map[string]string{
		"dbk-staging-314422:auth-db-primary-staging-mysql-8": "auth-db-primary-staging-mysql-8",
		"plain-name": "plain-name",
		"":           "",
	}
	for in, want := range cases {
		if got := shortName(in); got != want {
			t.Errorf("shortName(%q) = %q, want %q", in, got, want)
		}
	}
}
