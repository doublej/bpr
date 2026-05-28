# Context: internal/render — the output contract

## What this is

Resolves the output mode once and emits either a dense human view (TTY) or machine JSON (piped), keeping stdout a clean payload. This package *is* the "switches to JSON when piped" promise.

## Mental model

- `mode.go` — `Mode` (`Human`/`JSON`), `ResolveMode(explicitJSON, isTTY, raw)`, and `IsTTY()` (stdlib `os.Stdout.Stat` char-device check). Mode is decided once in `cli.Main` and passed in.
- `render.go` — `Renderer`: `Emit(human, machine)` (human string vs JSON, or to `--out` file), `Scalar` (bare value, identical in both modes — pipes into the next command), `Notice` (stderr diagnostics), `Fail` (structured error: JSON envelope on stdout in JSON mode, human hint on stderr otherwise).
- `table.go` / `fields.go` — dense table chrome for Human mode; `--fields` projection for JSON.

## Important invariants

- **stdout is data; stderr is diagnostics.** Payload → `Out`; notices/errors-in-human-mode → `Diag`. Never print a notice to stdout — it corrupts a pipe.
- **`Scalar` is byte-identical in both modes.** Ids and paths print bare so `bpr send … | next` works. Don't wrap a scalar in an envelope.
- **`Fail` in JSON mode prints the error envelope to *stdout*** (so an agent parsing stdout sees the failure); in Human mode it prints a hint to stderr. Keep both paths.
- **`--out` diverts machine data to a file** and prints only the path — this is how a large pull stays out of the agent's context. `.jsonl` suffix → one object per line; otherwise pretty JSON.
- **No box-drawing/ANSI chrome that breaks scannability**; the Human view is dense but plain.

## Common change patterns

- **A command that prints a record/list** → build a human string and the machine value, call `Out.Emit(human, machine)`. Don't branch on mode inside the command — `Emit` does that.
- **A bare id/path result** → `Out.Scalar(s)`.
- **A truncation/heads-up** → `Out.Notice(...)` (or `Deps.CapNotice`).
- **A new artifact command** (stays Markdown when piped) → implement `cli.RawArtifact`.

## Verification

```
go test ./internal/render/...
```

When testing, set `Out`/`Diag` to buffers and assert stdout vs stderr separately.

## Related context

- `internal/cli/cli.go` — resolves `Mode`, builds the `Renderer`, sets `Fields`/`OutPath`.
- `../apperr/` — the `*apperr.Error` shape `Fail` renders.
- Root `CLAUDE.md` — the output contract is part of the `prime` promise ([[../primer/CLAUDE]]).
