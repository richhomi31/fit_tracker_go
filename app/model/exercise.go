package model

type Exercise struct {
	ID          int     `db:"id" json:"id"`
	Name        string  `db:"name" json:"name"`
	MuscleGroup *string `db:"muscle_group" json:"muscle_group"`
	Type        string  `db:"type" json:"type"`
	IsCustom    bool    `db:"is_custom" json:"is_custom"`
	CreatedBy   *int    `db:"created_by" json:"created_by"`
}
