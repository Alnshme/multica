package dingtalk

import (
	"testing"

	"github.com/multica-ai/multica/server/pkg/protocol"
)

func TestEventContent(t *testing.T) {
	cases := []struct {
		name    string
		payload any
		want    string
	}{
		{"chat done typed", protocol.ChatDonePayload{Content: "reply"}, "reply"},
		{"quick create typed", protocol.QuickCreateDonePayload{Content: "✅ MUL-1 — done"}, "✅ MUL-1 — done"},
		{"map round trip", map[string]any{"content": "from map"}, "from map"},
		{"empty map", map[string]any{}, ""},
		{"nil", nil, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := eventContent(tc.payload); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}
