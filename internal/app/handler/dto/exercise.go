package dto

type ExerciseCreateRequest struct {
	Name        string  `json:"name"`
	MuscleGroup *string `json:"muscle_group"`
	Type        string  `json:"type"` // "strength", "cardio", "cardio_gps"
}

type ExerciseUpdateRequest struct {
	Name        string  `json:"name"`
	MuscleGroup *string `json:"muscle_group"`
	Type        string  `json:"type"`
}
