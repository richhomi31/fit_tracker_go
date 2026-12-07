package service

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"

	"github.com/richhomi31/fit_tracker_go.git/internal/app/model"
	"github.com/richhomi31/fit_tracker_go.git/internal/app/repository"
)

type UserService struct {
	userRepository *repository.UserRepository
}

func NewUserService(userRepository *repository.UserRepository) *UserService {
	return &UserService{userRepository: userRepository}
}

func (s *UserService) CreateUser(email, password, name string, gender *string) error {
	email = strings.TrimSpace(email)
	name = strings.TrimSpace(name)
	if email == "" || !strings.Contains(email, "@") {
		return errors.New("wrong email")
	}
	if password == "" {
		return errors.New("password can't be empty")
	}
	if name == "" {
		return errors.New("name can't be empty")
	}
	if gender != nil && *gender != "M" && *gender != "F" {
		return errors.New("gender must be M or F")
	}

	user := model.User{
		Email:        email,
		PasswordHash: hashPassword(password),
		Name:         name,
		Gender:       gender,
	}
	return s.userRepository.CreateUser(&user)
}

func (s *UserService) LoginUser(email, password string) (model.User, error) {
	if strings.TrimSpace(email) == "" || password == "" {
		return model.User{}, errors.New("email and password can't be empty")
	}

	user, err := s.userRepository.GetUserByEmail(email)
	if err != nil || user.PasswordHash != hashPassword(password) {
		return model.User{}, errors.New("wrong email or password")
	}
	return user, nil
}

func (s *UserService) UpdateUser(id int, name string, gender *string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return errors.New("name can't be empty")
	}
	if gender != nil && *gender != "M" && *gender != "F" {
		return errors.New("gender must be M or F")
	}

	return s.userRepository.UpdateUser(&model.User{ID: id, Name: name, Gender: gender})
}

func (s *UserService) DeleteUser(id int) error {
	return s.userRepository.DeleteUser(id)
}

func hashPassword(password string) string {
	sum := sha256.Sum256([]byte(password))
	return hex.EncodeToString(sum[:])
}
