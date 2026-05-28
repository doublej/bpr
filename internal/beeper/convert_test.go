package beeper

import (
	"testing"
	"time"

	beeperdesktopapi "github.com/beeper/desktop-api-go/v5"
	"github.com/beeper/desktop-api-go/v5/shared"

	"github.com/doublej/bpr/internal/ids"
)

func TestConvertMessageStripsMatrixSenderAndShortensID(t *testing.T) {
	s := ids.Open() // read-only here; no Flush, so the user cache is untouched
	m := shared.Message{ID: "raw-msg", ChatID: "!room:bp", SenderID: "@alice:beeper.com", Text: "hi", Timestamp: time.Now()}
	d := convertMessage(s, m)
	if d.Sender != "alice" {
		t.Errorf("sender = %q, want alice (matrix stripped)", d.Sender)
	}
	if d.ID[:4] != "MSG-" {
		t.Errorf("id not shortened: %q", d.ID)
	}
	if s.Resolve(d.ID) != "raw-msg" {
		t.Error("short id did not register its raw form")
	}
}

func TestConvertMessagePrefersSenderName(t *testing.T) {
	d := convertMessage(ids.Open(), shared.Message{SenderID: "@alice:bp", SenderName: "Alice Example"})
	if d.Sender != "Alice Example" {
		t.Errorf("sender = %q, want resolved display name", d.Sender)
	}
}

func TestConvertChatMapsType(t *testing.T) {
	d := convertChat(ids.Open(), beeperdesktopapi.Chat{ID: "raw", AccountID: "acc", Title: "Team", Type: "group"})
	if d.Type != "group" || d.Title != "Team" {
		t.Errorf("convertChat = %+v", d)
	}
	if d.ID[:4] != "CHT-" || d.Account[:4] != "ACC-" {
		t.Errorf("ids not shortened: %+v", d)
	}
}
