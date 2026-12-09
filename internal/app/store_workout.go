package app

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
)

func (s *Store) workouts() ([]WorkoutSummary, error) {
	rows, err := s.db.Query(`SELECT w.id, w.name, COUNT(we.exercise_id)
		FROM workouts w LEFT JOIN workout_exercises we ON we.workout_id = w.id
		GROUP BY w.id ORDER BY w.id`)
	if err != nil {
		return nil, fmt.Errorf("query workouts: %w", err)
	}
	defer rows.Close()
	var workouts []WorkoutSummary
	for rows.Next() {
		var workout WorkoutSummary
		if err := rows.Scan(&workout.ID, &workout.Name, &workout.ExerciseCount); err != nil {
			return nil, fmt.Errorf("scan workout: %w", err)
		}
		workouts = append(workouts, workout)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read workouts: %w", err)
	}
	return workouts, nil
}

func (s *Store) workout(id int64) (Workout, error) {
	var workout Workout
	if err := s.db.QueryRow("SELECT id, name FROM workouts WHERE id = ?", id).Scan(&workout.ID, &workout.Name); err != nil {
		return Workout{}, fmt.Errorf("query workout: %w", err)
	}
	exercises, err := s.workoutExercises(id)
	if err != nil {
		return Workout{}, err
	}
	workout.Exercises = exercises
	return workout, nil
}

func (s *Store) workoutExercises(id int64) ([]WorkoutExercise, error) {
	rows, err := s.db.Query(`SELECT e.id, e.slug, e.name, e.reps_per_side, we.sets, we.reps, we.weight, we.fields
		FROM workout_exercises we JOIN exercises e ON e.id = we.exercise_id
		WHERE we.workout_id = ? ORDER BY we.position`, id)
	if err != nil {
		return nil, fmt.Errorf("query workout exercises: %w", err)
	}
	defer rows.Close()
	var exercises []WorkoutExercise
	for rows.Next() {
		var exercise WorkoutExercise
		var weight sql.NullFloat64
		var fields string
		if err := rows.Scan(&exercise.ExerciseID, &exercise.Slug, &exercise.Name, &exercise.RepsPerSide, &exercise.Sets, &exercise.Reps, &weight, &fields); err != nil {
			return nil, fmt.Errorf("scan workout exercise: %w", err)
		}
		if weight.Valid {
			exercise.Weight = &weight.Float64
		}
		if err := json.Unmarshal([]byte(fields), &exercise.Fields); err != nil {
			return nil, fmt.Errorf("decode workout exercise fields: %w", err)
		}
		exercises = append(exercises, exercise)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read workout exercises: %w", err)
	}
	return exercises, nil
}

func (s *Store) saveWorkout(id int64, name string, exercises []WorkoutExerciseUpdate) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return fmt.Errorf("workout name is required")
	}
	for _, exercise := range exercises {
		if exercise.ExerciseID < 1 || exercise.Sets < 1 || exercise.Reps < 1 || exercise.Weight != nil && *exercise.Weight < 0 {
			return fmt.Errorf("invalid workout exercise values")
		}
		for _, value := range exercise.Fields {
			if value < 0 {
				return fmt.Errorf("invalid workout exercise field")
			}
		}
	}
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin workout save: %w", err)
	}
	rollback := func(err error) error {
		_ = tx.Rollback()
		return err
	}
	result, err := tx.Exec("UPDATE workouts SET name = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?", name, id)
	if err != nil {
		return rollback(fmt.Errorf("update workout: %w", err))
	}
	if err := requireChanged(result, "workout"); err != nil {
		return rollback(err)
	}
	if _, err := tx.Exec("DELETE FROM workout_exercises WHERE workout_id = ?", id); err != nil {
		return rollback(fmt.Errorf("replace workout exercises: %w", err))
	}
	for position, exercise := range exercises {
		fields := []byte("{}")
		if len(exercise.Fields) > 0 {
			fields, err = json.Marshal(exercise.Fields)
			if err != nil {
				return rollback(fmt.Errorf("encode workout exercise fields: %w", err))
			}
		}
		if _, err := tx.Exec(`INSERT INTO workout_exercises (workout_id, position, exercise_id, sets, reps, weight, fields)
			VALUES (?, ?, ?, ?, ?, ?, ?)`, id, position, exercise.ExerciseID, exercise.Sets, exercise.Reps, exercise.Weight, string(fields)); err != nil {
			return rollback(fmt.Errorf("insert workout exercise: %w", err))
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit workout save: %w", err)
	}
	return nil
}

func (s *Store) withWorkoutTx(workoutID int64, operation func(*sql.Tx) error) error {
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin workout update: %w", err)
	}
	if err := operation(tx); err != nil {
		tx.Rollback()
		return err
	}
	if _, err := tx.Exec("UPDATE workouts SET updated_at = CURRENT_TIMESTAMP WHERE id = ?", workoutID); err != nil {
		tx.Rollback()
		return fmt.Errorf("touch workout: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit workout update: %w", err)
	}
	return nil
}

func requireChanged(result sql.Result, subject string) error {
	changed, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("count changed %s: %w", subject, err)
	}
	if changed == 0 {
		return fmt.Errorf("%s not found", subject)
	}
	return nil
}
