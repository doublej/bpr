package chats

import (
	"context"
	"flag"
	"io"
	"sort"
	"time"

	"github.com/doublej/bpr/internal/apperr"
	"github.com/doublej/bpr/internal/beeper"
	"github.com/doublej/bpr/internal/cli"
)

// runStale lists chats with no activity for at least --days days (default 30),
// oldest first — a time-relative view sugar over the before: date filter.
func runStale(ctx context.Context, d *cli.Deps, args []string) error {
	days, err := staleDays(args)
	if err != nil {
		return err
	}
	cutoff := time.Now().AddDate(0, 0, -days)
	chats, err := d.Client.ChatsSearch(ctx, beeper.Query{Account: d.Account, Limit: d.Limit, Before: cutoff})
	if err != nil {
		return err
	}
	sort.Slice(chats, func(i, j int) bool { return chats[i].Activity.Before(chats[j].Activity) })
	return emit(d, chats, nil)
}

func staleDays(args []string) (int, error) {
	fs := flag.NewFlagSet("stale", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	days := fs.Int("days", 30, "inactive for at least this many days")
	if err := fs.Parse(args); err != nil {
		return 0, apperr.New(apperr.CategoryUser, "USAGE", "bad stale flags: "+err.Error()).
			WithHint("chats stale --days 30")
	}
	return *days, nil
}
