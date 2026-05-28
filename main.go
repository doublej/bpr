// Command bpr is a Beeper Desktop CLI built for LLM agents.
package main

import (
	"os"

	"bpr/internal/cli"
	"bpr/internal/command/accounts"
	"bpr/internal/command/agent"
	"bpr/internal/command/chats"
	"bpr/internal/command/config"
	"bpr/internal/command/contacts"
	"bpr/internal/command/count"
	"bpr/internal/command/doctor"
	"bpr/internal/command/messages"
	"bpr/internal/command/meta"
	"bpr/internal/command/open"
	"bpr/internal/command/pick"
	"bpr/internal/command/send"
	"bpr/internal/command/takeout"
	"bpr/internal/command/upgrade"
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
	return reg
}
