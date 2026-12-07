package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/gorilla/mux"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"

	"github.com/richhomi31/fit_tracker_go.git/app/model"
	"github.com/richhomi31/fit_tracker_go.git/app/repository"
)

type UserCredentials struct {
	Email    string `json:"email"` // используем email как логин
	Password string `json:"password"`
}

type HandlerFunc func(w http.ResponseWriter, r *http.Request)

func sendJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

// hashPassword — самое базовое хэширование: SHA-256 в hex
func hashPassword(password string) string {
	sum := sha256.Sum256([]byte(password))
	return hex.EncodeToString(sum[:])
}

// проверка введенного текста при регистрации
func validateUser(user *model.User) string {
	user.Email = strings.TrimSpace(user.Email)
	user.Name = strings.TrimSpace(user.Name)
	if user.Email == "" || !strings.Contains(user.Email, "@") {
		return "Wrong email"
	}
	if user.PasswordHash == "" {
		return "Password can't be empty"
	}
	if user.Name == "" {
		return "Name can't be empty"
	}
	if user.Gender != nil && *user.Gender != "M" && *user.Gender != "F" {
		return "Gender must be M or F"
	}
	return ""
}

// USERS
// Регистрация
func registerUser(userRepository *repository.UserRepository) HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var user model.User
		if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
			w.Write([]byte("Wrong JSON"))
			return
		}
		if msg := validateUser(&user); msg != "" {
			w.Write([]byte(msg))
			return
		}
		user.PasswordHash = hashPassword(user.PasswordHash)

		err := userRepository.CreateUser(&user)

		if err != nil {
			w.Write([]byte("User can't create"))
			return
		}

		w.Write([]byte("Create User"))
	}
}

// Вход
func loginUser(userRepository *repository.UserRepository) HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var creds UserCredentials
		if err := json.NewDecoder(r.Body).Decode(&creds); err != nil {
			w.Write([]byte("Wrong JSON"))
			return
		}
		if strings.TrimSpace(creds.Email) == "" || creds.Password == "" {
			w.Write([]byte("Email and password can't be empty"))
			return
		}

		user, err := userRepository.GetUserByEmail(creds.Email)

		if err != nil || user.PasswordHash != hashPassword(creds.Password) {
			w.Write([]byte("Wrong email or password"))
			return
		}

		sendJSON(w, http.StatusOK, map[string]interface{}{
			"message": "Успешный вход",
			"user_id": user.ID,
			"name":    user.Name,
		})
	}
}

// обновление
func updateUser(userRepository *repository.UserRepository) HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		vars := mux.Vars(r)
		id, err := strconv.Atoi(vars["id"])
		if err != nil {
			w.Write([]byte("Wrong id"))
			return
		}

		var user model.User
		if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
			w.Write([]byte("Wrong JSON"))
			return
		}

		if msg := validateUser(&user); msg != "" {
			w.Write([]byte(msg))
			return
		}
		
		user.ID = id

		err = userRepository.UpdateUser(&user)

		if err != nil {
			w.Write([]byte("User can't update"))
			return
		}

		w.Write([]byte("Update User"))
	}
}

// удаление
func deleteUser(userRepository *repository.UserRepository) HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		vars := mux.Vars(r)
		id, err := strconv.Atoi(vars["id"])
		if err != nil {
			w.Write([]byte("Wrong id"))
			return
		}

		err = userRepository.DeleteUser(id)

		if err != nil {
			w.Write([]byte("User can't delete"))
			return
		}

		w.Write([]byte("Delete User"))
	}
}

// EXERCISES
// Просмотр: системные + созданные пользователем
func getExercises(exerciseRepository *repository.ExerciseRepository) HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		vars := mux.Vars(r)
		userID, err := strconv.Atoi(vars["user_id"])
		if err != nil {
			w.Write([]byte("Wrong user_id"))
			return
		}

		exercises, err := exerciseRepository.GetExercises(userID)

		if err != nil {
			w.Write([]byte("Exercises can't get"))
			return
		}

		sendJSON(w, http.StatusOK, exercises)
	}
}

// Создание
func createExercise(exerciseRepository *repository.ExerciseRepository) HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		vars := mux.Vars(r)
		userID, err := strconv.Atoi(vars["user_id"])
		if err != nil {
			w.Write([]byte("Wrong user_id"))
			return
		}

		var exercise model.Exercise
		if err := json.NewDecoder(r.Body).Decode(&exercise); err != nil {
			w.Write([]byte("Wrong JSON"))
			return
		}
		exercise.CreatedBy = &userID

		err = exerciseRepository.CreateExercise(&exercise)

		if err != nil {
			w.Write([]byte("Exercise can't create"))
			return
		}

		w.Write([]byte("Create Exercise"))
	}
}

// Обновление
func updateExercise(exerciseRepository *repository.ExerciseRepository) HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		vars := mux.Vars(r)
		id, err := strconv.Atoi(vars["exercise_id"])
		if err != nil {
			w.Write([]byte("Wrong id"))
			return
		}
		userID, err := strconv.Atoi(vars["user_id"])
		if err != nil {
			w.Write([]byte("Wrong user_id"))
			return
		}

		var exercise model.Exercise
		if err := json.NewDecoder(r.Body).Decode(&exercise); err != nil {
			w.Write([]byte("Wrong JSON"))
			return
		}
		exercise.ID = id
		exercise.CreatedBy = &userID

		err = exerciseRepository.UpdateExercise(&exercise)

		if err != nil {
			w.Write([]byte("Exercise can't update"))
			return
		}

		w.Write([]byte("Update Exercise"))
	}
}

// Удаление
func deleteExercise(exerciseRepository *repository.ExerciseRepository) HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		vars := mux.Vars(r)
		id, err := strconv.Atoi(vars["exercise_id"])
		if err != nil {
			w.Write([]byte("Wrong id"))
			return
		}
		userID, err := strconv.Atoi(vars["user_id"])
		if err != nil {
			w.Write([]byte("Wrong user_id"))
			return
		}

		err = exerciseRepository.DeleteExercise(userID, id)

		if err != nil {
			w.Write([]byte("Exercise can't delete"))
			return
		}

		w.Write([]byte("Delete Exercise"))
	}
}

// WORKOUTS
// Список тренировок пользователя
func getWorkouts(workoutRepository *repository.WorkoutRepository) HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		vars := mux.Vars(r)
		userID, err := strconv.Atoi(vars["user_id"])
		if err != nil {
			w.Write([]byte("Wrong user_id"))
			return
		}

		workouts, err := workoutRepository.GetWorkouts(userID)

		if err != nil {
			w.Write([]byte("Workouts can't get"))
			return
		}

		sendJSON(w, http.StatusOK, workouts)
	}
}

// Одна тренировка с подходами и GPS-точками
func getWorkout(workoutRepository *repository.WorkoutRepository) HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		vars := mux.Vars(r)
		id, err := strconv.Atoi(vars["workout_id"])
		if err != nil {
			w.Write([]byte("Wrong id"))
			return
		}
		userID, err := strconv.Atoi(vars["user_id"])
		if err != nil {
			w.Write([]byte("Wrong user_id"))
			return
		}

		workout, err := workoutRepository.GetWorkout(userID, id)

		if err != nil {
			w.Write([]byte("Workout can't get"))
			return
		}

		sendJSON(w, http.StatusOK, workout)
	}
}

// Создание
func createWorkout(workoutRepository *repository.WorkoutRepository) HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		vars := mux.Vars(r)
		userID, err := strconv.Atoi(vars["user_id"])
		if err != nil {
			w.Write([]byte("Wrong user_id"))
			return
		}

		var workout model.WorkoutDetails
		if err := json.NewDecoder(r.Body).Decode(&workout); err != nil {
			w.Write([]byte("Wrong JSON"))
			return
		}
		workout.UserID = userID

		err = workoutRepository.CreateWorkout(&workout)

		if err != nil {
			w.Write([]byte("Workout can't create"))
			return
		}

		w.Write([]byte("Create Workout"))
	}
}

// Обновление, т.е. полная перезапись
func updateWorkout(workoutRepository *repository.WorkoutRepository) HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		vars := mux.Vars(r)
		id, err := strconv.Atoi(vars["workout_id"])
		if err != nil {
			w.Write([]byte("Wrong id"))
			return
		}
		userID, err := strconv.Atoi(vars["user_id"])
		if err != nil {
			w.Write([]byte("Wrong user_id"))
			return
		}

		var workout model.WorkoutDetails
		if err := json.NewDecoder(r.Body).Decode(&workout); err != nil {
			w.Write([]byte("Wrong JSON"))
			return
		}
		workout.ID = id
		workout.UserID = userID

		err = workoutRepository.UpdateWorkout(&workout)

		if err != nil {
			w.Write([]byte("Workout can't update"))
			return
		}

		w.Write([]byte("Update Workout"))
	}
}

// Удаление
func deleteWorkout(workoutRepository *repository.WorkoutRepository) HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		vars := mux.Vars(r)
		id, err := strconv.Atoi(vars["workout_id"])
		if err != nil {
			w.Write([]byte("Wrong id"))
			return
		}

		userID, err := strconv.Atoi(vars["user_id"])
		if err != nil {
			w.Write([]byte("Wrong user_id"))
			return
		}

		err = workoutRepository.DeleteWorkout(userID, id)

		if err != nil {
			w.Write([]byte("Workout can't delete"))
			return
		}

		w.Write([]byte("Delete Workout"))
	}
}

// ОТЧЕТЫ

// Отчет 1 Прогресс по объему работы
// Тоннаж = Сумма (вес * повторения) за каждый месяц
func getReport1(workoutRepository *repository.WorkoutRepository) HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		vars := mux.Vars(r)
		userID, err := strconv.Atoi(vars["user_id"])
		if err != nil {
			w.Write([]byte("Wrong user_id"))
			return
		}
		exerciseID, err := strconv.Atoi(vars["exercise_id"])
		if err != nil {
			w.Write([]byte("Wrong exercise_id"))
			return
		}
		period := r.URL.Query().Get("period")
		if period == "" {
			period = "month"
		}

		rows, err := workoutRepository.Report(userID, "volume", period, exerciseID)

		if err != nil {
			w.Write([]byte("Report can't get"))
			return
		}

		sendJSON(w, http.StatusOK, rows)
	}
}

// Отчет 2 Прогресс максимального веса по упражнениям
func getReport2(workoutRepository *repository.WorkoutRepository) HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		vars := mux.Vars(r)
		userID, err := strconv.Atoi(vars["user_id"])
		if err != nil {
			w.Write([]byte("Wrong user_id"))
			return
		}
		exerciseID, _ := strconv.Atoi(r.URL.Query().Get("exercise_id"))
		period := r.URL.Query().Get("period")
		if period == "" {
			period = "month"
		}

		rows, err := workoutRepository.Report(userID, "max-weight", period, exerciseID)

		if err != nil {
			w.Write([]byte("Report can't get"))
			return
		}

		sendJSON(w, http.StatusOK, rows)
	}
}

func main() {
	db, err := sqlx.Connect("postgres", "host=localhost port=54321 user=dev password=devpassword dbname=fit_tracker sslmode=disable")
	if err != nil {
		log.Fatalln(err)
	}

	UserRepository := repository.NewUserRepository(db)
	ExerciseRepository := repository.NewExerciseRepository(db)
	WorkoutRepository := repository.NewWorkoutRepository(db)

	r := mux.NewRouter()
	// Пользователи
	r.HandleFunc("/users", registerUser(UserRepository)).Methods("POST")
	r.HandleFunc("/login", loginUser(UserRepository)).Methods("POST")
	r.HandleFunc("/users/{id}", updateUser(UserRepository)).Methods("PUT")
	r.HandleFunc("/users/{id}", deleteUser(UserRepository)).Methods("DELETE")

	// Упражнения
	r.HandleFunc("/exercises/{user_id}", getExercises(ExerciseRepository)).Methods("GET")
	r.HandleFunc("/exercises/{user_id}", createExercise(ExerciseRepository)).Methods("POST")
	r.HandleFunc("/exercises/{user_id}/{exercise_id}", updateExercise(ExerciseRepository)).Methods("PUT")
	r.HandleFunc("/exercises/{user_id}/{exercise_id}", deleteExercise(ExerciseRepository)).Methods("DELETE")

	// Тренировки	 
	r.HandleFunc("/workouts/{user_id}", getWorkouts(WorkoutRepository)).Methods("GET")
	r.HandleFunc("/workouts/{user_id}/{workout_id}", getWorkout(WorkoutRepository)).Methods("GET")
	r.HandleFunc("/workouts/{user_id}", createWorkout(WorkoutRepository)).Methods("POST")
	r.HandleFunc("/workouts/{user_id}/{workout_id}", deleteWorkout(WorkoutRepository)).Methods("DELETE")
	r.HandleFunc("/workouts/{user_id}/{workout_id}", updateWorkout(WorkoutRepository)).Methods("PUT")

	// Отчеты
	r.HandleFunc("/reports/volume/{user_id}/{exercise_id}", getReport1(WorkoutRepository)).Methods("GET")
	r.HandleFunc("/reports/max-weight/{user_id}", getReport2(WorkoutRepository)).Methods("GET")

	fmt.Println("Сервер запущен на http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}
