package repository

import (
	"github.com/jmoiron/sqlx"
	"github.com/richhomi31/fit_tracker_go.git/internal/app/model"
)

type UserRepository struct {
	db *sqlx.DB
}

func NewUserRepository(db *sqlx.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) CreateUser(user *model.User) error {
	_, err := r.db.NamedExec(`INSERT INTO users (email, password_hash, name, gender)
							  VALUES (:email, :password_hash, :name, :gender)`, user)
	if err != nil {
		return err
	}
	return nil
}

func (r *UserRepository) UpdateUser(user *model.User) error {
	_, err := r.db.NamedExec(`UPDATE users SET name = :name, gender = :gender WHERE id = :id`, user)
	if err != nil {
		return err
	}
	return nil
}

func (r *UserRepository) DeleteUser(id int) error {
	_, err := r.db.Exec(`DELETE FROM users WHERE id = $1`, id)
	if err != nil {
		return err
	}
	return nil
}

// GetUserByEmail нужен для входа: по email достаём пользователя
// и сравниваем пароль в обработчике
func (r *UserRepository) GetUserByEmail(email string) (model.User, error) {
	var user model.User
	err := r.db.Get(&user, `SELECT * FROM users WHERE email = $1`, email)
	return user, err
}
