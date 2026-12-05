package app

import (
	"context"
	"database/sql"
	"io/fs"
	"path/filepath"
	"testing"
)

func newTestStoreUpgradedFromMigration(t *testing.T, firstPending string, prepare func(*sql.DB) error) *Store {
	t.Helper()
	dir := t.TempDir()
	db, err := sql.Open("sqlite", filepath.Join(dir, "simple-workout.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if _, err := db.Exec(`CREATE TABLE schema_migrations (name TEXT PRIMARY KEY, applied_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP) STRICT`); err != nil {
		t.Fatal(err)
	}
	paths, err := fs.Glob(migrations, "migrations/*.sql")
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, path := range paths {
		if filepath.Base(path) == firstPending {
			found = true
			break
		}
		data, err := migrations.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(string(data)); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec("INSERT INTO schema_migrations (name) VALUES (?)", filepath.Base(path)); err != nil {
			t.Fatal(err)
		}
	}
	if !found {
		t.Fatalf("migration %q not found", firstPending)
	}
	if prepare != nil {
		if err := prepare(db); err != nil {
			t.Fatal(err)
		}
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	store, err := newStore(context.Background(), dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	return store
}
