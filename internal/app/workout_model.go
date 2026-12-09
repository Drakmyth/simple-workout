package app

type WorkoutSummary struct {
	ID            int64
	Name          string
	ExerciseCount int
}

type Workout struct {
	ID        int64
	Name      string
	Exercises []WorkoutExercise
}

type WorkoutExercise struct {
	ExerciseID  int64
	Slug        string
	Name        string
	RepsPerSide bool
	Sets        int
	Reps        int
	Weight      *float64
	Fields      map[string]float64
}

type WorkoutExerciseUpdate struct {
	ExerciseID int64
	Sets       int
	Reps       int
	Weight     *float64
	Fields     map[string]float64
}
