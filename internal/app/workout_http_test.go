package app

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestWorkoutPages(t *testing.T) {
	application := newTestApp(t)
	for path, content := range map[string]string{
		"/workouts":        "Workout A",
		"/workouts/1/edit": "Save workout",
	} {
		request := httptest.NewRequest(http.MethodGet, path, nil)
		response := httptest.NewRecorder()
		application.Handler().ServeHTTP(response, request)
		if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), content) {
			t.Fatalf("GET %s = (%d, %q), want content %q", path, response.Code, response.Body.String(), content)
		}
		if path == "/workouts/1/edit" && !strings.Contains(response.Body.String(), "Reps per side") {
			t.Fatal("workout editor did not identify per-side reps")
		}
	}
}

func TestWorkoutEditNotFound(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/workouts/99/edit", nil)
	response := httptest.NewRecorder()
	newTestApp(t).Handler().ServeHTTP(response, request)
	if response.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusNotFound)
	}
}

func TestWorkoutDraftActionsDoNotPersist(t *testing.T) {
	application := newTestApp(t)
	form := workoutDraftForm("Draft name", []string{"7", "2"})
	form.Set("field_0_surface_height", "30")
	form.Set("action", "move-down:0")
	response := postWorkoutDraft(t, application, form)
	body := response.Body.String()
	if response.Code != http.StatusOK || strings.Index(body, "Dumbbell floor press") > strings.Index(body, "Incline push-up") ||
		!strings.Contains(body, `value="30"`) {
		t.Fatalf("move response = (%d, %q)", response.Code, body)
	}
	workout, err := application.store.workout(1)
	if err != nil || workout.Name != "Workout A" || workout.Exercises[0].Slug != "goblet-squat" {
		t.Fatalf("stored workout changed = (%#v, %v)", workout, err)
	}

	form = workoutDraftForm("Draft name", []string{"1", "2"})
	form.Set("action", "remove:0")
	response = postWorkoutDraft(t, application, form)
	if response.Code != http.StatusOK || strings.Count(response.Body.String(), `name="exercise_id"`) != 1 {
		t.Fatalf("remove response = (%d, %q)", response.Code, response.Body.String())
	}

	form = workoutDraftForm("Draft name", []string{"1", "2"})
	form.Set("action", "add")
	form.Set("add_exercise_id", "7")
	response = postWorkoutDraft(t, application, form)
	if response.Code != http.StatusOK || strings.Count(response.Body.String(), `name="exercise_id"`) != 3 ||
		!strings.Contains(response.Body.String(), "Surface height (in)") {
		t.Fatalf("add response = (%d, %q)", response.Code, response.Body.String())
	}
}

func TestWorkoutDraftSavesAllChanges(t *testing.T) {
	application := newTestApp(t)
	form := workoutDraftForm("Day one", []string{"5", "7", "5"})
	form["sets"] = []string{"3", "2", "1"}
	form["reps"] = []string{"8", "12", "6"}
	form["weight"] = []string{"4.5", "", "0"}
	form.Set("field_1_surface_height", "30")
	form.Set("action", "save")
	response := postWorkoutDraft(t, application, form)
	if response.Code != http.StatusSeeOther || response.Header().Get("Location") != "/workouts" {
		t.Fatalf("save response = (%d, %q)", response.Code, response.Header().Get("Location"))
	}
	workout, err := application.store.workout(1)
	if err != nil || workout.Name != "Day one" || len(workout.Exercises) != 3 {
		t.Fatalf("saved workout = (%#v, %v)", workout, err)
	}
	if workout.Exercises[0].Slug != "dead-bug" || workout.Exercises[0].Sets != 3 ||
		workout.Exercises[1].Slug != "incline-push-up" || workout.Exercises[1].Fields["surface_height"] != 30 ||
		workout.Exercises[2].Weight == nil || *workout.Exercises[2].Weight != 0 {
		t.Fatalf("saved exercises = %#v", workout.Exercises)
	}
}

func TestWorkoutDraftRejectsInvalidSaveAtomically(t *testing.T) {
	application := newTestApp(t)
	form := workoutDraftForm("Changed", []string{"1", "2"})
	form["sets"][1] = "0"
	form.Set("action", "save")
	response := postWorkoutDraft(t, application, form)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
	}
	workout, err := application.store.workout(1)
	if err != nil || workout.Name != "Workout A" || len(workout.Exercises) != 5 {
		t.Fatalf("stored workout changed = (%#v, %v)", workout, err)
	}

	form = workoutDraftForm("Changed", []string{"7"})
	form.Set("field_0_surface_height", "-1")
	form.Set("action", "save")
	if response := postWorkoutDraft(t, application, form); response.Code != http.StatusBadRequest {
		t.Fatalf("negative field status = %d, want %d", response.Code, http.StatusBadRequest)
	}
}

func workoutDraftForm(name string, exerciseIDs []string) url.Values {
	form := url.Values{"name": {name}}
	for _, exerciseID := range exerciseIDs {
		form.Add("exercise_id", exerciseID)
		form.Add("sets", "2")
		form.Add("reps", "10")
		form.Add("weight", "")
	}
	return form
}

func postWorkoutDraft(t *testing.T, application *App, values url.Values) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequest(http.MethodPost, "/workouts/1/edit", strings.NewReader(values.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	response := httptest.NewRecorder()
	application.Handler().ServeHTTP(response, request)
	return response
}
