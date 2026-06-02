// Package primer renders bpr's agent contract: the one command an agent reads
// to learn the whole CLI — commands, flags, id scheme, output shapes, error
// codes, workflow, and guardrails — without exploring or guessing.
package primer

import "os"

// Command is the primer's view of one verb-group.
type Command struct {
	Name    string `json:"name"`
	Summary string `json:"summary"`
	Usage   string `json:"usage"`
}

// ErrCode documents one error code an agent may encounter.
type ErrCode struct {
	Code    string `json:"code"`
	Meaning string `json:"meaning"`
}

// Env is the live detected auth/connection state.
type Env struct {
	TokenSet bool   `json:"tokenSet"`
	BaseURL  string `json:"baseURL,omitempty"`
}

// Data is the full contract; render it as Markdown (TTY) or marshal as JSON.
type Data struct {
	Name     string    `json:"name"`
	Version  string    `json:"version"`
	Purpose  string    `json:"purpose"`
	Commands []Command `json:"commands"`
	Globals  []string  `json:"globals"`
	Search   []string  `json:"searchSyntax"`
	IDScheme string    `json:"idScheme"`
	Output   string    `json:"outputContract"`
	Errors   []ErrCode `json:"errorCodes"`
	Workflow []string  `json:"workflow"`
	LiveChat []string  `json:"liveChat"`
	Guards   []string  `json:"guardrails"`
	Env      Env       `json:"env"`
}

const purpose = "Read and search Beeper chats and messages from the command line, built for LLM agents."

const idScheme = "Entities use short, stable ids: CHT- chat, MSG- message, ACC- account, USR- user. " +
	"An id printed by one command can be passed straight back to the next and survives re-query. " +
	"The most recent list/search is also addressable positionally as @1..@N and @last. " +
	"Raw Beeper ids are also accepted as input."

const outputContract = "Dense tables on a TTY; JSON when piped or with --json. stdout is data, stderr is notices. " +
	"On failure, JSON mode prints {\"error\":{code,message,hint,category,retryable,suggestion}} to stdout and exits non-zero."

var globals = []string{
	"--json        force JSON (otherwise auto-on when stdout is piped)",
	"--limit N     cap rows (default 20)",
	"--account ID  scope to one account (ACC- id; default all)",
	"--fields a,b  project JSON output to these fields",
	"--out FILE    write results to FILE (.jsonl = one per line) and print the path",
	"-q            suppress stderr notices",
}

var searchSyntax = []string{
	"messages search and count accept filters mixed with literal words:",
	"from:me | from:others | from:<USR-id>  — sender",
	"has:media|image|video|link|file        — attachment type (repeatable)",
	"is:group | is:single                   — chat type",
	"after:<when> · before:<when>           — time window",
	"<when> is 2026-01-01, an RFC3339 time, or a relative offset 7d/2w/12h",
	"bare words are literal text; all filtering happens server-side",
	"--rank re-orders messages search by relevance to your words (mechanical)",
}

var workflow = []string{
	"bpr doctor — confirm token, connectivity, and connected accounts",
	"bpr auth login [--ttl 12h] — cache the token for this dir (Keychain); then you can unset BEEPER_ACCESS_TOKEN",
	"bpr chats list / bpr chats search <q> — find a chat, note its CHT- id",
	"bpr chats stale [--days N] — surface chats that have gone quiet",
	`bpr messages search "<text> from:me has:media after:7d" — filtered search`,
	"bpr messages list <CHT-id> / bpr messages get <id> — read or inspect in full",
	"reuse results by position: bpr open @1, bpr messages list @2 (no re-query)",
	"bpr count messages|chats <query> — how many match, without fetching bodies",
	"bpr send <chat> <text> — reply, prints only the new id (add --dry-run to preview); set a nickname first (see Live chats) so the human knows it's you",
	"bpr takeout <chat> --out chat.md — export a full transcript to a file",
	"bpr contacts list --account <ACC-id> — look up people on an account",
	"bpr watch add <CHT-id> [--keyword <w>]… then bpr watch check — only what's new since you subscribed (or only your wake-words; see Live chats)",
}

// liveChat documents how to operate someone's real conversations responsibly:
// announce who is speaking (nickname), and choose what wakes you (wake-words).
var liveChat = []string{
	"Identify yourself before sending. Set a nickname once with `bpr config set nickname <name>`; it is prepended as \"<name>: \" to every message you send, so the other person knows it's the agent, not the account owner.",
	"If the user gave no nickname, pick a short, mildly funny/quirky one yourself (e.g. Sparky, Pip, Cobalt, Biscuit) and tell the user what you chose. Keep it friendly and clearly bot-ish.",
	"To send one message without the prefix (e.g. mid-thread), add --no-nick: `bpr send <chat> <text> --no-nick`. --dry-run previews the exact text, prefix included.",
	"Wake-words are optional. `bpr watch add <CHT-id> --keyword urgent --keyword \"call me\"` makes `bpr watch check` return only new messages containing one of those words (case-insensitive). Omit --keyword to be woken by ANY new message.",
	"Re-running `watch add` with new --keyword flags replaces the keywords and keeps the watermark; with no --keyword it leaves an existing watch unchanged.",
	"You may agree a wake-word with the other person — tell them e.g. \"reply URGENT if it can't wait\" — then watch that word, so routine chatter doesn't wake you but the real signal does.",
	"`watch check` always advances past everything seen. When keywords are set and new messages arrived but none matched, that is noted on stderr (the chat is active, just quiet on your words) — stdout stays empty so a pipe sees nothing.",
}

var guards = []string{
	"Use only the commands listed here; do not invent flags.",
	"Pipe to capture JSON (e.g. bpr chats list | jq) and check the exit code before trusting output.",
	"Set BEEPER_ACCESS_TOKEN before read commands; run bpr doctor to verify connectivity.",
	"Or run bpr auth login once to cache the token (macOS Keychain, per directory, default 12h); the env var still overrides it.",
	"send writes to a real chat — preview with --dry-run; it prints only the new message id.",
	"Set a nickname before sending and prefer narrow wake-words over watch-everything — see Live chats.",
	"Save repeated flags with bpr config set limit|account|format|nickname <value>.",
}

// New assembles the contract from the live command list and detected env plus
// the static guarantees an agent can depend on.
func New(version string, cmds []Command, env Env) Data {
	return Data{
		Name: "bpr", Version: version, Purpose: purpose, Commands: cmds, Globals: globals,
		Search: searchSyntax, IDScheme: idScheme, Output: outputContract, Errors: errorCodes(),
		Workflow: workflow, LiveChat: liveChat, Guards: guards, Env: env,
	}
}

func errorCodes() []ErrCode {
	return []ErrCode{
		{"AUTH", "token missing or rejected — set BEEPER_ACCESS_TOKEN"},
		{"NOT_FOUND", "no such id — re-run the matching list to refresh"},
		{"CONNECT", "Beeper Desktop unreachable — is it running?"},
		{"UPSTREAM", "Beeper API error"},
		{"USAGE", "bad subcommand or missing argument"},
		{"UNKNOWN_COMMAND", "no such command — see the suggestion"},
	}
}

// DetectEnv reads the live auth/connection environment.
func DetectEnv() Env {
	return Env{TokenSet: os.Getenv("BEEPER_ACCESS_TOKEN") != "", BaseURL: os.Getenv("BEEPER_BASE_URL")}
}
