package app

import (
	"database/sql"
	"testing"
)

func TestGluteBridgeMigrationUpgradesExistingDatabase(t *testing.T) {
	store := newTestStoreUpgradedFromMigration(t, "008_glute_bridge.sql", func(db *sql.DB) error {
		_, err := db.Exec("UPDATE workouts SET name = 'My workout' WHERE id = 1")
		return err
	})
	bridge, err := store.exercise("glute-bridge")
	if err != nil || bridge.Name != "Glute bridge" || len(bridge.Images) != 2 || len(bridge.Steps) != 3 {
		t.Fatalf("glute bridge = %+v, %v", bridge, err)
	}
	workout, err := store.playbackWorkout(1)
	if err != nil || workout.Name != "My workout" {
		t.Fatalf("workout = %+v, %v", workout, err)
	}
}
