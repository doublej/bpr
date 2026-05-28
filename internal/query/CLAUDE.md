# Context: internal/query — the search DSL

## What this is

Parses bpr's compact search syntax into a `Spec` that the command layer folds into a backend `beeper.Query`. Plus a mechanical, dependency-free relevance ranker. Zero SDK imports.

## Mental model

- `query.go` — the grammar and `Spec`. Bare words are literal text; recognized `key:value` tokens narrow the search. `Parse(args)` → `Spec`.
- `filters.go` — value normalization for `from:` (sender), `has:` (media-type map → backend set), `is:` (group/single).
- `dates.go` — `after:`/`before:` value parsing: relative offset (`7d`/`2w`/`12h`), ISO date (`2006-01-02`), or RFC3339.
- `rank.go` — `RankOrder(terms, docs)`: orders by descending **Jaccard** overlap of lowercased word sets, stable on ties. This is the seam where embeddings would later slot in behind the same signature.

The flow: command collects args → `query.Parse` → `Spec` → `cli.Deps.SearchQuery(spec)` → `beeper.Query` (which also resolves a short-id sender to raw and applies account/limit).

## Important invariants

- **The grammar is frozen at v1**: the recognized keys are exactly `from`, `has`, `is`, `after`, `before`. Adding/renaming a key is a contract change — update `recognized()`, `Spec.apply()`, **and** `internal/primer` `searchSyntax` (it is hand-maintained and will drift otherwise — see [[../primer/CLAUDE]]).
- **Unrecognized `key:value` is literal text, not an error.** A URL or a time like `3:00` in a message must still search. Only a *recognized* filter with a *bad value* errors (`has:banana`, `after:nope`).
- **A zero field means "no filter".** Never send an empty filter as a constraint.
- **Filtering is server-side.** `Spec`/`Query` describe intent; this package does not filter result rows itself. `RankOrder` only re-orders (it never drops rows).

## Common change patterns

- **New filter value** (e.g. a new `has:` type) → extend the map/switch in `filters.go` and its error hint; mirror it in primer `searchSyntax`.
- **New date format** → extend `dates.go` and the hint string.
- **Better ranking** → replace the body of `RankOrder`/`jaccard`, keep the `(terms, docs) []int` signature.

## Verification

```
go test ./internal/query/...
```

Tests pin the grammar (literal-colon passthrough, bad-value errors) and date parsing. Anchor relative dates with the test's injected `now`, not `time.Now()`.

## Related context

- `internal/cli/cli.go` `SearchQuery` — folds `Spec` → `beeper.Query`.
- [[../primer/CLAUDE]] — the hand-written `searchSyntax` that must mirror this grammar.
