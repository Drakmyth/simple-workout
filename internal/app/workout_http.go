package app

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

type workoutsPage struct {
	Workouts []WorkoutSummary
}

type workoutExerciseView struct {
	ExerciseID int64
	Name       string
	Sets       string
	Reps       string
	Weight     string
	CanUp      bool
	CanDown    bool
}

type workoutEditPage struct {
	WorkoutID int64
	Name      string
	Items     []workoutExerciseView
	Exercises []Exercise
	Unit      string
}

func (a *App) workoutList(w http.ResponseWriter, _ *http.Request) {
	workouts, err := a.store.workouts()
	if err != nil {
		a.serverError(w, "load workouts", err)
		return
	}
	a.render(w, "workouts.html", workoutsPage{Workouts: workouts})
}

func (a *App) workoutEdit(w http.ResponseWriter, r *http.Request) {
	id, ok := pathInt(w, r, "id")
	if !ok {
		return
	}
	workout, err := a.store.workout(id)
	if isNotFound(err) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		a.serverError(w, "load workout", err)
		return
	}
	exercises, err := a.store.exercises()
	if err != nil {
		a.serverError(w, "load exercises", err)
		return
	}
	unit, err := a.store.weightUnit()
	if err != nil {
		a.serverError(w, "load weight unit", err)
		return
	}
	items := make([]workoutExerciseView, len(workout.Exercises))
	for position, exercise := range workout.Exercises {
		weight := ""
		if exercise.Weight != nil {
			weight = strconv.FormatFloat(*exercise.Weight, 'f', -1, 64)
		}
		items[position] = workoutExerciseView{ExerciseID: exercise.ExerciseID, Name: exercise.Name,
			Sets: strconv.Itoa(exercise.Sets), Reps: strconv.Itoa(exercise.Reps), Weight: weight,
			CanUp: position > 0, CanDown: position < len(workout.Exercises)-1}
	}
	a.render(w, "workout-edit.html", workoutEditPage{WorkoutID: id, Name: workout.Name, Items: items, Exercises: exercises, Unit: unit})
}

func (a *App) workoutEditPost(w http.ResponseWriter, r *http.Request) {
	id, ok := pathInt(w, r, "id")
	if !ok {
		return
	}
	if _, err := a.store.workout(id); err != nil {
		if isNotFound(err) {
			http.NotFound(w, r)
		} else {
			a.serverError(w, "load workout", err)
		}
		return
	}
	exercises, err := a.store.exercises()
	if err != nil {
		a.serverError(w, "load exercises", err)
		return
	}
	items, err := parseWorkoutDraft(r, exercises)
	if err != nil {
		http.Error(w, "Invalid workout update", http.StatusBadRequest)
		return
	}
	action := r.FormValue("action")
	switch {
	case action == "save":
		updates, err := workoutUpdates(items)
		if err != nil || a.store.saveWorkout(id, r.FormValue("name"), updates) != nil {
			http.Error(w, "Invalid workout update", http.StatusBadRequest)
			return
		}
		http.Redirect(w, r, "/workouts", http.StatusSeeOther)
		return
	case action == "add":
		exerciseID, err := strconv.ParseInt(r.FormValue("add_exercise_id"), 10, 64)
		exercise, found := findExercise(exercises, exerciseID)
		if err != nil || !found {
			http.Error(w, "Invalid workout update", http.StatusBadRequest)
			return
		}
		items = append(items, workoutExerciseView{ExerciseID: exercise.ID, Name: exercise.Name, Sets: "2", Reps: "10"})
	case strings.HasPrefix(action, "remove:"):
		position, ok := draftPosition(action, "remove:", len(items))
		if !ok {
			http.Error(w, "Invalid workout update", http.StatusBadRequest)
			return
		}
		items = append(items[:position], items[position+1:]...)
	case strings.HasPrefix(action, "move-up:"):
		position, ok := draftPosition(action, "move-up:", len(items))
		if !ok || position == 0 {
			http.Error(w, "Invalid workout update", http.StatusBadRequest)
			return
		}
		items[position-1], items[position] = items[position], items[position-1]
	case strings.HasPrefix(action, "move-down:"):
		position, ok := draftPosition(action, "move-down:", len(items))
		if !ok || position == len(items)-1 {
			http.Error(w, "Invalid workout update", http.StatusBadRequest)
			return
		}
		items[position], items[position+1] = items[position+1], items[position]
	default:
		http.Error(w, "Invalid workout update", http.StatusBadRequest)
		return
	}
	a.renderWorkoutDraft(w, id, r.FormValue("name"), items, exercises)
}

func (a *App) renderWorkoutDraft(w http.ResponseWriter, id int64, name string, items []workoutExerciseView, exercises []Exercise) {
	unit, err := a.store.weightUnit()
	if err != nil {
		a.serverError(w, "load weight unit", err)
		return
	}
	for position := range items {
		items[position].CanUp = position > 0
		items[position].CanDown = position < len(items)-1
	}
	a.render(w, "workout-edit.html", workoutEditPage{WorkoutID: id, Name: name, Items: items, Exercises: exercises, Unit: unit})
}

func parseWorkoutDraft(r *http.Request, exercises []Exercise) ([]workoutExerciseView, error) {
	if err := r.ParseForm(); err != nil {
		return nil, err
	}
	ids, sets, reps, weights := r.Form["exercise_id"], r.Form["sets"], r.Form["reps"], r.Form["weight"]
	if len(ids) != len(sets) || len(ids) != len(reps) || len(ids) != len(weights) {
		return nil, fmt.Errorf("mismatched workout fields")
	}
	items := make([]workoutExerciseView, len(ids))
	for position := range ids {
		exerciseID, err := strconv.ParseInt(ids[position], 10, 64)
		exercise, found := findExercise(exercises, exerciseID)
		if err != nil || !found {
			return nil, fmt.Errorf("invalid exercise")
		}
		items[position] = workoutExerciseView{ExerciseID: exerciseID, Name: exercise.Name,
			Sets: sets[position], Reps: reps[position], Weight: weights[position]}
	}
	return items, nil
}

func workoutUpdates(items []workoutExerciseView) ([]WorkoutExerciseUpdate, error) {
	updates := make([]WorkoutExerciseUpdate, len(items))
	for position, item := range items {
		sets, err := strconv.Atoi(item.Sets)
		if err != nil {
			return nil, err
		}
		reps, err := strconv.Atoi(item.Reps)
		if err != nil {
			return nil, err
		}
		var weight *float64
		if value := strings.TrimSpace(item.Weight); value != "" {
			parsed, err := strconv.ParseFloat(value, 64)
			if err != nil {
				return nil, err
			}
			weight = &parsed
		}
		updates[position] = WorkoutExerciseUpdate{ExerciseID: item.ExerciseID, Sets: sets, Reps: reps, Weight: weight}
	}
	return updates, nil
}

func findExercise(exercises []Exercise, id int64) (Exercise, bool) {
	for _, exercise := range exercises {
		if exercise.ID == id {
			return exercise, true
		}
	}
	return Exercise{}, false
}

func draftPosition(action, prefix string, length int) (int, bool) {
	position, err := strconv.Atoi(strings.TrimPrefix(action, prefix))
	return position, err == nil && position >= 0 && position < length
}

func (a *App) workoutRename(w http.ResponseWriter, r *http.Request) {
	a.workoutAction(w, r, func(id int64) error { return a.store.renameWorkout(id, r.FormValue("name")) })
}

func (a *App) workoutExerciseAdd(w http.ResponseWriter, r *http.Request) {
	a.workoutAction(w, r, func(id int64) error {
		exerciseID, err := strconv.ParseInt(r.FormValue("exercise_id"), 10, 64)
		if err != nil {
			return err
		}
		return a.store.addWorkoutExercise(id, exerciseID)
	})
}

func (a *App) workoutExerciseUpdate(w http.ResponseWriter, r *http.Request) {
	position, ok := pathPosition(w, r)
	if !ok {
		return
	}
	a.workoutAction(w, r, func(id int64) error {
		sets, err := strconv.Atoi(r.FormValue("sets"))
		if err != nil {
			return err
		}
		reps, err := strconv.Atoi(r.FormValue("reps"))
		if err != nil {
			return err
		}
		var weight *float64
		if value := strings.TrimSpace(r.FormValue("weight")); value != "" {
			parsed, err := strconv.ParseFloat(value, 64)
			if err != nil {
				return err
			}
			weight = &parsed
		}
		return a.store.updateWorkoutExercise(id, position, sets, reps, weight)
	})
}

func (a *App) workoutExerciseRemove(w http.ResponseWriter, r *http.Request) {
	position, ok := pathPosition(w, r)
	if !ok {
		return
	}
	a.workoutAction(w, r, func(id int64) error { return a.store.removeWorkoutExercise(id, position) })
}

func (a *App) workoutExerciseMove(w http.ResponseWriter, r *http.Request) {
	position, ok := pathPosition(w, r)
	if !ok {
		return
	}
	direction := map[string]int{"up": -1, "down": 1}[r.FormValue("direction")]
	a.workoutAction(w, r, func(id int64) error { return a.store.moveWorkoutExercise(id, position, direction) })
}

func (a *App) workoutAction(w http.ResponseWriter, r *http.Request, action func(int64) error) {
	id, ok := pathInt(w, r, "id")
	if !ok {
		return
	}
	if err := action(id); err != nil {
		http.Error(w, "Invalid workout update", http.StatusBadRequest)
		return
	}
	http.Redirect(w, r, "/workouts/"+strconv.FormatInt(id, 10)+"/edit", http.StatusSeeOther)
}

func pathPosition(w http.ResponseWriter, r *http.Request) (int, bool) {
	value, err := strconv.Atoi(r.PathValue("position"))
	if err != nil || value < 0 {
		http.Error(w, "Invalid exercise position", http.StatusBadRequest)
		return 0, false
	}
	return value, true
}

func pathInt(w http.ResponseWriter, r *http.Request, name string) (int64, bool) {
	value, err := strconv.ParseInt(r.PathValue(name), 10, 64)
	if err != nil || value < 1 {
		http.Error(w, "Invalid identifier", http.StatusBadRequest)
		return 0, false
	}
	return value, true
}
