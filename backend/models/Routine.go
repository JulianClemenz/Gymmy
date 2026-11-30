package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Routine struct {
	ID               primitive.ObjectID   `bson:"_id,omitempty" json:"id"`
	Name             string               `bson:"name" json:"name" binding:"required"`
	Description      string               `bson:"description,omitempty" json:"description,omitempty"`
	CreatorUserID    primitive.ObjectID   `bson:"creator_user_id" json:"creator_user_id"`
	IsTemplate       bool                 `bson:"is_template,omitempty" json:"is_template,omitempty"`
	TargetExperience ExperienceLevel      `bson:"target_experience,omitempty" json:"target_experience,omitempty"`
	TargetObjetive   ObjetiveLevel        `bson:"target_objetive,omitempty" json:"target_objetive,omitempty"`
	ClonedFromID     *primitive.ObjectID  `bson:"cloned_from_id,omitempty" json:"cloned_from_id,omitempty"`
	ExcerciseList    []ExcerciseInRoutine `bson:"exercise_list,omitempty" json:"exercise_list,omitempty"`
	EditionDate      time.Time            `bson:"edition_date" json:"edition_date"`
	EliminationDate  time.Time            `bson:"elimination_date" json:"elimination_date"`
	CreationDate     time.Time            `bson:"creation_date" json:"creation_date"`
}

type ExcerciseInRoutine struct {
	ExcerciseID     primitive.ObjectID `bson:"excercise_id,omitempty" json:"excercise_id" binding:"required"`
	Repetitions     int                `bson:"repetitions"  json:"repetitions"  binding:"required,min=1"`
	Series          int                `bson:"series"       json:"series"       binding:"required,min=1"`
	Weight          string             `bson:"weight"       json:"weight"`
	RestSeconds     int                `bson:"rest_seconds,omitempty" json:"rest_seconds,omitempty"`
	EliminationDate time.Time          `bson:"elimination_date" json:"elimination_date"`
	CreationDate    time.Time          `bson:"creation_date" json:"creation_date"`
}
