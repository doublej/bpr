# Context: internal/beeper — the SDK seam

## What this is

The sole adapter over the Beeper Desktop SDK (`github.com/beeper/desktop-api-go/v5`). This is **the seam**: the only package in the tree allowed to import the SDK. Everything above it speaks `domain` types and short ids.

## Mental model

- `client.go` — the `Client` interface (the capability surface bpr needs), plus the boundary value types `Query`, `SendParams`, `Config`. Expressed entirely in `domain` types and raw ids.
- `adapter.go` — the real implementation: calls the SDK, hands raw ids through the converters.
- `convert.go` — one-directional mapping SDK struct → `domain` type. Every converter takes the `ids.Store` and calls `s.Register(...)`, so a raw id becomes a short id *at this boundary* and nowhere else.
- `beepertest/fake.go` — an in-memory `Client` used by every command test. No network, no SDK calls.

Both the real adapter and the fake implement `Client`; the command layer only ever holds the interface.

## Important invariants

- **Only this package imports the SDK** (`beeperdesktopapi`, `shared`, `option`, `param`). This is absolute — it is what keeps a raw Matrix id from structurally reaching the user. Do not import the SDK above this seam, ever.
- **Nothing SDK-shaped crosses out.** Methods return `domain` types and raw-id strings only. No SDK struct in a signature, return, or error.
- **Conversion registers short ids.** Every `convert*` builds its `domain` value via `s.Register(ids.X, rawID)` (see [[../ids/CLAUDE]]). Matrix ids that surface as text (sender, user) are run through `ids.StripMatrix`, not exposed raw.
- **SDK churn is confined here.** The `/v5` in the import path is a version seam; an upgrade touches only this package.

## Common change patterns

- **Add a Beeper capability** → add a method to `Client` (`client.go`), implement it in `adapter.go`, add a converter in `convert.go`, then add the matching stub/state to `beepertest.Fake`. The fake must satisfy `Client` or the build breaks — that compile error is the reminder.
- **A new SDK field you want to surface** → add it to the `domain` type first, then map it in the relevant `convert*`.

## Verification

```
go test ./internal/beeper/...
go vet ./internal/beeper/...
```

A dropped `Client` method or signature drift fails the fake's compile-time conformance.

## Related context

- [[../ids/CLAUDE]] — the short↔raw id store the converters write into.
- `../domain/` — the flat output types (zero SDK imports).
- Root `CLAUDE.md` — the global "SDK seam is absolute" invariant.
