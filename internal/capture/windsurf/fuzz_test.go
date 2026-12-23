package windsurf

import (
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// FuzzRead varies chat payloads inside the synthetic state database used by the
// adapter tests. The database itself remains a valid fixture.
func FuzzRead(f *testing.F) {
	seed := chatJSON("fuzz-conversation")
	f.Add([]byte(seed))
	f.Add([]byte("{}"))
	f.Add([]byte("[]"))
	f.Add([]byte("not valid json at all"))

	f.Fuzz(func(t *testing.T, data []byte) {
		path := filepath.Join(t.TempDir(), "state.vscdb")
		makeDB(t, path, []fixtureMsg{
			{key: "workbench.panel.aichat.view.aichat.chatdata", value: string(data)},
		}, time.Date(2026, 2, 3, 4, 5, 6, 0, time.UTC))

		eps, err := Read(path)
		if err != nil {
			t.Fatal("Read rejected a valid synthetic database")
		}
		if string(data) == seed && len(eps) != 2 {
			t.Fatalf("valid seed returned %d episodes, want 2", len(eps))
		}
		for i, e := range eps {
			if strings.TrimSpace(e.Role) == "" || strings.TrimSpace(e.Text) == "" {
				t.Fatalf("episode %d has empty role or text", i)
			}
			if e.Source != Source {
				t.Fatalf("episode %d has the wrong source", i)
			}
		}
	})
}
