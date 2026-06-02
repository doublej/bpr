package primer

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestMarkdownIncludesEveryContractSection(t *testing.T) {
	d := New("0.1.0", []Command{{Name: "chats", Summary: "list chats", Usage: "chats list"}}, Env{TokenSet: true})
	md := d.Markdown()
	for _, want := range []string{
		"# bpr v0.1.0", "## Commands", "chats", "## IDs", "CHT-",
		"## Error codes", "AUTH", "## Workflow", "## Live chats", "nickname",
		"--keyword", "## Guardrails", "BEEPER_ACCESS_TOKEN: set",
	} {
		if !strings.Contains(md, want) {
			t.Errorf("markdown missing %q", want)
		}
	}
}

func TestMarkdownReportsMissingToken(t *testing.T) {
	if !strings.Contains(New("0.1.0", nil, Env{}).Markdown(), "BEEPER_ACCESS_TOKEN: missing") {
		t.Error("env block should report a missing token")
	}
}

func TestJSONCarriesErrorCodes(t *testing.T) {
	b, err := json.Marshal(New("0.1.0", nil, Env{}))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), "errorCodes") || !strings.Contains(string(b), "AUTH") {
		t.Errorf("json contract missing error codes: %s", b)
	}
}
