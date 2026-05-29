// Package authcache caches the Beeper access token per working directory, in the
// macOS Keychain, with an expiry. It is a fallback for BEEPER_ACCESS_TOKEN: when
// the env var is unset, a command reads a fresh cached token for the current
// directory instead, so an agent authenticates once per project and can drop the
// secret from its environment. The env var, when set, always wins.
//
// Security: the token is encrypted at rest by the Keychain. The expiry is stored
// alongside it. login passes the secret to the `security` CLI as an argument, so
// it is briefly visible to local processes via `ps` during that one call.
package authcache

import (
	"encoding/json"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

const service = "bpr"

// vault is the secret store keyed by account (the working directory). The real
// backend is the macOS Keychain; tests swap in an in-memory fake.
type vault interface {
	get(account string) (string, error)
	set(account, value string) error
	del(account string) error
}

var backend vault = keychain{}

// entry is the stored payload: the token plus its expiry.
type entry struct {
	Token   string    `json:"token"`
	Expires time.Time `json:"expires"`
}

// Info is the cache state for the current directory, for `auth status`.
type Info struct {
	Dir     string    `json:"dir"`
	Cached  bool      `json:"cached"`
	Expires time.Time `json:"expires,omitempty"`
	Expired bool      `json:"expired,omitempty"`
}

// Available reports whether the secure backend exists on this platform.
func Available() bool { return runtime.GOOS == "darwin" }

// Store caches token for the current directory, expiring after ttl.
func Store(token string, ttl time.Duration) error {
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	return put(cwd, token, time.Now().Add(ttl))
}

// Token returns the cached token for the current directory, or "" if absent or
// expired. It never errors: a miss is simply no token.
func Token() string {
	cwd, err := os.Getwd()
	if err != nil {
		return ""
	}
	tok, expires, ok := lookup(cwd)
	if !ok || time.Now().After(expires) {
		return ""
	}
	return tok
}

// Clear removes any cached token for the current directory (idempotent).
func Clear() error {
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	_ = backend.del(cwd) // best-effort: an absent entry is already clear
	return nil
}

// Status reports the cache state for the current directory.
func Status() Info {
	cwd, _ := os.Getwd()
	info := Info{Dir: cwd}
	if _, expires, ok := lookup(cwd); ok {
		info.Cached, info.Expires, info.Expired = true, expires, time.Now().After(expires)
	}
	return info
}

func put(account, token string, expires time.Time) error {
	data, err := json.Marshal(entry{Token: token, Expires: expires})
	if err != nil {
		return err
	}
	return backend.set(account, string(data))
}

func lookup(account string) (string, time.Time, bool) {
	raw, err := backend.get(account)
	if err != nil {
		return "", time.Time{}, false
	}
	var e entry
	if json.Unmarshal([]byte(raw), &e) != nil {
		return "", time.Time{}, false
	}
	return e.Token, e.Expires, true
}

// keychain is the macOS Keychain backend, shelling out to the `security` CLI. A
// missing item or missing `security` binary surfaces as an error and is treated
// as a cache miss by the callers.
type keychain struct{}

func (keychain) get(account string) (string, error) {
	out, err := exec.Command("security", "find-generic-password",
		"-s", service, "-a", account, "-w").Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

func (keychain) set(account, value string) error {
	return exec.Command("security", "add-generic-password", "-U",
		"-s", service, "-a", account, "-D", "bpr auth cache", "-w", value).Run()
}

func (keychain) del(account string) error {
	return exec.Command("security", "delete-generic-password",
		"-s", service, "-a", account).Run()
}
