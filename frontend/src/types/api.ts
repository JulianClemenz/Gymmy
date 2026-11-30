export interface WeightEntry {
  date: string;
  weight: number;
  note?: string;
}

export interface UserProfile {
  id: string;
  name: string;
  last_name: string;
  user_name: string;
  email: string;
  birth_date: string;
  weight: number;
  height: number;
  bmi: number;
  bmi_category: string;
  experience: 'beginner' | 'intermediate' | 'advanced' | string;
  objetive: 'lose_weight' | 'gain_weight' | 'maintain' | string;
  weekly_goal: number;
  weight_history: WeightEntry[];
  is_active?: boolean;
  role: 'admin' | 'client' | string;
  creation_date: string;
}

export interface LoginResponse {
  access_token: string;
  refresh_token: string;
  user: UserProfile;
}

export interface Exercise {
  id: string;
  name: string;
  description: string;
  creator_user_id: string;
  category: 'strength' | 'cardio' | 'flexibility' | 'balance' | string;
  main_muscle_group: string;
  difficult_level: string;
  example: string;
  instructions: string;
  recommendation_reason?: string;
  match_score?: number;
  creation_date: string;
  edition_date: string;
}

export interface ExerciseInRoutine {
  exercise_id: string;
  exercise_name?: string;
  main_muscle_group?: string;
  category?: string;
  difficult_level?: string;
  example?: string;
  repetitions: number;
  series: number;
  weight: string;
  rest_seconds: number;
}

export interface Routine {
  id: string;
  name: string;
  description: string;
  creator_user_id: string;
  is_template: boolean;
  target_experience?: string;
  target_objetive?: string;
  cloned_from_id?: string;
  is_recommended?: boolean;
  recommendation_reason?: string;
  exercise_list: ExerciseInRoutine[];
  creation_date: string;
  edition_date: string;
}

export interface WorkoutSet {
  set_number: number;
  repetitions: number;
  weight: number;
}

export interface WorkoutExercise {
  exercise_id: string;
  exercise_name?: string;
  muscle_group?: string;
  category?: string;
  sets: WorkoutSet[];
}

export interface Workout {
  id: string;
  user_id: string;
  routine_id: string;
  routine_name: string;
  exercises: WorkoutExercise[];
  duration_seconds: number;
  rpe: number;
  notes: string;
  total_volume: number;
  done_at: string;
}

export interface WorkoutPrefillItem {
  exercise_id: string;
  exercise_name: string;
  main_muscle_group: string;
  category: string;
  example: string;
  instructions: string;
  planned_series: number;
  planned_repetitions: number;
  planned_weight: string;
  rest_seconds: number;
  prefilled_sets: WorkoutSet[];
  last_max_weight: number;
  suggest_increase_weight: boolean;
  suggested_weight: number;
  overload_message?: string;
}

export interface WorkoutPrefill {
  routine_id: string;
  routine_name: string;
  description: string;
  last_trained?: string;
  exercises: WorkoutPrefillItem[];
}

export interface ExerciseTimePoint {
  date: string;
  max_weight: number;
  estimated_1rm: number;
  session_volume: number;
}

export interface ExerciseProgress {
  exercise_id: string;
  exercise_name: string;
  muscle_group: string;
  category: string;
  max_weight: number;
  best_1rm: number;
  best_set_label: string;
  total_sets: number;
  total_volume: number;
  timeline: ExerciseTimePoint[];
}

export interface DistributionItem {
  label: string;
  sets: number;
  volume: number;
  percentage: number;
}

export interface PlannedVsActualItem {
  routine_id: string;
  routine_name: string;
  sessions_count: number;
  planned_sets: number;
  avg_actual_sets: number;
  completion_pct: number;
}

export interface VolumeTrendPoint {
  period: string;
  workouts: number;
  volume_kg: number;
}

export interface HeatmapDay {
  date: string;
  workouts: number;
  volume_kg: number;
}

export interface CoachInsight {
  type: 'positive' | 'warning' | 'tip' | string;
  title: string;
  message: string;
}

export interface UserAdvancedAnalytics {
  range: string;
  total_workouts: number;
  workouts_in_range: number;
  workouts_this_week: number;
  weekly_goal: number;
  current_streak_weeks: number;
  best_streak_weeks: number;
  weekly_frequency: number;
  total_volume_kg: number;
  volume_this_week_kg: number;
  volume_change_pct: number;
  avg_duration_minutes: number;
  avg_rpe: number;
  adherence_pct: number;
  most_used_routines: { routine_name: string; count: number }[];
  exercise_progress: ExerciseProgress[];
  muscle_distribution: DistributionItem[];
  category_distribution: DistributionItem[];
  planned_vs_actual: PlannedVsActualItem[];
  volume_over_time: VolumeTrendPoint[];
  activity_heatmap: HeatmapDay[];
  insights: CoachInsight[];
}

// Admin Types
export interface FunnelStage {
  stage: string;
  users: number;
  percentage: number;
}

export interface ChurnRiskUser {
  user_id: string;
  full_name: string;
  email: string;
  experience: string;
  objetive: string;
  total_workouts: number;
  days_since_last_workout: number;
  days_since_last_login: number;
  risk_level: 'high' | 'medium' | 'onboarding' | string;
  status_summary: string;
}

export interface AdminOverviewAnalytics {
  range: string;
  total_users: number;
  total_clients: number;
  active_users_7d: number;
  active_users_30d: number;
  live_sessions: number;
  total_workouts: number;
  workouts_in_range: number;
  global_volume_tons: number;
  avg_weekly_frequency: number;
  avg_workout_minutes: number;
  avg_rpe: number;
  funnel: FunnelStage[];
  churn_risk_users: ChurnRiskUser[];
  activity_trend: {
    period: string;
    workouts: number;
    active_users: number;
    volume_tons: number;
  }[];
}

export interface CatalogExerciseStat {
  exercise_id: string;
  name: string;
  category: string;
  muscle_group: string;
  difficulty: string;
  routine_appearances: number;
  workout_appearances: number;
  total_sets_logged: number;
  expected_appearances: number;
  skip_rate_pct: number;
  status: 'star' | 'healthy' | 'skipped' | 'orphan' | string;
}

export interface ContentGapAlert {
  severity: 'warning' | 'info' | 'ok' | string;
  segment: string;
  users_pct: number;
  catalog_pct: number;
  recommendation: string;
}

export interface AdminCatalogAnalytics {
  total_exercises: number;
  total_templates: number;
  orphan_count: number;
  high_skip_count: number;
  exercises: CatalogExerciseStat[];
  content_gaps: ContentGapAlert[];
}

export interface PeakHourCell {
  day_index: number;
  day_name: string;
  hour: number;
  workouts: number;
  sessions: number;
}

export interface SegmentCount {
  label: string;
  key: string;
  count: number;
  percentage: number;
}

export interface ExperienceCollectiveKPI {
  experience: string;
  users_count: number;
  avg_weekly_workouts: number;
  avg_volume_per_workout: number;
  avg_rpe: number;
}

export interface AdminDemographicsAnalytics {
  peak_window_summary: string;
  avg_bmi: number;
  peak_heatmap: PeakHourCell[];
  by_experience: SegmentCount[];
  by_objetive: SegmentCount[];
  by_age_range: SegmentCount[];
  progress_by_experience: ExperienceCollectiveKPI[];
}
