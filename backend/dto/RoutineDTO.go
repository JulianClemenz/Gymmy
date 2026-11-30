package dto

import (
	"AppFitness/models"
	"AppFitness/utils"
	"fmt"
	"strings"
	"time"
)

type RoutineRegisterDTO struct {
	Name             string                  `json:"name"`
	Description      string                  `json:"description"`
	CreatorUserID    string                  `json:"-"`
	IsTemplate       bool                    `json:"is_template"`
	TargetExperience string                  `json:"target_experience"`
	TargetObjetive   string                  `json:"target_objetive"`
	Exercises        []ExcerciseInRoutineDTO `json:"exercise_list"`
}

type ExcerciseInRoutineDTO struct {
	ExcerciseID     string `json:"exercise_id" binding:"required"`
	ExerciseName    string `json:"exercise_name,omitempty"`
	MainMuscleGroup string `json:"main_muscle_group,omitempty"`
	Category        string `json:"category,omitempty"`
	DifficultLevel  string `json:"difficult_level,omitempty"`
	Example         string `json:"example,omitempty"`
	Repetitions     int    `json:"repetitions" binding:"required,gt=0,lte=500"`
	Series          int    `json:"series" binding:"required,gt=0,lte=30"`
	Weight          string `json:"weight" binding:"max=300"`
	RestSeconds     int    `json:"rest_seconds"`
}

func GetModelRoutineRegisterDTO(routine *RoutineRegisterDTO) (*models.Routine, error) {
	creatorOID, err := utils.GetObjectIDFromStringID(routine.CreatorUserID)
	if err != nil {
		return nil, fmt.Errorf("ID de creador con formato inválido: %w", err)
	}

	now := time.Now()
	var list []models.ExcerciseInRoutine
	for _, ex := range routine.Exercises {
		mEx, err := GetModelExerciseInRoutineDTO(&ex)
		if err != nil {
			return nil, err
		}
		mEx.CreationDate = now
		list = append(list, mEx)
	}

	return &models.Routine{
		Name:             routine.Name,
		Description:      strings.TrimSpace(routine.Description),
		CreatorUserID:    creatorOID,
		IsTemplate:       routine.IsTemplate,
		TargetExperience: models.ExperienceLevel(routine.TargetExperience),
		TargetObjetive:   models.ObjetiveLevel(routine.TargetObjetive),
		ExcerciseList:    list,
		CreationDate:     now,
		EditionDate:      now,
	}, nil
}

func GetModelExerciseInRoutineDTO(excercise *ExcerciseInRoutineDTO) (models.ExcerciseInRoutine, error) {
	excerciseOID, err := utils.GetObjectIDFromStringID(excercise.ExcerciseID)
	if err != nil {
		return models.ExcerciseInRoutine{}, fmt.Errorf("ID de ejercicio con formato inválido: %w", err)
	}
	rest := excercise.RestSeconds
	if rest <= 0 {
		rest = 90
	}
	return models.ExcerciseInRoutine{
		ExcerciseID: excerciseOID,
		Repetitions: excercise.Repetitions,
		Series:      excercise.Series,
		Weight:      strings.TrimSpace(excercise.Weight),
		RestSeconds: rest,
	}, nil
}

func newExcerciseInRoutineResponseDTO(excerciseList []models.ExcerciseInRoutine) []ExcerciseInRoutineDTO {
	excerciseInRoutineDTOList := make([]ExcerciseInRoutineDTO, 0, len(excerciseList))
	for _, excercise := range excerciseList {
		rest := excercise.RestSeconds
		if rest <= 0 {
			rest = 90
		}
		excerciseDTO := ExcerciseInRoutineDTO{
			ExcerciseID: utils.GetStringIDFromObjectID(excercise.ExcerciseID),
			Repetitions: excercise.Repetitions,
			Series:      excercise.Series,
			Weight:      excercise.Weight,
			RestSeconds: rest,
		}
		excerciseInRoutineDTOList = append(excerciseInRoutineDTOList, excerciseDTO)
	}
	return excerciseInRoutineDTOList
}

type RoutineResponseDTO struct {
	ID                   string                  `json:"id"`
	Name                 string                  `json:"name"`
	Description          string                  `json:"description"`
	CreatorUserID        string                  `json:"creator_user_id"`
	IsTemplate           bool                    `json:"is_template"`
	TargetExperience     string                  `json:"target_experience,omitempty"`
	TargetObjetive       string                  `json:"target_objetive,omitempty"`
	ClonedFromID         string                  `json:"cloned_from_id,omitempty"`
	IsRecommended        bool                    `json:"is_recommended"`
	RecommendationReason string                  `json:"recommendation_reason,omitempty"`
	ExcerciseList        []ExcerciseInRoutineDTO `json:"exercise_list"`
	EditionDate          time.Time               `json:"edition_date"`
	EliminationDate      time.Time               `json:"elimination_date,omitempty"`
	CreationDate         time.Time               `json:"creation_date"`
}

func NewRoutineResponseDTO(routine models.Routine) *RoutineResponseDTO {
	clonedID := ""
	if routine.ClonedFromID != nil && !routine.ClonedFromID.IsZero() {
		clonedID = utils.GetStringIDFromObjectID(*routine.ClonedFromID)
	}
	return &RoutineResponseDTO{
		ID:               utils.GetStringIDFromObjectID(routine.ID),
		Name:             routine.Name,
		Description:      routine.Description,
		CreatorUserID:    utils.GetStringIDFromObjectID(routine.CreatorUserID),
		IsTemplate:       routine.IsTemplate,
		TargetExperience: string(routine.TargetExperience),
		TargetObjetive:   string(routine.TargetObjetive),
		ClonedFromID:     clonedID,
		ExcerciseList:    newExcerciseInRoutineResponseDTO(routine.ExcerciseList),
		EditionDate:      routine.EditionDate,
		EliminationDate:  routine.EliminationDate,
		CreationDate:     routine.CreationDate,
	}
}

type RoutineModifyDTO struct {
	IDRoutine        string                  `json:"-"`
	EditorID         string                  `json:"-"`
	IsAdmin          bool                    `json:"-"`
	Name             string                  `json:"name"`
	Description      string                  `json:"description"`
	TargetExperience string                  `json:"target_experience"`
	TargetObjetive   string                  `json:"target_objetive"`
	Exercises        []ExcerciseInRoutineDTO `json:"exercise_list"`
	ReplaceExercises bool                    `json:"replace_exercises"`
}

type CloneRoutineRequestDTO struct {
	CustomName string `json:"custom_name"`
}

type RoutineRemoveDTO struct {
	IDExercise string `json:"exercise_id" binding:"required"`
	IDRoutine  string `json:"routine_id" binding:"required"`
}

type ExcerciseInRoutineModifyDTO struct {
	RoutineID   string `json:"-"`
	ExcerciseID string `json:"-"`
	Repetitions int    `json:"repetitions" binding:"required,gt=0,lte=500"`
	Series      int    `json:"series" binding:"required,gt=0,lte=30"`
	Weight      string `json:"weight" binding:"max=300"`
	RestSeconds int    `json:"rest_seconds"`
}

func GetModelFromExerciseInRoutineModifyDTO(excercise *ExcerciseInRoutineModifyDTO) models.ExcerciseInRoutine {
	return models.ExcerciseInRoutine{
		Repetitions: excercise.Repetitions,
		Series:      excercise.Series,
		Weight:      strings.TrimSpace(excercise.Weight),
		RestSeconds: excercise.RestSeconds,
	}
}
