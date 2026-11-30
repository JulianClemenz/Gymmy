package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Workout struct {
	ID              primitive.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`
	UserID          primitive.ObjectID `bson:"user_id,omitempty" json:"user_id"`
	RoutineID       primitive.ObjectID `bson:"routine_id,omitempty" json:"routine_id"`
	RoutineName     string             `bson:"routine_name,omitempty" json:"routine_name"`
	Exercises       []WorkoutExercise  `bson:"exercises,omitempty" json:"exercises,omitempty"`
	DurationSeconds int                `bson:"duration_seconds,omitempty" json:"duration_seconds,omitempty"`
	RPE             int                `bson:"rpe,omitempty" json:"rpe,omitempty"`
	Notes           string             `bson:"notes,omitempty" json:"notes,omitempty"`
	TotalVolume     float64            `bson:"total_volume,omitempty" json:"total_volume,omitempty"`
	Date            time.Time          `bson:"date_and_hours" json:"date_and_hours"`
}

type WorkoutExercise struct {
	ExcerciseID   primitive.ObjectID `bson:"excercise_id" json:"exercise_id"`
	ExcerciseName string             `bson:"excercise_name" json:"exercise_name"`
	Sets          []WorkoutSet       `bson:"sets" json:"sets"`
}

type WorkoutSet struct {
	SetNumber   int     `bson:"set_number" json:"set_number"`
	Repetitions int     `bson:"repetitions" json:"repetitions"`
	Weight      float64 `bson:"weight" json:"weight"`
}
