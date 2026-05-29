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
	"github.com/doublej/bpr/internal/render"
)

type command struct{}

// New returns the `watch` command.
func New() cli.Command { return command{} }

func (command) Name() string    { return "watch" }
func (command) Summary() string { return "subscribe to a chat and pull only what's new" }
func (command) Usage() string {
	return "watch add <chat> | watch list | watch rm <chat> | watch check [chat] [--peek]"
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
		WithHint("watch add <chat> | watch list | watch rm <chat> | watch check [chat] [--peek]").
		WithSuggestion("bpr watch list")
}

func runAdd(ctx context.Context, d *cli.Deps, args []string) error {
	if len(args) == 0 {
		return needChat("watch add")
	}
	chat, err := d.Client.ChatGet(ctx, d.ResolveRef(args[0]))
	if err != nil {
		return err
	}
	store := Open()
	if existing, ok := store.Get(chat.ID); ok {
		return d.Out.Emit(subLine("already watching", existing), existing)
	}
	now := time.Now()
	sub := Sub{Chat: chat.ID, Title: chat.Title, Since: now, Added: now}
	if err := store.Upsert(sub); err != nil {
		return saveErr(err)
	}
	return d.Out.Emit(subLine("watching", sub), sub)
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
	return verb + " " + s.Chat + "  " + s.Title + "\n"
}

func listText(subs []Sub) string {
	rows := make([][]string, 0, len(subs))
	for _, s := range subs {
		rows = append(rows, []string{s.Chat, render.Trunc(s.Title, 28),
			s.Since.Format("01-02 15:04")})
	}
	return render.Table([]string{"CHAT", "TITLE", "SINCE"}, rows)
}

func needChat(cmd string) error {
	return apperr.New(apperr.CategoryUser, "USAGE", cmd+" needs a chat id").
		WithHint(cmd + " <chat>").WithSuggestion("bpr chats list")
}

func saveErr(err error) error {
	return apperr.New(apperr.CategoryInternal, "WATCH_WRITE", err.Error())
}
