# Context: internal/primer — the prime contract

## What this is

Renders bpr's **agent contract**: the one document `bpr prime` emits so an agent learns the whole CLI — commands, flags, id scheme, output shapes, error codes, workflow, guardrails — without exploring or guessing. The keystone of "built for agents": if it drifts, every agent is misled.

## Mental model

- `primer.go` — `Data` (the full contract struct), `New(version, cmds, env)` assembles it, `DetectEnv()` reads live auth/connection state.
- `markdown.go` — renders `Data` as Markdown for a TTY; `Data` marshals straight to JSON otherwise.

`New` is called by `internal/command/agent` with the **live registry's** command list.

## Important invariants

- **Two sources of truth, by design.** The `Commands` list is passed in from the live registry, so it auto-syncs. **Everything else is hand-maintained here** and will silently drift if you forget it: `globals`, `searchSyntax`, `idScheme`, `outputContract`, `workflow`, `guards`, `errorCodes()`. These are package-level `var`/`const`/func — *not* derived from code.
- **The contract must match real behavior.** When you change one of these, update the matching slice in `primer.go` in the same change:
  - add/remove a global flag → `globals` (and `cli/globals.go`).
  - change the query DSL → `searchSyntax` (and [[../query/CLAUDE]]).
  - add an `apperr` code an agent can hit → `errorCodes()`.
  - add/retire a command or workflow step → it appears via the registry, but check `workflow`/`guards` for stale mentions.
- **No guessing language.** Guardrails tell agents to use only listed commands and not invent flags — so the listed set must be complete and accurate.

## Common change patterns

- **Document a new capability for agents** → update the relevant hand-maintained slice; keep wording terse and imperative (it is read by a model).
- **A new error code** → add to `errorCodes()` with a one-line recovery meaning.

## Verification

```
go test ./internal/primer/...
just run -- prime          # eyeball the Markdown
just run -- prime --json   # the machine contract
```

## Related context

- `internal/command/agent` — calls `primer.New` with the registry's commands.
- [[../query/CLAUDE]], `internal/cli/globals.go`, `../apperr/` — the upstreams the hand-maintained slices must mirror.
- Root `CLAUDE.md` vocabulary — *prime contract*.
