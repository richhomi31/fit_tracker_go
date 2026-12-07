package repository

import (
	"errors"

	"github.com/jmoiron/sqlx"
	"github.com/richhomi31/fit_tracker_go.git/internal/app/model"
)

type ExerciseRepository struct {
	db *sqlx.DB
}

func NewExerciseRepository(db *sqlx.DB) *ExerciseRepository {
	return &ExerciseRepository{db: db}
}

// GetExercises возвращает системные упражнения (is_custom = FALSE)
// плюс созданные самим пользователем
func (r *ExerciseRepository) GetExercises(userID int) ([]model.Exercise, error) {
	exercises := []model.Exercise{}
	err := r.db.Select(&exercises, `SELECT * FROM exercises
									WHERE NOT is_custom OR created_by = $1 ORDER BY id`, userID)
	if err != nil {
		return nil, err
	}
	return exercises, nil
}

// CreateExercise добавляет пользовательское упражнение:
// is_custom = TRUE, created_by = текущий пользователь
func (r *ExerciseRepository) CreateExercise(exercise *model.Exercise) error {
	err := r.db.Get(&exercise.ID, `INSERT INTO exercises (name, muscle_group, type, is_custom, created_by)
									VALUES ($1, $2, $3, TRUE, $4) RETURNING id`,
		exercise.Name, exercise.MuscleGroup, exercise.Type, exercise.CreatedBy)
	if err != nil {
		return err
	}
	return nil
}

// UpdateExercise правит только собственное упражнение пользователя:
// условие created_by не даёт изменить чужое или системное
func (r *ExerciseRepository) UpdateExercise(exercise *model.Exercise) error {
	res, err := r.db.NamedExec(`UPDATE exercises SET name = :name, muscle_group = :muscle_group, type = :type
								WHERE id = :id AND created_by = :created_by`, exercise)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return errors.New("exercise not found")
	}
	return nil
}

// DeleteExercise удаляет только собственное упражнение пользователя.
// Если оно используется в подходах, БД запретит удаление (ON DELETE RESTRICT)
func (r *ExerciseRepository) DeleteExercise(userID, id int) error {
	res, err := r.db.Exec(`DELETE FROM exercises WHERE id = $1 AND created_by = $2`, id, userID)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return errors.New("exercise not found")
	}
	return nil
}
