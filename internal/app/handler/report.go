package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"

	"github.com/richhomi31/fit_tracker_go.git/internal/app/service"
)

type ReportHandler struct {
	workoutService *service.WorkoutService
}

func NewReportHandler(workoutService *service.WorkoutService) *ReportHandler {
	return &ReportHandler{workoutService: workoutService}
}

// GetVolumeReport godoc
// @summary     Volume report
// @description Прогресс по объему работы (тоннаж = сумма вес*повторения) по упражнению
// @tags        Report
// @success     200
// @param       user_id path int true "user id"
// @param       exercise_id path int true "exercise id"
// @param       period query string false "day, week, month (default) or year"
// @failure 400 {string} string "неверные id или недопустимый period"
// @router      /reports/volume/{user_id}/{exercise_id} [get]
func (h *ReportHandler) GetVolumeReport(w http.ResponseWriter, r *http.Request) {
	h.getReport(w, r, "volume", true)
}

// GetMaxWeightReport godoc
// @summary     Max weight report
// @description Прогресс максимального веса по всем упражнениям
// @tags        Report
// @success     200
// @param       user_id path int true "user id"
// @param       period query string false "day, week, month (default) or year"
// @failure 400 {string} string "неверный user_id или недопустимый period"
// @router      /reports/max-weight/{user_id} [get]
func (h *ReportHandler) GetMaxWeightReport(w http.ResponseWriter, r *http.Request) {
	h.getReport(w, r, "max-weight", false)
}

func (h *ReportHandler) getReport(w http.ResponseWriter, r *http.Request, metric string, needExercise bool) {
	vars := mux.Vars(r)
	userID, err := strconv.Atoi(vars["user_id"])
	if err != nil {
		w.WriteHeader(400)
		w.Write([]byte("wrong user_id"))
		return
	}
	exerciseID := 0 // 0 = все упражнения
	if needExercise {
		exerciseID, err = strconv.Atoi(vars["exercise_id"])
		if err != nil {
			w.WriteHeader(400)
			w.Write([]byte("wrong exercise_id"))
			return
		}
	}
	period := r.URL.Query().Get("period")

	rows, err := h.workoutService.GetReport(userID, metric, period, exerciseID)
	if err != nil {
		w.WriteHeader(400)
		w.Write([]byte(err.Error()))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(200)
	json.NewEncoder(w).Encode(rows)
}
