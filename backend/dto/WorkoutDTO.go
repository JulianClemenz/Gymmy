package dto

import (
	"AppFitness/models"
	"AppFitness/utils"
	"fmt"
	"math"
	"time"
)

type WorkoutSetDTO struct {
	SetNumber   int     `json:"set_number" binding:"required,gt=0"`
	Repetitions int     `json:"repetitions" binding:"required,gt=0,lte=1000"`
	Weight      float64 `json:"weight" binding:"gte=0,lte=1500"`
}

type WorkoutExerciseDTO struct {
	ExcerciseID   string          `json:"exercise_id" binding:"required"`
	ExcerciseName string          `json:"exercise_name,omitempty"`
	MuscleGroup   string          `json:"muscle_group,omitempty"`
	Category      string          `json:"category,omitempty"`
	Sets          []WorkoutSetDTO `json:"sets" binding:"required,min=1,dive"`
}

type WorkoutRegisterDTO struct {
	RoutineID       string               `json:"-"`
	RoutineName     string               `json:"-"`
	UserID          string               `json:"-"`
	DurationSeconds int                  `json:"duration_seconds"`
	RPE             int                  `json:"rpe"`
	Notes           string               `json:"notes"`
	Exercises       []WorkoutExerciseDTO `json:"exercises" binding:"omitempty,dive"`
}

type WorkoutResponseDTO struct {
	ID              string               `json:"id"`
	UserID          string               `json:"user_id"`
	RoutineID       string               `json:"routine_id"`
	RoutineName     string               `json:"routine_name"`
	Exercises       []WorkoutExerciseDTO `json:"exercises"`
	DurationSeconds int                  `json:"duration_seconds"`
	RPE             int                  `json:"rpe"`
	Notes           string               `json:"notes"`
	TotalVolume     float64              `json:"total_volume"`
	DoneAt          time.Time            `json:"done_at"`
}

func ComputeWorkoutVolume(exercises []models.WorkoutExercise) float64 {
	var vol float64
	for _, ex := range exercises {
		for _, s := range ex.Sets {
			if s.Weight > 0 && s.Repetitions > 0 {
				vol += float64(s.Repetitions) * s.Weight
			}
		}
	}
	return math.Round(vol*10) / 10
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
		RoutineID:       routineOID,
		UserID:          userOID,
		RoutineName:     dto.RoutineName,
		Exercises:       exercisesModel,
		DurationSeconds: dto.DurationSeconds,
		RPE:             dto.RPE,
		Notes:           dto.Notes,
		TotalVolume:     ComputeWorkoutVolume(exercisesModel),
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

	vol := workout.TotalVolume
	if vol <= 0 {
		vol = ComputeWorkoutVolume(workout.Exercises)
	}

	return &WorkoutResponseDTO{
		ID:              utils.GetStringIDFromObjectID(workout.ID),
		UserID:          utils.GetStringIDFromObjectID(workout.UserID),
		RoutineID:       utils.GetStringIDFromObjectID(workout.RoutineID),
		RoutineName:     workout.RoutineName,
		Exercises:       exercisesDTO,
		DurationSeconds: workout.DurationSeconds,
		RPE:             workout.RPE,
		Notes:           workout.Notes,
		TotalVolume:     vol,
		DoneAt:          workout.Date,
	}
}

// Prefill & Sobrecarga Progresiva para Entrenamiento en Vivo
type WorkoutPrefillDTO struct {
	RoutineID   string                    `json:"routine_id"`
	RoutineName string                    `json:"routine_name"`
	Description string                    `json:"description"`
	LastTrained *time.Time                `json:"last_trained,omitempty"`
	Exercises   []WorkoutPrefillItemDTO   `json:"exercises"`
}

type WorkoutPrefillItemDTO struct {
	ExerciseID            string          `json:"exercise_id"`
	ExerciseName          string          `json:"exercise_name"`
	MainMuscleGroup       string          `json:"main_muscle_group"`
	Category              string          `json:"category"`
	Example               string          `json:"example"`
	Instructions          string          `json:"instructions"`
	PlannedSeries         int             `json:"planned_series"`
	PlannedRepetitions    int             `json:"planned_repetitions"`
	PlannedWeight         string          `json:"planned_weight"`
	RestSeconds           int             `json:"rest_seconds"`
	PrefilledSets         []WorkoutSetDTO `json:"prefilled_sets"`
	LastMaxWeight         float64         `json:"last_max_weight"`
	SuggestIncreaseWeight bool            `json:"suggest_increase_weight"`
	SuggestedWeight       float64         `json:"suggested_weight"`
	OverloadMessage       string          `json:"overload_message,omitempty"`
}

// Analítica Avanzada 360° de Usuario
type UserAdvancedAnalyticsDTO struct {
	Range                string                   `json:"range"`
	TotalWorkouts        int                      `json:"total_workouts"`
	WorkoutsInRange      int                      `json:"workouts_in_range"`
	WorkoutsThisWeek     int                      `json:"workouts_this_week"`
	WeeklyGoal           int                      `json:"weekly_goal"`
	CurrentStreakWeeks   int                      `json:"current_streak_weeks"`
	BestStreakWeeks      int                      `json:"best_streak_weeks"`
	WeeklyFrequency      float64                  `json:"weekly_frequency"`
	TotalVolumeKg        float64                  `json:"total_volume_kg"`
	VolumeThisWeekKg     float64                  `json:"volume_this_week_kg"`
	VolumeChangePct      float64                  `json:"volume_change_pct"`
	AvgDurationMinutes   int                      `json:"avg_duration_minutes"`
	AvgRPE               float64                  `json:"avg_rpe"`
	AdherencePct         float64                  `json:"adherence_pct"`
	MostUsedRoutines     []RoutineUsageDTO        `json:"most_used_routines"`
	ExerciseProgress     []ExerciseProgressDTO    `json:"exercise_progress"`
	MuscleDistribution   []DistributionItemDTO    `json:"muscle_distribution"`
	CategoryDistribution []DistributionItemDTO    `json:"category_distribution"`
	PlannedVsActual      []PlannedVsActualItemDTO `json:"planned_vs_actual"`
	VolumeOverTime       []VolumeTrendPointDTO    `json:"volume_over_time"`
	ActivityHeatmap      []HeatmapDayDTO          `json:"activity_heatmap"`
	Insights             []CoachInsightDTO        `json:"insights"`
}

type ExerciseProgressDTO struct {
	ExerciseID   string                  `json:"exercise_id"`
	ExerciseName string                  `json:"exercise_name"`
	MuscleGroup  string                  `json:"muscle_group"`
	Category     string                  `json:"category"`
	MaxWeight    float64                 `json:"max_weight"`
	Best1RM      float64                 `json:"best_1rm"`
	BestSetLabel string                  `json:"best_set_label"`
	TotalSets    int                     `json:"total_sets"`
	TotalVolume  float64                 `json:"total_volume"`
	Timeline     []ExerciseTimePointDTO  `json:"timeline"`
}

type ExerciseTimePointDTO struct {
	Date          string  `json:"date"`
	MaxWeight     float64 `json:"max_weight"`
	Estimated1RM  float64 `json:"estimated_1rm"`
	SessionVolume float64 `json:"session_volume"`
}

type DistributionItemDTO struct {
	Label      string  `json:"label"`
	Sets       int     `json:"sets"`
	Volume     float64 `json:"volume"`
	Percentage float64 `json:"percentage"`
}

type PlannedVsActualItemDTO struct {
	RoutineID      string  `json:"routine_id"`
	RoutineName    string  `json:"routine_name"`
	SessionsCount  int     `json:"sessions_count"`
	PlannedSets    int     `json:"planned_sets"`
	AvgActualSets  float64 `json:"avg_actual_sets"`
	CompletionPct  float64 `json:"completion_pct"`
}

type VolumeTrendPointDTO struct {
	Period   string  `json:"period"`
	Workouts int     `json:"workouts"`
	VolumeKg float64 `json:"volume_kg"`
}

type HeatmapDayDTO struct {
	Date     string  `json:"date"`
	Workouts int     `json:"workouts"`
	VolumeKg float64 `json:"volume_kg"`
}

type CoachInsightDTO struct {
	Type    string `json:"type"` // "positive", "warning", "tip"
	Title   string `json:"title"`
	Message string `json:"message"`
}

// Legacy stats DTO preservado por compatibilidad
type WorkoutStatsDTO struct {
	TotalWorkouts    int                `json:"total_workouts"`
	WeeklyFrequency  float64            `json:"weekly_frequency"`
	MostUsedRoutines []RoutineUsageDTO  `json:"most_used_routines"`
	ProgressOverTime []ProgressPointDTO `json:"progress_over_time"`
}

type RoutineUsageDTO struct {
	RoutineName string `json:"routine_name"`
	Count       int    `json:"count"`
}

type ProgressPointDTO struct {
	Date  string `json:"date"`
	Count int    `json:"count"`
}

type WorkoutDeleteDTO struct {
	RoutineID string
	UserID    string
}
