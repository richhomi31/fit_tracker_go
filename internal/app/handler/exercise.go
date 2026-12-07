package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"

	"github.com/richhomi31/fit_tracker_go.git/internal/app/handler/dto"
	"github.com/richhomi31/fit_tracker_go.git/internal/app/service"
)

type ExerciseHandler struct {
	exerciseService *service.ExerciseService
}

func NewExerciseHandler(exerciseService *service.ExerciseService) *ExerciseHandler {
	return &ExerciseHandler{exerciseService: exerciseService}
}

// GetExercises godoc
// @summary     Get exercises
// @description Системные упражнения плюс созданные пользователем
// @tags        Exercise
// @success     200
// @param       user_id path int true "user id"
// @failure 400 {string} string "неверный user_id"
// @failure 500 {string} string "ошибка базы данных"
// @router      /exercises/{user_id} [get]
func (h *ExerciseHandler) GetExercises(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID, err := strconv.Atoi(vars["user_id"])
	if err != nil {
		w.WriteHeader(400)
		w.Write([]byte("wrong user_id"))
		return
	}

	exercises, err := h.exerciseService.GetExercises(userID)
	if err != nil {
		w.WriteHeader(500)
		w.Write([]byte("Exercises can't get"))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(200)
	json.NewEncoder(w).Encode(exercises)
}

// CreateExercise godoc
// @summary     Create exercise
// @description Создание пользовательского упражнения
// @tags        Exercise
// @success     200
// @param       user_id path int true "user id"
// @failure 400 {string} string "неверный user_id, неверный JSON или ошибка валидации (name, type)"
// @router      /exercises/{user_id} [post]
// @param       request body dto.ExerciseCreateRequest true "request"
func (h *ExerciseHandler) CreateExercise(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID, err := strconv.Atoi(vars["user_id"])
	if err != nil {
		w.WriteHeader(400)
		w.Write([]byte("wrong user_id"))
		return
	}

	var request dto.ExerciseCreateRequest
	err = json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		w.WriteHeader(400)
		w.Write([]byte("invalid json create exercise"))
		return
	}

	err = h.exerciseService.CreateExercise(userID, request.Name, request.MuscleGroup, request.Type)
	if err != nil {
		w.WriteHeader(400)
		w.Write([]byte(err.Error()))
		return
	}

	w.WriteHeader(200)
	w.Write([]byte("Create Exercise"))
}

// UpdateExercise godoc
// @summary     Update exercise
// @description Обновление собственного упражнения пользователя
// @tags        Exercise
// @success     200
// @param       user_id path int true "user id"
// @param       exercise_id path int true "exercise id"
// @failure 400 {string} string "неверные id, неверный JSON, ошибка валидации или упражнение не найдено/чужое"
// @router      /exercises/{user_id}/{exercise_id} [put]
// @param       request body dto.ExerciseUpdateRequest true "request"
func (h *ExerciseHandler) UpdateExercise(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID, err := strconv.Atoi(vars["user_id"])
	if err != nil {
		w.WriteHeader(400)
		w.Write([]byte("wrong user_id"))
		return
	}
	id, err := strconv.Atoi(vars["exercise_id"])
	if err != nil {
		w.WriteHeader(400)
		w.Write([]byte("wrong id"))
		return
	}

	var request dto.ExerciseUpdateRequest
	err = json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		w.WriteHeader(400)
		w.Write([]byte("invalid json update exercise"))
		return
	}

	err = h.exerciseService.UpdateExercise(userID, id, request.Name, request.MuscleGroup, request.Type)
	if err != nil {
		w.WriteHeader(400)
		w.Write([]byte(err.Error()))
		return
	}

	w.WriteHeader(200)
	w.Write([]byte("Update Exercise"))
}

// DeleteExercise godoc
// @summary     Delete exercise
// @description Удаление собственного упражнения пользователя
// @tags        Exercise
// @success     200
// @param       user_id path int true "user id"
// @param       exercise_id path int true "exercise id"
// @failure 400 {string} string "неверные id или упражнение не найдено/чужое/используется в подходах"
// @router      /exercises/{user_id}/{exercise_id} [delete]
func (h *ExerciseHandler) DeleteExercise(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID, err := strconv.Atoi(vars["user_id"])
	if err != nil {
		w.WriteHeader(400)
		w.Write([]byte("wrong user_id"))
		return
	}
	id, err := strconv.Atoi(vars["exercise_id"])
	if err != nil {
		w.WriteHeader(400)
		w.Write([]byte("wrong id"))
		return
	}

	err = h.exerciseService.DeleteExercise(userID, id)
	if err != nil {
		w.WriteHeader(400)
		w.Write([]byte(err.Error()))
		return
	}

	w.WriteHeader(200)
	w.Write([]byte("Delete Exercise"))
}
