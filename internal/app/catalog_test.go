package app

import (
	"bytes"
	"database/sql"
	"testing"
)

func TestSeededExerciseCatalog(t *testing.T) {
	application := newTestApp(t)
	exercises, err := application.store.exercises()
	if err != nil {
		t.Fatalf("exercises() error = %v", err)
	}
	if len(exercises) != 11 {
		t.Fatalf("exercise count = %d, want 11", len(exercises))
	}
	for _, exercise := range exercises {
		if len(exercise.Images) != 2 {
			t.Errorf("%s image count = %d, want 2", exercise.Slug, len(exercise.Images))
		}
		if exercise.Images[imageMale].Path == "" || exercise.Images[imageFemale].Path == "" {
			t.Errorf("%s is missing a model variant", exercise.Slug)
		}
	}

	deadBug, err := application.store.exercise("dead-bug")
	if err != nil {
		t.Fatalf("exercise(dead-bug) error = %v", err)
	}
	if deadBug.Name != "Dead bug" || len(deadBug.Steps) != 3 {
		t.Fatalf("dead bug = (%q, %d steps), want (Dead bug, 3 steps)", deadBug.Name, len(deadBug.Steps))
	}

	bridge, err := application.store.exercise("glute-bridge")
	if err != nil {
		t.Fatalf("exercise(glute-bridge) error = %v", err)
	}
	if bridge.Name != "Glute bridge" || len(bridge.Steps) != 3 {
		t.Fatalf("glute bridge = (%q, %d steps), want (Glute bridge, 3 steps)", bridge.Name, len(bridge.Steps))
	}
	if bridge.Notes == "" {
		t.Fatal("glute bridge notes are empty")
	}
	for position, step := range bridge.Steps {
		if step == "" {
			t.Errorf("glute bridge step %d is empty", position)
		}
	}

	calfRaise, err := application.store.exercise("single-leg-calf-raise")
	if err != nil {
		t.Fatalf("exercise(single-leg-calf-raise) error = %v", err)
	}
	if calfRaise.Name != "Single-leg calf raise" || len(calfRaise.Steps) != 3 || calfRaise.Notes == "" {
		t.Fatalf("single-leg calf raise = %+v", calfRaise)
	}
	for position, step := range calfRaise.Steps {
		if step == "" {
			t.Errorf("single-leg calf raise step %d is empty", position)
		}
	}
	if _, err := application.store.exercise("missing"); !isNotFound(err) {
		t.Fatalf("exercise(missing) error = %v, want sql.ErrNoRows", err)
	}
}

func TestImagePreference(t *testing.T) {
	application := newTestApp(t)
	preference, err := application.store.imagePreference()
	if err != nil {
		t.Fatalf("imagePreference() error = %v", err)
	}
	if preference != imageAlternating {
		t.Fatalf("initial preference = %q, want %q", preference, imageAlternating)
	}
	if err := application.store.setImagePreference(imageFemale); err != nil {
		t.Fatalf("setImagePreference() error = %v", err)
	}
	preference, err = application.store.imagePreference()
	if err != nil || preference != imageFemale {
		t.Fatalf("updated preference = (%q, %v), want (%q, nil)", preference, err, imageFemale)
	}
	if err := application.store.setImagePreference("unsupported"); err == nil {
		t.Fatal("setImagePreference(unsupported) error = nil")
	}
}

func TestSelectImageVariant(t *testing.T) {
	tests := []struct {
		name       string
		preference string
		next       string
		want       string
		wantNext   string
	}{
		{name: "male", preference: imageMale, next: imageFemale, want: imageMale, wantNext: imageFemale},
		{name: "female", preference: imageFemale, next: imageMale, want: imageFemale, wantNext: imageMale},
		{name: "alternating starts male", preference: imageAlternating, want: imageMale, wantNext: imageFemale},
		{name: "alternating continues female", preference: imageAlternating, next: imageFemale, want: imageFemale, wantNext: imageMale},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, next, err := selectImageVariant(test.preference, test.next)
			if err != nil || got != test.want || next != test.wantNext {
				t.Fatalf("selectImageVariant() = (%q, %q, %v), want (%q, %q, nil)", got, next, err, test.want, test.wantNext)
			}
		})
	}
	if _, _, err := selectImageVariant("unsupported", ""); err == nil {
		t.Fatal("selectImageVariant(unsupported) error = nil")
	}
}

func TestRandomImageVariant(t *testing.T) {
	male, _, err := randomImageVariant(bytes.NewReader([]byte{2}))
	if err != nil || male != imageMale {
		t.Fatalf("even random variant = (%q, %v), want (%q, nil)", male, err, imageMale)
	}
	female, _, err := randomImageVariant(bytes.NewReader([]byte{3}))
	if err != nil || female != imageFemale {
		t.Fatalf("odd random variant = (%q, %v), want (%q, nil)", female, err, imageFemale)
	}
	if _, _, err := randomImageVariant(bytes.NewReader(nil)); err == nil {
		t.Fatal("empty random source error = nil")
	}
}

func TestMissingExerciseUsesSQLNotFound(t *testing.T) {
	if !isNotFound(sql.ErrNoRows) {
		t.Fatal("isNotFound(sql.ErrNoRows) = false")
	}
}
