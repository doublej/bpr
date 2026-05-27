package main

import "testing"

func TestRegistryHasExpectedCommands(t *testing.T) {
	reg := registry()
	for _, name := range []string{"version", "chats", "messages", "accounts", "prime"} {
		if _, ok := reg.Get(name); !ok {
			t.Errorf("registry missing %q", name)
		}
	}
}
