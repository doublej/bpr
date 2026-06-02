// Package watch implements the `watch` verb group: subscribe to a chat and pull
// only the messages that arrived since the last check. bpr is a one-shot CLI, so
// "subscribe to updates" is pull-with-a-watermark — each `watch check` advances a
// per-chat watermark and returns just what is new, with no daemon or live stream.
package watch

import (
	"context"
	"strings"
	"time"

	"github.com/doublej/bpr/internal/apperr"
	"github.com/doublej/bpr/internal/cli"
	"github.com/doublej/bpr/internal/domain"
	"github.com/doublej/bpr/internal/render"
)

type command struct{}

// New returns the `watch` command.
func New() cli.Command { return command{} }

func (command) Name() string    { return "watch" }
func (command) Summary() string { return "subscribe to a chat and pull only what's new" }
func (command) Usage() string {
	return "watch add <chat> [--keyword <w>]… | watch list | watch rm <chat> | watch check [chat] [--peek]"
}

func (command) Run(ctx context.Context, d *cli.Deps, args []string) error {
	if len(args) == 0 {
		return usage()
	}
	switch args[0] {
	case "add":
		return runAdd(ctx, d, args[1:])
	case "list":
		return runList(d)
	case "rm":
		return runRemove(d, args[1:])
	case "check":
		return runCheck(ctx, d, args[1:])
	default:
		return usage()
	}
}

func usage() error {
	return apperr.New(apperr.CategoryUser, "USAGE", "unknown watch subcommand").
		WithHint("watch add <chat> [--keyword <w>]… | watch list | watch rm <chat> | watch check [chat] [--peek]").
		WithSuggestion("bpr watch list")
}

func runAdd(ctx context.Context, d *cli.Deps, args []string) error {
	keywords, rest := pullKeywords(args)
	if len(rest) == 0 {
		return needChat("watch add")
	}
	chat, err := d.Client.ChatGet(ctx, d.ResolveRef(rest[0]))
	if err != nil {
		return err
	}
	return saveWatch(d, chat, keywords)
}

// saveWatch creates a new subscription, or — if the chat is already watched —
// replaces its keywords while keeping the watermark. Re-adding with no --keyword
// leaves an existing watch unchanged.
func saveWatch(d *cli.Deps, chat domain.Chat, keywords []string) error {
	store := Open()
	sub, ok := store.Get(chat.ID)
	switch {
	case !ok:
		now := time.Now()
		sub = Sub{Chat: chat.ID, Title: chat.Title, Since: now, Added: now, Keywords: keywords}
	case keywords != nil:
		sub.Keywords = keywords
	default:
		return d.Out.Emit(subLine("already watching", sub), sub)
	}
	if err := store.Upsert(sub); err != nil {
		return saveErr(err)
	}
	return d.Out.Emit(subLine(verbFor(ok), sub), sub)
}

func verbFor(existing bool) string {
	if existing {
		return "updated"
	}
	return "watching"
}

// pullKeywords extracts every --keyword <w> / -k <w> / --keyword=<w> from args,
// returning the collected wake-words and the remaining args. A nil result means
// none were given — distinct from an explicit empty replacement.
func pullKeywords(args []string) ([]string, []string) {
	var keywords, rest []string
	for i := 0; i < len(args); i++ {
		switch {
		case (args[i] == "--keyword" || args[i] == "-k") && i+1 < len(args):
			i++
			keywords = append(keywords, args[i])
		case strings.HasPrefix(args[i], "--keyword="):
			keywords = append(keywords, strings.TrimPrefix(args[i], "--keyword="))
		default:
			rest = append(rest, args[i])
		}
	}
	return keywords, rest
}

func runList(d *cli.Deps) error {
	subs := Open().List()
	return d.Out.Emit(listText(subs), subs)
}

func runRemove(d *cli.Deps, args []string) error {
	if len(args) == 0 {
		return needChat("watch rm")
	}
	key := keyOf(d, args[0])
	ok, err := Open().Remove(key)
	if err != nil {
		return saveErr(err)
	}
	if !ok {
		return d.Out.Scalar("not watching " + key)
	}
	return d.Out.Scalar("unwatched " + key)
}

// keyOf maps a chat argument to its short-id store key: an @N/@last ref expands to
// its short id; anything else is taken as a short id (canonical uppercase).
func keyOf(d *cli.Deps, arg string) string {
	if short, ok := d.RefShort(arg); ok {
		return short
	}
	return strings.ToUpper(arg)
}

func subLine(verb string, s Sub) string {
	line := verb + " " + s.Chat + "  " + s.Title
	if len(s.Keywords) > 0 {
		line += "  [" + strings.Join(s.Keywords, ", ") + "]"
	}
	return line + "\n"
}

func listText(subs []Sub) string {
	rows := make([][]string, 0, len(subs))
	for _, s := range subs {
		rows = append(rows, []string{s.Chat, render.Trunc(s.Title, 24),
			s.Since.Format("01-02 15:04"), strings.Join(s.Keywords, ",")})
	}
	return render.Table([]string{"CHAT", "TITLE", "SINCE", "KEYWORDS"}, rows)
}

func needChat(cmd string) error {
	return apperr.New(apperr.CategoryUser, "USAGE", cmd+" needs a chat id").
		WithHint(cmd + " <chat>").WithSuggestion("bpr chats list")
}

func saveErr(err error) error {
	return apperr.New(apperr.CategoryInternal, "WATCH_WRITE", err.Error())
}
