// Package send implements bpr's write path: post a message to a chat and print
// only the new short message id. --dry-run validates and echoes without sending.
package send

import (
	"context"
	"strings"

	"github.com/doublej/bpr/internal/apperr"
	"github.com/doublej/bpr/internal/beeper"
	"github.com/doublej/bpr/internal/cli"
)

type command struct{}

// New returns the `send` command.
func New() cli.Command { return command{} }

func (command) Name() string    { return "send" }
func (command) Summary() string { return "send a message to a chat (prints the new id)" }
func (command) Usage() string {
	return "send <chat> <text...> [--reply-to <id>] [--no-nick] [--dry-run]"
}

type req struct {
	chat, text, replyTo string
	dry, noNick         bool
}

func (command) Run(ctx context.Context, d *cli.Deps, args []string) error {
	r, err := parse(args)
	if err != nil {
		return err
	}
	r.text = withNick(d.Nickname, r)
	if r.dry {
		return d.Out.Scalar("dry-run → would send to " + r.chat + ": " + r.text)
	}
	msg, err := d.Client.MessageSend(ctx, sendParams(d, r))
	if err != nil {
		return err
	}
	return d.Out.Scalar(msg.ID)
}

// withNick prepends the agent's nickname as "<nick>: " so the human on the other
// end knows the message is from the agent, not the account owner. An unset
// nickname or --no-nick sends the text verbatim.
func withNick(nick string, r req) string {
	if nick == "" || r.noNick {
		return r.text
	}
	return nick + ": " + r.text
}

func sendParams(d *cli.Deps, r req) beeper.SendParams {
	p := beeper.SendParams{Chat: d.ResolveRef(r.chat), Text: r.text}
	if r.replyTo != "" {
		p.ReplyTo = d.ResolveRef(r.replyTo)
	}
	return p
}

// parse pulls --reply-to/--dry-run from anywhere on the line, leaving the chat
// and the (space-joined) message text as positionals.
func parse(args []string) (req, error) {
	var r req
	var rest []string
	for i := 0; i < len(args); i++ {
		switch {
		case args[i] == "--dry-run":
			r.dry = true
		case args[i] == "--no-nick":
			r.noNick = true
		case args[i] == "--reply-to" && i+1 < len(args):
			i++
			r.replyTo = args[i]
		case strings.HasPrefix(args[i], "--reply-to="):
			r.replyTo = strings.TrimPrefix(args[i], "--reply-to=")
		default:
			rest = append(rest, args[i])
		}
	}
	if len(rest) < 2 {
		return req{}, apperr.New(apperr.CategoryUser, "USAGE", "send needs a chat and message text").
			WithHint("send <chat> <text...> [--reply-to <id>] [--no-nick] [--dry-run]").
			WithSuggestion(`bpr send @1 "on my way"`)
	}
	r.chat, r.text = rest[0], strings.Join(rest[1:], " ")
	return r, nil
}
