package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"

	"github.com/richhomi31/fit_tracker_go.git/internal/app/handler/dto"
	"github.com/richhomi31/fit_tracker_go.git/internal/app/model"
	"github.com/richhomi31/fit_tracker_go.git/internal/app/service"
)

type WorkoutHandler struct {
	workoutService *service.WorkoutService
}

func NewWorkoutHandler(workoutService *service.WorkoutService) *WorkoutHandler {
	return &WorkoutHandler{workoutService: workoutService}
}

// GetWorkouts godoc
// @summary     Get workouts
// @description Список тренировок пользователя
// @tags        Workout
// @success     200
// @param       user_id path int true "user id"
// @failure 400 {string} string "неверный user_id"
// @failure 500 {string} string "ошибка базы данных"
// @router      /workouts/{user_id} [get]
func (h *WorkoutHandler) GetWorkouts(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID, err := strconv.Atoi(vars["user_id"])
	if err != nil {
		w.WriteHeader(400)
		w.Write([]byte("wrong user_id"))
		return
	}

	workouts, err := h.workoutService.GetWorkouts(userID)
	if err != nil {
		w.WriteHeader(500)
		w.Write([]byte("Workouts can't get"))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(200)
	json.NewEncoder(w).Encode(workouts)
}

// GetWorkout godoc
// @summary     Get workout
// @description Одна тренировка с подходами и GPS-точками
// @tags        Workout
// @success     200
// @param       user_id path int true "user id"
// @param       workout_id path int true "workout id"
// @failure 400 {string} string "неверные id или тренировка не найдена/чужая"
// @router      /workouts/{user_id}/{workout_id} [get]
func (h *WorkoutHandler) GetWorkout(w http.ResponseWriter, r *http.Request) {
	userID, id, ok := workoutIDs(w, r)
	if !ok {
		return
	}

	workout, err := h.workoutService.GetWorkout(userID, id)
	if err != nil {
		w.WriteHeader(400)
		w.Write([]byte("Workout can't get"))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(200)
	json.NewEncoder(w).Encode(workout)
}

// CreateWorkout godoc
// @summary     Create workout
// @description Создание тренировки с подходами и GPS-точками
// @tags        Workout
// @success     200
// @param       user_id path int true "user id"
// @failure 400 {string} string "неверный user_id, неверный JSON или ошибка валидации (started_at, finished_at)"
// @router      /workouts/{user_id} [post]
// @param       request body dto.WorkoutCreateRequest true "request"
func (h *WorkoutHandler) CreateWorkout(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID, err := strconv.Atoi(vars["user_id"])
	if err != nil {
		w.WriteHeader(400)
		w.Write([]byte("wrong user_id"))
		return
	}

	var request dto.WorkoutCreateRequest
	err = json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		w.WriteHeader(400)
		w.Write([]byte("invalid json create workout"))
		return
	}

	workout := workoutFromRequest(userID, 0, request.StartedAt, request.FinishedAt, request.Notes, request.Sets)
	err = h.workoutService.CreateWorkout(&workout)
	if err != nil {
		w.WriteHeader(400)
		w.Write([]byte(err.Error()))
		return
	}

	w.WriteHeader(200)
	w.Write([]byte("Create Workout"))
}

// UpdateWorkout godoc
// @summary     Update workout
// @description Полная перезапись тренировки
// @tags        Workout
// @success     200
// @param       user_id path int true "user id"
// @param       workout_id path int true "workout id"
// @failure 400 {string} string "неверные id, неверный JSON, ошибка валидации или тренировка не найдена/чужая"
// @router      /workouts/{user_id}/{workout_id} [put]
// @param       request body dto.WorkoutUpdateRequest true "request"
func (h *WorkoutHandler) UpdateWorkout(w http.ResponseWriter, r *http.Request) {
	userID, id, ok := workoutIDs(w, r)
	if !ok {
		return
	}

	var request dto.WorkoutUpdateRequest
	err := json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		w.WriteHeader(400)
		w.Write([]byte("invalid json update workout"))
		return
	}

	workout := workoutFromRequest(userID, id, request.StartedAt, request.FinishedAt, request.Notes, request.Sets)
	err = h.workoutService.UpdateWorkout(&workout)
	if err != nil {
		w.WriteHeader(400)
		w.Write([]byte(err.Error()))
		return
	}

	w.WriteHeader(200)
	w.Write([]byte("Update Workout"))
}

// DeleteWorkout godoc
// @summary     Delete workout
// @description Удаление тренировки пользователя
// @tags        Workout
// @success     200
// @param       user_id path int true "user id"
// @param       workout_id path int true "workout id"
// @failure 400 {string} string "неверные id или тренировка не найдена/чужая"
// @router      /workouts/{user_id}/{workout_id} [delete]
func (h *WorkoutHandler) DeleteWorkout(w http.ResponseWriter, r *http.Request) {
	userID, id, ok := workoutIDs(w, r)
	if !ok {
		return
	}

	err := h.workoutService.DeleteWorkout(userID, id)
	if err != nil {
		w.WriteHeader(400)
		w.Write([]byte(err.Error()))
		return
	}

	w.WriteHeader(200)
	w.Write([]byte("Delete Workout"))
}

// workoutIDs достаёт user_id и workout_id из пути
func workoutIDs(w http.ResponseWriter, r *http.Request) (int, int, bool) {
	vars := mux.Vars(r)
	userID, err := strconv.Atoi(vars["user_id"])
	if err != nil {
		w.WriteHeader(400)
		w.Write([]byte("wrong user_id"))
		return 0, 0, false
	}
	id, err := strconv.Atoi(vars["workout_id"])
	if err != nil {
		w.WriteHeader(400)
		w.Write([]byte("wrong id"))
		return 0, 0, false
	}
	return userID, id, true
}

// workoutFromRequest собирает модель тренировки из dto запроса
func workoutFromRequest(userID, id int, startedAt time.Time, finishedAt *time.Time, notes *string, sets []dto.WorkoutSetRequest) model.WorkoutDetails {
	workout := model.WorkoutDetails{
		Workout: model.Workout{
			ID:         id,
			UserID:     userID,
			StartedAt:  startedAt,
			FinishedAt: finishedAt,
			Notes:      notes,
		},
		Sets: []model.WorkoutSet{},
	}
	for _, set := range sets {
		workoutSet := model.WorkoutSet{
			ExerciseID:      set.ExerciseID,
			SetNumber:       set.SetNumber,
			WeightKg:        set.WeightKg,
			Reps:            set.Reps,
			DurationSeconds: set.DurationSeconds,
			DistanceM:       set.DistanceM,
			GPSPoints:       []model.GPSPoint{},
		}
		for _, point := range set.GPSPoints {
			workoutSet.GPSPoints = append(workoutSet.GPSPoints, model.GPSPoint{
				Lat:        point.Lat,
				Lon:        point.Lon,
				RecordedAt: point.RecordedAt,
			})
		}
		workout.Sets = append(workout.Sets, workoutSet)
	}
	return workout
}
