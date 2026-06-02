// Package config implements the `config` verb: view, get, and set bpr's saved
// defaults (limit, account, format). Flags always override these at runtime.
package config

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/doublej/bpr/internal/apperr"
	"github.com/doublej/bpr/internal/cli"
	"github.com/doublej/bpr/internal/settings"
)

type command struct{}

// New returns the `config` command.
func New() cli.Command { return command{} }

func (command) Name() string { return "config" }
func (command) Summary() string {
	return "view or set saved defaults (limit, account, format, nickname)"
}
func (command) Usage() string { return "config | config get <key> | config set <key> <value>" }

func (command) Run(_ context.Context, d *cli.Deps, args []string) error {
	switch {
	case len(args) == 0:
		return show(d)
	case args[0] == "get":
		return get(d, args[1:])
	case args[0] == "set":
		return set(d, args[1:])
	default:
		return usage()
	}
}

func usage() error {
	return apperr.New(apperr.CategoryUser, "USAGE", "unknown config subcommand").
		WithHint("config | config get <key> | config set <key> <value>").WithSuggestion("bpr config")
}

func show(d *cli.Deps) error {
	c := settings.Load()
	return d.Out.Emit(text(c), c)
}

func get(d *cli.Deps, args []string) error {
	if len(args) == 0 {
		return usage()
	}
	c := settings.Load()
	switch args[0] {
	case "limit":
		return d.Out.Scalar(strconv.Itoa(c.Limit))
	case "account":
		return d.Out.Scalar(c.Account)
	case "format":
		return d.Out.Scalar(c.Format)
	case "auth-ttl":
		return d.Out.Scalar(c.AuthTTL)
	case "nickname":
		return d.Out.Scalar(c.Nickname)
	default:
		return unknownKey(args[0])
	}
}

func set(d *cli.Deps, args []string) error {
	if len(args) < 2 {
		return apperr.New(apperr.CategoryUser, "USAGE", "config set needs a key and value").
			WithHint("config set <limit|account|format|auth-ttl|nickname> <value>")
	}
	c := settings.Load()
	if err := apply(&c, args[0], args[1]); err != nil {
		return err
	}
	if err := settings.Save(c); err != nil {
		return apperr.New(apperr.CategoryInternal, "CONFIG_WRITE", err.Error())
	}
	return d.Out.Emit(text(c), c)
}

func apply(c *settings.Config, key, value string) error {
	switch key {
	case "limit":
		c.Limit = atoi(value)
	case "account":
		c.Account = value
	case "format":
		if value != "json" && value != "md" {
			return apperr.New(apperr.CategoryUser, "BAD_VALUE", "format must be json or md")
		}
		c.Format = value
	case "auth-ttl":
		if _, err := time.ParseDuration(value); err != nil {
			return apperr.New(apperr.CategoryUser, "BAD_VALUE", "auth-ttl must be a duration like 12h")
		}
		c.AuthTTL = value
	case "nickname":
		c.Nickname = value
	default:
		return unknownKey(key)
	}
	return nil
}

func unknownKey(key string) error {
	return apperr.New(apperr.CategoryUser, "BAD_KEY", "no such config key: "+key).
		WithHint("keys: limit, account, format, auth-ttl")
}

func atoi(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}

func text(c settings.Config) string {
	var b strings.Builder
	fmt.Fprintf(&b, "limit:    %d\n", c.Limit)
	fmt.Fprintf(&b, "account:  %s\n", c.Account)
	fmt.Fprintf(&b, "format:   %s\n", c.Format)
	fmt.Fprintf(&b, "auth-ttl: %s\n", c.AuthTTL)
	fmt.Fprintf(&b, "nickname: %s\n", c.Nickname)
	return b.String()
}
