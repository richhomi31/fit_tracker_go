package dto

import "time"

type GPSPointRequest struct {
	Lat        float64   `json:"lat"`
	Lon        float64   `json:"lon"`
	RecordedAt time.Time `json:"recorded_at"`
}

type WorkoutSetRequest struct {
	ExerciseID      int               `json:"exercise_id"`
	SetNumber       *int              `json:"set_number"`
	WeightKg        *float64          `json:"weight_kg"`
	Reps            *int              `json:"reps"`
	DurationSeconds *int              `json:"duration_seconds"`
	DistanceM       *float64          `json:"distance_m"`
	GPSPoints       []GPSPointRequest `json:"gps_points"`
}

type WorkoutCreateRequest struct {
	StartedAt  time.Time           `json:"started_at"`
	FinishedAt *time.Time          `json:"finished_at"`
	Notes      *string             `json:"notes"`
	Sets       []WorkoutSetRequest `json:"sets"`
}

type WorkoutUpdateRequest struct {
	StartedAt  time.Time           `json:"started_at"`
	FinishedAt *time.Time          `json:"finished_at"`
	Notes      *string             `json:"notes"`
	Sets       []WorkoutSetRequest `json:"sets"`
}
