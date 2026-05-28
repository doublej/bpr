# bpr

> Better Beeper CLI for Agents

A Beeper Desktop CLI designed for LLM agents: short stable ids, output that
switches to JSON when piped, structured errors with hints, and a one-shot
`prime` contract. Wraps the official Go SDK (`github.com/beeper/desktop-api-go/v5`).

## Requirements

- [Go](https://go.dev/dl/) 1.24+
- [Beeper Desktop](https://www.beeper.com/) running locally, with `BEEPER_ACCESS_TOKEN` set

## Getting Started

```bash
just build-release            # → bin/bpr
export BEEPER_ACCESS_TOKEN=…   # bpr prime shows whether it is detected
bin/bpr prime                 # the full agent contract
bin/bpr chats list            # dense table on a TTY, JSON when piped
bin/bpr chats list | jq       # auto-JSON on pipe
```

## Commands

| Command | Description |
|---------|-------------|
| `bpr prime` | print the full agent contract (commands, ids, output, errors) |
| `bpr doctor` | check token, connectivity, and account health (exit 1 if unhealthy) |
| `bpr chats list` · `chats search <q>` · `chats get <id>` | list / search / inspect chats |
| `bpr messages list <chat>` · `messages search <q>` · `messages get <id>` | list / search / inspect messages |
| `bpr accounts list` · `contacts list --account <id>` | accounts / per-account contacts |
| `bpr config set <key> <value>` | save defaults (limit, account, format) |
| `bpr version` | print the version |

Global flags (accepted anywhere on the line): `--json`, `--limit N`, `--account <id>`, `--fields a,b`, `-q`.
IDs are short and stable (`CHT-`, `MSG-`, `ACC-`, `USR-`) and can be passed
straight back into the next command.

## Development

| Command | Description |
|---------|-------------|
| `just run -- <args>` | run the CLI |
| `just check` | all quality gates (just-fmt, loc, dir, fmt, vet, test) |
| `just smoke` | live smoke test (needs `BEEPER_ACCESS_TOKEN`) |
| `just build-release` | stripped release binary into `bin/` |

See `CLAUDE.md` for the package tree and the SDK adapter boundary.
