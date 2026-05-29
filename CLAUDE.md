# bpr

> Better Beeper CLI for Agents

## What this is

A Beeper Desktop CLI designed for LLM agents. It wraps the official Go SDK (`github.com/beeper/desktop-api-go/v5`) behind a hard adapter boundary and exposes short stable ids, output that switches to JSON when piped, structured errors with hints, and a one-shot `prime` contract. `go` manages the module; errors bubble up to `main`, which maps them to an exit code.

<vocabulary>
Use these names exactly — they are this project's ubiquitous language.

- **short id** — the `CHT-`/`MSG-`/`ACC-`/`USR-` handle; the only id form ever *shown* to users.
- **raw id** — the opaque Beeper/Matrix id behind a short id; accepted as input, never displayed.
- **Chat** — a conversation (`domain.Chat`, `CHT-`). Not "conversation", "thread", or "room".
- **Message** — `domain.Message`, `MSG-`.
- **Account** — a connected network login (`domain.Account`, `ACC-`). The platform name is its **Network** field — not itself an "account".
- **Contact** — a person on an account; the user-facing word for `domain.User` (`USR-`). The *type* is `User`, the *command/word* is `contacts`.
- **Spec** — a parsed query (`query.Spec`): free text + filters.
- **Query** — the backend request (`beeper.Query`) a Spec folds into at the command layer.
- **Ref** — a positional handle (`@1`..`@N`, `@last`) into the last result set.
- **watch** — subscribing to a Chat's updates, pull-style: `watch check` returns only Messages newer than the watermark, then advances it. No daemon — bpr is one-shot.
- **subscription** — a watched Chat (`watch.Sub`): a `CHT-` id plus a watermark; persisted in `~/.config/bpr/watch.json`.
- **watermark** — the `Since` timestamp on a subscription: the newest Message already seen, so a check returns only what arrived after it.
- **auth cache** — the per-working-directory access-token store (`internal/authcache`, macOS Keychain, TTL'd). A fallback for `BEEPER_ACCESS_TOKEN`: `bpr auth login` caches it, commands read it when the env var is unset. The env var always wins.
- **verb-group** — a top-level command package (chats, messages, …) doing 2nd-level dispatch on `args[0]`.
- **the seam** — the `internal/beeper` adapter boundary; the only SDK importer.
- **prime contract** — the agent-orientation document emitted by `bpr prime` (built in `internal/primer`).
</vocabulary>

## Mental model

```
main.go                  # thin: main() → cli.Main(os.Args[1:], registry()) → exit code
internal/
  cli/                   # composition root: globals pre-parse, registry, dispatch, help, error→exit
  command/<group>/       # one verb-group per dir (chats, messages, count, open, pick, send, takeout, accounts, contacts, doctor, config, upgrade, agent, watch, auth, meta); 2nd-level dispatch on args[0]
  beeper/                # THE SDK adapter — the only package importing the SDK; + beepertest fake
  domain/                # bpr's own flat models — zero SDK imports
  ids/                   # short stable ids (CHT-/MSG-/ACC-/USR-) + Matrix strip + persistent short→raw store
  query/                 # compact search syntax (from:/has:/is:/after:/before:) → Spec + Jaccard rank; zero SDK imports
  session/               # persists last result set for @1/@last refs (regenerable cache)
  render/                # adaptive output: tables (TTY) vs JSON (piped), --out files, structured errors
  primer/                # the `prime` agent contract (Markdown + JSON)
  apperr/                # structured code/message/hint/category/retryable errors
  settings/              # persisted user defaults (~/.config/bpr/config.json)
  authcache/             # per-CWD access-token cache (macOS Keychain, TTL'd); BEEPER_ACCESS_TOKEN fallback
```

The runtime path is `binary → main → cli.Main → registry dispatch → command → beeper adapter → SDK`. `main` only builds the registry and maps the returned error to an exit code. New behaviour is a new `command/<group>` package (registered in `main`) or a method on the `beeper.Client` interface; the adapter boundary keeps everything above it testable against `beepertest.Fake`.

**Context boundaries** — before changing one of these, read its package packet (each has its own `CLAUDE.md`): `internal/beeper/` (the SDK seam), `internal/cli/` (dispatch + Deps + error→exit), `internal/ids/` (short↔raw id store), `internal/query/` (the search DSL), `internal/render/` (output contract), `internal/primer/` (the `prime` contract), `internal/authcache/` (the per-CWD token cache).

## Invariants

- Go 1.24. One sanctioned dependency — the Beeper SDK `github.com/beeper/desktop-api-go/v5`, imported only inside `internal/beeper`. Add further deps only with a reason (`go get` + `go mod tidy`); keep `go.mod`/`go.sum` committed.
- The SDK seam is absolute: nothing outside `internal/beeper/*` imports `beeperdesktopapi`/`shared`/`option`/`param`. Above it, only `domain` types and short ids exist, so a raw Matrix id cannot structurally reach the user.
- `go vet ./...` must be clean — it is the lint bar.
- `gofmt` is non-negotiable: all `.go` files stay formatted (`just fmt`).
- `main` is thin; real logic lives in testable functions that return `error`.
- Errors surface — return them up to `main`. Do not `panic` for expected failures or discard errors with `_`.
- Functions stay small (5–10 lines target, 20 max); ≤2 params where practical.

## Common change patterns

- **Add a verb-group command** → new `internal/command/<group>` package implementing `cli.Command` (Name/Summary/Usage/Run with 2nd-level dispatch on `args[0]`); register it in `main.registry()`.
- **Add a subcommand** → a new `case` in that group's `Run` switch plus one small `run<Sub>` function.
- **Add a Beeper capability** → add a method to `beeper.Client`, implement it in the adapter (+ a converter), and stub it in `beepertest.Fake`.
- **Add a global flag** → parse it in `cli/globals.go` and thread it through `Deps`.
- **Add a dependency** → `go get <module>` then `go mod tidy` (justify per agent.md).

## Verification

Run `just check` after every change. It composes:

`just-fmt-check` + `loc-check` + `dir-check` + `fmt-check` + `lint` (`go vet`) + `test`

Recipe reference:

- `just lint` — `go vet ./...`
- `just fmt` / `just fmt-check` — `gofmt -w .` / fail if any file is unformatted
- `just test` — `go test ./...`
- `just smoke` — live smoke test against Beeper Desktop (no-op without `BEEPER_ACCESS_TOKEN`)
- `just run -- <args>` — `go run .`
- `just build` / `just build-release` — compile all packages / stripped release binary into `bin/`
- `just loc-check` / `just dir-check` — file-size and per-directory thresholds from `.quality.json`
- `just just-fmt-check` — verify Justfile formatting
- `just update-scaffold` — pull updates from the cookiecutter template

## Related context

- [agent.md](agent.md) — verify loop, auto-fix commands, common tasks, boundaries
- `.claude/` — Claude Code settings, scaffold-update hook, library-freshness hook, diagnostic logging
- `.quality.json` — loc / dir thresholds (single source of truth)
- High-value packages carry their own context packets: `internal/{beeper,cli,ids,query,render,primer,authcache}/CLAUDE.md`. When a package grows a distinct mental model or invariant of its own, add one following the `claude-md-tree` skill's context-packet pattern.
