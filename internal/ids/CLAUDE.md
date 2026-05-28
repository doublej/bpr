# Context: internal/ids — short stable ids

## What this is

Hides Beeper's opaque, fully-qualified Matrix ids behind short, stable, collision-resistant **short ids** (`CHT-7Q2X`, `MSG-…`, `ACC-…`, `USR-…`) and resolves them back to **raw ids** across separate CLI invocations.

## Mental model

- `id.go` — `Short(prefix, raw)` derives the short id: `sha256(prefix + ":" + raw)` → 4 Crockford-base32 chars. Pure and deterministic. Prefix constants `Chat`/`Message`/`Account`/`User`.
- `store.go` — `Store`, a `short → raw` map persisted to `$CACHE/bpr/ids.json`. `Register` records a mapping (used by the `beeper` converters); `Resolve` turns user input back into a raw id (short id → raw; anything else passes through unchanged). `Flush` writes atomically (tmp + rename, 0600) only when dirty.
- `matrix.go` — `StripMatrix` reduces `@alice:beeper.com` → `alice`, `!room:server` → `room`. For display text only.

## Important invariants

- **Stability**: the same `(prefix, raw)` must always yield the same short id, so an id survives re-query, filter, and sort. `Short` is therefore a pure hash — do not introduce per-run state, counters, or randomness.
- **Reversibility is best-effort, not guaranteed.** The store is a **regenerable cache**: deleting `ids.json` only means re-running a list/get to repopulate. `Resolve` must pass unknown input through unchanged (raw ids are accepted as input directly). Never error on a cache miss here.
- **Short ids are canonical uppercase**; `Resolve` is case-insensitive for them, but raw ids (e.g. `@user:server`) are matched exactly as typed.
- **Persistence is non-fatal**: a missing/unreadable file yields an empty store (best-effort `json.Unmarshal`). Don't promote cache I/O errors into user-facing failures.

## Common change patterns

- **New entity kind** → add a prefix constant in `id.go`; converters in `internal/beeper/convert.go` call `s.Register(ids.NewKind, raw)`.
- **Changing the short-id encoding** is a breaking change: it invalidates every persisted mapping and every id a user has copied. Avoid; if unavoidable, treat as a cache reset.

## Verification

```
go test ./internal/ids/...
```

`ids_test.go` covers `Short`/`StripMatrix`; `store_test.go` covers register/resolve/flush.

## Related context

- [[../beeper/CLAUDE]] — calls `Register` during conversion (the only writer of short ids).
- `../session/` — a separate cache for `@1`/`@last` refs; resolved before id resolution in `cli.Deps.ResolveRef`.
- Root `CLAUDE.md` vocabulary — *short id* vs *raw id*.
