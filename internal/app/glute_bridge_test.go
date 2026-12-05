package app

import (
	"context"
	"database/sql"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
)

func TestGluteBridgeMigrationUpgradesExistingDatabase(t *testing.T) {
	dir := t.TempDir()
	db, err := sql.Open("sqlite", filepath.Join(dir, "simple-workout.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`CREATE TABLE schema_migrations (name TEXT PRIMARY KEY, applied_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP) STRICT`); err != nil {
		t.Fatal(err)
	}
	paths, err := fs.Glob(migrations, "migrations/*.sql")
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range paths {
		if strings.HasSuffix(path, "008_glute_bridge.sql") {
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
	if _, err := db.Exec("UPDATE workouts SET name = 'My workout' WHERE id = 1"); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	store, err := newStore(context.Background(), dir)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	bridge, err := store.exercise("glute-bridge")
	if err != nil || bridge.Name != "Glute bridge" || len(bridge.Images) != 2 || len(bridge.Steps) != 3 {
		t.Fatalf("glute bridge = %+v, %v", bridge, err)
	}
	workout, err := store.playbackWorkout(1)
	if err != nil || workout.Name != "My workout" {
		t.Fatalf("workout = %+v, %v", workout, err)
	}
}
