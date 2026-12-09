package app

import "testing"

func TestSeededWorkouts(t *testing.T) {
	application := newTestApp(t)
	workouts, err := application.store.workouts()
	if err != nil {
		t.Fatalf("workouts() error = %v", err)
	}
	if len(workouts) != 2 || workouts[0].Name != "Workout A" || workouts[0].ExerciseCount != 5 {
		t.Fatalf("workouts = %#v, want Workout A and Workout B with five exercises", workouts)
	}
	workout, err := application.store.workout(2)
	if err != nil {
		t.Fatalf("workout(2) error = %v", err)
	}
	if len(workout.Exercises) != 5 || workout.Exercises[2].Slug != "one-arm-dumbbell-row" {
		t.Fatalf("Workout B exercises = %#v", workout.Exercises)
	}
	if workout.Exercises[1].Weight != nil || workout.Exercises[2].Weight == nil || *workout.Exercises[2].Weight != 3 {
		t.Fatal("Workout B bodyweight and row weights were not seeded correctly")
	}
	if _, err := application.store.workout(99); !isNotFound(err) {
		t.Fatalf("workout(99) error = %v, want not found", err)
	}
}

func TestSaveWorkoutReplacesCompleteDraft(t *testing.T) {
	application := newTestApp(t)
	weight := 4.5
	updates := []WorkoutExerciseUpdate{
		{ExerciseID: 5, Sets: 3, Reps: 8, Weight: &weight},
		{ExerciseID: 7, Sets: 2, Reps: 12, Fields: map[string]float64{"surface_height": 30}},
		{ExerciseID: 5, Sets: 1, Reps: 6},
	}
	if err := application.store.saveWorkout(1, "  Strength day  ", updates); err != nil {
		t.Fatalf("saveWorkout() error = %v", err)
	}
	workout, err := application.store.workout(1)
	if err != nil {
		t.Fatal(err)
	}
	if workout.Name != "Strength day" || len(workout.Exercises) != 3 {
		t.Fatalf("workout = %#v", workout)
	}
	if workout.Exercises[0].Slug != "dead-bug" || workout.Exercises[0].Weight == nil || *workout.Exercises[0].Weight != 4.5 ||
		workout.Exercises[1].Slug != "incline-push-up" || workout.Exercises[1].Fields["surface_height"] != 30 || workout.Exercises[2].Slug != "dead-bug" {
		t.Fatalf("workout exercises = %#v", workout.Exercises)
	}
}

func TestSaveWorkoutIsAtomic(t *testing.T) {
	application := newTestApp(t)
	before, err := application.store.workout(1)
	if err != nil {
		t.Fatal(err)
	}
	updates := []WorkoutExerciseUpdate{{ExerciseID: 1, Sets: 2, Reps: 10}, {ExerciseID: 999, Sets: 2, Reps: 10}}
	if err := application.store.saveWorkout(1, "Changed", updates); err == nil {
		t.Fatal("saveWorkout() error = nil")
	}
	after, err := application.store.workout(1)
	if err != nil {
		t.Fatal(err)
	}
	if after.Name != before.Name || len(after.Exercises) != len(before.Exercises) || after.Exercises[0].Slug != before.Exercises[0].Slug {
		t.Fatalf("workout changed after failed save: before=%#v after=%#v", before, after)
	}
	if err := application.store.saveWorkout(1, " ", nil); err == nil {
		t.Fatal("saveWorkout(empty name) error = nil")
	}
	if err := application.store.saveWorkout(1, "Changed", []WorkoutExerciseUpdate{{ExerciseID: 7, Sets: 2, Reps: 10,
		Fields: map[string]float64{"surface_height": -1}}}); err == nil {
		t.Fatal("saveWorkout(negative field) error = nil")
	}
}
