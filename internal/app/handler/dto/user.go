package dto

type UserCreateRequest struct {
	Email    string  `json:"email"`
	Password string  `json:"password"`
	Name     string  `json:"name"`
	Gender   *string `json:"gender"`
}

type UserLoginRequest struct {
	Email    string `json:"email"` // email как логин
	Password string `json:"password"`
}

type UserUpdateRequest struct {
	Name   string  `json:"name"`
	Gender *string `json:"gender"`
}

type LoginResponse struct {
	Message string `json:"message"`
	UserID  int    `json:"user_id"`
	Name    string `json:"name"`
}
