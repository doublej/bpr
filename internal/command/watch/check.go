package watch

import (
	"context"
	"sort"
	"strings"

	"github.com/doublej/bpr/internal/apperr"
	"github.com/doublej/bpr/internal/beeper"
	"github.com/doublej/bpr/internal/cli"
	"github.com/doublej/bpr/internal/domain"
	"github.com/doublej/bpr/internal/render"
)

// runCheck reports only the messages that arrived after each subscription's
// watermark, then advances the watermark to the newest seen (unless --peek).
func runCheck(ctx context.Context, d *cli.Deps, args []string) error {
	peek, args := pullPeek(args)
	store := Open()
	subs, err := pick(store, d, args)
	if err != nil {
		return err
	}
	msgs := []domain.Message{}
	for _, sub := range subs {
		fresh, err := newSince(ctx, d, sub)
		if err != nil {
			return err
		}
		if err := maybeAdvance(store, sub, fresh, peek); err != nil {
			return saveErr(err)
		}
		msgs = append(msgs, wake(d, sub, fresh)...)
	}
	return emit(d, msgs)
}

// wake returns the messages that should wake the agent: all fresh ones when the
// sub has no keywords, otherwise only those containing a keyword. The watermark
// has already advanced past everything seen, so when keywords filter all the
// fresh messages out, wake notes the activity on stderr — letting the agent tell
// "nothing new" apart from "new chatter, but none of my words".
func wake(d *cli.Deps, sub Sub, fresh []domain.Message) []domain.Message {
	if len(sub.Keywords) == 0 {
		return fresh
	}
	matched := matching(fresh, sub.Keywords)
	if len(matched) == 0 && len(fresh) > 0 {
		d.Out.Notice("%s: %d new, none matched keywords", sub.Chat, len(fresh))
	}
	return matched
}

func matching(msgs []domain.Message, keywords []string) []domain.Message {
	out := msgs[:0:0]
	for _, m := range msgs {
		if hasKeyword(m.Text, keywords) {
			out = append(out, m)
		}
	}
	return out
}

func hasKeyword(text string, keywords []string) bool {
	lower := strings.ToLower(text)
	for _, k := range keywords {
		if strings.Contains(lower, strings.ToLower(k)) {
			return true
		}
	}
	return false
}

// pick returns the sub for an optional chat arg, or all subs when none is given.
func pick(store *Store, d *cli.Deps, args []string) ([]Sub, error) {
	if len(args) == 0 {
		return store.List(), nil
	}
	key := keyOf(d, args[0])
	sub, ok := store.Get(key)
	if !ok {
		return nil, notWatching(key)
	}
	return []Sub{sub}, nil
}

// newSince fetches a sub's recent messages and returns those after its watermark,
// sorted oldest→newest (MessagesList ordering is unspecified, so we sort).
func newSince(ctx context.Context, d *cli.Deps, sub Sub) ([]domain.Message, error) {
	q := beeper.Query{Account: d.Account, Limit: d.Limit}
	msgs, err := d.Client.MessagesList(ctx, d.IDs.Resolve(sub.Chat), q)
	if err != nil {
		return nil, err
	}
	return after(msgs, sub), nil
}

func after(msgs []domain.Message, sub Sub) []domain.Message {
	out := make([]domain.Message, 0, len(msgs))
	for _, m := range msgs {
		if m.Timestamp.After(sub.Since) {
			out = append(out, m)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Timestamp.Before(out[j].Timestamp) })
	return out
}

// maybeAdvance moves the watermark to the newest message just seen and persists,
// unless peeking or nothing was new.
func maybeAdvance(store *Store, sub Sub, msgs []domain.Message, peek bool) error {
	if peek || len(msgs) == 0 {
		return nil
	}
	sub.Since = msgs[len(msgs)-1].Timestamp
	return store.Upsert(sub)
}

func pullPeek(args []string) (bool, []string) {
	peek := false
	rest := args[:0:0]
	for _, a := range args {
		if a == "--peek" {
			peek = true
			continue
		}
		rest = append(rest, a)
	}
	return peek, rest
}

func emit(d *cli.Deps, msgs []domain.Message) error {
	d.CapNotice(len(msgs))
	d.Remember(messageIDs(msgs))
	return d.Out.Emit(table(msgs), msgs)
}

func messageIDs(msgs []domain.Message) []string {
	out := make([]string, len(msgs))
	for i, m := range msgs {
		out[i] = m.ID
	}
	return out
}

func table(msgs []domain.Message) string {
	rows := make([][]string, 0, len(msgs))
	for _, m := range msgs {
		rows = append(rows, []string{m.Chat, m.ID, m.Timestamp.Format("01-02 15:04"),
			render.Trunc(m.Sender, 14), render.Trunc(m.Text, 40)})
	}
	return render.Table([]string{"CHAT", "ID", "TIME", "SENDER", "TEXT"}, rows)
}

func notWatching(key string) error {
	return apperr.New(apperr.CategoryUser, "NOT_FOUND", "not watching "+key).
		WithHint("bpr watch add " + key + " to subscribe").WithSuggestion("bpr watch list")
}
