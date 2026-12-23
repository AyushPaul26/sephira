package hermes

import (
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// FuzzRead varies the role and content of a message in the existing synthetic
// fixture, never opening the user's actual Hermes state database.
func FuzzRead(f *testing.F) {
	seed, err := os.ReadFile(makeDB(f))
	if err != nil {
		f.Fatal(err)
	}
	f.Add("user", "hello")
	f.Add("assistant", "hi")
	f.Add("", "   ")
	f.Add("", "nonempty synthetic message")
	f.Add("unknown", "not a recognized role")

	f.Fuzz(func(t *testing.T, role, content string) {
		// Fuzz seed subtest names contain #, which SQLite interprets as a
		// URI fragment. Use an independent path without a subtest name.
		dir, err := os.MkdirTemp("", "hermes-fuzz-")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.RemoveAll(dir) })
		path := filepath.Join(dir, "state.db")
		if err := os.WriteFile(path, seed, 0o600); err != nil {
			t.Fatal(err)
		}
		db, err := sql.Open("sqlite", "file:"+path)
		if err != nil {
			t.Fatalf("open fixture: %v", err)
		}
		_, err = db.Exec(`UPDATE messages SET role = ?, content = ? WHERE id = 1`, role, content)
		closeErr := db.Close()
		if err != nil {
			t.Fatalf("update fixture: %v", err)
		}
		if closeErr != nil {
			t.Fatalf("close fixture: %v", closeErr)
		}

		t.Setenv("SEPHIRA_HERMES_DB", path)
		eps, err := Read("s1")
		if err != nil {
			t.Fatal("Read rejected a valid synthetic database")
		}
		if len(eps) < 1 {
			t.Fatal("unmodified assistant message was not read")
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
