package app

import (
	"database/sql"
	"testing"
)

func TestMigration011AddsExerciseFields(t *testing.T) {
	store := newTestStoreUpgradedFromMigration(t, "011_exercise_fields.sql", func(db *sql.DB) error {
		_, err := db.Exec("UPDATE workouts SET name = 'My workout' WHERE id = 1")
		return err
	})
	workout, err := store.workout(1)
	if err != nil || workout.Name != "My workout" || len(workout.Exercises) != 5 {
		t.Fatalf("workout = %+v, %v", workout, err)
	}
	for _, exercise := range workout.Exercises {
		if len(exercise.Fields) != 0 {
			t.Errorf("%s fields = %+v", exercise.Slug, exercise.Fields)
		}
	}
}
