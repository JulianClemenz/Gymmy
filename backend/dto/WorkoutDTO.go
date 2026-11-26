package dto

import (
	"AppFitness/models"
	"AppFitness/utils"
	"fmt"
	"time"
)

type WorkoutSetDTO struct {
	SetNumber   int     `json:"set_number" binding:"required,gt=0"`
	Repetitions int     `json:"repetitions" binding:"required,gt=0,lte=500"`
	Weight      float64 `json:"weight" binding:"gte=0,lte=1000"`
}

type WorkoutExerciseDTO struct {
	ExcerciseID   string          `json:"exercise_id" binding:"required"`
	ExcerciseName string          `json:"exercise_name,omitempty"`
	Sets          []WorkoutSetDTO `json:"sets" binding:"required,min=1,dive"`
}

type WorkoutRegisterDTO struct {
	RoutineID   string               `json:"-"`
	RoutineName string               `json:"-"`
	UserID      string               `json:"-"`
	Exercises   []WorkoutExerciseDTO `json:"exercises" binding:"omitempty,dive"`
}

type WorkoutResponseDTO struct {
	ID          string               `json:"id"`
	UserID      string               `json:"user_id"`
	RoutineID   string               `json:"routine_id"`
	RoutineName string               `json:"RoutineName"`
	Exercises   []WorkoutExerciseDTO `json:"exercises"`
	DoneAt      time.Time            `json:"DoneAt"`
}

func GetModelWorkoutRegisterDTO(dto *WorkoutRegisterDTO) (models.Workout, error) {
	routineOID, err := utils.GetObjectIDFromStringID(dto.RoutineID)
	if err != nil {
		return models.Workout{}, fmt.Errorf("ID de rutina con formato inválido: %w", err)
	}

	userOID, err := utils.GetObjectIDFromStringID(dto.UserID)
	if err != nil {
		return models.Workout{}, fmt.Errorf("ID de usuario con formato inválido: %w", err)
	}

	exercisesModel := make([]models.WorkoutExercise, 0, len(dto.Exercises))
	for _, ex := range dto.Exercises {
		exOID, err := utils.GetObjectIDFromStringID(ex.ExcerciseID)
		if err != nil {
			return models.Workout{}, fmt.Errorf("ID de ejercicio con formato inválido: %w", err)
		}
		setsModel := make([]models.WorkoutSet, 0, len(ex.Sets))
		for _, s := range ex.Sets {
			setsModel = append(setsModel, models.WorkoutSet{
				SetNumber:   s.SetNumber,
				Repetitions: s.Repetitions,
				Weight:      s.Weight,
			})
		}
		exercisesModel = append(exercisesModel, models.WorkoutExercise{
			ExcerciseID:   exOID,
			ExcerciseName: ex.ExcerciseName,
			Sets:          setsModel,
		})
	}

	return models.Workout{
		RoutineID:   routineOID,
		UserID:      userOID,
		RoutineName: dto.RoutineName,
		Exercises:   exercisesModel,
	}, nil
}

func NewWorkoutResponseDTO(workout models.Workout) *WorkoutResponseDTO {
	exercisesDTO := make([]WorkoutExerciseDTO, 0, len(workout.Exercises))
	for _, ex := range workout.Exercises {
		setsDTO := make([]WorkoutSetDTO, 0, len(ex.Sets))
		for _, s := range ex.Sets {
			setsDTO = append(setsDTO, WorkoutSetDTO{
				SetNumber:   s.SetNumber,
				Repetitions: s.Repetitions,
				Weight:      s.Weight,
			})
		}
		exercisesDTO = append(exercisesDTO, WorkoutExerciseDTO{
			ExcerciseID:   utils.GetStringIDFromObjectID(ex.ExcerciseID),
			ExcerciseName: ex.ExcerciseName,
			Sets:          setsDTO,
		})
	}

	return &WorkoutResponseDTO{
		ID:          utils.GetStringIDFromObjectID(workout.ID),
		UserID:      utils.GetStringIDFromObjectID(workout.UserID),
		RoutineID:   utils.GetStringIDFromObjectID(workout.RoutineID),
		RoutineName: workout.RoutineName,
		Exercises:   exercisesDTO,
		DoneAt:      workout.Date,
	}
}

type WorkoutStatsDTO struct {
	TotalWorkouts    int                //cantidad total de workouts del user
	WeeklyFrequency  float64            // promedio de entrenamientos desde que se realizop el primero (ir contando la cantidad de dias que hay entre entrenamientos (desde el primero hasta el ult) y dividir por la cantidad de entrenamientos)
	MostUsedRoutines []RoutineUsageDTO  //ranking de rutinas mas usadas
	ProgressOverTime []ProgressPointDTO //para grafica entrenamientos-dias
}

type RoutineUsageDTO struct {
	RoutineName string
	Count       int
}

type ProgressPointDTO struct {
	Date  string
	Count int
}

type WorkoutDeleteDTO struct {
	RoutineID string
	UserID    string
}
