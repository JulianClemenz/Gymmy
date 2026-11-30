package dto

type TopUsedExcerciseDTO struct {
	ExcerciseID   string `json:"exercise_id"`
	ExcerciseName string `json:"exercise_name"`
	Count         int    `json:"count"`
}

// 1. Overview Ejecutivo, Embudo y Riesgo de Abandono (Churn)
type AdminOverviewAnalyticsDTO struct {
	Range               string                   `json:"range"`
	TotalUsers          int                      `json:"total_users"`
	TotalClients        int                      `json:"total_clients"`
	ActiveUsers7d       int                      `json:"active_users_7d"`
	ActiveUsers30d      int                      `json:"active_users_30d"`
	LiveSessions        int                      `json:"live_sessions"`
	TotalWorkouts       int                      `json:"total_workouts"`
	WorkoutsInRange     int                      `json:"workouts_in_range"`
	GlobalVolumeTons    float64                  `json:"global_volume_tons"`
	AvgWeeklyFrequency  float64                  `json:"avg_weekly_frequency"`
	AvgWorkoutMinutes   int                      `json:"avg_workout_minutes"`
	AvgRPE              float64                  `json:"avg_rpe"`
	Funnel              []FunnelStageDTO         `json:"funnel"`
	ChurnRiskUsers      []ChurnRiskUserDTO       `json:"churn_risk_users"`
	ActivityTrend       []AdminActivityPointDTO  `json:"activity_trend"`
}

type FunnelStageDTO struct {
	Stage      string  `json:"stage"`
	Users      int     `json:"users"`
	Percentage float64 `json:"percentage"`
}

type ChurnRiskUserDTO struct {
	UserID               string `json:"user_id"`
	FullName             string `json:"full_name"`
	Email                string `json:"email"`
	Experience           string `json:"experience"`
	Objetive             string `json:"objetive"`
	TotalWorkouts        int    `json:"total_workouts"`
	DaysSinceLastWorkout int    `json:"days_since_last_workout"`
	DaysSinceLastLogin   int    `json:"days_since_last_login"`
	RiskLevel            string `json:"risk_level"` // "high" | "medium" | "onboarding"
	StatusSummary        string `json:"status_summary"`
}

type AdminActivityPointDTO struct {
	Period       string  `json:"period"`
	Workouts     int     `json:"workouts"`
	ActiveUsers  int     `json:"active_users"`
	VolumeTons   float64 `json:"volume_tons"`
}

// 2. Inteligencia de Catálogo (Intención vs. Realidad)
type AdminCatalogAnalyticsDTO struct {
	TotalExercises      int                        `json:"total_exercises"`
	TotalTemplates      int                        `json:"total_templates"`
	OrphanCount         int                        `json:"orphan_count"`
	HighSkipCount       int                        `json:"high_skip_count"`
	Exercises           []CatalogExerciseStatDTO   `json:"exercises"`
	ContentGaps         []ContentGapAlertDTO       `json:"content_gaps"`
}

type CatalogExerciseStatDTO struct {
	ExerciseID          string  `json:"exercise_id"`
	Name                string  `json:"name"`
	Category            string  `json:"category"`
	MuscleGroup         string  `json:"muscle_group"`
	Difficulty          string  `json:"difficulty"`
	RoutineAppearances  int     `json:"routine_appearances"`
	WorkoutAppearances  int     `json:"workout_appearances"`
	TotalSetsLogged     int     `json:"total_sets_logged"`
	ExpectedAppearances int     `json:"expected_appearances"`
	SkipRatePct         float64 `json:"skip_rate_pct"`
	Status              string  `json:"status"` // "star" | "healthy" | "skipped" | "orphan"
}

type ContentGapAlertDTO struct {
	Severity       string `json:"severity"` // "warning" | "info" | "ok"
	Segment        string `json:"segment"`
	UsersPct       float64 `json:"users_pct"`
	CatalogPct     float64 `json:"catalog_pct"`
	Recommendation string `json:"recommendation"`
}

// 3. Demografía, Horarios Pico y Progreso Colectivo
type AdminDemographicsDTO struct {
	PeakWindowSummary    string                       `json:"peak_window_summary"`
	AvgBMI               float64                      `json:"avg_bmi"`
	PeakHeatmap          []PeakHourCellDTO            `json:"peak_heatmap"`
	ByExperience         []SegmentCountDTO            `json:"by_experience"`
	ByObjetive           []SegmentCountDTO            `json:"by_objetive"`
	ByAgeRange           []SegmentCountDTO            `json:"by_age_range"`
	ProgressByExperience []ExperienceCollectiveKPI    `json:"progress_by_experience"`
}

type PeakHourCellDTO struct {
	DayIndex int    `json:"day_index"` // 0=Lun .. 6=Dom
	DayName  string `json:"day_name"`
	Hour     int    `json:"hour"`      // 0..23
	Workouts int    `json:"workouts"`
	Sessions int    `json:"sessions"`
}

type SegmentCountDTO struct {
	Label      string  `json:"label"`
	Key        string  `json:"key"`
	Count      int     `json:"count"`
	Percentage float64 `json:"percentage"`
}

type ExperienceCollectiveKPI struct {
	Experience          string  `json:"experience"`
	UsersCount          int     `json:"users_count"`
	AvgWeeklyWorkouts   float64 `json:"avg_weekly_workouts"`
	AvgVolumePerWorkout float64 `json:"avg_volume_per_workout"`
	AvgRPE              float64 `json:"avg_rpe"`
}
