package repository

import (
	"errors"
	"fmt"

	"github.com/jmoiron/sqlx"
	"github.com/richhomi31/fit_tracker_go.git/app/model"
)

type WorkoutRepository struct {
	db *sqlx.DB
}

func NewWorkoutRepository(db *sqlx.DB) *WorkoutRepository {
	return &WorkoutRepository{db: db}
}

func (r *WorkoutRepository) GetWorkouts(userID int) ([]model.Workout, error) {
	workouts := []model.Workout{}
	err := r.db.Select(&workouts, `SELECT * FROM workouts WHERE user_id = $1 ORDER BY started_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	return workouts, err
}

func (r *WorkoutRepository) GetWorkout(userID, id int) (model.WorkoutDetails, error) {
	result := model.WorkoutDetails{Sets: []model.WorkoutSet{}}
	rows := []struct {
		model.Workout
		SetID           *int     `db:"set_id"`
		ExerciseID      *int     `db:"exercise_id"`
		SetNumber       *int     `db:"set_number"`
		WeightKg        *float64 `db:"weight_kg"`
		Reps            *int     `db:"reps"`
		DurationSeconds *int     `db:"duration_seconds"`
		DistanceM       *float64 `db:"distance_m"`
	}{}

	err := r.db.Select(&result, `SELECT *
		FROM workouts w
		LEFT JOIN workout_sets ws ON ws.workout_id = w.id
		WHERE w.id = $1 AND w.user_id = $2
		ORDER BY ws.id`, id, userID)

	if err != nil {
		fmt.Println(result)

		return result, err
	}

	result.Workout = rows[0].Workout
	for _, row := range rows {
		result.Sets = append(result.Sets, model.WorkoutSet{
			ID:              *row.SetID,
			WorkoutID:       row.Workout.ID,
			ExerciseID:      *row.ExerciseID,
			SetNumber:       row.SetNumber,
			WeightKg:        row.WeightKg,
			Reps:            row.Reps,
			DurationSeconds: row.DurationSeconds,
			DistanceM:       row.DistanceM,
		})
	}

	for i := range result.Sets {
		points := []model.GPSPoint{}
		err = r.db.Select(&points, `SELECT * FROM gps_points WHERE set_id = $1 ORDER BY recorded_at`, result.Sets[i].ID)
		if err != nil {
			return result, err
		}
		result.Sets[i].GPSPoints = points
	}
	return result, nil
}

// insertSets вставляет подходы и GPS-точки тренировки внутри транзакции
func insertSets(tx *sqlx.Tx, workout *model.WorkoutDetails) error {
	for _, set := range workout.Sets {
		var setID int
		err := tx.Get(&setID, `INSERT INTO workout_sets
			(workout_id, exercise_id, set_number, weight_kg, reps, duration_seconds, distance_m)
			VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id`,
			workout.ID, set.ExerciseID, set.SetNumber, set.WeightKg, set.Reps, set.DurationSeconds, set.DistanceM)
		if err != nil {
			return err
		}
		for _, point := range set.GPSPoints {
			_, err := tx.Exec(`INSERT INTO gps_points (set_id, lat, lon, recorded_at)
							   VALUES ($1, $2, $3, $4)`, setID, point.Lat, point.Lon, point.RecordedAt)
			if err != nil {
				return err
			}
		}
	}
	return nil
}

// CreateWorkout сохраняет тренировку вместе с подходами и GPS-точками
// в одной транзакции: при любой ошибке всё откатывается целиком
func (r *WorkoutRepository) CreateWorkout(workout *model.WorkoutDetails) error {
	tx, err := r.db.Beginx()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	err = tx.Get(&workout.ID, `INSERT INTO workouts (user_id, started_at, finished_at, notes)
							   VALUES ($1, $2, $3, $4) RETURNING id`,
		workout.UserID, workout.StartedAt, workout.FinishedAt, workout.Notes)
	if err != nil {
		return err
	}
	if err := insertSets(tx, workout); err != nil {
		return err
	}
	return tx.Commit()
}

// UpdateWorkout полностью перезаписывает тренировку (только свою):
// обновляет поля, удаляет старые подходы и вставляет новые, всё в транзакции
func (r *WorkoutRepository) UpdateWorkout(workout *model.WorkoutDetails) error {
	tx, err := r.db.Beginx()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	res, err := tx.NamedExec(`UPDATE workouts SET started_at = :started_at, finished_at = :finished_at, notes = :notes
							  WHERE id = :id AND user_id = :user_id`, &workout.Workout)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return errors.New("workout not found")
	}
	// GPS-точки удалятся каскадом вместе с подходами
	_, err = tx.Exec(`DELETE FROM workout_sets WHERE workout_id = $1`, workout.ID)
	if err != nil {
		return err
	}
	if err := insertSets(tx, workout); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *WorkoutRepository) DeleteWorkout(userID, id int) error {
	res, err := r.db.Exec(`DELETE FROM workouts WHERE id = $1 AND user_id = $2`, id, userID)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return errors.New("workout not found")
	}
	return nil
}
