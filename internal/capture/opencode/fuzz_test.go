package opencode

import (
	"database/sql"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// FuzzRead varies message values in the synthetic OpenCode database, including
// plain text and structured message parts.
func FuzzRead(f *testing.F) {
	f.Add("assistant", `[{"type":"text","text":"Press Esc then :q!"}]`)
	f.Add("user", "How do I exit vim?")
	f.Add("assistant", `[{"type":`)
	f.Add("", "   ")

	f.Fuzz(func(t *testing.T, role, content string) {
		path := filepath.Join(t.TempDir(), "opencode.db")
		makeOpenCodeDB(t, path, time.Date(2026, 2, 3, 4, 5, 6, 0, time.UTC))
		db, err := sql.Open("sqlite", path)
		if err != nil {
			t.Fatalf("open fixture: %v", err)
		}
		_, err = db.Exec(`UPDATE messages SET role = ?, content = ? WHERE id = 'm2'`, role, content)
		closeErr := db.Close()
		if err != nil {
			t.Fatalf("update fixture: %v", err)
		}
		if closeErr != nil {
			t.Fatalf("close fixture: %v", closeErr)
		}

		eps, err := Read(path)
		if err != nil {
			t.Fatal("Read rejected a valid synthetic database")
		}
		if len(eps) < 2 {
			t.Fatal("unmodified fixture messages were not read")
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
