package service

import (
	"errors"

	"github.com/richhomi31/fit_tracker_go.git/internal/app/model"
	"github.com/richhomi31/fit_tracker_go.git/internal/app/repository"
)

type WorkoutService struct {
	workoutRepository *repository.WorkoutRepository
}

func NewWorkoutService(workoutRepository *repository.WorkoutRepository) *WorkoutService {
	return &WorkoutService{workoutRepository: workoutRepository}
}

func (s *WorkoutService) GetWorkouts(userID int) ([]model.Workout, error) {
	return s.workoutRepository.GetWorkouts(userID)
}

func (s *WorkoutService) GetWorkout(userID, id int) (model.WorkoutDetails, error) {
	return s.workoutRepository.GetWorkout(userID, id)
}

func (s *WorkoutService) CreateWorkout(workout *model.WorkoutDetails) error {
	if err := validateWorkout(workout); err != nil {
		return err
	}
	return s.workoutRepository.CreateWorkout(workout)
}

func (s *WorkoutService) UpdateWorkout(workout *model.WorkoutDetails) error {
	if err := validateWorkout(workout); err != nil {
		return err
	}
	return s.workoutRepository.UpdateWorkout(workout)
}

func (s *WorkoutService) DeleteWorkout(userID, id int) error {
	return s.workoutRepository.DeleteWorkout(userID, id)
}

func (s *WorkoutService) GetReport(userID int, metric, period string, exerciseID int) ([]repository.ReportRow, error) {
	if period == "" {
		period = "month"
	}
	if period != "day" && period != "week" && period != "month" && period != "year" {
		return nil, errors.New("period must be day, week, month or year")
	}
	return s.workoutRepository.Report(userID, metric, period, exerciseID)
}

func validateWorkout(workout *model.WorkoutDetails) error {
	if workout.StartedAt.IsZero() {
		return errors.New("started_at can't be empty")
	}
	if workout.FinishedAt != nil && workout.FinishedAt.Before(workout.StartedAt) {
		return errors.New("finished_at must be after started_at")
	}
	return nil
}
