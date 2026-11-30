package dto

import (
	"AppFitness/models"
	"AppFitness/utils"
	"time"
)

type ExcerciseRegisterDTO struct {
	CreatorUserID   string `json:"-"`
	Name            string `json:"name" bson:"name" binding:"required"`
	Description     string `json:"description" bson:"description" binding:"required"`
	Category        string `json:"category" bson:"category" binding:"required"`
	MainMuscleGroup string `json:"main_muscle_group" bson:"main_muscle_group" binding:"required"`
	DifficultLevel  string `json:"difficult_level" bson:"difficult_level" binding:"required"`
	Example         string `json:"example" bson:"example" binding:"required"`
	Instructions    string `json:"instructions" bson:"instructions" binding:"required"`
}

func GetModelExcerciseRegister(excercise *ExcerciseRegisterDTO) *models.Excercise {
	now := time.Now()
	return &models.Excercise{
		Name:            excercise.Name,
		Description:     excercise.Description,
		Category:        models.CategoryLevel(excercise.Category),
		MainMuscleGroup: excercise.MainMuscleGroup,
		DifficultLevel:  excercise.DifficultLevel,
		Example:         excercise.Example,
		Instructions:    excercise.Instructions,
		CreationDate:    now,
		EditionDate:     now,
	}
}

type ExcerciseResponseDTO struct {
	ID                   string    `json:"id"`
	Name                 string    `json:"name"`
	Description          string    `json:"description"`
	CreatorUserID        string    `json:"creator_user_id"`
	Category             string    `json:"category"`
	MainMuscleGroup      string    `json:"main_muscle_group"`
	DifficultLevel       string    `json:"difficult_level"`
	Example              string    `json:"example"`
	Instructions         string    `json:"instructions"`
	RecommendationReason string    `json:"recommendation_reason,omitempty"`
	MatchScore           int       `json:"match_score,omitempty"`
	EditionDate          time.Time `json:"edition_date"`
	EliminationDate      time.Time `json:"elimination_date,omitempty"`
	CreationDate         time.Time `json:"creation_date"`
}

func NewExcerciseResponseDTO(excercise models.Excercise) *ExcerciseResponseDTO {
	return &ExcerciseResponseDTO{
		ID:              utils.GetStringIDFromObjectID(excercise.ID),
		Name:            excercise.Name,
		Description:     excercise.Description,
		CreatorUserID:   utils.GetStringIDFromObjectID(excercise.CreatorUserID),
		Category:        string(excercise.Category),
		MainMuscleGroup: excercise.MainMuscleGroup,
		DifficultLevel:  excercise.DifficultLevel,
		Example:         excercise.Example,
		Instructions:    excercise.Instructions,
		EditionDate:     excercise.EditionDate,
		EliminationDate: excercise.EliminationDate,
		CreationDate:    excercise.CreationDate,
	}
}

type ExcerciseModifyDTO struct {
	ID              string `json:"-"`
	Name            string `json:"name" binding:"required"`
	Description     string `json:"description" binding:"required"`
	Category        string `json:"category" binding:"required"`
	MainMuscleGroup string `json:"main_muscle_group" binding:"required"`
	DifficultLevel  string `json:"difficult_level" binding:"required"`
	Example         string `json:"example" binding:"required"`
	Instructions    string `json:"instructions" binding:"required"`
}

func GetModelExcerciseModify(excercise *ExcerciseModifyDTO) *models.Excercise {
	return &models.Excercise{
		Name:            excercise.Name,
		Description:     excercise.Description,
		Category:        models.CategoryLevel(excercise.Category),
		MainMuscleGroup: excercise.MainMuscleGroup,
		DifficultLevel:  excercise.DifficultLevel,
		Example:         excercise.Example,
		Instructions:    excercise.Instructions,
	}
}

type ExcerciseModifyResponseDTO struct {
	ID              string    `json:"id"`
	Name            string    `json:"name"`
	Description     string    `json:"description"`
	CreatorUserID   string    `json:"creator_user_id"`
	Category        string    `json:"category"`
	MainMuscleGroup string    `json:"main_muscle_group"`
	DifficultLevel  string    `json:"difficult_level"`
	Example         string    `json:"example"`
	Instructions    string    `json:"instructions"`
	EditionDate     time.Time `json:"edition_date"`
}

func NewExcerciseModifyResponseDTO(excercise models.Excercise) *ExcerciseModifyResponseDTO {
	return &ExcerciseModifyResponseDTO{
		ID:              utils.GetStringIDFromObjectID(excercise.ID),
		Name:            excercise.Name,
		Description:     excercise.Description,
		CreatorUserID:   utils.GetStringIDFromObjectID(excercise.CreatorUserID),
		Category:        string(excercise.Category),
		MainMuscleGroup: excercise.MainMuscleGroup,
		DifficultLevel:  excercise.DifficultLevel,
		Example:         excercise.Example,
		Instructions:    excercise.Instructions,
		EditionDate:     excercise.EditionDate,
	}
}

type ExerciseFilterDTO struct {
	Name        string `form:"name" json:"name,omitempty"`
	Category    string `form:"category" json:"category,omitempty"`
	MuscleGroup string `form:"muscle_group" json:"muscle_group,omitempty"`
	Difficulty  string `form:"difficulty" json:"difficulty,omitempty"`
}
