# Context: internal/authcache — the per-CWD token cache

## What this is

A fallback source for the Beeper access token: when `BEEPER_ACCESS_TOKEN` is unset,
a command reads a **fresh, per-working-directory** token from the **macOS Keychain**
instead. So an agent authenticates once per project (`bpr auth login`) and can drop
the secret from its environment. The env var, when set, always wins.

## Mental model

- `authcache.go` — the whole package. Public surface: `Store(token, ttl)`,
  `Token()` (fresh cached token or `""`), `Clear()`, `Status() Info`, `Available()`.
  The secret store is the `vault` interface; the real backend (`keychain`) shells out
  to the `security` CLI, keyed by `service="bpr"` + account = the working directory.
- The stored value is a JSON `entry{token, expires}` — the expiry travels **with**
  the token in the Keychain item, so there is no plaintext sidecar.

## Important invariants

- **CWD is the key.** Account = `os.Getwd()`; each directory has its own token.
- **Env wins.** `cli.beeperEnv` only calls `Token()` when `BEEPER_ACCESS_TOKEN` is
  empty. Never make the cache override an explicit env var.
- **A miss is never an error.** `Token()`/`lookup` swallow not-found / missing-`security`
  / bad-JSON and return "no token". Only `Store`/`Clear` surface write errors.
- **Expiry is enforced on read.** `Token()` returns `""` once `now > expires`, even
  though the Keychain has no native TTL.
- **Encrypted at rest, but `login` exposes the secret in argv.** The token is passed
  to `security add-generic-password -w <json>`, so it is briefly visible via `ps`
  during that one call. Acceptable for a single-user dev machine; documented, not hidden.
- **Darwin-only backend.** `Available()` gates the `auth` command; off darwin the
  `security` exec just fails and every lookup is a clean miss.

## Common change patterns

- **Swap the secret store** (e.g. a Linux secret service) → add a `vault` impl and
  pick it by `runtime.GOOS`; keep `Available()` honest.
- **Add cache metadata** → extend `entry` (it round-trips as the Keychain value).

## Verification

```
go test ./internal/authcache/...   # uses an in-memory vault — never touches the real Keychain
```

Tests swap `backend` for `memVault`; do the same for any new test so CI stays hermetic.

## Related context

- `internal/cli/cli.go` — `beeperEnv()` calls `Token()` as the env fallback.
- `internal/command/auth/` — `login`/`status`/`logout` over this package.
- `internal/command/doctor` — its token check reports the effective (env or cached) token.
- Root `CLAUDE.md` vocabulary — *auth cache*.
