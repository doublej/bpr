// Package takeout writes a chat's full message history to a Markdown transcript
// file and prints the path, keeping a large export out of the agent's context.
// (For a JSON/JSONL dump instead, use: messages list <chat> --out file.jsonl.)
package takeout

import (
	"context"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/doublej/bpr/internal/apperr"
	"github.com/doublej/bpr/internal/beeper"
	"github.com/doublej/bpr/internal/cli"
	"github.com/doublej/bpr/internal/domain"
)

type command struct{}

// New returns the `takeout` command.
func New() cli.Command { return command{} }

func (command) Name() string    { return "takeout" }
func (command) Summary() string { return "export a chat's full history to a Markdown file" }
func (command) Usage() string   { return "takeout <chat> [--out file.md]" }

func (command) Run(ctx context.Context, d *cli.Deps, args []string) error {
	chat, err := chatArg(args)
	if err != nil {
		return err
	}
	msgs, err := d.Client.MessagesList(ctx, d.ResolveRef(chat), beeper.Query{Account: d.Account})
	if err != nil {
		return err
	}
	sort.Slice(msgs, func(i, j int) bool { return msgs[i].Timestamp.Before(msgs[j].Timestamp) })
	path := outPath(d)
	if err := os.WriteFile(path, []byte(transcript(chat, msgs)), 0o600); err != nil {
		return apperr.New(apperr.CategoryInternal, "WRITE", err.Error()).WithHint("check the --out path is writable")
	}
	d.Out.Notice("wrote %d messages to %s", len(msgs), path)
	return d.Out.Scalar(path)
}

func chatArg(args []string) (string, error) {
	for _, a := range args {
		if !strings.HasPrefix(a, "-") {
			return a, nil
		}
	}
	return "", apperr.New(apperr.CategoryUser, "USAGE", "takeout needs a chat").
		WithHint("takeout <chat> [--out file.md]").WithSuggestion("bpr takeout @1")
}

func outPath(d *cli.Deps) string {
	if d.Out.OutPath != "" {
		return d.Out.OutPath
	}
	return "takeout.md"
}

func transcript(chat string, msgs []domain.Message) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Transcript: %s\n\n", chat)
	for _, m := range msgs {
		fmt.Fprintf(&b, "**%s** · %s\n\n%s\n\n", m.Sender, m.Timestamp.Format("2006-01-02 15:04"), m.Text)
	}
	return b.String()
}
