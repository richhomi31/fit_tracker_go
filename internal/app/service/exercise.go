package service

import (
	"errors"
	"strings"

	"github.com/richhomi31/fit_tracker_go.git/internal/app/model"
	"github.com/richhomi31/fit_tracker_go.git/internal/app/repository"
)

type ExerciseService struct {
	exerciseRepository *repository.ExerciseRepository
}

func NewExerciseService(exerciseRepository *repository.ExerciseRepository) *ExerciseService {
	return &ExerciseService{exerciseRepository: exerciseRepository}
}

func (s *ExerciseService) GetExercises(userID int) ([]model.Exercise, error) {
	return s.exerciseRepository.GetExercises(userID)
}

func (s *ExerciseService) CreateExercise(userID int, name string, muscleGroup *string, exerciseType string) error {
	if err := validateExercise(name, exerciseType); err != nil {
		return err
	}

	exercise := model.Exercise{
		Name:        strings.TrimSpace(name),
		MuscleGroup: muscleGroup,
		Type:        exerciseType,
		CreatedBy:   &userID,
	}
	return s.exerciseRepository.CreateExercise(&exercise)
}

func (s *ExerciseService) UpdateExercise(userID, id int, name string, muscleGroup *string, exerciseType string) error {
	if err := validateExercise(name, exerciseType); err != nil {
		return err
	}

	exercise := model.Exercise{
		ID:          id,
		Name:        strings.TrimSpace(name),
		MuscleGroup: muscleGroup,
		Type:        exerciseType,
		CreatedBy:   &userID,
	}
	return s.exerciseRepository.UpdateExercise(&exercise)
}

func (s *ExerciseService) DeleteExercise(userID, id int) error {
	return s.exerciseRepository.DeleteExercise(userID, id)
}

func validateExercise(name, exerciseType string) error {
	if strings.TrimSpace(name) == "" {
		return errors.New("name can't be empty")
	}
	if exerciseType != "strength" && exerciseType != "cardio" && exerciseType != "cardio_gps" {
		return errors.New("type must be strength, cardio or cardio_gps")
	}
	return nil
}
