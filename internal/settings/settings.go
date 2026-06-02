// Package settings persists bpr's user defaults (limit, account, format) under
// ~/.config/bpr/config.json so repeated flags can be dropped. An explicit flag
// always overrides a stored default.
package settings

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// Config holds the persisted defaults. Zero values mean "unset".
type Config struct {
	Limit    int    `json:"limit,omitempty"`
	Account  string `json:"account,omitempty"`
	Format   string `json:"format,omitempty"`   // "json" | "md" | ""
	AuthTTL  string `json:"authTTL,omitempty"`  // default `auth login` lifetime, e.g. "12h"
	Nickname string `json:"nickname,omitempty"` // agent's chat persona, prepended to each send
}

func path() string {
	base := os.Getenv("XDG_CONFIG_HOME")
	if base == "" {
		base = filepath.Join(os.Getenv("HOME"), ".config")
	}
	return filepath.Join(base, "bpr", "config.json")
}

// Load reads the config; a missing or unreadable file yields the zero Config.
func Load() Config { return loadAt(path()) }

func loadAt(p string) Config {
	var c Config
	if data, err := os.ReadFile(p); err == nil {
		_ = json.Unmarshal(data, &c)
	}
	return c
}

// Save writes the config atomically with mode 0600.
func Save(c Config) error { return saveAt(path(), c) }

func saveAt(p string, c Config) error {
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	tmp := p + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, p)
}
