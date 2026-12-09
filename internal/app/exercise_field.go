package app

type exerciseFieldDefinition struct {
	Key   string
	Label string
	Unit  string
}

var exerciseFieldDefinitions = map[string][]exerciseFieldDefinition{
	"incline-push-up": {{Key: "surface_height", Label: "Surface height", Unit: "in"}},
}

func fieldsForExercise(slug string) []exerciseFieldDefinition {
	return exerciseFieldDefinitions[slug]
}
