package app

import (
	"database/sql"
	"testing"
)

func TestMigration009AddsSingleLegCalfRaise(t *testing.T) {
	store := newTestStoreUpgradedFromMigration(t, "009_single_leg_calf_raise.sql", func(db *sql.DB) error {
		_, err := db.Exec("UPDATE workouts SET name = 'My workout' WHERE id = 1")
		return err
	})
	calfRaise, err := store.exercise("single-leg-calf-raise")
	if err != nil || calfRaise.Name != "Single-leg calf raise" || len(calfRaise.Images) != 2 || len(calfRaise.Steps) != 3 {
		t.Fatalf("single-leg calf raise = %+v, %v", calfRaise, err)
	}
	workout, err := store.playbackWorkout(1)
	if err != nil || workout.Name != "My workout" {
		t.Fatalf("workout = %+v, %v", workout, err)
	}
}
