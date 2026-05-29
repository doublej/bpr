// Command bpr is a Beeper Desktop CLI built for LLM agents.
package main

import (
	"os"

	"github.com/doublej/bpr/internal/cli"
	"github.com/doublej/bpr/internal/command/accounts"
	"github.com/doublej/bpr/internal/command/agent"
	"github.com/doublej/bpr/internal/command/auth"
	"github.com/doublej/bpr/internal/command/chats"
	"github.com/doublej/bpr/internal/command/config"
	"github.com/doublej/bpr/internal/command/contacts"
	"github.com/doublej/bpr/internal/command/count"
	"github.com/doublej/bpr/internal/command/doctor"
	"github.com/doublej/bpr/internal/command/messages"
	"github.com/doublej/bpr/internal/command/meta"
	"github.com/doublej/bpr/internal/command/open"
	"github.com/doublej/bpr/internal/command/pick"
	"github.com/doublej/bpr/internal/command/send"
	"github.com/doublej/bpr/internal/command/takeout"
	"github.com/doublej/bpr/internal/command/upgrade"
	"github.com/doublej/bpr/internal/command/watch"
)

func main() { os.Exit(cli.Main(os.Args[1:], registry())) }

// registry wires every verb-group into the dispatch table.
func registry() *cli.Registry {
	reg := cli.NewRegistry()
	reg.Add(meta.New())
	reg.Add(chats.New())
	reg.Add(messages.New())
	reg.Add(count.New())
	reg.Add(open.New())
	reg.Add(pick.New())
	reg.Add(send.New())
	reg.Add(takeout.New())
	reg.Add(accounts.New())
	reg.Add(contacts.New())
	reg.Add(doctor.New())
	reg.Add(config.New())
	reg.Add(upgrade.New())
	reg.Add(agent.New())
	reg.Add(watch.New())
	reg.Add(auth.New())
	return reg
}
