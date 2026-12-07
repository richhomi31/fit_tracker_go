package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"

	"github.com/richhomi31/fit_tracker_go.git/internal/app/handler/dto"
	"github.com/richhomi31/fit_tracker_go.git/internal/app/service"
)

type UserHandler struct {
	userService *service.UserService
}

func NewUserHandler(userService *service.UserService) *UserHandler {
	return &UserHandler{userService: userService}
}

// CreateUser godoc
// @summary     Create user
// @description Регистрация пользователя
// @tags        User
// @success     200
// @failure     400 {string} string "неверный JSON или ошибка валидации (email, пароль, имя, пол)"
// @router      /users [post]
// @param       request body dto.UserCreateRequest true "request"
func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var request dto.UserCreateRequest
	err := json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		w.WriteHeader(400)
		w.Write([]byte("invalid json create user"))
		return
	}

	err = h.userService.CreateUser(request.Email, request.Password, request.Name, request.Gender)
	if err != nil {
		w.WriteHeader(400)
		w.Write([]byte(err.Error()))
		return
	}

	w.WriteHeader(200)
	w.Write([]byte("Create User"))
}

// LoginUser godoc
// @summary     Login user
// @description Вход по email и паролю, возвращает user_id
// @tags        User
// @success     200
// @failure     400 {string} string "неверный JSON, неверный email или пароль"
// @router      /login [post]
// @param       request body dto.UserLoginRequest true "request"
func (h *UserHandler) LoginUser(w http.ResponseWriter, r *http.Request) {
	var request dto.UserLoginRequest
	err := json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		w.WriteHeader(400)
		w.Write([]byte("invalid json login user"))
		return
	}

	user, err := h.userService.LoginUser(request.Email, request.Password)
	if err != nil {
		w.WriteHeader(400)
		w.Write([]byte(err.Error()))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(200)
	json.NewEncoder(w).Encode(dto.LoginResponse{
		Message: "Успешный вход",
		UserID:  user.ID,
		Name:    user.Name,
	})
}

// UpdateUser godoc
// @summary     Update user
// @description Обновление имени и пола пользователя
// @tags        User
// @success     200
// @param       id path int true "user id"
// @failure     400 {string} string "неверный id, неверный JSON или ошибка валидации"
// @router      /users/{id} [put]
// @param       request body dto.UserUpdateRequest true "request"
func (h *UserHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		w.WriteHeader(400)
		w.Write([]byte("wrong id"))
		return
	}

	var request dto.UserUpdateRequest
	err = json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		w.WriteHeader(400)
		w.Write([]byte("invalid json update user"))
		return
	}

	err = h.userService.UpdateUser(id, request.Name, request.Gender)
	if err != nil {
		w.WriteHeader(400)
		w.Write([]byte(err.Error()))
		return
	}

	w.WriteHeader(200)
	w.Write([]byte("Update User"))
}

// DeleteUser godoc
// @summary     Delete user
// @description Удаление пользователя вместе с его тренировками
// @tags        User
// @success     200
// @param       id path int true "user id"
// @failure     400 {string} string "неверный id"
// @failure     500 {string} string "ошибка базы данных"
// @router      /users/{id} [delete]
func (h *UserHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		w.WriteHeader(400)
		w.Write([]byte("wrong id"))
		return
	}

	err = h.userService.DeleteUser(id)
	if err != nil {
		w.WriteHeader(500)
		w.Write([]byte("User can't delete"))
		return
	}

	w.WriteHeader(200)
	w.Write([]byte("Delete User"))
}
