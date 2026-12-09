package app

import (
	"database/sql"
	"testing"
)

func TestMigration010MarksPerSideExercises(t *testing.T) {
	store := newTestStoreUpgradedFromMigration(t, "010_per_side_reps.sql", func(db *sql.DB) error {
		_, err := db.Exec("UPDATE workouts SET name = 'My workout' WHERE id = 1")
		return err
	})
	for _, slug := range []string{"one-arm-dumbbell-row", "single-leg-calf-raise", "dead-bug"} {
		exercise, err := store.exercise(slug)
		if err != nil || !exercise.RepsPerSide {
			t.Errorf("exercise %q = %+v, %v", slug, exercise, err)
		}
	}
	exercise, err := store.exercise("goblet-squat")
	if err != nil || exercise.RepsPerSide {
		t.Errorf("goblet squat = %+v, %v", exercise, err)
	}
	workout, err := store.playbackWorkout(1)
	if err != nil || workout.Name != "My workout" {
		t.Fatalf("workout = %+v, %v", workout, err)
	}
}
