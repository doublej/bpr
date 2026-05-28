// Package domain holds bpr's own flat models. It imports no SDK packages, so a
// raw Matrix ID or SDK struct can never structurally reach the user through it.
package domain

import "time"

// User is a person, addressed by a short USR- id.
type User struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Handle string `json:"handle,omitempty"`
	IsSelf bool   `json:"isSelf,omitempty"`
}

// Account is a connected chat account, addressed by a short ACC- id.
type Account struct {
	ID      string `json:"id"`
	Network string `json:"network"`
	Status  string `json:"status"`
	User    User   `json:"user"`
}

// Chat is a conversation, addressed by a short CHT- id.
type Chat struct {
	ID       string    `json:"id"`
	Account  string    `json:"account"`
	Network  string    `json:"network"`
	Title    string    `json:"title"`
	Type     string    `json:"type"`
	Unread   int64     `json:"unread"`
	Muted    bool      `json:"muted,omitempty"`
	Pinned   bool      `json:"pinned,omitempty"`
	Archived bool      `json:"archived,omitempty"`
	Activity time.Time `json:"lastActivity"`
	Preview  string    `json:"preview,omitempty"`
}

// Health is Beeper Desktop's server/app status, from the no-auth info endpoint.
type Health struct {
	AppName      string `json:"app"`
	AppVersion   string `json:"appVersion"`
	ServerStatus string `json:"serverStatus"`
	Port         int64  `json:"port"`
	McpEnabled   bool   `json:"mcpEnabled"`
}

// Message is a single message, addressed by a short MSG- id.
type Message struct {
	ID        string    `json:"id"`
	Chat      string    `json:"chat"`
	Sender    string    `json:"sender"`
	Text      string    `json:"text"`
	Type      string    `json:"type,omitempty"`
	Timestamp time.Time `json:"timestamp"`
	IsSender  bool      `json:"isSender,omitempty"`
	Unread    bool      `json:"unread,omitempty"`
}
