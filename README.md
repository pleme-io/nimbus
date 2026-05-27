# nimbus

A batteries-included, cohesive Go client for Google Cloud — normalized
construction with sensible defaults, authenticating against your **existing
local gcloud credentials** (no Application Default Credentials, no environment
changes), exposing typed primitives that are friendlier than parsing `gcloud`
CLI text.

Sibling to [`borealis`](https://github.com/pleme-io/borealis) (terminal) and
[`shikumi-go`](https://github.com/pleme-io/shikumi-go) (config) in the pleme-io
Go toolkit.

## Why

The Cloud SDKs default to Application Default Credentials. In many corporate /
VPN setups ADC requires a separate `gcloud auth application-default login` and
its refresh can stall — while the user token you already have from
`gcloud auth login` just works. nimbus authenticates with that token by default
(`GcloudTokenSource`), cached and auto-refreshed, so it works out of the box
against your creds with nothing to set up.

## Usage

```go
c, err := nimbus.New(ctx, nimbus.WithProject("my-project"))
if err != nil {
    return err
}

// One API call returns all instances as a queryable, typed collection —
// no per-instance `gcloud describe`, no text parsing.
insts, err := c.SQL().List(ctx)
for _, in := range insts.ReadReplicas() {
    fmt.Println(in.Name, in.State, in.PrimaryIP, in.MasterName)
}

// Point probes:
state := insts.State("auth-db-read-replica-staging") // "" if absent
in, found, err := c.SQL().Get(ctx, "some-instance")
```

`nimbus.New(ctx)` with no options is the supported path: gcloud-user-credential
auth and the gcloud-configured project. Override with `WithProject` /
`WithTokenSource`.

## Surface

- **Auth** — `GcloudTokenSource()`, `DefaultProject()`.
- **Client** — `New(ctx, ...Option)`, `WithProject`, `WithTokenSource`.
- **Cloud SQL** — `Client.SQL()`: `List`, `Get`; `Instances` helpers
  `ByName`, `State`, `ReadReplicas`, `WithPrefix`, `Names`; `Instance` with
  `IsReplica`, `Running`, and the raw API resource.

## License

MIT
