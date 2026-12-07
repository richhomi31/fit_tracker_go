package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
	httpSwagger "github.com/swaggo/http-swagger"

	"github.com/richhomi31/fit_tracker_go.git/internal/app/handler"
	"github.com/richhomi31/fit_tracker_go.git/internal/app/repository"
	"github.com/richhomi31/fit_tracker_go.git/internal/app/service"

	_ "github.com/richhomi31/fit_tracker_go.git/docs"
)

// @title       Fit Tracker API
// @version     1.0
// @description API трекера тренировок: пользователи, упражнения, тренировки, отчеты
// @host        localhost:8080
// @BasePath    /
func main() {
	db, err := sqlx.Connect("postgres", "host=localhost port=54321 user=dev password=devpassword dbname=fit_tracker sslmode=disable")
	if err != nil {
		log.Fatalln(err)
	}

	userRepository := repository.NewUserRepository(db)
	exerciseRepository := repository.NewExerciseRepository(db)
	workoutRepository := repository.NewWorkoutRepository(db)

	userService := service.NewUserService(userRepository)
	exerciseService := service.NewExerciseService(exerciseRepository)
	workoutService := service.NewWorkoutService(workoutRepository)

	userHandler := handler.NewUserHandler(userService)
	exerciseHandler := handler.NewExerciseHandler(exerciseService)
	workoutHandler := handler.NewWorkoutHandler(workoutService)
	reportHandler := handler.NewReportHandler(workoutService)

	r := mux.NewRouter()
	// Пользователи
	r.HandleFunc("/users", userHandler.CreateUser).Methods(http.MethodPost)
	r.HandleFunc("/login", userHandler.LoginUser).Methods(http.MethodPost)
	r.HandleFunc("/users/{id}", userHandler.UpdateUser).Methods(http.MethodPut)
	r.HandleFunc("/users/{id}", userHandler.DeleteUser).Methods(http.MethodDelete)

	// Упражнения
	r.HandleFunc("/exercises/{user_id}", exerciseHandler.GetExercises).Methods(http.MethodGet)
	r.HandleFunc("/exercises/{user_id}", exerciseHandler.CreateExercise).Methods(http.MethodPost)
	r.HandleFunc("/exercises/{user_id}/{exercise_id}", exerciseHandler.UpdateExercise).Methods(http.MethodPut)
	r.HandleFunc("/exercises/{user_id}/{exercise_id}", exerciseHandler.DeleteExercise).Methods(http.MethodDelete)

	// Тренировки
	r.HandleFunc("/workouts/{user_id}", workoutHandler.GetWorkouts).Methods(http.MethodGet)
	r.HandleFunc("/workouts/{user_id}/{workout_id}", workoutHandler.GetWorkout).Methods(http.MethodGet)
	r.HandleFunc("/workouts/{user_id}", workoutHandler.CreateWorkout).Methods(http.MethodPost)
	r.HandleFunc("/workouts/{user_id}/{workout_id}", workoutHandler.DeleteWorkout).Methods(http.MethodDelete)
	r.HandleFunc("/workouts/{user_id}/{workout_id}", workoutHandler.UpdateWorkout).Methods(http.MethodPut)

	// Отчеты
	r.HandleFunc("/reports/volume/{user_id}/{exercise_id}", reportHandler.GetVolumeReport).Methods(http.MethodGet)
	r.HandleFunc("/reports/max-weight/{user_id}", reportHandler.GetMaxWeightReport).Methods(http.MethodGet)

	// Swagger UI
	r.PathPrefix("/swagger/").Handler(httpSwagger.Handler(
		httpSwagger.URL("http://localhost:8080/swagger/doc.json"),
		httpSwagger.DeepLinking(true),
		httpSwagger.DocExpansion("none"),
		httpSwagger.DomID("swagger-ui"),
	)).Methods(http.MethodGet)

	fmt.Println("Сервер запущен на http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}
