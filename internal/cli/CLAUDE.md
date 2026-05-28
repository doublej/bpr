# Context: internal/cli — the composition root

## What this is

Parses global flags, assembles the shared `Deps`, dispatches to a verb-group command, and maps the returned error to a process exit code. Command packages import `cli`; `cli` imports none of them — so `main` wires the registry without an import cycle.

## Mental model

- `cli.go` — `Main(args, reg)`: parse globals → load settings → open the id store → resolve render mode once → dispatch → `fail()` maps error to exit code. Also defines `Deps` (the services threaded into every command) and its helpers (`SearchQuery`, `ResolveRef`/`RefShort`, `Remember`, `Dispatch`, `CapNotice`).
- `globals.go` — `parseGlobals`: pulls `--json`, `-q`, `--limit`, `--account`, `--fields`, `--out` from *anywhere* on the line, leaving the verb + its args in `Rest`.
- `registry.go` — `Command` interface (Name/Summary/Usage/Run), `RawArtifact` marker, and the registration-order `Registry`.
- `help.go` — top-level help / unknown-command output.

## Important invariants

- **Globals are positional-free.** An agent won't recall flag position, so `parseGlobals` accepts them anywhere. Keep new globals here and thread them through `Deps` — do not re-parse flags inside a command for cross-cutting concerns.
- **Mode is resolved once** (`mode()` → `render.ResolveMode`) before dispatch and never re-decided downstream. Explicit `--json` wins; `RawArtifact` commands stay Human unless `--json`; otherwise non-TTY → JSON.
- **`fail()` is the only error→exit mapper.** Structured `apperr.Error` renders as-is and uses its own exit code; an `ExitError` carries a bare code (command already printed its own output, e.g. `doctor`); anything else is wrapped as an internal error. Commands return errors — they do not call `os.Exit`.
- **Ref before id.** `ResolveRef` expands an `@N`/`@last` ref first, then falls back to short/raw id resolution. Preserve that order.
- **`cli` must not import command packages** (import-cycle guard). Cross-command calls go through `Deps.Dispatch`.

## Common change patterns

- **Add a global flag** → parse in `globals.go`, add a field to `Globals`, thread into `Deps` in `deps()`, consume in commands.
- **Add a shared command service** → a method on `Deps` (keep it small; commands stay thin).
- **A new error→exit behavior** → extend `fail()` / `apperr` categories, not ad-hoc exits.

## Verification

```
go test ./internal/cli/...
go vet ./internal/cli/...
```

## Related context

- [[../render/CLAUDE]] — the `Renderer` built here from the resolved `Mode`.
- [[../query/CLAUDE]] — `SearchQuery` folds a `Spec` into a `beeper.Query`.
- `../apperr/` — the structured error type `fail()` renders.
- `main.go` — builds the `Registry` and calls `Main`.
